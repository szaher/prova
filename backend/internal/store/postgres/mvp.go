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

// MVPStore provides PostgreSQL-backed storage for MVP feature items
type MVPStore struct {
	pool *pgxpool.Pool
}

// NewMVPStore creates a new MVPStore
func NewMVPStore(pool *pgxpool.Pool) *MVPStore {
	return &MVPStore{
		pool: pool,
	}
}

// Create inserts a new MVP feature item into the database
func (s *MVPStore) Create(ctx context.Context, item *domain.MVPFeatureItem) error {
	// Generate UUID if not set
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now()
	}

	// Set UpdatedAt to now if not set
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = time.Now()
	}

	query := `
		INSERT INTO mvp_feature_items (
			id, experiment_id, name, description, priority, acceptance_criteria,
			is_completed, is_in_scope, sort_order, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
		)
	`

	_, err := s.pool.Exec(ctx, query,
		item.ID,
		item.ExperimentID,
		item.Name,
		item.Description,
		item.Priority,
		item.AcceptanceCriteria,
		item.IsCompleted,
		item.IsInScope,
		item.SortOrder,
		item.CreatedAt,
		item.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create MVP feature item: %w", err)
	}

	return nil
}

// ListByExperiment retrieves all MVP feature items for an experiment, ordered by sort_order
func (s *MVPStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.MVPFeatureItem, error) {
	query := `
		SELECT
			id, experiment_id, name, description, priority, acceptance_criteria,
			is_completed, is_in_scope, sort_order, created_at, updated_at
		FROM mvp_feature_items
		WHERE experiment_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`

	rows, err := s.pool.Query(ctx, query, experimentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query MVP feature items: %w", err)
	}
	defer rows.Close()

	var items []domain.MVPFeatureItem
	for rows.Next() {
		var item domain.MVPFeatureItem
		err := rows.Scan(
			&item.ID,
			&item.ExperimentID,
			&item.Name,
			&item.Description,
			&item.Priority,
			&item.AcceptanceCriteria,
			&item.IsCompleted,
			&item.IsInScope,
			&item.SortOrder,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan MVP feature item: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating MVP feature items: %w", err)
	}

	return items, nil
}

// Update updates an existing MVP feature item (partial update)
func (s *MVPStore) Update(ctx context.Context, item *domain.MVPFeatureItem) error {
	// Set UpdatedAt to now
	item.UpdatedAt = time.Now()

	query := `
		UPDATE mvp_feature_items
		SET name = $1,
		    description = $2,
		    priority = $3,
		    acceptance_criteria = $4,
		    is_completed = $5,
		    is_in_scope = $6,
		    sort_order = $7,
		    updated_at = $8
		WHERE id = $9
	`

	result, err := s.pool.Exec(ctx, query,
		item.Name,
		item.Description,
		item.Priority,
		item.AcceptanceCriteria,
		item.IsCompleted,
		item.IsInScope,
		item.SortOrder,
		item.UpdatedAt,
		item.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update MVP feature item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// Delete removes an MVP feature item from the database
func (s *MVPStore) Delete(ctx context.Context, itemID uuid.UUID) error {
	query := `DELETE FROM mvp_feature_items WHERE id = $1`

	result, err := s.pool.Exec(ctx, query, itemID)
	if err != nil {
		return fmt.Errorf("failed to delete MVP feature item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// GetByID retrieves an MVP feature item by its ID
func (s *MVPStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.MVPFeatureItem, error) {
	query := `
		SELECT
			id, experiment_id, name, description, priority, acceptance_criteria,
			is_completed, is_in_scope, sort_order, created_at, updated_at
		FROM mvp_feature_items
		WHERE id = $1
	`

	var item domain.MVPFeatureItem
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.ExperimentID,
		&item.Name,
		&item.Description,
		&item.Priority,
		&item.AcceptanceCriteria,
		&item.IsCompleted,
		&item.IsInScope,
		&item.SortOrder,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get MVP feature item: %w", err)
	}

	return &item, nil
}
