package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/bartug/applybot/backend/internal/db"
	"github.com/bartug/applybot/backend/internal/services/cv"
)

// CVHandler bundles CV endpoints.
type CVHandler struct {
	repo *db.CVRepo
	svc  *cv.Service
}

func NewCVHandler(repo *db.CVRepo, svc *cv.Service) *CVHandler {
	return &CVHandler{repo: repo, svc: svc}
}

// Routes registers CV endpoints on r.
func (h *CVHandler) Routes(r chi.Router) {
	r.Post("/cv", h.Upload)
	r.Get("/cv", h.List)
	r.Get("/cv/{id}", h.Get)
	r.Post("/cv/{id}/parse", h.Parse)
	r.Delete("/cv/{id}", h.Delete)
}

// Upload — POST /api/v1/cv (multipart/form-data, field: "file")
func (h *CVHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(cv.MaxSize); err != nil {
		writeErr(w, http.StatusBadRequest, "form parse: "+err.Error())
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "file field gerekli")
		return
	}
	defer file.Close()

	c, err := h.svc.SaveUpload(r.Context(), header)
	if err != nil {
		slog.Error("cv upload failed", "err", err)
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// List — GET /api/v1/cv
func (h *CVHandler) List(w http.ResponseWriter, r *http.Request) {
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

// Get — GET /api/v1/cv/{id}
func (h *CVHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := h.repo.FindByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if c == nil {
		writeErr(w, http.StatusNotFound, "cv not found")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// Parse — POST /api/v1/cv/{id}/parse (sync, calls Claude)
func (h *CVHandler) Parse(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	parsed, err := h.svc.Parse(r.Context(), id)
	if err != nil {
		slog.Error("cv parse failed", "id", id, "err", err)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "parsed": parsed})
}

// Delete — DELETE /api/v1/cv/{id}
func (h *CVHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── helpers ─────────────────────────────────────────────────────

func parseID(r *http.Request) (int64, error) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		return 0, errors.New("id gerekli")
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, errors.New("id geçersiz")
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
