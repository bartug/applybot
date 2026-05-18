package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/bartug/applybot/backend/internal/db"
	"github.com/bartug/applybot/backend/internal/models"
	"github.com/bartug/applybot/backend/internal/services/companies"
)

type CompanyHandler struct {
	discRepo    *db.DiscoveryRunRepo
	companyRepo *db.CompanyRepo
	outreachRepo *db.OutreachRepo
	svc         *companies.Service
}

func NewCompanyHandler(
	discRepo *db.DiscoveryRunRepo,
	companyRepo *db.CompanyRepo,
	outreachRepo *db.OutreachRepo,
	svc *companies.Service,
) *CompanyHandler {
	return &CompanyHandler{
		discRepo:     discRepo,
		companyRepo:  companyRepo,
		outreachRepo: outreachRepo,
		svc:          svc,
	}
}

func (h *CompanyHandler) Routes(r chi.Router) {
	// Reference data
	r.Get("/companies/sectors", h.Sectors)
	r.Get("/companies/countries", h.Countries)

	// Discovery
	r.Post("/companies/discover", h.StartDiscovery)
	r.Get("/companies/discoveries", h.ListDiscoveries)
	r.Get("/companies/discoveries/{id}", h.GetDiscovery)

	// Companies CRUD
	r.Get("/companies", h.List)
	r.Get("/companies/{id}", h.Get)
	r.Patch("/companies/{id}", h.Patch)
	r.Delete("/companies/{id}", h.Delete)

	// Outreach
	r.Post("/companies/{id}/outreach/generate", h.GenerateOutreach)
	r.Get("/companies/{id}/outreach", h.GetOutreach)
	r.Put("/outreach/{id}", h.UpdateOutreach)
}

func (h *CompanyHandler) Sectors(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, models.ValidSectors)
}

func (h *CompanyHandler) Countries(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, models.ValidCountries)
}

type startDiscoveryRequest struct {
	ProfileID   int64    `json:"profile_id"`
	Countries   []string `json:"countries"`
	Sectors     []string `json:"sectors"`
	TargetCount int      `json:"target_count"`
}

func (h *CompanyHandler) StartDiscovery(w http.ResponseWriter, r *http.Request) {
	var req startDiscoveryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if req.ProfileID == 0 {
		writeErr(w, http.StatusBadRequest, "profile_id gerekli")
		return
	}
	dr, err := h.svc.StartDiscovery(r.Context(), req.ProfileID, req.Countries, req.Sectors, req.TargetCount)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, dr)
}

func (h *CompanyHandler) ListDiscoveries(w http.ResponseWriter, r *http.Request) {
	list, err := h.discRepo.List(r.Context(), 50)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": list, "count": len(list)})
}

func (h *CompanyHandler) GetDiscovery(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	d, err := h.discRepo.FindByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if d == nil {
		writeErr(w, http.StatusNotFound, "discovery not found")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *CompanyHandler) List(w http.ResponseWriter, r *http.Request) {
	f := db.CompanyListFilter{}
	q := r.URL.Query()
	if v := q.Get("profile_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			f.ProfileID = &id
		}
	}
	if v := q.Get("discovery_run_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			f.DiscoveryRunID = &id
		}
	}
	if v := q.Get("status"); v != "" {
		f.Status = v
	}
	if v := q.Get("country"); v != "" {
		f.Country = v
	}
	if v := q.Get("min_score"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.MinScore = n
		}
	}
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.Limit = n
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.Offset = n
		}
	}

	list, err := h.companyRepo.List(r.Context(), f)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": list, "count": len(list)})
}

func (h *CompanyHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := h.companyRepo.FindByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if c == nil {
		writeErr(w, http.StatusNotFound, "company not found")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// Patch — sadece editable alanlar (contact, linkedin, careers, notes, status).
func (h *CompanyHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := h.companyRepo.FindByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if c == nil {
		writeErr(w, http.StatusNotFound, "company not found")
		return
	}

	var patch struct {
		ContactEmail *string `json:"contact_email,omitempty"`
		LinkedinURL  *string `json:"linkedin_url,omitempty"`
		CareersURL   *string `json:"careers_url,omitempty"`
		Notes        *string `json:"notes,omitempty"`
		Status       *string `json:"status,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if patch.ContactEmail != nil {
		c.ContactEmail = *patch.ContactEmail
	}
	if patch.LinkedinURL != nil {
		c.LinkedinURL = *patch.LinkedinURL
	}
	if patch.CareersURL != nil {
		c.CareersURL = *patch.CareersURL
	}
	if patch.Notes != nil {
		c.Notes = *patch.Notes
	}
	if patch.Status != nil {
		c.Status = *patch.Status
	}
	if err := h.companyRepo.UpdateEditable(r.Context(), c); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *CompanyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.companyRepo.Delete(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CompanyHandler) GenerateOutreach(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	o, err := h.svc.GenerateOutreach(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *CompanyHandler) GetOutreach(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	o, err := h.outreachRepo.FindByCompany(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if o == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *CompanyHandler) UpdateOutreach(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	o, err := h.outreachRepo.FindByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if o == nil {
		writeErr(w, http.StatusNotFound, "outreach not found")
		return
	}
	var patch struct {
		Subject     *string `json:"subject,omitempty"`
		CoverLetter *string `json:"cover_letter,omitempty"`
		Status      *string `json:"status,omitempty"`
		SentToEmail *string `json:"sent_to_email,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if patch.Subject != nil {
		o.Subject = *patch.Subject
		o.EditedByUser = true
	}
	if patch.CoverLetter != nil {
		o.CoverLetter = *patch.CoverLetter
		o.EditedByUser = true
	}
	if patch.Status != nil {
		o.Status = *patch.Status
	}
	if patch.SentToEmail != nil {
		o.SentToEmail = *patch.SentToEmail
	}
	if err := h.outreachRepo.Update(r.Context(), o); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, o)
}
