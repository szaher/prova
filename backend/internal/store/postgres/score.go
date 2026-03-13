package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// ScoreStore provides PostgreSQL-backed storage for scores
type ScoreStore struct {
	pool *pgxpool.Pool
}

// NewScoreStore creates a new ScoreStore
func NewScoreStore(pool *pgxpool.Pool) *ScoreStore {
	return &ScoreStore{
		pool: pool,
	}
}

// Upsert inserts or updates a score in the database
func (s *ScoreStore) Upsert(ctx context.Context, score *domain.Score) error {
	// Generate UUID if not set
	if score.ID == uuid.Nil {
		score.ID = uuid.New()
	}

	// Set timestamps if not set
	if score.CreatedAt.IsZero() {
		score.CreatedAt = time.Now()
	}
	if score.UpdatedAt.IsZero() {
		score.UpdatedAt = time.Now()
	}

	query := `
		INSERT INTO scores (
			id, experiment_id, impact, feasibility, evidence_strength,
			strategic_alignment, cost_efficiency, composite_score, scored_by,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
		)
		ON CONFLICT (experiment_id) DO UPDATE SET
			impact = $3,
			feasibility = $4,
			evidence_strength = $5,
			strategic_alignment = $6,
			cost_efficiency = $7,
			composite_score = $8,
			scored_by = $9,
			updated_at = NOW()
	`

	_, err := s.pool.Exec(ctx, query,
		score.ID,
		score.ExperimentID,
		score.Impact,
		score.Feasibility,
		score.EvidenceStrength,
		score.StrategicAlignment,
		score.CostEfficiency,
		score.CompositeScore,
		score.ScoredBy,
		score.CreatedAt,
		score.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to upsert score: %w", err)
	}

	return nil
}

// GetByExperiment retrieves a score for a specific experiment
func (s *ScoreStore) GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.Score, error) {
	query := `
		SELECT
			id, experiment_id, impact, feasibility, evidence_strength,
			strategic_alignment, cost_efficiency, composite_score, scored_by,
			created_at, updated_at
		FROM scores
		WHERE experiment_id = $1
	`

	var score domain.Score
	err := s.pool.QueryRow(ctx, query, experimentID).Scan(
		&score.ID,
		&score.ExperimentID,
		&score.Impact,
		&score.Feasibility,
		&score.EvidenceStrength,
		&score.StrategicAlignment,
		&score.CostEfficiency,
		&score.CompositeScore,
		&score.ScoredBy,
		&score.CreatedAt,
		&score.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get score: %w", err)
	}

	return &score, nil
}

// ScoreWeightStore provides PostgreSQL-backed storage for score weights
type ScoreWeightStore struct {
	pool *pgxpool.Pool
}

// NewScoreWeightStore creates a new ScoreWeightStore
func NewScoreWeightStore(pool *pgxpool.Pool) *ScoreWeightStore {
	return &ScoreWeightStore{
		pool: pool,
	}
}

// GetAll retrieves all score weights
func (s *ScoreWeightStore) GetAll(ctx context.Context) ([]domain.ScoreWeight, error) {
	query := `
		SELECT
			id, dimension, weight, updated_by, updated_at
		FROM score_weights
		ORDER BY dimension
	`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query score weights: %w", err)
	}
	defer rows.Close()

	var weights []domain.ScoreWeight
	for rows.Next() {
		var weight domain.ScoreWeight
		err := rows.Scan(
			&weight.ID,
			&weight.Dimension,
			&weight.Weight,
			&weight.UpdatedBy,
			&weight.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan score weight: %w", err)
		}
		weights = append(weights, weight)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating score weights: %w", err)
	}

	return weights, nil
}

// Update updates score weights in the database
func (s *ScoreWeightStore) Update(ctx context.Context, weights []domain.ScoreWeight) error {
	// Use a transaction to update all weights atomically
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE score_weights
		SET weight = $1, updated_by = $2, updated_at = $3
		WHERE id = $4
	`

	for _, weight := range weights {
		// Set UpdatedAt to now if not set
		if weight.UpdatedAt.IsZero() {
			weight.UpdatedAt = time.Now()
		}

		_, err := tx.Exec(ctx, query,
			weight.Weight,
			weight.UpdatedBy,
			weight.UpdatedAt,
			weight.ID,
		)
		if err != nil {
			return fmt.Errorf("failed to update score weight: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
