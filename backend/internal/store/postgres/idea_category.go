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

// IdeaCategoryStore provides PostgreSQL-backed storage for idea categories
type IdeaCategoryStore struct {
	pool *pgxpool.Pool
}

// NewIdeaCategoryStore creates a new IdeaCategoryStore
func NewIdeaCategoryStore(pool *pgxpool.Pool) *IdeaCategoryStore {
	return &IdeaCategoryStore{
		pool: pool,
	}
}

// List retrieves all active categories ordered by display order
func (s *IdeaCategoryStore) List(ctx context.Context) ([]domain.IdeaCategory, error) {
	query := `
		SELECT id, name, display_order, is_active, created_at, updated_at
		FROM idea_categories
		WHERE is_active = true
		ORDER BY display_order ASC
	`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %w", err)
	}
	defer rows.Close()

	var categories []domain.IdeaCategory
	for rows.Next() {
		var category domain.IdeaCategory
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.DisplayOrder,
			&category.IsActive,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating categories: %w", err)
	}

	return categories, nil
}

// GetByID retrieves a category by its ID
func (s *IdeaCategoryStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.IdeaCategory, error) {
	query := `
		SELECT id, name, display_order, is_active, created_at, updated_at
		FROM idea_categories
		WHERE id = $1
	`

	var category domain.IdeaCategory
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&category.ID,
		&category.Name,
		&category.DisplayOrder,
		&category.IsActive,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	return &category, nil
}

// Create inserts a new category into the database
func (s *IdeaCategoryStore) Create(ctx context.Context, category *domain.IdeaCategory) error {
	// Generate UUID if not set
	if category.ID == uuid.Nil {
		category.ID = uuid.New()
	}

	query := `
		INSERT INTO idea_categories (id, name, display_order, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, true, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		category.ID,
		category.Name,
		category.DisplayOrder,
	).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}

	category.IsActive = true
	return nil
}

// Update updates an existing category
func (s *IdeaCategoryStore) Update(ctx context.Context, category *domain.IdeaCategory) error {
	query := `
		UPDATE idea_categories
		SET name = $1,
		    display_order = $2,
		    updated_at = NOW()
		WHERE id = $3
		RETURNING updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		category.Name,
		category.DisplayOrder,
		category.ID,
	).Scan(&category.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to update category: %w", err)
	}

	return nil
}
