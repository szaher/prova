package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// CommentStore defines the interface for comment persistence
type CommentStore interface {
	Create(ctx context.Context, comment *domain.Comment) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID, page, perPage int) ([]domain.Comment, int, error)
	SoftDelete(ctx context.Context, commentID uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error)
}

// CommentService handles comment operations
type CommentService struct {
	store        CommentStore
	historyStore HistoryStore
	notifier     EventEnqueuer
}

// NewCommentService creates a new comment service
func NewCommentService(store CommentStore, historyStore HistoryStore) *CommentService {
	return &CommentService{
		store:        store,
		historyStore: historyStore,
	}
}

// SetNotifier sets the optional notification event enqueuer.
func (s *CommentService) SetNotifier(n EventEnqueuer) {
	s.notifier = n
}

// Create creates a new comment and records it in history
func (s *CommentService) Create(ctx context.Context, experimentID uuid.UUID, authorID, authorName, content string, parentID *uuid.UUID) (*domain.Comment, error) {
	// Validate content
	if len(content) == 0 {
		return nil, fmt.Errorf("comment content cannot be empty")
	}
	if len(content) > 5000 {
		return nil, fmt.Errorf("comment content exceeds maximum length of 5000 characters")
	}

	comment := &domain.Comment{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		AuthorID:     authorID,
		AuthorName:   authorName,
		ParentID:     parentID,
		Content:      content,
		IsDeleted:    false,
	}

	// Create the comment
	if err := s.store.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	// Enqueue notification for the comment
	if s.notifier != nil {
		eventType := "comment"
		summary := fmt.Sprintf("New comment by %s", authorName)
		if parentID != nil {
			eventType = "comment_reply"
			summary = fmt.Sprintf("New reply by %s", authorName)
		}
		s.notifier.Enqueue(domain.NotificationEvent{
			ExperimentID: experimentID,
			EventType:    eventType,
			ActorID:      authorID,
			ActorName:    authorName,
			Summary:      summary,
		})
	}

	// Determine history entry type
	entryType := domain.HistoryEntryTypeComment
	if parentID != nil {
		entryType = domain.HistoryEntryTypeCommentReply
	}

	// Record in history
	newValue, err := json.Marshal(map[string]interface{}{
		"comment_id": comment.ID,
		"content":    content,
		"parent_id":  parentID,
	})
	if err != nil {
		// Log error but don't fail the comment creation
		return comment, nil
	}

	historyEntry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		EntryType:    entryType,
		NewValue:     newValue,
		ChangedBy:    authorID,
	}

	// Record history (non-critical, log error if it fails)
	if err := s.historyStore.Create(ctx, historyEntry); err != nil {
		// Log error but don't fail the comment creation
		// In a production system, you would log this properly
	}

	return comment, nil
}

// ListByExperiment retrieves comments for an experiment with pagination
func (s *CommentService) ListByExperiment(ctx context.Context, experimentID uuid.UUID, page, perPage int) ([]domain.Comment, int, error) {
	return s.store.ListByExperiment(ctx, experimentID, page, perPage)
}

// SoftDelete soft deletes a comment and records it in history
func (s *CommentService) SoftDelete(ctx context.Context, commentID uuid.UUID, deletedBy string) error {
	// Get the comment first to record its content in history
	comment, err := s.store.GetByID(ctx, commentID)
	if err != nil {
		return fmt.Errorf("failed to get comment: %w", err)
	}

	// Soft delete the comment
	if err := s.store.SoftDelete(ctx, commentID); err != nil {
		return fmt.Errorf("failed to soft delete comment: %w", err)
	}

	// Record in history
	newValue, err := json.Marshal(map[string]interface{}{
		"comment_id": commentID,
		"deleted":    true,
	})
	if err != nil {
		// Log error but don't fail the deletion
		return nil
	}

	historyEntry := &domain.HistoryEntry{
		ID:           uuid.New(),
		ExperimentID: comment.ExperimentID,
		EntryType:    domain.HistoryEntryTypeComment,
		NewValue:     newValue,
		ChangedBy:    deletedBy,
	}

	// Record history (non-critical)
	if err := s.historyStore.Create(ctx, historyEntry); err != nil {
		// Log error but don't fail the deletion
	}

	return nil
}
