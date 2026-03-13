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

// HypothesisStore provides PostgreSQL-backed storage for hypotheses
type HypothesisStore struct {
	pool *pgxpool.Pool
}

// NewHypothesisStore creates a new HypothesisStore
func NewHypothesisStore(pool *pgxpool.Pool) *HypothesisStore {
	return &HypothesisStore{
		pool: pool,
	}
}

// Create inserts a new hypothesis into the database
func (s *HypothesisStore) Create(ctx context.Context, h *domain.Hypothesis) error {
	// Generate UUID if not set
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if h.CreatedAt.IsZero() {
		h.CreatedAt = time.Now()
	}

	// Set UpdatedAt to now if not set
	if h.UpdatedAt.IsZero() {
		h.UpdatedAt = time.Now()
	}

	query := `
		INSERT INTO hypotheses (
			id, experiment_id, statement, success_criteria, failure_criteria, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
	`

	_, err := s.pool.Exec(ctx, query,
		h.ID,
		h.ExperimentID,
		h.Statement,
		h.SuccessCriteria,
		h.FailureCriteria,
		h.CreatedAt,
		h.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create hypothesis: %w", err)
	}

	return nil
}

// GetByExperimentID retrieves a hypothesis for a specific experiment
func (s *HypothesisStore) GetByExperimentID(ctx context.Context, experimentID uuid.UUID) (*domain.Hypothesis, error) {
	query := `
		SELECT
			id, experiment_id, statement, success_criteria, failure_criteria, created_at, updated_at
		FROM hypotheses
		WHERE experiment_id = $1
	`

	var h domain.Hypothesis
	err := s.pool.QueryRow(ctx, query, experimentID).Scan(
		&h.ID,
		&h.ExperimentID,
		&h.Statement,
		&h.SuccessCriteria,
		&h.FailureCriteria,
		&h.CreatedAt,
		&h.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get hypothesis: %w", err)
	}

	return &h, nil
}

// Update updates an existing hypothesis
func (s *HypothesisStore) Update(ctx context.Context, h *domain.Hypothesis) error {
	query := `
		UPDATE hypotheses
		SET statement = $1, success_criteria = $2, failure_criteria = $3, updated_at = NOW()
		WHERE id = $4
	`

	result, err := s.pool.Exec(ctx, query,
		h.Statement,
		h.SuccessCriteria,
		h.FailureCriteria,
		h.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update hypothesis: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
