// Package handlers translates HTTP requests into service/repository calls
// and writes JSON responses.
package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/config"
	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/repositories"
	"github.com/stjoseph-khulna/school-website/backend/services"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type Handler struct {
	Cfg        config.Config
	DB         *sql.DB
	Resources  *repositories.ResourceRepo
	School     *repositories.SchoolRepo
	Admins     *repositories.AdminRepo
	Dashboard  *repositories.DashboardRepo
	Notices    *services.NoticeService
	Admissions *services.AdmissionService
	Visitors   *services.VisitorService
	Auth       *services.AuthService
	Portal     *services.PortalService
	Students   *repositories.StudentRepo
	Results    *repositories.ResultRepo
	Session    int // current academic session year
}

func New(cfg config.Config, db *sql.DB) *Handler {
	admins := &repositories.AdminRepo{DB: db}
	students := &repositories.StudentRepo{DB: db}
	h := &Handler{
		Cfg:        cfg,
		DB:         db,
		Resources:  &repositories.ResourceRepo{DB: db},
		School:     &repositories.SchoolRepo{DB: db},
		Admins:     admins,
		Dashboard:  &repositories.DashboardRepo{DB: db},
		Notices:    &services.NoticeService{Repo: &repositories.NoticeRepo{DB: db}},
		Admissions: &services.AdmissionService{Repo: &repositories.AdmissionRepo{DB: db}},
		Visitors:   &services.VisitorService{Repo: &repositories.VisitorRepo{DB: db}},
		Auth:       &services.AuthService{Admins: admins, SessionTTL: cfg.SessionTTL},
		Students:   students,
		Results:    &repositories.ResultRepo{DB: db},
		Session:    cfg.CurrentSession,
	}
	h.Portal = &services.PortalService{
		Portal: &repositories.PortalRepo{DB: db}, Students: students,
		SessionTTL: cfg.SessionTTL, Session: func() int { return h.Session },
	}
	return h
}

type listResponse struct {
	Items any   `json:"items"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
}

// Health reports API and database status.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	dbStatus := "up"
	status := http.StatusOK
	if err := h.DB.PingContext(ctx); err != nil {
		dbStatus, status = "down", http.StatusServiceUnavailable
	}
	utils.WriteJSON(w, status, map[string]any{"status": "ok", "database": dbStatus, "time": time.Now().UTC()})
}

// NotFoundAPI returns JSON for unknown /api/ routes.
func (h *Handler) NotFoundAPI(w http.ResponseWriter, r *http.Request) {
	utils.WriteError(w, utils.NewError(http.StatusNotFound, "Unknown API endpoint: "+r.Method+" "+r.URL.Path))
}

// ---------- generic resource helpers ----------

func (h *Handler) listResource(w http.ResponseWriter, r *http.Request, res *models.Resource, public bool) {
	q := r.URL.Query()
	limit, offset, page := utils.Pagination(r, 50, 200)
	opt := repositories.ListOptions{
		Search:  strings.TrimSpace(q.Get("q")),
		Filters: map[string]any{},
		Public:  public,
		Limit:   limit,
		Offset:  offset,
	}
	if len(opt.Search) > 100 {
		opt.Search = opt.Search[:100]
	}
	for _, f := range res.Fields {
		if !f.Filterable || !q.Has(f.Name) || q.Get(f.Name) == "" {
			continue
		}
		v, ok := services.ParseFilterValue(f, q.Get(f.Name))
		if !ok {
			utils.WriteError(w, utils.NewError(http.StatusBadRequest, "Invalid filter: "+f.Name))
			return
		}
		opt.Filters[f.Name] = v
	}
	items, total, err := h.Resources.List(r.Context(), res, opt)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, listResponse{Items: items, Total: total, Page: page, Limit: limit})
}

func (h *Handler) getResource(w http.ResponseWriter, r *http.Request, res *models.Resource, public bool) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	item, err := h.Resources.Get(r.Context(), res, id, public)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	// events carry their photo gallery
	var parentCol string
	switch res.Name {
	case "activities":
		parentCol = "activity_id"
	case "sports":
		parentCol = "sports_event_id"
	}
	if parentCol != "" {
		photos, _, err := h.Resources.List(r.Context(), models.Resources["gallery"], repositories.ListOptions{
			Filters: map[string]any{parentCol: id}, Limit: 100,
		})
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		item["gallery"] = photos
	}
	utils.WriteJSON(w, http.StatusOK, item)
}
