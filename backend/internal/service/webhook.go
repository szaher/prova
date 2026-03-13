package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	wh "github.com/szaher/designs/aiexphub/backend/internal/webhook"
)

// WebhookMappingStore defines the persistence interface for webhook mappings.
type WebhookMappingStore interface {
	Create(ctx context.Context, m *domain.WebhookMapping) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.WebhookMapping, error)
	ListBySource(ctx context.Context, sourceType domain.WebhookSourceType, sourceIdentifier string) ([]domain.WebhookMapping, error)
	Deactivate(ctx context.Context, id uuid.UUID) error
}

// WebhookService handles inbound webhook processing.
type WebhookService struct {
	mappings    WebhookMappingStore
	experiments ExperimentStore
	history     *HistoryService
}

// NewWebhookService creates a new webhook service.
func NewWebhookService(mappings WebhookMappingStore, experiments ExperimentStore, history *HistoryService) *WebhookService {
	return &WebhookService{
		mappings:    mappings,
		experiments: experiments,
		history:     history,
	}
}

// VerifyHMAC validates the HMAC-SHA256 signature of a webhook payload.
func VerifyHMAC(payload []byte, signature string, secret string) bool {
	// Remove "sha256=" prefix if present
	signature = strings.TrimPrefix(signature, "sha256=")

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(signature))
}

// ProcessGitHub handles an inbound GitHub webhook event.
func (s *WebhookService) ProcessGitHub(ctx context.Context, payload []byte) (string, error) {
	parsed, err := wh.ParseGitHubPayload(payload)
	if err != nil {
		return "", fmt.Errorf("parse payload: %w", err)
	}

	sourceID := parsed.SourceIdentifier()
	if sourceID == "" {
		return "no_mapping", nil
	}

	mappings, err := s.mappings.ListBySource(ctx, domain.WebhookSourceTypeGitHub, sourceID)
	if err != nil {
		return "", fmt.Errorf("list mappings: %w", err)
	}

	if len(mappings) == 0 {
		log.Printf("webhook: no mapping for github:%s", sourceID)
		return "no_mapping", nil
	}

	eventType := parsed.EventType()
	for _, mapping := range mappings {
		if err := s.applyMapping(ctx, mapping, eventType, "github"); err != nil {
			log.Printf("webhook: failed to apply mapping %s: %v", mapping.ID, err)
		}
	}

	return "processed", nil
}

// ProcessJira handles an inbound Jira webhook event.
func (s *WebhookService) ProcessJira(ctx context.Context, payload []byte) (string, error) {
	parsed, err := wh.ParseJiraPayload(payload)
	if err != nil {
		return "", fmt.Errorf("parse payload: %w", err)
	}

	sourceID := parsed.SourceIdentifier()
	if sourceID == "" {
		return "no_mapping", nil
	}

	mappings, err := s.mappings.ListBySource(ctx, domain.WebhookSourceTypeJira, sourceID)
	if err != nil {
		return "", fmt.Errorf("list mappings: %w", err)
	}

	if len(mappings) == 0 {
		log.Printf("webhook: no mapping for jira:%s", sourceID)
		return "no_mapping", nil
	}

	eventType := parsed.EventType()
	for _, mapping := range mappings {
		if err := s.applyMapping(ctx, mapping, eventType, "jira"); err != nil {
			log.Printf("webhook: failed to apply mapping %s: %v", mapping.ID, err)
		}
	}

	return "processed", nil
}

// applyMapping applies field mappings from a webhook event to an experiment.
func (s *WebhookService) applyMapping(ctx context.Context, mapping domain.WebhookMapping, eventType string, source string) error {
	var fieldMappings map[string]json.RawMessage
	if err := json.Unmarshal(mapping.FieldMappings, &fieldMappings); err != nil {
		return fmt.Errorf("unmarshal field mappings: %w", err)
	}

	actionData, exists := fieldMappings[eventType]
	if !exists {
		return nil // No mapping for this event type
	}

	var action map[string]interface{}
	if err := json.Unmarshal(actionData, &action); err != nil {
		return fmt.Errorf("unmarshal action: %w", err)
	}

	fieldsUpdated := make(map[string]interface{})

	// Apply status update
	if statusStr, ok := action["update_status"].(string); ok {
		exp, err := s.experiments.GetByID(ctx, mapping.ExperimentID)
		if err != nil {
			return fmt.Errorf("get experiment: %w", err)
		}
		newStatus := domain.ExperimentStatus(statusStr)
		if exp.IsValidTransition(newStatus) {
			exp.Status = newStatus
			if err := s.experiments.Update(ctx, exp); err != nil {
				return fmt.Errorf("update experiment status: %w", err)
			}
			fieldsUpdated["status"] = statusStr
		}
	}

	if len(fieldsUpdated) > 0 {
		s.history.RecordWebhookUpdate(ctx, mapping.ExperimentID, source, fieldsUpdated)
	}

	return nil
}

// CreateMapping creates a new webhook mapping.
func (s *WebhookService) CreateMapping(ctx context.Context, m *domain.WebhookMapping) error {
	return s.mappings.Create(ctx, m)
}

// ListMappings lists webhook mappings for an experiment.
func (s *WebhookService) ListMappings(ctx context.Context, experimentID uuid.UUID) ([]domain.WebhookMapping, error) {
	return s.mappings.ListByExperiment(ctx, experimentID)
}

// DeactivateMapping soft-deletes a webhook mapping.
func (s *WebhookService) DeactivateMapping(ctx context.Context, id uuid.UUID) error {
	return s.mappings.Deactivate(ctx, id)
}
