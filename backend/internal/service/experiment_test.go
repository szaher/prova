package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// Mock stores for experiment service tests

type mockExperimentStore struct {
	createFunc func(ctx context.Context, exp *domain.Experiment) error
	getFunc    func(ctx context.Context, id uuid.UUID) (*domain.Experiment, error)
	updateFunc func(ctx context.Context, exp *domain.Experiment) error
	listFunc   func(ctx context.Context, filters domain.ExperimentFilters) ([]domain.Experiment, int, error)
}

func (m *mockExperimentStore) Create(ctx context.Context, exp *domain.Experiment) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, exp)
	}
	return nil
}

func (m *mockExperimentStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, id)
	}
	return nil, ErrNotFound
}

func (m *mockExperimentStore) Update(ctx context.Context, exp *domain.Experiment) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, exp)
	}
	return nil
}

func (m *mockExperimentStore) List(ctx context.Context, filters domain.ExperimentFilters) ([]domain.Experiment, int, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, filters)
	}
	return nil, 0, nil
}

// FindSimilar satisfies DuplicateStore for ExperimentStore used as DuplicateStore
func (m *mockExperimentStore) FindSimilar(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
	return nil, nil
}

type mockHypothesisStore struct {
	createFunc func(ctx context.Context, h *domain.Hypothesis) error
	getFunc    func(ctx context.Context, experimentID uuid.UUID) (*domain.Hypothesis, error)
}

func (m *mockHypothesisStore) Create(ctx context.Context, h *domain.Hypothesis) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, h)
	}
	return nil
}

func (m *mockHypothesisStore) GetByExperimentID(ctx context.Context, experimentID uuid.UUID) (*domain.Hypothesis, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, experimentID)
	}
	return nil, nil
}

func (m *mockHypothesisStore) Update(ctx context.Context, h *domain.Hypothesis) error {
	return nil
}

type mockMetricStore struct {
	createFunc func(ctx context.Context, m *domain.Metric) error
	listFunc   func(ctx context.Context, experimentID uuid.UUID) ([]domain.Metric, error)
}

func (m *mockMetricStore) Create(ctx context.Context, metric *domain.Metric) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, metric)
	}
	return nil
}

func (m *mockMetricStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.Metric, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, experimentID)
	}
	return nil, nil
}

func (m *mockMetricStore) Update(ctx context.Context, metric *domain.Metric) error {
	return nil
}

func (m *mockMetricStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Metric, error) {
	return nil, nil
}

type mockHistoryStore struct {
	createFunc func(ctx context.Context, entry *domain.HistoryEntry) error
}

func (m *mockHistoryStore) Create(ctx context.Context, entry *domain.HistoryEntry) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, entry)
	}
	return nil
}

func (m *mockHistoryStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID, entryType *string, page, perPage int) ([]domain.HistoryEntry, int, error) {
	return nil, 0, nil
}

func newTestExperimentService(expStore *mockExperimentStore, hypStore *mockHypothesisStore, metricStore *mockMetricStore, histStore *mockHistoryStore) *ExperimentService {
	historySvc := NewHistoryService(histStore)
	return NewExperimentService(expStore, hypStore, metricStore, historySvc)
}

func TestExperimentService_UpdateStatus_ValidTransitions(t *testing.T) {
	tests := []struct {
		name      string
		from      domain.ExperimentStatus
		to        domain.ExperimentStatus
		rationale string
		wantErr   bool
	}{
		{"proposed → active", domain.ExperimentStatusProposed, domain.ExperimentStatusActive, "", false},
		{"active → under_review", domain.ExperimentStatusActive, domain.ExperimentStatusUnderReview, "", false},
		{"active → paused", domain.ExperimentStatusActive, domain.ExperimentStatusPaused, "", false},
		{"paused → active", domain.ExperimentStatusPaused, domain.ExperimentStatusActive, "", false},
		{"paused → under_review", domain.ExperimentStatusPaused, domain.ExperimentStatusUnderReview, "", false},
		{"under_review → closed", domain.ExperimentStatusUnderReview, domain.ExperimentStatusClosed, "", false},
		{"under_review → paused", domain.ExperimentStatusUnderReview, domain.ExperimentStatusPaused, "", false},
		{"closed → proposed (reopen)", domain.ExperimentStatusClosed, domain.ExperimentStatusProposed, "Needs more investigation", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expID := uuid.New()
			expStore := &mockExperimentStore{
				getFunc: func(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
					return &domain.Experiment{
						ID:                 expID,
						Status:             tt.from,
						Title:              "Test",
						ProblemStatement:   "Test problem",
						OwnerID:            "user1",
						Team:               "team1",
						IntendedReviewDate: time.Now().AddDate(0, 0, 30),
					}, nil
				},
			}

			svc := newTestExperimentService(expStore, &mockHypothesisStore{}, &mockMetricStore{}, &mockHistoryStore{})
			err := svc.UpdateStatus(context.Background(), expID, tt.to, tt.rationale, "user1")

			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateStatus(%s → %s) error = %v, wantErr %v", tt.from, tt.to, err, tt.wantErr)
			}
		})
	}
}

func TestExperimentService_UpdateStatus_InvalidTransitions(t *testing.T) {
	tests := []struct {
		name string
		from domain.ExperimentStatus
		to   domain.ExperimentStatus
	}{
		{"proposed → closed", domain.ExperimentStatusProposed, domain.ExperimentStatusClosed},
		{"proposed → paused", domain.ExperimentStatusProposed, domain.ExperimentStatusPaused},
		{"proposed → under_review", domain.ExperimentStatusProposed, domain.ExperimentStatusUnderReview},
		{"active → proposed", domain.ExperimentStatusActive, domain.ExperimentStatusProposed},
		{"active → closed", domain.ExperimentStatusActive, domain.ExperimentStatusClosed},
		{"closed → active", domain.ExperimentStatusClosed, domain.ExperimentStatusActive},
		{"closed → paused", domain.ExperimentStatusClosed, domain.ExperimentStatusPaused},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expID := uuid.New()
			expStore := &mockExperimentStore{
				getFunc: func(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
					return &domain.Experiment{
						ID:     expID,
						Status: tt.from,
					}, nil
				},
			}

			svc := newTestExperimentService(expStore, &mockHypothesisStore{}, &mockMetricStore{}, &mockHistoryStore{})
			err := svc.UpdateStatus(context.Background(), expID, tt.to, "", "user1")

			if err == nil {
				t.Errorf("UpdateStatus(%s → %s) should have returned error for invalid transition", tt.from, tt.to)
			}
			if !errors.Is(err, ErrInvalidTransition) {
				t.Errorf("UpdateStatus(%s → %s) error should be ErrInvalidTransition, got: %v", tt.from, tt.to, err)
			}
		})
	}
}

func TestExperimentService_UpdateStatus_ReopenRequiresRationale(t *testing.T) {
	expID := uuid.New()
	expStore := &mockExperimentStore{
		getFunc: func(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
			return &domain.Experiment{
				ID:     expID,
				Status: domain.ExperimentStatusClosed,
			}, nil
		},
	}

	svc := newTestExperimentService(expStore, &mockHypothesisStore{}, &mockMetricStore{}, &mockHistoryStore{})

	// Without rationale should fail
	err := svc.UpdateStatus(context.Background(), expID, domain.ExperimentStatusProposed, "", "user1")
	if !errors.Is(err, ErrMissingRationale) {
		t.Errorf("UpdateStatus(closed → proposed) without rationale should return ErrMissingRationale, got: %v", err)
	}

	// With rationale should succeed
	err = svc.UpdateStatus(context.Background(), expID, domain.ExperimentStatusProposed, "Need more data", "user1")
	if err != nil {
		t.Errorf("UpdateStatus(closed → proposed) with rationale should succeed, got: %v", err)
	}
}

func TestExperimentService_UpdateStatus_ClosedSetsClosedAt(t *testing.T) {
	expID := uuid.New()
	var updatedExp *domain.Experiment

	expStore := &mockExperimentStore{
		getFunc: func(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
			return &domain.Experiment{
				ID:     expID,
				Status: domain.ExperimentStatusUnderReview,
			}, nil
		},
		updateFunc: func(ctx context.Context, exp *domain.Experiment) error {
			updatedExp = exp
			return nil
		},
	}

	svc := newTestExperimentService(expStore, &mockHypothesisStore{}, &mockMetricStore{}, &mockHistoryStore{})
	err := svc.UpdateStatus(context.Background(), expID, domain.ExperimentStatusClosed, "", "user1")
	if err != nil {
		t.Fatalf("UpdateStatus() error = %v", err)
	}

	if updatedExp.ClosedAt == nil {
		t.Error("UpdateStatus(→ closed) should set ClosedAt")
	}
}

func TestExperimentService_CreateExperiment(t *testing.T) {
	var createdExp *domain.Experiment
	expStore := &mockExperimentStore{
		createFunc: func(ctx context.Context, exp *domain.Experiment) error {
			createdExp = exp
			return nil
		},
	}

	svc := newTestExperimentService(expStore, &mockHypothesisStore{}, &mockMetricStore{}, &mockHistoryStore{})

	exp := &domain.Experiment{
		Title:            "Test Experiment",
		ProblemStatement: "Test problem",
		OwnerID:          "user1",
		OwnerName:        "User One",
		Team:             "team-alpha",
	}

	err := svc.CreateExperiment(context.Background(), exp, nil, nil)
	if err != nil {
		t.Fatalf("CreateExperiment() error = %v", err)
	}

	if createdExp.Status != domain.ExperimentStatusProposed {
		t.Errorf("CreateExperiment() status = %v, want proposed", createdExp.Status)
	}
	if createdExp.ReviewState != domain.ReviewStateDraft {
		t.Errorf("CreateExperiment() review_state = %v, want draft", createdExp.ReviewState)
	}
	if createdExp.ID == uuid.Nil {
		t.Error("CreateExperiment() should generate an ID")
	}
}

func TestExperimentService_ListExperiments_DefaultPagination(t *testing.T) {
	var receivedFilters domain.ExperimentFilters
	expStore := &mockExperimentStore{
		listFunc: func(ctx context.Context, filters domain.ExperimentFilters) ([]domain.Experiment, int, error) {
			receivedFilters = filters
			return []domain.Experiment{}, 0, nil
		},
	}

	svc := newTestExperimentService(expStore, &mockHypothesisStore{}, &mockMetricStore{}, &mockHistoryStore{})
	_, _, _ = svc.ListExperiments(context.Background(), domain.ExperimentFilters{})

	if receivedFilters.Page != 1 {
		t.Errorf("default Page = %d, want 1", receivedFilters.Page)
	}
	if receivedFilters.PerPage != 50 {
		t.Errorf("default PerPage = %d, want 50", receivedFilters.PerPage)
	}
	if receivedFilters.Sort != "updated_at" {
		t.Errorf("default Sort = %s, want updated_at", receivedFilters.Sort)
	}
	if receivedFilters.Order != "desc" {
		t.Errorf("default Order = %s, want desc", receivedFilters.Order)
	}
}

func TestExperimentService_ListExperiments_CapsPerPage(t *testing.T) {
	var receivedFilters domain.ExperimentFilters
	expStore := &mockExperimentStore{
		listFunc: func(ctx context.Context, filters domain.ExperimentFilters) ([]domain.Experiment, int, error) {
			receivedFilters = filters
			return nil, 0, nil
		},
	}

	svc := newTestExperimentService(expStore, &mockHypothesisStore{}, &mockMetricStore{}, &mockHistoryStore{})
	_, _, _ = svc.ListExperiments(context.Background(), domain.ExperimentFilters{PerPage: 500})

	if receivedFilters.PerPage != 200 {
		t.Errorf("PerPage = %d, want 200 (capped)", receivedFilters.PerPage)
	}
}
