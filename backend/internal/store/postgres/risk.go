package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// RiskStore provides PostgreSQL-backed storage for risk entries
type RiskStore struct {
	pool *pgxpool.Pool
}

// NewRiskStore creates a new RiskStore
func NewRiskStore(pool *pgxpool.Pool) *RiskStore {
	return &RiskStore{pool: pool}
}

// Create inserts a new risk entry
func (s *RiskStore) Create(ctx context.Context, entry *domain.RiskEntry) error {
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}

	query := `
		INSERT INTO risk_entries (
			id, experiment_id, category, description,
			likelihood, impact, mitigation
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
		RETURNING risk_score, created_at, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		entry.ID,
		entry.ExperimentID,
		entry.Category,
		entry.Description,
		entry.Likelihood,
		entry.Impact,
		entry.Mitigation,
	).Scan(&entry.RiskScore, &entry.CreatedAt, &entry.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create risk entry: %w", err)
	}

	return nil
}

// ListByExperiment retrieves all risk entries for an experiment
func (s *RiskStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.RiskEntry, error) {
	query := `
		SELECT
			id, experiment_id, category, description,
			likelihood, impact, risk_score, mitigation,
			created_at, updated_at
		FROM risk_entries
		WHERE experiment_id = $1
		ORDER BY risk_score DESC, created_at ASC
	`

	rows, err := s.pool.Query(ctx, query, experimentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list risk entries: %w", err)
	}
	defer rows.Close()

	var entries []domain.RiskEntry
	for rows.Next() {
		var entry domain.RiskEntry
		err := rows.Scan(
			&entry.ID,
			&entry.ExperimentID,
			&entry.Category,
			&entry.Description,
			&entry.Likelihood,
			&entry.Impact,
			&entry.RiskScore,
			&entry.Mitigation,
			&entry.CreatedAt,
			&entry.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan risk entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating risk entries: %w", err)
	}

	return entries, nil
}

// Update updates an existing risk entry
func (s *RiskStore) Update(ctx context.Context, entry *domain.RiskEntry) error {
	query := `
		UPDATE risk_entries
		SET category = $1,
		    description = $2,
		    likelihood = $3,
		    impact = $4,
		    mitigation = $5,
		    updated_at = NOW()
		WHERE id = $6
		RETURNING risk_score, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		entry.Category,
		entry.Description,
		entry.Likelihood,
		entry.Impact,
		entry.Mitigation,
		entry.ID,
	).Scan(&entry.RiskScore, &entry.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to update risk entry: %w", err)
	}

	return nil
}

// Delete removes a risk entry
func (s *RiskStore) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM risk_entries WHERE id = $1`

	result, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete risk entry: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
