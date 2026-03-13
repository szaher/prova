package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// DuplicateStore defines the persistence interface for duplicate detection.
type DuplicateStore interface {
	FindSimilar(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error)
}

// DuplicateService handles duplicate experiment detection.
type DuplicateService struct {
	store     DuplicateStore
	threshold float64
}

// NewDuplicateService creates a new duplicate detection service.
func NewDuplicateService(store DuplicateStore, threshold float64) *DuplicateService {
	if threshold <= 0 {
		threshold = 0.3
	}
	return &DuplicateService{
		store:     store,
		threshold: threshold,
	}
}

// CheckDuplicates finds experiments similar to the given title and problem statement.
func (s *DuplicateService) CheckDuplicates(ctx context.Context, title, problemStatement string, threshold *float64) ([]domain.SimilarExperiment, error) {
	t := s.threshold
	if threshold != nil && *threshold > 0 {
		t = *threshold
	}
	return s.store.FindSimilar(ctx, title, problemStatement, t)
}

// ExperimentGetter is an interface for retrieving experiments by ID.
type ExperimentGetter interface {
	GetExperiment(ctx context.Context, id uuid.UUID) (*domain.Experiment, error)
}

// CheckDuplicatesByID finds experiments similar to an existing experiment.
func (s *DuplicateService) CheckDuplicatesByID(ctx context.Context, getter ExperimentGetter, id uuid.UUID, threshold *float64) ([]domain.SimilarExperiment, error) {
	exp, err := getter.GetExperiment(ctx, id)
	if err != nil {
		return nil, err
	}

	results, err := s.CheckDuplicates(ctx, exp.Title, exp.ProblemStatement, threshold)
	if err != nil {
		return nil, err
	}

	// Filter out the experiment itself
	filtered := make([]domain.SimilarExperiment, 0, len(results))
	for _, r := range results {
		if r.ID != id {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}
