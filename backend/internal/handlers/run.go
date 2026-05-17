package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/bartug/applybot/backend/internal/db"
	"github.com/bartug/applybot/backend/internal/models"
	"github.com/bartug/applybot/backend/internal/services/jobs"
	"github.com/bartug/applybot/backend/internal/services/runs"
)

type RunHandler struct {
	repo     *db.RunRepo
	jobRepo  *db.JobRepo
	svc      *runs.Service
	registry *jobs.SourceRegistry
}

func NewRunHandler(repo *db.RunRepo, jobRepo *db.JobRepo, svc *runs.Service, reg *jobs.SourceRegistry) *RunHandler {
	return &RunHandler{repo: repo, jobRepo: jobRepo, svc: svc, registry: reg}
}

func (h *RunHandler) Routes(r chi.Router) {
	r.Post("/runs", h.Start)
	r.Get("/runs", h.List)
	r.Get("/runs/{id}", h.Get)
	r.Get("/runs/{id}/jobs", h.ListJobs)
	r.Get("/runs/sources", h.Sources)
}

type startRunRequest struct {
	ProfileID int64    `json:"profile_id"`
	Sources   []string `json:"sources,omitempty"` // boş → tüm registered
}

func (h *RunHandler) Start(w http.ResponseWriter, r *http.Request) {
	var req startRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if req.ProfileID == 0 {
		writeErr(w, http.StatusBadRequest, "profile_id gerekli")
		return
	}
	run, err := h.svc.Start(r.Context(), req.ProfileID, req.Sources)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, run)
}

func (h *RunHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if q := r.URL.Query().Get("limit"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	list, err := h.repo.List(r.Context(), limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": list, "count": len(list)})
}

func (h *RunHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	run, err := h.repo.FindByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if run == nil {
		writeErr(w, http.StatusNotFound, "run not found")
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (h *RunHandler) ListJobs(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	limit := 50
	offset := 0
	if q := r.URL.Query().Get("limit"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	if q := r.URL.Query().Get("offset"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n >= 0 {
			offset = n
		}
	}
	sortByScore := r.URL.Query().Get("sort") == "score"

	items, err := h.jobRepo.ListByRun(r.Context(), id, limit, offset, sortByScore)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	total, _ := h.jobRepo.CountByRun(r.Context(), id)

	writeJSON(w, http.StatusOK, map[string]any{
		"items":  items,
		"count":  len(items),
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *RunHandler) Sources(w http.ResponseWriter, r *http.Request) {
	type srcInfo struct {
		Name       string `json:"name"`
		Configured bool   `json:"configured"`
	}
	out := make([]srcInfo, 0)
	for _, n := range h.registry.Names() {
		s, _ := h.registry.Get(n)
		configured := true
		// Adzuna gibi configurable olanlar için Configured() check
		if c, ok := s.(interface{ Configured() bool }); ok {
			configured = c.Configured()
		}
		out = append(out, srcInfo{Name: n, Configured: configured})
	}
	writeJSON(w, http.StatusOK, out)
}

// guard against unused import elimination (models referenced via http_helpers'a)
var _ = models.RunStatusPending
