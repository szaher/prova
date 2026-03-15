package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// AdminHandler handles admin API endpoints.
type AdminHandler struct {
	users   *service.UserService
	scoring *service.ScoringService
}

// NewAdminHandler creates a new admin handler.
func NewAdminHandler(users *service.UserService, scoring *service.ScoringService) *AdminHandler {
	return &AdminHandler{
		users:   users,
		scoring: scoring,
	}
}

// ListUsers handles GET /api/v1/admin/users.
func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	search := r.URL.Query().Get("search")
	role := r.URL.Query().Get("role")

	var activeOnly *bool
	if activeStr := r.URL.Query().Get("active"); activeStr != "" {
		active := activeStr == "true"
		activeOnly = &active
	}

	users, err := h.users.ListUsers(r.Context(), search, role, activeOnly)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Handle nil slice → empty slice
	if users == nil {
		users = []domain.User{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"users": users})
}

// UpdateUserRole handles PUT /api/v1/admin/users/:subject_id/role.
func (h *AdminHandler) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	subjectID := chi.URLParam(r, "subjectID")
	if subjectID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "subject_id is required"})
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	role := domain.UserRole(req.Role)
	if !role.IsValid() {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid role"})
		return
	}

	user, err := h.users.UpdateRole(r.Context(), subjectID, role)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// UpdateUserActive handles PUT /api/v1/admin/users/:subject_id/active.
func (h *AdminHandler) UpdateUserActive(w http.ResponseWriter, r *http.Request) {
	subjectID := chi.URLParam(r, "subjectID")
	if subjectID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "subject_id is required"})
		return
	}

	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	user, err := h.users.UpdateActive(r.Context(), subjectID, req.IsActive)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// GetScoreWeights handles GET /api/v1/admin/score-weights.
func (h *AdminHandler) GetScoreWeights(w http.ResponseWriter, r *http.Request) {
	weights, err := h.scoring.GetWeights(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, weights)
}

// AdminSettings represents application-wide settings.
type AdminSettings struct {
	BaseCurrency       string `json:"base_currency"`
	StaleThresholdDays int    `json:"stale_threshold_days"`
}

var defaultSettings = AdminSettings{
	BaseCurrency:       "USD",
	StaleThresholdDays: 30,
}

// GetSettings handles GET /api/v1/admin/settings.
func (h *AdminHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, defaultSettings)
}

// UpdateSettings handles PUT /api/v1/admin/settings.
func (h *AdminHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req AdminSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.BaseCurrency == "" {
		req.BaseCurrency = "USD"
	}
	if req.StaleThresholdDays <= 0 {
		req.StaleThresholdDays = 30
	}
	defaultSettings = req
	writeJSON(w, http.StatusOK, defaultSettings)
}

// UpdateScoreWeights handles PUT /api/v1/admin/score-weights.
func (h *AdminHandler) UpdateScoreWeights(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var req map[string]float64
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	newWeights := make(map[domain.ScoreDimension]float64)
	for k, v := range req {
		newWeights[domain.ScoreDimension(k)] = v
	}

	if err := h.scoring.UpdateWeights(r.Context(), newWeights, user.SubjectID); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}

	weights, err := h.scoring.GetWeights(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, weights)
}
