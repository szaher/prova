package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// MVPStore defines the interface for MVP feature item persistence
type MVPStore interface {
	Create(ctx context.Context, item *domain.MVPFeatureItem) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.MVPFeatureItem, error)
	Update(ctx context.Context, item *domain.MVPFeatureItem) error
	Delete(ctx context.Context, itemID uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.MVPFeatureItem, error)
}

// MVPService handles MVP feature item operations
type MVPService struct {
	store        MVPStore
	historyStore HistoryStore
}

// NewMVPService creates a new MVP service
func NewMVPService(store MVPStore, historyStore HistoryStore) *MVPService {
	return &MVPService{
		store:        store,
		historyStore: historyStore,
	}
}

// Create creates a new MVP feature item and records it in history
func (s *MVPService) Create(ctx context.Context, item *domain.MVPFeatureItem) (*domain.MVPFeatureItem, error) {
	// Validate name
	if len(item.Name) == 0 {
		return nil, fmt.Errorf("MVP item name cannot be empty")
	}
	if len(item.Name) > 200 {
		return nil, fmt.Errorf("MVP item name exceeds maximum length of 200 characters")
	}

	// Validate priority
	if item.Priority != "must_have" && item.Priority != "should_have" && item.Priority != "nice_to_have" {
		return nil, fmt.Errorf("invalid priority: must be 'must_have', 'should_have', or 'nice_to_have'")
	}

	// Generate UUID if not set
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}

	// Create the item
	if err := s.store.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("failed to create MVP feature item: %w", err)
	}

	// Record in history
	newValue, err := json.Marshal(map[string]interface{}{
		"item_id":  item.ID,
		"name":     item.Name,
		"priority": item.Priority,
	})
	if err != nil {
		// Log error but don't fail the item creation
		return item, nil
	}

	historyEntry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: item.ExperimentID,
		EntryType:    domain.HistoryEntryTypeMVPItemAdded,
		NewValue:     newValue,
		ChangedBy:    "", // This should be set by the handler/caller
	}

	// Record history (non-critical)
	if err := s.historyStore.Create(ctx, historyEntry); err != nil {
		// Log error but don't fail the item creation
	}

	return item, nil
}

// List retrieves all MVP feature items for an experiment and computes summary statistics
func (s *MVPService) List(ctx context.Context, experimentID uuid.UUID) ([]domain.MVPFeatureItem, *domain.MVPSummary, error) {
	items, err := s.store.ListByExperiment(ctx, experimentID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list MVP feature items: %w", err)
	}

	// Compute summary statistics
	summary := &domain.MVPSummary{}
	inScopeCompleted := 0
	inScopeTotal := 0

	for _, item := range items {
		summary.Total++

		// Count by priority
		switch item.Priority {
		case "must_have":
			summary.MustHave++
		case "should_have":
			summary.ShouldHave++
		case "nice_to_have":
			summary.NiceToHave++
		}

		// Count completion and scope
		if item.IsInScope {
			inScopeTotal++
			if item.IsCompleted {
				summary.Completed++
				inScopeCompleted++
			}
		} else {
			summary.OutOfScope++
		}
	}

	// Calculate completion percentage (only for in-scope items)
	if inScopeTotal > 0 {
		summary.CompletionPercentage = float64(inScopeCompleted) / float64(inScopeTotal) * 100
	}

	return items, summary, nil
}

// Update updates an MVP feature item and records history if completion status changed
func (s *MVPService) Update(ctx context.Context, itemID uuid.UUID, updates *domain.MVPFeatureItem) (*domain.MVPFeatureItem, error) {
	// Get existing item
	existing, err := s.store.GetByID(ctx, itemID)
	if err != nil {
		return nil, fmt.Errorf("failed to get MVP feature item: %w", err)
	}

	// Track if completion status changed
	completionChanged := existing.IsCompleted != updates.IsCompleted && updates.IsCompleted

	// Apply updates (preserve ID and timestamps)
	updates.ID = existing.ID
	updates.ExperimentID = existing.ExperimentID
	updates.CreatedAt = existing.CreatedAt

	// Validate name if provided
	if len(updates.Name) == 0 {
		return nil, fmt.Errorf("MVP item name cannot be empty")
	}
	if len(updates.Name) > 200 {
		return nil, fmt.Errorf("MVP item name exceeds maximum length of 200 characters")
	}

	// Validate priority if provided
	if updates.Priority != "must_have" && updates.Priority != "should_have" && updates.Priority != "nice_to_have" {
		return nil, fmt.Errorf("invalid priority: must be 'must_have', 'should_have', or 'nice_to_have'")
	}

	// Update the item
	if err := s.store.Update(ctx, updates); err != nil {
		return nil, fmt.Errorf("failed to update MVP feature item: %w", err)
	}

	// Record in history if completion status changed
	if completionChanged {
		newValue, err := json.Marshal(map[string]interface{}{
			"item_id":      itemID,
			"name":         updates.Name,
			"is_completed": updates.IsCompleted,
		})
		if err != nil {
			// Log error but don't fail the update
			return updates, nil
		}

		historyEntry := &domain.HistoryEntry{
			ID:           uuid.New(),
			ExperimentID: updates.ExperimentID,
			EntryType:    domain.HistoryEntryTypeMVPItemCompleted,
			NewValue:     newValue,
			ChangedBy:    "", // This should be set by the handler/caller
		}

		// Record history (non-critical)
		if err := s.historyStore.Create(ctx, historyEntry); err != nil {
			// Log error but don't fail the update
		}
	}

	return updates, nil
}

// MVPPartialUpdate represents partial update fields for MVP items
type MVPPartialUpdate struct {
	Name               *string
	Description        *string
	Priority           *string
	AcceptanceCriteria *string
	IsCompleted        *bool
	IsInScope          *bool
	SortOrder          *int
}

// UpdatePartial updates an MVP feature item with partial updates
func (s *MVPService) UpdatePartial(ctx context.Context, experimentID, itemID uuid.UUID, req *MVPPartialUpdate) (*domain.MVPFeatureItem, error) {
	// Get existing item
	existing, err := s.store.GetByID(ctx, itemID)
	if err != nil {
		return nil, fmt.Errorf("failed to get MVP feature item: %w", err)
	}

	// Verify the item belongs to the correct experiment
	if existing.ExperimentID != experimentID {
		return nil, fmt.Errorf("item does not belong to this experiment")
	}

	// Track if completion status changed
	completionChanged := false
	if req.IsCompleted != nil && existing.IsCompleted != *req.IsCompleted && *req.IsCompleted {
		completionChanged = true
	}

	// Apply updates
	updated := *existing
	if req.Name != nil {
		updated.Name = *req.Name
	}
	if req.Description != nil {
		updated.Description = *req.Description
	}
	if req.Priority != nil {
		updated.Priority = *req.Priority
	}
	if req.AcceptanceCriteria != nil {
		updated.AcceptanceCriteria = *req.AcceptanceCriteria
	}
	if req.IsCompleted != nil {
		updated.IsCompleted = *req.IsCompleted
	}
	if req.IsInScope != nil {
		updated.IsInScope = *req.IsInScope
	}
	if req.SortOrder != nil {
		updated.SortOrder = *req.SortOrder
	}

	// Validate
	if len(updated.Name) == 0 {
		return nil, fmt.Errorf("MVP item name cannot be empty")
	}
	if len(updated.Name) > 200 {
		return nil, fmt.Errorf("MVP item name exceeds maximum length of 200 characters")
	}
	if updated.Priority != "must_have" && updated.Priority != "should_have" && updated.Priority != "nice_to_have" {
		return nil, fmt.Errorf("invalid priority: must be 'must_have', 'should_have', or 'nice_to_have'")
	}

	// Update the item
	if err := s.store.Update(ctx, &updated); err != nil {
		return nil, fmt.Errorf("failed to update MVP feature item: %w", err)
	}

	// Record in history if completion status changed
	if completionChanged {
		newValue, err := json.Marshal(map[string]interface{}{
			"item_id":      itemID,
			"name":         updated.Name,
			"is_completed": updated.IsCompleted,
		})
		if err != nil {
			// Log error but don't fail the update
			return &updated, nil
		}

		historyEntry := &domain.HistoryEntry{
			ID:           uuid.New(),
			ExperimentID: updated.ExperimentID,
			EntryType:    domain.HistoryEntryTypeMVPItemCompleted,
			NewValue:     newValue,
			ChangedBy:    "", // This should be set by the handler/caller
		}

		// Record history (non-critical)
		if err := s.historyStore.Create(ctx, historyEntry); err != nil {
			// Log error but don't fail the update
		}
	}

	return &updated, nil
}

// GetByID retrieves an MVP feature item by its ID
func (s *MVPService) GetByID(ctx context.Context, id uuid.UUID) (*domain.MVPFeatureItem, error) {
	return s.store.GetByID(ctx, id)
}

// Delete removes an MVP feature item
func (s *MVPService) Delete(ctx context.Context, itemID uuid.UUID) error {
	if err := s.store.Delete(ctx, itemID); err != nil {
		return fmt.Errorf("failed to delete MVP feature item: %w", err)
	}

	return nil
}
