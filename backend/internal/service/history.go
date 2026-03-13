package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// HistoryStore defines the interface for history persistence
type HistoryStore interface {
	Create(ctx context.Context, entry *domain.HistoryEntry) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID, entryType *string, page, perPage int) ([]domain.HistoryEntry, int, error)
}

// HistoryService handles history tracking for experiments
type HistoryService struct {
	store HistoryStore
}

// NewHistoryService creates a new history service
func NewHistoryService(store HistoryStore) *HistoryService {
	return &HistoryService{
		store: store,
	}
}

// RecordStatusChange records a status change event
func (s *HistoryService) RecordStatusChange(ctx context.Context, experimentID uuid.UUID, previousStatus, newStatus string, changedBy string) error {
	previousValue, err := json.Marshal(map[string]string{"status": previousStatus})
	if err != nil {
		return fmt.Errorf("failed to marshal previous status: %w", err)
	}

	newValue, err := json.Marshal(map[string]string{"status": newStatus})
	if err != nil {
		return fmt.Errorf("failed to marshal new status: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:            uuid.New(),
		ExperimentID:  experimentID,
		EntryType:     domain.HistoryEntryTypeStatusChange,
		PreviousValue: previousValue,
		NewValue:      newValue,
		ChangedBy:     changedBy,
	}

	return s.store.Create(ctx, entry)
}

// RecordOwnerChange records an owner change event
func (s *HistoryService) RecordOwnerChange(ctx context.Context, experimentID uuid.UUID, previousOwnerID, previousOwnerName, newOwnerID, newOwnerName, changedBy string) error {
	previousValue, err := json.Marshal(map[string]string{
		"owner_id":   previousOwnerID,
		"owner_name": previousOwnerName,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal previous owner: %w", err)
	}

	newValue, err := json.Marshal(map[string]string{
		"owner_id":   newOwnerID,
		"owner_name": newOwnerName,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal new owner: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:            uuid.New(),
		ExperimentID:  experimentID,
		EntryType:     domain.HistoryEntryTypeOwnerChange,
		PreviousValue: previousValue,
		NewValue:      newValue,
		ChangedBy:     changedBy,
	}

	return s.store.Create(ctx, entry)
}

// RecordDecision records a decision event
func (s *HistoryService) RecordDecision(ctx context.Context, experimentID uuid.UUID, decisionType, rationale, reviewerID string) error {
	newValue, err := json.Marshal(map[string]string{
		"decision_type": decisionType,
		"rationale":     rationale,
		"reviewer_id":   reviewerID,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal decision: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		EntryType:    domain.HistoryEntryTypeDecision,
		NewValue:     newValue,
		ChangedBy:    reviewerID,
	}

	return s.store.Create(ctx, entry)
}

// RecordMetricUpdate records a metric update event
func (s *HistoryService) RecordMetricUpdate(ctx context.Context, experimentID uuid.UUID, metricName string, previousValue, newValue interface{}, changedBy string) error {
	prevValue, err := json.Marshal(map[string]interface{}{
		"metric_name": metricName,
		"value":       previousValue,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal previous metric value: %w", err)
	}

	newVal, err := json.Marshal(map[string]interface{}{
		"metric_name": metricName,
		"value":       newValue,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal new metric value: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:            uuid.New(),
		ExperimentID:  experimentID,
		EntryType:     domain.HistoryEntryTypeMetricUpdate,
		PreviousValue: prevValue,
		NewValue:      newVal,
		ChangedBy:     changedBy,
	}

	return s.store.Create(ctx, entry)
}

// RecordSpendAdded records a spend addition event
func (s *HistoryService) RecordSpendAdded(ctx context.Context, experimentID uuid.UUID, amount float64, currency, changedBy string) error {
	newValue, err := json.Marshal(map[string]interface{}{
		"amount":   amount,
		"currency": currency,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal spend: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		EntryType:    domain.HistoryEntryTypeSpendAdded,
		NewValue:     newValue,
		ChangedBy:    changedBy,
	}

	return s.store.Create(ctx, entry)
}

// RecordArtifactAdded records an artifact addition event
func (s *HistoryService) RecordArtifactAdded(ctx context.Context, experimentID uuid.UUID, title, url, changedBy string) error {
	newValue, err := json.Marshal(map[string]string{
		"title": title,
		"url":   url,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal artifact: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		EntryType:    domain.HistoryEntryTypeArtifactAdded,
		NewValue:     newValue,
		ChangedBy:    changedBy,
	}

	return s.store.Create(ctx, entry)
}

// RecordWebhookUpdate records a webhook update event
func (s *HistoryService) RecordWebhookUpdate(ctx context.Context, experimentID uuid.UUID, source string, fieldsUpdated map[string]interface{}) error {
	newValue, err := json.Marshal(fieldsUpdated)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook update: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		EntryType:    domain.HistoryEntryTypeWebhookUpdate,
		NewValue:     newValue,
		ChangedBy:    "webhook:" + source,
	}

	return s.store.Create(ctx, entry)
}

// RecordReopen records a reopen event
func (s *HistoryService) RecordReopen(ctx context.Context, experimentID uuid.UUID, rationale, changedBy string) error {
	newValue, err := json.Marshal(map[string]string{
		"rationale": rationale,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal reopen: %w", err)
	}

	entry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		EntryType:    domain.HistoryEntryTypeReopen,
		NewValue:     newValue,
		ChangedBy:    changedBy,
		Rationale:    &rationale,
	}

	return s.store.Create(ctx, entry)
}

// ListByExperiment retrieves history entries for an experiment
func (s *HistoryService) ListByExperiment(ctx context.Context, experimentID uuid.UUID, entryType *string, page, perPage int) ([]domain.HistoryEntry, int, error) {
	return s.store.ListByExperiment(ctx, experimentID, entryType, page, perPage)
}
