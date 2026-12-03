// Package middleware provides HTTP middleware: logging, panic recovery,
// security headers, CORS, rate limiting, authentication and authorization.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/services"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type Middleware func(http.Handler) http.Handler

// Chain applies middleware so the first listed runs first.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// ---------- logging ----------

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", sw.status,
			"bytes", sw.bytes, "duration_ms", time.Since(start).Milliseconds())
	})
}

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic", "error", rec, "stack", string(debug.Stack()))
				utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error."})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ---------- security headers ----------

func SecurityHeaders(next http.Handler) http.Handler {
	csp := "default-src 'self'; " +
		"script-src 'self'; " +
		"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
		"font-src 'self' https://fonts.gstatic.com; " +
		"img-src 'self' data: https:; " +
		"frame-src https://www.google.com https://maps.google.com; " +
		"connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", csp)
		next.ServeHTTP(w, r)
	})
}

// NoStore stops browsers/proxies caching private API responses.
func NoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// ---------- CORS (only needed if the frontend is served from another origin) ----------

func CORS(allowed []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && slices.Contains(allowed, origin) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Content-Type, X-Requested-With")
				h.Add("Vary", "Origin")
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ---------- rate limiting (fixed window, in memory) ----------

type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]*bucket
	trust   bool
}

type bucket struct {
	count int
	reset time.Time
}

func NewRateLimiter(limit int, window time.Duration, trustProxy bool) *RateLimiter {
	rl := &RateLimiter{limit: limit, window: window, buckets: map[string]*bucket{}, trust: trustProxy}
	go func() { // periodic cleanup
		for range time.Tick(window) {
			rl.mu.Lock()
			now := time.Now()
			for k, b := range rl.buckets {
				if now.After(b.reset) {
					delete(rl.buckets, k)
				}
			}
			rl.mu.Unlock()
		}
	}()
	return rl
}

func (rl *RateLimiter) Allow(key string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok || now.After(b.reset) {
		b = &bucket{reset: now.Add(rl.window)}
		rl.buckets[key] = b
	}
	b.count++
	return b.count <= rl.limit, time.Until(b.reset)
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, retry := rl.Allow(utils.ClientIP(r, rl.trust) + r.URL.Path)
		if !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
			utils.WriteError(w, utils.NewError(http.StatusTooManyRequests, "Too many attempts. Please wait and try again."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---------- authentication & authorization ----------

type ctxKey int

const adminKey ctxKey = 1

const SessionCookie = "sj_admin"

// CurrentAdmin returns the authenticated admin stored by RequireAdmin.
func CurrentAdmin(r *http.Request) *models.Admin {
	a, _ := r.Context().Value(adminKey).(*models.Admin)
	return a
}

// RequireAdmin validates the session cookie. For state-changing requests it
// also requires the X-Requested-With header: browsers cannot add custom headers
// to cross-site form posts, so together with SameSite=Strict cookies this
// blocks CSRF.
func RequireAdmin(auth *services.AuthService) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(SessionCookie)
			if err != nil {
				utils.WriteError(w, utils.ErrUnauthorized)
				return
			}
			admin, err := auth.Authenticate(r.Context(), c.Value)
			if err != nil {
				utils.WriteError(w, err)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Requested-With") != "fetch" {
				utils.WriteError(w, utils.NewError(http.StatusForbidden, "Missing CSRF header."))
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), adminKey, admin)))
		})
	}
}

// RequireSuperAdmin must run after RequireAdmin.
func RequireSuperAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !CurrentAdmin(r).IsSuperAdmin() {
			utils.WriteError(w, utils.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---------- teacher & student portals ----------

const (
	teacherKey ctxKey = 2
	studentKey ctxKey = 3

	TeacherCookie = "sj_teacher"
	StudentCookie = "sj_student"
)

func CurrentTeacher(r *http.Request) *models.TeacherAccount {
	t, _ := r.Context().Value(teacherKey).(*models.TeacherAccount)
	return t
}

func CurrentStudentID(r *http.Request) int64 {
	id, _ := r.Context().Value(studentKey).(int64)
	return id
}

func csrfOK(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead || r.Header.Get("X-Requested-With") == "fetch"
}

// RequireTeacher protects /api/teacher/* (session cookie + CSRF header).
func RequireTeacher(p *services.PortalService) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(TeacherCookie)
			if err != nil {
				utils.WriteError(w, utils.ErrUnauthorized)
				return
			}
			t, err := p.Teacher(r.Context(), c.Value)
			if err != nil {
				utils.WriteError(w, err)
				return
			}
			if !csrfOK(r) {
				utils.WriteError(w, utils.NewError(http.StatusForbidden, "Missing CSRF header."))
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), teacherKey, t)))
		})
	}
}

// RequireStudent protects /api/student/*. A student can only ever reach their own
// record: the student id comes from the session, never from the URL.
func RequireStudent(p *services.PortalService) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(StudentCookie)
			if err != nil {
				utils.WriteError(w, utils.ErrUnauthorized)
				return
			}
			id, err := p.StudentID(r.Context(), c.Value)
			if err != nil {
				utils.WriteError(w, err)
				return
			}
			if !csrfOK(r) {
				utils.WriteError(w, utils.NewError(http.StatusForbidden, "Missing CSRF header."))
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), studentKey, id)))
		})
	}
}
