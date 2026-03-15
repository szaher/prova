package service

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

type mockScoreStore struct {
	upsertFunc func(ctx context.Context, s *domain.Score) error
	getFunc    func(ctx context.Context, experimentID uuid.UUID) (*domain.Score, error)
}

func (m *mockScoreStore) Upsert(ctx context.Context, s *domain.Score) error {
	if m.upsertFunc != nil {
		return m.upsertFunc(ctx, s)
	}
	return nil
}

func (m *mockScoreStore) GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.Score, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, experimentID)
	}
	return nil, nil
}

type mockScoreWeightStore struct {
	getAllFunc  func(ctx context.Context) ([]domain.ScoreWeight, error)
	updateFunc func(ctx context.Context, weights []domain.ScoreWeight) error
}

func (m *mockScoreWeightStore) GetAll(ctx context.Context) ([]domain.ScoreWeight, error) {
	if m.getAllFunc != nil {
		return m.getAllFunc(ctx)
	}
	// Return default equal weights
	return []domain.ScoreWeight{
		{Dimension: domain.ScoreDimensionImpact, Weight: 1.0},
		{Dimension: domain.ScoreDimensionFeasibility, Weight: 1.0},
		{Dimension: domain.ScoreDimensionEvidenceStrength, Weight: 1.0},
		{Dimension: domain.ScoreDimensionStrategicAlignment, Weight: 1.0},
		{Dimension: domain.ScoreDimensionCostEfficiency, Weight: 1.0},
	}, nil
}

func (m *mockScoreWeightStore) Update(ctx context.Context, weights []domain.ScoreWeight) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, weights)
	}
	return nil
}

func TestScoringService_UpsertScore_EqualWeights(t *testing.T) {
	var upsertedScore *domain.Score
	scoreStore := &mockScoreStore{
		upsertFunc: func(ctx context.Context, s *domain.Score) error {
			upsertedScore = s
			return nil
		},
	}
	weightStore := &mockScoreWeightStore{}

	svc := NewScoringService(scoreStore, weightStore)
	expID := uuid.New()

	score, err := svc.UpsertScore(context.Background(), expID, 5, 4, 3, 2, 1, "user1")
	if err != nil {
		t.Fatalf("UpsertScore() error = %v", err)
	}

	// With equal weights of 1.0: (5+4+3+2+1) / 5 = 3.0
	expected := 3.0
	if math.Abs(score.CompositeScore-expected) > 0.001 {
		t.Errorf("UpsertScore() composite = %v, want %v", score.CompositeScore, expected)
	}

	if upsertedScore == nil {
		t.Fatal("Score should have been upserted")
	}
	if upsertedScore.ExperimentID != expID {
		t.Errorf("Upserted score experimentID = %v, want %v", upsertedScore.ExperimentID, expID)
	}
}

func TestScoringService_UpsertScore_CustomWeights(t *testing.T) {
	scoreStore := &mockScoreStore{}
	weightStore := &mockScoreWeightStore{
		getAllFunc: func(ctx context.Context) ([]domain.ScoreWeight, error) {
			return []domain.ScoreWeight{
				{Dimension: domain.ScoreDimensionImpact, Weight: 2.0},
				{Dimension: domain.ScoreDimensionFeasibility, Weight: 1.0},
				{Dimension: domain.ScoreDimensionEvidenceStrength, Weight: 1.0},
				{Dimension: domain.ScoreDimensionStrategicAlignment, Weight: 1.0},
				{Dimension: domain.ScoreDimensionCostEfficiency, Weight: 1.0},
			}, nil
		},
	}

	svc := NewScoringService(scoreStore, weightStore)

	score, err := svc.UpsertScore(context.Background(), uuid.New(), 5, 4, 3, 2, 1, "user1")
	if err != nil {
		t.Fatalf("UpsertScore() error = %v", err)
	}

	// With weights [2,1,1,1,1]: (5*2 + 4*1 + 3*1 + 2*1 + 1*1) / (2+1+1+1+1) = 20/6 ≈ 3.333
	expected := 20.0 / 6.0
	if math.Abs(score.CompositeScore-expected) > 0.001 {
		t.Errorf("UpsertScore() composite = %v, want %v", score.CompositeScore, expected)
	}
}

func TestScoringService_UpsertScore_ValidationErrors(t *testing.T) {
	scoreStore := &mockScoreStore{}
	weightStore := &mockScoreWeightStore{}
	svc := NewScoringService(scoreStore, weightStore)

	tests := []struct {
		name                                                   string
		impact, feasibility, evidence, strategic, costEfficiency int
	}{
		{"impact too low", 0, 3, 3, 3, 3},
		{"impact too high", 6, 3, 3, 3, 3},
		{"feasibility too low", 3, 0, 3, 3, 3},
		{"feasibility too high", 3, 6, 3, 3, 3},
		{"evidence too low", 3, 3, 0, 3, 3},
		{"all zeros", 0, 0, 0, 0, 0},
		{"one too high", 3, 3, 3, 3, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.UpsertScore(context.Background(), uuid.New(), tt.impact, tt.feasibility, tt.evidence, tt.strategic, tt.costEfficiency, "user1")
			if err == nil {
				t.Error("UpsertScore() should return error for out-of-range scores")
			}
		})
	}
}

func TestScoringService_UpsertScore_StoreError(t *testing.T) {
	scoreStore := &mockScoreStore{
		upsertFunc: func(ctx context.Context, s *domain.Score) error {
			return errors.New("database error")
		},
	}
	weightStore := &mockScoreWeightStore{}
	svc := NewScoringService(scoreStore, weightStore)

	_, err := svc.UpsertScore(context.Background(), uuid.New(), 3, 3, 3, 3, 3, "user1")
	if err == nil {
		t.Error("UpsertScore() should propagate store errors")
	}
}

func TestScoringService_UpdateWeights_ValidWeights(t *testing.T) {
	var updatedWeights []domain.ScoreWeight
	weightStore := &mockScoreWeightStore{
		updateFunc: func(ctx context.Context, weights []domain.ScoreWeight) error {
			updatedWeights = weights
			return nil
		},
	}
	svc := NewScoringService(&mockScoreStore{}, weightStore)

	newWeights := map[domain.ScoreDimension]float64{
		domain.ScoreDimensionImpact:      2.0,
		domain.ScoreDimensionFeasibility: 1.5,
	}

	err := svc.UpdateWeights(context.Background(), newWeights, "admin1")
	if err != nil {
		t.Fatalf("UpdateWeights() error = %v", err)
	}

	if updatedWeights == nil {
		t.Fatal("Weights should have been updated")
	}

	for _, w := range updatedWeights {
		if w.Dimension == domain.ScoreDimensionImpact && w.Weight != 2.0 {
			t.Errorf("Impact weight = %v, want 2.0", w.Weight)
		}
		if w.Dimension == domain.ScoreDimensionFeasibility && w.Weight != 1.5 {
			t.Errorf("Feasibility weight = %v, want 1.5", w.Weight)
		}
	}
}

func TestScoringService_UpdateWeights_ZeroWeightRejected(t *testing.T) {
	weightStore := &mockScoreWeightStore{}
	svc := NewScoringService(&mockScoreStore{}, weightStore)

	newWeights := map[domain.ScoreDimension]float64{
		domain.ScoreDimensionImpact: 0,
	}

	err := svc.UpdateWeights(context.Background(), newWeights, "admin1")
	if err == nil {
		t.Error("UpdateWeights() should reject zero weight")
	}
}

func TestScoringService_UpdateWeights_NegativeWeightRejected(t *testing.T) {
	weightStore := &mockScoreWeightStore{}
	svc := NewScoringService(&mockScoreStore{}, weightStore)

	newWeights := map[domain.ScoreDimension]float64{
		domain.ScoreDimensionImpact: -1.0,
	}

	err := svc.UpdateWeights(context.Background(), newWeights, "admin1")
	if err == nil {
		t.Error("UpdateWeights() should reject negative weight")
	}
}
