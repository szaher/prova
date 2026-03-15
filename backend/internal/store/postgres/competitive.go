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

// CompetitiveStore provides PostgreSQL-backed storage for competitive entries
type CompetitiveStore struct {
	pool *pgxpool.Pool
}

// NewCompetitiveStore creates a new CompetitiveStore
func NewCompetitiveStore(pool *pgxpool.Pool) *CompetitiveStore {
	return &CompetitiveStore{pool: pool}
}

// Create inserts a new competitive entry
func (s *CompetitiveStore) Create(ctx context.Context, entry *domain.CompetitiveEntry) error {
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}

	query := `
		INSERT INTO competitive_entries (
			id, experiment_id, competitor_name, description, feature_scores
		) VALUES (
			$1, $2, $3, $4, $5
		)
		RETURNING created_at, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		entry.ID,
		entry.ExperimentID,
		entry.CompetitorName,
		entry.Description,
		entry.FeatureScores,
	).Scan(&entry.CreatedAt, &entry.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create competitive entry: %w", err)
	}

	return nil
}

// ListByExperiment retrieves all competitive entries for an experiment
func (s *CompetitiveStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.CompetitiveEntry, error) {
	query := `
		SELECT
			id, experiment_id, competitor_name, description,
			feature_scores, created_at, updated_at
		FROM competitive_entries
		WHERE experiment_id = $1
		ORDER BY created_at ASC
	`

	rows, err := s.pool.Query(ctx, query, experimentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list competitive entries: %w", err)
	}
	defer rows.Close()

	var entries []domain.CompetitiveEntry
	for rows.Next() {
		var entry domain.CompetitiveEntry
		err := rows.Scan(
			&entry.ID,
			&entry.ExperimentID,
			&entry.CompetitorName,
			&entry.Description,
			&entry.FeatureScores,
			&entry.CreatedAt,
			&entry.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan competitive entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating competitive entries: %w", err)
	}

	return entries, nil
}

// Update updates an existing competitive entry
func (s *CompetitiveStore) Update(ctx context.Context, entry *domain.CompetitiveEntry) error {
	query := `
		UPDATE competitive_entries
		SET competitor_name = $1,
		    description = $2,
		    feature_scores = $3,
		    updated_at = NOW()
		WHERE id = $4
		RETURNING updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		entry.CompetitorName,
		entry.Description,
		entry.FeatureScores,
		entry.ID,
	).Scan(&entry.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to update competitive entry: %w", err)
	}

	return nil
}

// Delete removes a competitive entry
func (s *CompetitiveStore) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM competitive_entries WHERE id = $1`

	result, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete competitive entry: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
