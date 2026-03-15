package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// NotificationHandler handles notification-related API endpoints
type NotificationHandler struct {
	svc *service.NotificationService
}

// NewNotificationHandler creates a new NotificationHandler
func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		svc: svc,
	}
}

// GetPreferences retrieves the user's notification preferences
func (h *NotificationHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok := middleware.UserFromContext(ctx)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	prefs, err := h.svc.GetPreferences(ctx, user.SubjectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if prefs == nil {
		prefs = []domain.NotificationPreference{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prefs)
}

// UpdatePreferences updates the user's notification preferences
func (h *NotificationHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok := middleware.UserFromContext(ctx)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var prefs []domain.NotificationPreference
	if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.svc.UpdatePreferences(ctx, user.SubjectID, prefs); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// NotificationConfig represents the system notification configuration
type NotificationConfig struct {
	EmailEnabled   bool   `json:"email_enabled"`
	SlackEnabled   bool   `json:"slack_enabled"`
	DigestSchedule string `json:"digest_schedule"`
}

// GetAdminConfig retrieves the system notification configuration (admin only)
func (h *NotificationHandler) GetAdminConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok := middleware.UserFromContext(ctx)
	if !ok || user.Role != domain.UserRoleAdmin {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	// In a real implementation, this would come from a config store
	// For now, return a placeholder
	config := NotificationConfig{
		EmailEnabled:   true,
		SlackEnabled:   true,
		DigestSchedule: "0 9 * * *",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// UpdateAdminConfig updates the system notification configuration (admin only)
func (h *NotificationHandler) UpdateAdminConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok := middleware.UserFromContext(ctx)
	if !ok || user.Role != domain.UserRoleAdmin {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var config NotificationConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// In a real implementation, this would update the config store
	// For now, just return success
	w.WriteHeader(http.StatusNoContent)
}
