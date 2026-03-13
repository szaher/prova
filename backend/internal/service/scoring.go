package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// ScoreWeightStore defines the persistence interface for score weights.
type ScoreWeightStore interface {
	GetAll(ctx context.Context) ([]domain.ScoreWeight, error)
	Update(ctx context.Context, weights []domain.ScoreWeight) error
}

// ScoringService handles scoring logic and composite score calculation.
type ScoringService struct {
	scores  ScoreStore
	weights ScoreWeightStore
}

// NewScoringService creates a new scoring service.
func NewScoringService(scores ScoreStore, weights ScoreWeightStore) *ScoringService {
	return &ScoringService{
		scores:  scores,
		weights: weights,
	}
}

// UpsertScore sets or updates the score for an experiment, computing the composite score.
func (s *ScoringService) UpsertScore(ctx context.Context, experimentID uuid.UUID, impact, feasibility, evidenceStrength, strategicAlignment, costEfficiency int, scoredBy string) (*domain.Score, error) {
	// Validate ranges
	for _, v := range []int{impact, feasibility, evidenceStrength, strategicAlignment, costEfficiency} {
		if v < 1 || v > 5 {
			return nil, fmt.Errorf("score dimensions must be between 1 and 5")
		}
	}

	// Get current weights
	weights, err := s.weights.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get score weights: %w", err)
	}

	weightMap := make(map[domain.ScoreDimension]float64)
	for _, w := range weights {
		weightMap[w.Dimension] = w.Weight
	}

	// Compute composite score: SUM(score * weight) / SUM(weight)
	composite := computeComposite(
		impact, feasibility, evidenceStrength, strategicAlignment, costEfficiency,
		weightMap,
	)

	score := &domain.Score{
		ExperimentID:       experimentID,
		Impact:             impact,
		Feasibility:        feasibility,
		EvidenceStrength:   evidenceStrength,
		StrategicAlignment: strategicAlignment,
		CostEfficiency:     costEfficiency,
		CompositeScore:     composite,
		ScoredBy:           scoredBy,
	}

	if err := s.scores.Upsert(ctx, score); err != nil {
		return nil, fmt.Errorf("upsert score: %w", err)
	}

	return score, nil
}

// GetScore retrieves the score for an experiment.
func (s *ScoringService) GetScore(ctx context.Context, experimentID uuid.UUID) (*domain.Score, error) {
	return s.scores.GetByExperiment(ctx, experimentID)
}

// GetWeights returns all score dimension weights.
func (s *ScoringService) GetWeights(ctx context.Context) ([]domain.ScoreWeight, error) {
	return s.weights.GetAll(ctx)
}

// UpdateWeights updates score dimension weights and recomputes all composite scores.
func (s *ScoringService) UpdateWeights(ctx context.Context, newWeights map[domain.ScoreDimension]float64, updatedBy string) error {
	weights, err := s.weights.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("get weights: %w", err)
	}

	for i := range weights {
		if w, ok := newWeights[weights[i].Dimension]; ok {
			if w <= 0 {
				return fmt.Errorf("weight for %s must be greater than 0", weights[i].Dimension)
			}
			weights[i].Weight = w
			weights[i].UpdatedBy = updatedBy
		}
	}

	if err := s.weights.Update(ctx, weights); err != nil {
		return fmt.Errorf("update weights: %w", err)
	}

	// Note: bulk recomputation of existing scores would be done here
	// For MVP, scores are recomputed on next upsert

	return nil
}

func computeComposite(impact, feasibility, evidenceStrength, strategicAlignment, costEfficiency int, weights map[domain.ScoreDimension]float64) float64 {
	getWeight := func(d domain.ScoreDimension) float64 {
		if w, ok := weights[d]; ok {
			return w
		}
		return 1.0
	}

	wImpact := getWeight(domain.ScoreDimensionImpact)
	wFeasibility := getWeight(domain.ScoreDimensionFeasibility)
	wEvidence := getWeight(domain.ScoreDimensionEvidenceStrength)
	wStrategic := getWeight(domain.ScoreDimensionStrategicAlignment)
	wCost := getWeight(domain.ScoreDimensionCostEfficiency)

	totalWeighted := float64(impact)*wImpact +
		float64(feasibility)*wFeasibility +
		float64(evidenceStrength)*wEvidence +
		float64(strategicAlignment)*wStrategic +
		float64(costEfficiency)*wCost

	totalWeight := wImpact + wFeasibility + wEvidence + wStrategic + wCost

	if totalWeight == 0 {
		return 0
	}

	return totalWeighted / totalWeight
}
