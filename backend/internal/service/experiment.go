package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

var (
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrMissingRationale  = errors.New("reopen rationale is required")
	ErrNotReviewReady    = errors.New("experiment is not ready for review")
	ErrNotFound          = errors.New("not found")
)

// ExperimentStore defines the persistence interface for experiments.
type ExperimentStore interface {
	Create(ctx context.Context, exp *domain.Experiment) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Experiment, error)
	Update(ctx context.Context, exp *domain.Experiment) error
	List(ctx context.Context, filters domain.ExperimentFilters) ([]domain.Experiment, int, error)
}

// HypothesisStore defines the persistence interface for hypotheses.
type HypothesisStore interface {
	Create(ctx context.Context, h *domain.Hypothesis) error
	GetByExperimentID(ctx context.Context, experimentID uuid.UUID) (*domain.Hypothesis, error)
	Update(ctx context.Context, h *domain.Hypothesis) error
}

// MetricStore defines the persistence interface for metrics.
type MetricStore interface {
	Create(ctx context.Context, m *domain.Metric) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.Metric, error)
	Update(ctx context.Context, m *domain.Metric) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Metric, error)
}

// EventEnqueuer is an optional interface for enqueuing notification events.
type EventEnqueuer interface {
	Enqueue(event domain.NotificationEvent)
}

// ExperimentService handles experiment business logic.
type ExperimentService struct {
	experiments    ExperimentStore
	hypotheses     HypothesisStore
	metrics        MetricStore
	history        *HistoryService
	notifier       EventEnqueuer
	activityWriter *ActivityWriter
}

// NewExperimentService creates a new experiment service.
func NewExperimentService(
	experiments ExperimentStore,
	hypotheses HypothesisStore,
	metrics MetricStore,
	history *HistoryService,
) *ExperimentService {
	return &ExperimentService{
		experiments: experiments,
		hypotheses:  hypotheses,
		metrics:     metrics,
		history:     history,
	}
}

// SetNotifier sets the optional notification event enqueuer.
func (s *ExperimentService) SetNotifier(n EventEnqueuer) {
	s.notifier = n
}

// SetActivityWriter sets the optional activity writer for timeline events.
func (s *ExperimentService) SetActivityWriter(w *ActivityWriter) {
	s.activityWriter = w
}

// CreateExperiment creates a new experiment with its hypothesis and initial metrics.
func (s *ExperimentService) CreateExperiment(
	ctx context.Context,
	exp *domain.Experiment,
	hypothesis *domain.Hypothesis,
	initialMetrics []domain.Metric,
) error {
	if exp.ID == uuid.Nil {
		exp.ID = uuid.New()
	}
	exp.Status = domain.ExperimentStatusProposed
	exp.ReviewState = domain.ReviewStateDraft
	now := time.Now()
	exp.CreatedAt = now
	exp.UpdatedAt = now
	if exp.IntendedReviewDate.IsZero() {
		exp.IntendedReviewDate = now.AddDate(0, 0, 30)
	}

	if err := s.experiments.Create(ctx, exp); err != nil {
		return fmt.Errorf("create experiment: %w", err)
	}

	// Create hypothesis
	if hypothesis != nil {
		hypothesis.ExperimentID = exp.ID
		if err := s.hypotheses.Create(ctx, hypothesis); err != nil {
			return fmt.Errorf("create hypothesis: %w", err)
		}
	}

	// Create initial metrics
	for i := range initialMetrics {
		initialMetrics[i].ExperimentID = exp.ID
		if err := s.metrics.Create(ctx, &initialMetrics[i]); err != nil {
			return fmt.Errorf("create metric: %w", err)
		}
	}

	// Record activity event
	if s.activityWriter != nil {
		s.activityWriter.RecordExperimentCreated(ctx, exp)
	}

	return nil
}

// GetExperiment retrieves an experiment by ID.
func (s *ExperimentService) GetExperiment(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
	return s.experiments.GetByID(ctx, id)
}

// UpdateStatus validates and applies a status transition.
func (s *ExperimentService) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	newStatus domain.ExperimentStatus,
	reopenRationale string,
	changedBy string,
) error {
	exp, err := s.experiments.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Validate transition
	if !exp.IsValidTransition(newStatus) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, exp.Status, newStatus)
	}

	// Reopen requires rationale
	if exp.Status == domain.ExperimentStatusClosed && newStatus == domain.ExperimentStatusProposed {
		if reopenRationale == "" {
			return ErrMissingRationale
		}
		if err := s.history.RecordReopen(ctx, id, reopenRationale, changedBy); err != nil {
			return fmt.Errorf("record reopen: %w", err)
		}
	}

	previousStatus := string(exp.Status)
	exp.Status = newStatus

	// Set closed_at timestamp
	if newStatus == domain.ExperimentStatusClosed {
		now := time.Now()
		exp.ClosedAt = &now
	} else {
		exp.ClosedAt = nil
	}

	if err := s.experiments.Update(ctx, exp); err != nil {
		return fmt.Errorf("update experiment: %w", err)
	}

	// Enqueue notification for status change
	if s.notifier != nil {
		s.notifier.Enqueue(domain.NotificationEvent{
			ExperimentID:    exp.ID,
			ExperimentTitle: exp.Title,
			EventType:       "status_change",
			ActorID:         changedBy,
			ActorName:       changedBy,
			Summary:         fmt.Sprintf("Status changed from %s to %s", previousStatus, string(newStatus)),
		})
	}

	// Record activity event
	if s.activityWriter != nil {
		s.activityWriter.RecordStatusChanged(ctx, exp, previousStatus, string(newStatus), changedBy, changedBy)
	}

	return s.history.RecordStatusChange(ctx, id, previousStatus, string(newStatus), changedBy)
}

// UpdateFields updates non-status experiment fields.
func (s *ExperimentService) UpdateFields(
	ctx context.Context,
	id uuid.UUID,
	updates map[string]interface{},
) (*domain.Experiment, error) {
	exp, err := s.experiments.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if v, ok := updates["title"].(string); ok {
		exp.Title = v
	}
	if v, ok := updates["problem_statement"].(string); ok {
		exp.ProblemStatement = v
	}
	if v, ok := updates["team"].(string); ok {
		exp.Team = v
	}
	if v, ok := updates["intended_review_date"].(time.Time); ok {
		exp.IntendedReviewDate = v
	}

	if err := s.experiments.Update(ctx, exp); err != nil {
		return nil, fmt.Errorf("update experiment: %w", err)
	}

	return exp, nil
}

// UpdateReviewState validates and sets the review state.
func (s *ExperimentService) UpdateReviewState(
	ctx context.Context,
	id uuid.UUID,
	newState domain.ReviewState,
) error {
	exp, err := s.experiments.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Validate review-ready requirements (FR-002)
	if newState == domain.ReviewStateReadyForReview {
		if err := s.validateReviewReady(ctx, exp); err != nil {
			return err
		}
	}

	exp.ReviewState = newState
	return s.experiments.Update(ctx, exp)
}

// validateReviewReady checks FR-002 completeness requirements.
func (s *ExperimentService) validateReviewReady(ctx context.Context, exp *domain.Experiment) error {
	var missing []string

	if exp.Title == "" {
		missing = append(missing, "title")
	}
	if exp.ProblemStatement == "" {
		missing = append(missing, "problem_statement")
	}
	if exp.OwnerID == "" {
		missing = append(missing, "owner")
	}
	if exp.Team == "" {
		missing = append(missing, "team")
	}
	if exp.IntendedReviewDate.IsZero() {
		missing = append(missing, "intended_review_date")
	}

	// Check hypothesis exists
	h, err := s.hypotheses.GetByExperimentID(ctx, exp.ID)
	if err != nil || h == nil {
		missing = append(missing, "hypothesis")
	}

	// Check at least one metric with baseline and target
	metrics, err := s.metrics.ListByExperiment(ctx, exp.ID)
	if err != nil {
		return fmt.Errorf("check metrics: %w", err)
	}

	hasCompleteMetric := false
	for _, m := range metrics {
		if m.BaselineValue != nil && m.TargetValue != nil {
			hasCompleteMetric = true
			break
		}
	}
	if !hasCompleteMetric {
		missing = append(missing, "metric with baseline and target")
	}

	if len(missing) > 0 {
		return fmt.Errorf("%w: missing %v", ErrNotReviewReady, missing)
	}

	return nil
}

// UpdateOwner reassigns experiment ownership (Admin only).
func (s *ExperimentService) UpdateOwner(
	ctx context.Context,
	id uuid.UUID,
	newOwnerID, newOwnerName, changedBy string,
) error {
	exp, err := s.experiments.GetByID(ctx, id)
	if err != nil {
		return err
	}

	previousOwnerID := exp.OwnerID
	previousOwnerName := exp.OwnerName
	exp.OwnerID = newOwnerID
	exp.OwnerName = newOwnerName

	if err := s.experiments.Update(ctx, exp); err != nil {
		return fmt.Errorf("update owner: %w", err)
	}

	// Enqueue notification for ownership change
	if s.notifier != nil {
		s.notifier.Enqueue(domain.NotificationEvent{
			ExperimentID:    exp.ID,
			ExperimentTitle: exp.Title,
			EventType:       "ownership_change",
			ActorID:         changedBy,
			ActorName:       changedBy,
			Summary:         fmt.Sprintf("Ownership changed from %s to %s", previousOwnerName, newOwnerName),
		})
	}

	// Record activity event
	if s.activityWriter != nil {
		s.activityWriter.RecordOwnerChanged(ctx, exp.ID, exp.Title, previousOwnerName, newOwnerName, changedBy, changedBy)
	}

	return s.history.RecordOwnerChange(ctx, id, previousOwnerID, previousOwnerName, newOwnerID, newOwnerName, changedBy)
}

// ListExperiments lists experiments with filters.
func (s *ExperimentService) ListExperiments(ctx context.Context, filters domain.ExperimentFilters) ([]domain.Experiment, int, error) {
	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.PerPage <= 0 {
		filters.PerPage = 50
	}
	if filters.PerPage > 200 {
		filters.PerPage = 200
	}
	if filters.Sort == "" {
		filters.Sort = "updated_at"
	}
	if filters.Order == "" {
		filters.Order = "desc"
	}
	return s.experiments.List(ctx, filters)
}
