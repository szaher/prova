package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
	"github.com/szaher/designs/aiexphub/backend/internal/store/postgres"
)

// BusinessHandler handles business analysis API endpoints
type BusinessHandler struct {
	business *service.BusinessService
}

// NewBusinessHandler creates a new business handler
func NewBusinessHandler(business *service.BusinessService) *BusinessHandler {
	return &BusinessHandler{
		business: business,
	}
}

// Market Analysis endpoints

// GetMarketAnalysis handles GET /api/v1/experiments/:experimentID/market-analysis
func (h *BusinessHandler) GetMarketAnalysis(w http.ResponseWriter, r *http.Request) {
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	ma, err := h.business.GetMarketAnalysis(r.Context(), experimentID)
	if err != nil {
		if err == postgres.ErrNotFound {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "market analysis not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, ma)
}

// UpsertMarketAnalysis handles PUT /api/v1/experiments/:experimentID/market-analysis
func (h *BusinessHandler) UpsertMarketAnalysis(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var ma domain.MarketAnalysis
	if err := json.NewDecoder(r.Body).Decode(&ma); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	ma.ExperimentID = experimentID

	if err := h.business.UpsertMarketAnalysis(r.Context(), &ma); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, ma)
}

// GTM Strategy endpoints

// GetGTMStrategy handles GET /api/v1/experiments/:experimentID/gtm-strategy
func (h *BusinessHandler) GetGTMStrategy(w http.ResponseWriter, r *http.Request) {
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	gtm, err := h.business.GetGTMStrategy(r.Context(), experimentID)
	if err != nil {
		if err == postgres.ErrNotFound {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "GTM strategy not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, gtm)
}

// UpsertGTMStrategy handles PUT /api/v1/experiments/:experimentID/gtm-strategy
func (h *BusinessHandler) UpsertGTMStrategy(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var gtm domain.GTMStrategy
	if err := json.NewDecoder(r.Body).Decode(&gtm); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	gtm.ExperimentID = experimentID

	if err := h.business.UpsertGTMStrategy(r.Context(), &gtm); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, gtm)
}

// ROI Projection endpoints

// GetROIProjection handles GET /api/v1/experiments/:experimentID/roi-projection
func (h *BusinessHandler) GetROIProjection(w http.ResponseWriter, r *http.Request) {
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	roi, err := h.business.GetROIProjection(r.Context(), experimentID)
	if err != nil {
		if err == postgres.ErrNotFound {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ROI projection not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, roi)
}

// UpsertROIProjection handles PUT /api/v1/experiments/:experimentID/roi-projection
func (h *BusinessHandler) UpsertROIProjection(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var roi domain.ROIProjection
	if err := json.NewDecoder(r.Body).Decode(&roi); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	roi.ExperimentID = experimentID

	if err := h.business.UpsertROIProjection(r.Context(), &roi); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, roi)
}

// Competitive Entry endpoints

// ListCompetitiveEntries handles GET /api/v1/experiments/:experimentID/competitive-entries
func (h *BusinessHandler) ListCompetitiveEntries(w http.ResponseWriter, r *http.Request) {
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	entries, err := h.business.ListCompetitiveEntries(r.Context(), experimentID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if entries == nil {
		entries = []domain.CompetitiveEntry{}
	}

	writeJSON(w, http.StatusOK, entries)
}

// CreateCompetitiveEntry handles POST /api/v1/experiments/:experimentID/competitive-entries
func (h *BusinessHandler) CreateCompetitiveEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var entry domain.CompetitiveEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	entry.ExperimentID = experimentID

	if err := h.business.CreateCompetitiveEntry(r.Context(), &entry); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, entry)
}

// UpdateCompetitiveEntry handles PATCH /api/v1/experiments/:experimentID/competitive-entries/:entryID
func (h *BusinessHandler) UpdateCompetitiveEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	entryID, err := uuid.Parse(chi.URLParam(r, "entryID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid entry ID"})
		return
	}

	var entry domain.CompetitiveEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	entry.ID = entryID
	entry.ExperimentID = experimentID

	if err := h.business.UpdateCompetitiveEntry(r.Context(), &entry); err != nil {
		if err == postgres.ErrNotFound {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "competitive entry not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, entry)
}

// DeleteCompetitiveEntry handles DELETE /api/v1/experiments/:experimentID/competitive-entries/:entryID
func (h *BusinessHandler) DeleteCompetitiveEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	entryID, err := uuid.Parse(chi.URLParam(r, "entryID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid entry ID"})
		return
	}

	if err := h.business.DeleteCompetitiveEntry(r.Context(), entryID); err != nil {
		if err == postgres.ErrNotFound {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "competitive entry not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}

// Risk Entry endpoints

// ListRiskEntries handles GET /api/v1/experiments/:experimentID/risk-entries
func (h *BusinessHandler) ListRiskEntries(w http.ResponseWriter, r *http.Request) {
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	entries, summary, err := h.business.ListRiskEntries(r.Context(), experimentID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if entries == nil {
		entries = []domain.RiskEntry{}
	}

	response := map[string]interface{}{
		"entries": entries,
		"summary": summary,
	}

	writeJSON(w, http.StatusOK, response)
}

// CreateRiskEntry handles POST /api/v1/experiments/:experimentID/risk-entries
func (h *BusinessHandler) CreateRiskEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var entry domain.RiskEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	entry.ExperimentID = experimentID

	if err := h.business.CreateRiskEntry(r.Context(), &entry); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, entry)
}

// UpdateRiskEntry handles PATCH /api/v1/experiments/:experimentID/risk-entries/:entryID
func (h *BusinessHandler) UpdateRiskEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	entryID, err := uuid.Parse(chi.URLParam(r, "entryID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid entry ID"})
		return
	}

	var entry domain.RiskEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	entry.ID = entryID
	entry.ExperimentID = experimentID

	if err := h.business.UpdateRiskEntry(r.Context(), &entry); err != nil {
		if err == postgres.ErrNotFound {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "risk entry not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, entry)
}

// DeleteRiskEntry handles DELETE /api/v1/experiments/:experimentID/risk-entries/:entryID
func (h *BusinessHandler) DeleteRiskEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Only Editor and Admin can modify
	if user.Role != domain.UserRoleEditor && user.Role != domain.UserRoleAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
		return
	}

	entryID, err := uuid.Parse(chi.URLParam(r, "entryID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid entry ID"})
		return
	}

	if err := h.business.DeleteRiskEntry(r.Context(), entryID); err != nil {
		if err == postgres.ErrNotFound {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "risk entry not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}
