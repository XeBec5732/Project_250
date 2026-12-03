package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// PublicList / PublicGet serve read-only content to the website.
func (h *Handler) PublicList(name string) http.HandlerFunc {
	res := models.Resources[name]
	return func(w http.ResponseWriter, r *http.Request) { h.listResource(w, r, res, true) }
}

func (h *Handler) PublicGet(name string) http.HandlerFunc {
	res := models.Resources[name]
	return func(w http.ResponseWriter, r *http.Request) { h.getResource(w, r, res, true) }
}

func (h *Handler) GetSchool(w http.ResponseWriter, r *http.Request) {
	info, err := h.School.Get(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, info)
}

// ---------- notices ----------

func (h *Handler) ListNotices(w http.ResponseWriter, r *http.Request) {
	h.listNotices(w, r, true)
}

func (h *Handler) listNotices(w http.ResponseWriter, r *http.Request, public bool) {
	q := r.URL.Query()
	limit, offset, page := utils.Pagination(r, 10, 100)
	f := models.NoticeFilter{
		Search: strings.TrimSpace(q.Get("q")), Category: q.Get("category"),
		Public: public, Limit: limit, Offset: offset,
	}
	if len(f.Search) > 100 {
		f.Search = f.Search[:100]
	}
	if p := q.Get("pinned"); p == "true" || p == "false" {
		b := p == "true"
		f.Pinned = &b
	}
	list, total, err := h.Notices.Repo.List(r.Context(), f)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, listResponse{Items: list, Total: total, Page: page, Limit: limit})
}

func (h *Handler) GetNotice(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	n, err := h.Notices.Repo.Get(r.Context(), id, true)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, n)
}

// ---------- admissions (public form) ----------

func (h *Handler) SubmitAdmission(w http.ResponseWriter, r *http.Request) {
	var in models.AdmissionInput
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	ref, err := h.Admissions.Submit(r.Context(), in, utils.ClientIP(r, h.Cfg.TrustProxy))
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, map[string]string{
		"reference_no": ref,
		"message":      "Thank you. Your inquiry has been received. Please keep your reference number.",
	})
}

// ---------- visitor counter ----------

const (
	visitorCookie = "sj_vid"
	sessionCookie = "sj_vs"
	sessionWindow = 30 * time.Minute
)

func (h *Handler) VisitorStats(w http.ResponseWriter, r *http.Request) {
	st, err := h.Visitors.Repo.Stats(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, st)
}

// TrackVisit counts a new visit when the browser has no live session cookie.
// Refreshing or browsing other pages within 30 minutes does not add a visit.
func (h *Handler) TrackVisit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	_ = utils.DecodeJSON(r, &body) // body is optional

	visitorKey := ""
	if c, err := r.Cookie(visitorCookie); err == nil && utils.IsUUID(c.Value) {
		visitorKey = c.Value
	} else {
		visitorKey = utils.NewUUID()
	}
	sessionKey, alive := "", false
	if c, err := r.Cookie(sessionCookie); err == nil && utils.IsUUID(c.Value) {
		sessionKey, alive = c.Value, true
	} else {
		sessionKey = utils.NewUUID()
	}

	st, err := h.Visitors.Track(r.Context(), visitorKey, sessionKey,
		utils.ClientIP(r, h.Cfg.TrustProxy), r.UserAgent(), body.Path, alive)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: visitorCookie, Value: visitorKey, Path: "/",
		MaxAge: 365 * 24 * 3600, HttpOnly: true, Secure: h.Cfg.CookieSecure, SameSite: http.SameSiteLaxMode})
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: sessionKey, Path: "/",
		MaxAge: int(sessionWindow.Seconds()), HttpOnly: true, Secure: h.Cfg.CookieSecure, SameSite: http.SameSiteLaxMode})
	utils.WriteJSON(w, http.StatusOK, st)
}
