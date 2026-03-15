package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

type mockDuplicateStore struct {
	findSimilarFunc func(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error)
}

func (m *mockDuplicateStore) FindSimilar(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
	if m.findSimilarFunc != nil {
		return m.findSimilarFunc(ctx, title, problemStatement, threshold)
	}
	return nil, nil
}

func TestDuplicateService_CheckDuplicates_DefaultThreshold(t *testing.T) {
	var receivedThreshold float64
	store := &mockDuplicateStore{
		findSimilarFunc: func(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
			receivedThreshold = threshold
			return []domain.SimilarExperiment{
				{ID: uuid.New(), Title: "Similar Exp", SimilarityScore: 0.85},
			}, nil
		},
	}

	svc := NewDuplicateService(store, 0.3)
	results, err := svc.CheckDuplicates(context.Background(), "Test Title", "Test Problem", nil)
	if err != nil {
		t.Fatalf("CheckDuplicates() error = %v", err)
	}

	if receivedThreshold != 0.3 {
		t.Errorf("CheckDuplicates() used threshold = %v, want 0.3", receivedThreshold)
	}

	if len(results) != 1 {
		t.Errorf("CheckDuplicates() returned %d results, want 1", len(results))
	}
}

func TestDuplicateService_CheckDuplicates_CustomThreshold(t *testing.T) {
	var receivedThreshold float64
	store := &mockDuplicateStore{
		findSimilarFunc: func(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
			receivedThreshold = threshold
			return nil, nil
		},
	}

	svc := NewDuplicateService(store, 0.3)
	customThreshold := 0.8
	_, err := svc.CheckDuplicates(context.Background(), "Test Title", "Test Problem", &customThreshold)
	if err != nil {
		t.Fatalf("CheckDuplicates() error = %v", err)
	}

	if receivedThreshold != 0.8 {
		t.Errorf("CheckDuplicates() used threshold = %v, want 0.8", receivedThreshold)
	}
}

func TestDuplicateService_CheckDuplicates_NoResults(t *testing.T) {
	store := &mockDuplicateStore{
		findSimilarFunc: func(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
			return []domain.SimilarExperiment{}, nil
		},
	}

	svc := NewDuplicateService(store, 0.3)
	results, err := svc.CheckDuplicates(context.Background(), "Unique Title", "Unique Problem", nil)
	if err != nil {
		t.Fatalf("CheckDuplicates() error = %v", err)
	}

	if len(results) != 0 {
		t.Errorf("CheckDuplicates() returned %d results, want 0", len(results))
	}
}

func TestDuplicateService_CheckDuplicates_StoreError(t *testing.T) {
	store := &mockDuplicateStore{
		findSimilarFunc: func(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
			return nil, errors.New("database error")
		},
	}

	svc := NewDuplicateService(store, 0.3)
	_, err := svc.CheckDuplicates(context.Background(), "Title", "Problem", nil)
	if err == nil {
		t.Error("CheckDuplicates() should propagate store errors")
	}
}

func TestDuplicateService_CheckDuplicatesByID_FiltersSelf(t *testing.T) {
	selfID := uuid.New()
	otherID := uuid.New()

	store := &mockDuplicateStore{
		findSimilarFunc: func(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
			return []domain.SimilarExperiment{
				{ID: selfID, Title: "Self", SimilarityScore: 1.0},
				{ID: otherID, Title: "Other", SimilarityScore: 0.7},
			}, nil
		},
	}

	// Create a mock ExperimentGetter
	getter := &mockExperimentGetter{
		getFunc: func(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
			return &domain.Experiment{
				ID:               selfID,
				Title:            "Self",
				ProblemStatement: "Problem",
			}, nil
		},
	}

	svc := NewDuplicateService(store, 0.3)
	results, err := svc.CheckDuplicatesByID(context.Background(), getter, selfID, nil)
	if err != nil {
		t.Fatalf("CheckDuplicatesByID() error = %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("CheckDuplicatesByID() returned %d results, want 1 (self filtered)", len(results))
	}

	if results[0].ID != otherID {
		t.Errorf("CheckDuplicatesByID() result ID = %v, want %v", results[0].ID, otherID)
	}
}

func TestDuplicateService_DefaultThresholdIfZero(t *testing.T) {
	svc := NewDuplicateService(&mockDuplicateStore{}, 0)
	if svc.threshold != 0.3 {
		t.Errorf("NewDuplicateService(0) threshold = %v, want 0.3", svc.threshold)
	}
}

func TestDuplicateService_DefaultThresholdIfNegative(t *testing.T) {
	svc := NewDuplicateService(&mockDuplicateStore{}, -1)
	if svc.threshold != 0.3 {
		t.Errorf("NewDuplicateService(-1) threshold = %v, want 0.3", svc.threshold)
	}
}

// mockExperimentGetter implements ExperimentGetter for testing
type mockExperimentGetter struct {
	getFunc func(ctx context.Context, id uuid.UUID) (*domain.Experiment, error)
}

func (m *mockExperimentGetter) GetExperiment(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, id)
	}
	return nil, nil
}
