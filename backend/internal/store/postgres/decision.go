package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// DecisionStore provides PostgreSQL-backed storage for decisions
type DecisionStore struct {
	pool *pgxpool.Pool
}

// NewDecisionStore creates a new DecisionStore
func NewDecisionStore(pool *pgxpool.Pool) *DecisionStore {
	return &DecisionStore{
		pool: pool,
	}
}

// Create inserts a new decision into the database
func (s *DecisionStore) Create(ctx context.Context, d *domain.Decision) error {
	// Generate UUID if not set
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if d.CreatedAt.IsZero() {
		d.CreatedAt = time.Now()
	}

	query := `
		INSERT INTO decisions (
			id, experiment_id, decision_type, rationale, reviewer_id, reviewer_name, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
	`

	_, err := s.pool.Exec(ctx, query,
		d.ID,
		d.ExperimentID,
		d.DecisionType,
		d.Rationale,
		d.ReviewerID,
		d.ReviewerName,
		d.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create decision: %w", err)
	}

	return nil
}

// ListByExperiment retrieves all decisions for a specific experiment
func (s *DecisionStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.Decision, error) {
	query := `
		SELECT
			id, experiment_id, decision_type, rationale, reviewer_id, reviewer_name, created_at
		FROM decisions
		WHERE experiment_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.pool.Query(ctx, query, experimentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query decisions: %w", err)
	}
	defer rows.Close()

	var decisions []domain.Decision
	for rows.Next() {
		var decision domain.Decision
		err := rows.Scan(
			&decision.ID,
			&decision.ExperimentID,
			&decision.DecisionType,
			&decision.Rationale,
			&decision.ReviewerID,
			&decision.ReviewerName,
			&decision.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan decision: %w", err)
		}
		decisions = append(decisions, decision)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating decisions: %w", err)
	}

	return decisions, nil
}
