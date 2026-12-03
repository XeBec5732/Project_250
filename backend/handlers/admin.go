package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/stjoseph-khulna/school-website/backend/middleware"
	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/services"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// ---------- auth ----------

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	token, admin, err := h.Auth.Login(r.Context(), in.Username, in.Password,
		utils.ClientIP(r, h.Cfg.TrustProxy), r.UserAgent())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: middleware.SessionCookie, Value: token, Path: "/",
		MaxAge:   int(h.Cfg.SessionTTL.Seconds()),
		HttpOnly: true,                    // not readable by JavaScript (XSS protection)
		Secure:   h.Cfg.CookieSecure,      // HTTPS only in production
		SameSite: http.SameSiteStrictMode, // not sent on cross-site requests (CSRF protection)
	})
	utils.WriteJSON(w, http.StatusOK, admin)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookie); err == nil {
		_ = h.Auth.Logout(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: middleware.SessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: h.Cfg.CookieSecure, SameSite: http.SameSiteStrictMode})
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Logged out."})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, middleware.CurrentAdmin(r))
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Auth.ChangePassword(r.Context(), middleware.CurrentAdmin(r), in.Current, in.New); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Password changed. Please log in again."})
}

// ---------- dashboard & schema ----------

func (h *Handler) DashboardStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var s models.DashboardStats
	var err error
	if s.Visitors, err = h.Visitors.Repo.Stats(ctx); err != nil {
		utils.WriteError(w, err)
		return
	}
	if s.VisitsByDay, err = h.Visitors.Repo.ByDay(ctx, 14); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err = h.Dashboard.Counts(ctx, &s); err != nil {
		utils.WriteError(w, err)
		return
	}
	if s.RecentAdmissions, _, err = h.Admissions.Repo.List(ctx, "", "", 5, 0); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, s)
}

// Schema exposes field definitions so the dashboard can build forms dynamically.
func (h *Handler) Schema(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"resources":          models.Resources,
		"school":             models.SchoolInfo,
		"notice_categories":  models.NoticeCategories,
		"admission_statuses": models.AdmissionStatuses,
	})
}

// ---------- generic content CRUD ----------

func (h *Handler) AdminList(name string) http.HandlerFunc {
	res := models.Resources[name]
	return func(w http.ResponseWriter, r *http.Request) { h.listResource(w, r, res, false) }
}

func (h *Handler) AdminGet(name string) http.HandlerFunc {
	res := models.Resources[name]
	return func(w http.ResponseWriter, r *http.Request) { h.getResource(w, r, res, false) }
}

func decodeMap(r *http.Request) (map[string]any, error) {
	var in map[string]any
	if err := utils.DecodeJSON(r, &in); err != nil {
		return nil, err
	}
	if in == nil {
		return nil, utils.NewError(http.StatusBadRequest, "Expected a JSON object.")
	}
	return in, nil
}

func (h *Handler) AdminCreate(name string) http.HandlerFunc {
	res := models.Resources[name]
	return func(w http.ResponseWriter, r *http.Request) {
		in, err := decodeMap(r)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		values, err := services.ValidateResource(res, in)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		id, err := h.Resources.Create(r.Context(), res, values)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		item, err := h.Resources.Get(r.Context(), res, id, false)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		utils.WriteJSON(w, http.StatusCreated, item)
	}
}

func (h *Handler) AdminUpdate(name string) http.HandlerFunc {
	res := models.Resources[name]
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := utils.PathID(r)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		in, err := decodeMap(r)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		values, err := services.ValidateResource(res, in)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		if name == "administration" && values["reports_to_id"] == id {
			utils.WriteError(w, utils.ValidationError(map[string]string{"reports_to_id": "A person cannot report to themselves."}))
			return
		}
		if err := h.Resources.Update(r.Context(), res, id, values); err != nil {
			utils.WriteError(w, err)
			return
		}
		item, err := h.Resources.Get(r.Context(), res, id, false)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		utils.WriteJSON(w, http.StatusOK, item)
	}
}

func (h *Handler) AdminDelete(name string) http.HandlerFunc {
	res := models.Resources[name]
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := utils.PathID(r)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		if err := h.Resources.Delete(r.Context(), res, id); err != nil {
			utils.WriteError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ---------- school information ----------

func (h *Handler) UpdateSchool(w http.ResponseWriter, r *http.Request) {
	in, err := decodeMap(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	values, err := services.ValidateResource(models.SchoolInfo, in)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if e, _ := values["email"].(string); e != "" && !utils.IsEmail(e) {
		utils.WriteError(w, utils.ValidationError(map[string]string{"email": "Invalid email address."}))
		return
	}
	if err := h.School.Update(r.Context(), values, middleware.CurrentAdmin(r).ID); err != nil {
		utils.WriteError(w, err)
		return
	}
	h.GetSchool(w, r)
}

// ---------- notices ----------

func (h *Handler) AdminListNotices(w http.ResponseWriter, r *http.Request) {
	h.listNotices(w, r, false)
}

func (h *Handler) AdminGetNotice(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	n, err := h.Notices.Repo.Get(r.Context(), id, false)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, n)
}

func (h *Handler) CreateNotice(w http.ResponseWriter, r *http.Request) {
	var in models.NoticeInput
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	id, err := h.Notices.Create(r.Context(), in, middleware.CurrentAdmin(r).ID)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	n, err := h.Notices.Repo.Get(r.Context(), id, false)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, n)
}

func (h *Handler) UpdateNotice(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var in models.NoticeInput
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Notices.Update(r.Context(), id, in); err != nil {
		utils.WriteError(w, err)
		return
	}
	h.AdminGetNotice(w, r)
}

func (h *Handler) PinNotice(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var in struct {
		Pinned bool `json:"is_pinned"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Notices.Repo.SetPinned(r.Context(), id, in.Pinned); err != nil {
		utils.WriteError(w, err)
		return
	}
	h.AdminGetNotice(w, r)
}

func (h *Handler) DeleteNotice(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Notices.Repo.Delete(r.Context(), id); err != nil {
		utils.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- admission applications ----------

func (h *Handler) ListAdmissions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset, page := utils.Pagination(r, 20, 100)
	status := q.Get("status")
	if status != "" && !contains(models.AdmissionStatuses, status) {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "Invalid status filter."))
		return
	}
	search := strings.TrimSpace(q.Get("q"))
	if len(search) > 100 {
		search = search[:100]
	}
	list, total, err := h.Admissions.Repo.List(r.Context(), status, search, limit, offset)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, listResponse{Items: list, Total: total, Page: page, Limit: limit})
}

func (h *Handler) GetAdmission(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	a, err := h.Admissions.Repo.Get(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, a)
}

func (h *Handler) UpdateAdmissionStatus(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var in models.AdmissionStatusInput
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Admissions.UpdateStatus(r.Context(), id, in, middleware.CurrentAdmin(r).ID); err != nil {
		utils.WriteError(w, err)
		return
	}
	h.GetAdmission(w, r)
}

func (h *Handler) DeleteAdmission(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Admissions.Repo.Delete(r.Context(), id); err != nil {
		utils.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- admin users (superadmin only) ----------

func (h *Handler) ListAdmins(w http.ResponseWriter, r *http.Request) {
	list, err := h.Admins.List(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, listResponse{Items: list, Total: int64(len(list)), Page: 1, Limit: len(list)})
}

func (h *Handler) CreateAdmin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		FullName string `json:"full_name"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	id, err := h.Auth.CreateAdmin(r.Context(), in.Username, in.FullName, in.Password, in.Role)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	a, err := h.Admins.GetByID(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, a)
}

func (h *Handler) SetAdminActive(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if id == middleware.CurrentAdmin(r).ID {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "You cannot deactivate your own account."))
		return
	}
	var in struct {
		IsActive json.RawMessage `json:"is_active"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	active := string(in.IsActive) == "true"
	if err := h.Admins.SetActive(r.Context(), id, active); err != nil {
		utils.WriteError(w, err)
		return
	}
	a, err := h.Admins.GetByID(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, a)
}

func (h *Handler) DeleteAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if id == middleware.CurrentAdmin(r).ID {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "You cannot delete your own account."))
		return
	}
	if err := h.Admins.Delete(r.Context(), id); err != nil {
		utils.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
