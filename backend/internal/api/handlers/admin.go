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
	userStore middleware.UserStore
	scoring   *service.ScoringService
}

// NewAdminHandler creates a new admin handler.
func NewAdminHandler(userStore middleware.UserStore, scoring *service.ScoringService) *AdminHandler {
	return &AdminHandler{
		userStore: userStore,
		scoring:   scoring,
	}
}

// ListUsers handles GET /api/v1/admin/users.
// In the MVP, this returns the current authenticated user since there's no user store.
func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	writeJSON(w, http.StatusOK, []domain.User{*user})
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

	user, err := h.userStore.GetBySubjectID(r.Context(), subjectID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	user.Role = role
	// Note: would need an Update method on UserStore - for MVP, this is a placeholder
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
