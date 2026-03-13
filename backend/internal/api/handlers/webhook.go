package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// WebhookHandler handles webhook API endpoints.
type WebhookHandler struct {
	webhooks     *service.WebhookService
	githubSecret string
	jiraSecret   string
}

// NewWebhookHandler creates a new webhook handler.
func NewWebhookHandler(webhooks *service.WebhookService, githubSecret, jiraSecret string) *WebhookHandler {
	return &WebhookHandler{
		webhooks:     webhooks,
		githubSecret: githubSecret,
		jiraSecret:   jiraSecret,
	}
}

// HandleGitHub handles POST /api/v1/webhooks/github.
func (h *WebhookHandler) HandleGitHub(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}

	// Verify HMAC signature
	signature := r.Header.Get("X-Hub-Signature-256")
	if h.githubSecret != "" && !service.VerifyHMAC(body, signature, h.githubSecret) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid signature"})
		return
	}

	status, err := h.webhooks.ProcessGitHub(r.Context(), body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": status})
}

// HandleJira handles POST /api/v1/webhooks/jira.
func (h *WebhookHandler) HandleJira(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}

	// Verify signature
	signature := r.Header.Get("X-Jira-Signature")
	if h.jiraSecret != "" && !service.VerifyHMAC(body, signature, h.jiraSecret) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid signature"})
		return
	}

	status, err := h.webhooks.ProcessJira(r.Context(), body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": status})
}

// CreateWebhookMapping handles POST /api/v1/experiments/:id/webhook-mappings.
func (h *WebhookHandler) CreateWebhookMapping(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var req struct {
		SourceType       string          `json:"source_type"`
		SourceIdentifier string          `json:"source_identifier"`
		FieldMappings    json.RawMessage `json:"field_mappings"`
		SecretRef        string          `json:"secret_ref"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	sourceType := domain.WebhookSourceType(req.SourceType)
	if !sourceType.IsValid() {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid source_type"})
		return
	}

	mapping := &domain.WebhookMapping{
		ExperimentID:     expID,
		SourceType:       sourceType,
		SourceIdentifier: req.SourceIdentifier,
		FieldMappings:    req.FieldMappings,
		SecretRef:        req.SecretRef,
		CreatedBy:        user.SubjectID,
	}

	if err := h.webhooks.CreateMapping(r.Context(), mapping); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, mapping)
}

// ListWebhookMappings handles GET /api/v1/experiments/:id/webhook-mappings.
func (h *WebhookHandler) ListWebhookMappings(w http.ResponseWriter, r *http.Request) {
	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	mappings, err := h.webhooks.ListMappings(r.Context(), expID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if mappings == nil {
		mappings = []domain.WebhookMapping{}
	}

	writeJSON(w, http.StatusOK, mappings)
}

// DeleteWebhookMapping handles DELETE /api/v1/experiments/:id/webhook-mappings/:mapping_id.
func (h *WebhookHandler) DeleteWebhookMapping(w http.ResponseWriter, r *http.Request) {
	mappingID, err := uuid.Parse(chi.URLParam(r, "mappingID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid mapping ID"})
		return
	}

	if err := h.webhooks.DeactivateMapping(r.Context(), mappingID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
