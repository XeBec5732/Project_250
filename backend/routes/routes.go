// Package routes wires URLs to handlers using Go 1.22+ method-aware ServeMux patterns.
package routes

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/handlers"
	mw "github.com/stjoseph-khulna/school-website/backend/middleware"
)

// contentResources share identical public (read) and admin (CRUD) endpoints.
var contentResources = []string{"teachers", "administration", "activities", "sports", "achievements", "facilities", "gallery", "alumni"}

func New(h *handlers.Handler) http.Handler {
	mux := http.NewServeMux()

	// ---------- public API ----------
	mux.HandleFunc("GET /api/health", h.Health)
	mux.HandleFunc("GET /api/school", h.GetSchool)
	mux.HandleFunc("GET /api/visitors", h.VisitorStats)
	mux.HandleFunc("POST /api/visitors/track", h.TrackVisit)
	mux.HandleFunc("GET /api/notices", h.ListNotices)
	mux.HandleFunc("GET /api/notices/{id}", h.GetNotice)
	for _, name := range contentResources {
		mux.HandleFunc("GET /api/"+name, h.PublicList(name))
		mux.HandleFunc("GET /api/"+name+"/{id}", h.PublicGet(name))
	}
	admissionLimiter := mw.NewRateLimiter(10, time.Hour, h.Cfg.TrustProxy)
	mux.Handle("POST /api/admissions", admissionLimiter.Middleware(http.HandlerFunc(h.SubmitAdmission)))

	// ---------- admin auth ----------
	loginLimiter := mw.NewRateLimiter(10, 15*time.Minute, h.Cfg.TrustProxy)
	mux.Handle("POST /api/admin/login", loginLimiter.Middleware(http.HandlerFunc(h.Login)))
	mux.HandleFunc("POST /api/admin/logout", h.Logout)

	// ---------- protected admin API ----------
	auth := mw.RequireAdmin(h.Auth)
	admin := func(pattern string, fn http.HandlerFunc) { mux.Handle(pattern, auth(fn)) }
	super := func(pattern string, fn http.HandlerFunc) { mux.Handle(pattern, auth(mw.RequireSuperAdmin(fn))) }

	admin("GET /api/admin/me", h.Me)
	admin("PUT /api/admin/me/password", h.ChangePassword)
	admin("GET /api/admin/dashboard", h.DashboardStats)
	admin("GET /api/admin/schema", h.Schema)
	admin("PUT /api/admin/school", h.UpdateSchool)
	admin("POST /api/admin/uploads", h.Upload)

	for _, name := range contentResources {
		base := "/api/admin/" + name
		admin("GET "+base, h.AdminList(name))
		admin("GET "+base+"/{id}", h.AdminGet(name))
		admin("POST "+base, h.AdminCreate(name))
		admin("PUT "+base+"/{id}", h.AdminUpdate(name))
		admin("DELETE "+base+"/{id}", h.AdminDelete(name))
	}

	admin("GET /api/admin/notices", h.AdminListNotices)
	admin("GET /api/admin/notices/{id}", h.AdminGetNotice)
	admin("POST /api/admin/notices", h.CreateNotice)
	admin("PUT /api/admin/notices/{id}", h.UpdateNotice)
	admin("PATCH /api/admin/notices/{id}/pin", h.PinNotice)
	admin("DELETE /api/admin/notices/{id}", h.DeleteNotice)

	admin("GET /api/admin/admissions", h.ListAdmissions)
	admin("GET /api/admin/admissions/{id}", h.GetAdmission)
	admin("PATCH /api/admin/admissions/{id}", h.UpdateAdmissionStatus)
	super("DELETE /api/admin/admissions/{id}", h.DeleteAdmission)

	super("GET /api/admin/admins", h.ListAdmins)
	super("POST /api/admin/admins", h.CreateAdmin)
	super("PATCH /api/admin/admins/{id}", h.SetAdminActive)
	super("DELETE /api/admin/admins/{id}", h.DeleteAdmin)

	mux.HandleFunc("GET /api/stats", h.PublicStats)

	// ---------- teacher portal ----------
	portalLimiter := mw.NewRateLimiter(10, 15*time.Minute, h.Cfg.TrustProxy)
	mux.Handle("POST /api/teacher/login", portalLimiter.Middleware(http.HandlerFunc(h.TeacherLogin)))
	mux.HandleFunc("POST /api/teacher/logout", h.TeacherLogout())
	teacher := func(pattern string, fn http.HandlerFunc) { mux.Handle(pattern, mw.RequireTeacher(h.Portal)(fn)) }
	teacher("GET /api/teacher/me", h.TeacherMe)
	teacher("PUT /api/teacher/me/password", h.TeacherChangePassword)
	teacher("GET /api/teacher/meta", h.TeacherMeta)
	teacher("GET /api/teacher/overview", h.TeacherOverview)
	teacher("GET /api/teacher/students", h.TeacherListStudents)
	teacher("POST /api/teacher/students", h.TeacherCreateStudent)
	teacher("GET /api/teacher/students/{id}", h.TeacherGetStudent)
	teacher("PUT /api/teacher/students/{id}", h.TeacherUpdateStudent)
	teacher("DELETE /api/teacher/students/{id}", h.TeacherDeleteStudent)
	teacher("PUT /api/teacher/students/{id}/password", h.TeacherSetStudentPassword)
	teacher("POST /api/teacher/achievements", h.TeacherAddAchievement)
	teacher("DELETE /api/teacher/achievements/{id}", h.TeacherDeleteAchievement)
	teacher("POST /api/teacher/exams", h.TeacherCreateExam)
	teacher("PATCH /api/teacher/exams/{id}", h.TeacherPublishExam)
	teacher("GET /api/teacher/marksheet", h.TeacherMarkSheet)
	teacher("PUT /api/teacher/results", h.TeacherSaveMarks)
	teacher("POST /api/teacher/results/import", h.TeacherImportMarks)
	teacher("GET /api/teacher/results/template", h.TeacherMarksTemplate)
	teacher("POST /api/teacher/uploads", h.Upload)

	// ---------- student portal ----------
	mux.Handle("POST /api/student/login", portalLimiter.Middleware(http.HandlerFunc(h.StudentLogin)))
	mux.HandleFunc("POST /api/student/logout", h.StudentLogout())
	student := func(pattern string, fn http.HandlerFunc) { mux.Handle(pattern, mw.RequireStudent(h.Portal)(fn)) }
	student("GET /api/student/me", h.StudentMe)
	student("GET /api/student/results", h.StudentResults)
	student("PUT /api/student/me/password", h.StudentChangePassword)

	// ---------- admin: teacher login accounts ----------
	admin("GET /api/admin/teacher-accounts", h.ListTeacherAccounts)
	admin("POST /api/admin/teacher-accounts", h.CreateTeacherAccount)
	admin("PATCH /api/admin/teacher-accounts/{id}", h.UpdateTeacherAccount)
	admin("DELETE /api/admin/teacher-accounts/{id}", h.DeleteTeacherAccount)

	// JSON 404 for unknown API paths (one per method so it never conflicts with "GET /")
	for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		mux.HandleFunc(m+" /api/", h.NotFoundAPI)
	}

	// ---------- static files ----------
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", noDirListing(h.Cfg.UploadDir, true)))
	mux.Handle("GET /", noDirListing(h.Cfg.FrontendDir, false))

	var handler http.Handler = mux
	return mw.Chain(handler,
		mw.Recoverer,
		mw.Logger,
		mw.SecurityHeaders,
		mw.CORS(h.Cfg.AllowedOrigins),
		apiNoStore,
	)
}

// apiNoStore marks every /api/ response as non-cacheable.
func apiNoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// noDirListing serves files from root but returns 404 for directories that
// have no index.html, so folder contents are never listed.
func noDirListing(root string, forceDownloadSafe bool) http.Handler {
	fs := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(root, filepath.FromSlash(filepath.Clean("/"+r.URL.Path)))
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			if _, err := os.Stat(filepath.Join(p, "index.html")); err != nil {
				http.NotFound(w, r)
				return
			}
		}
		if forceDownloadSafe {
			// uploaded files are never executed as active content in the page's origin
			w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; sandbox")
		}
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})
}
