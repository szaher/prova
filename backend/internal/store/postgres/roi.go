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

// ROIStore provides PostgreSQL-backed storage for ROI projections
type ROIStore struct {
	pool *pgxpool.Pool
}

// NewROIStore creates a new ROIStore
func NewROIStore(pool *pgxpool.Pool) *ROIStore {
	return &ROIStore{pool: pool}
}

// Upsert creates or updates an ROI projection
func (s *ROIStore) Upsert(ctx context.Context, roi *domain.ROIProjection) error {
	if roi.ID == uuid.Nil {
		roi.ID = uuid.New()
	}

	query := `
		INSERT INTO roi_projections (
			id, experiment_id, costs, benefits,
			payback_period_months, discount_rate, npv,
			currency, projection_date
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		ON CONFLICT (experiment_id) DO UPDATE SET
			costs = EXCLUDED.costs,
			benefits = EXCLUDED.benefits,
			payback_period_months = EXCLUDED.payback_period_months,
			discount_rate = EXCLUDED.discount_rate,
			npv = EXCLUDED.npv,
			currency = EXCLUDED.currency,
			projection_date = EXCLUDED.projection_date,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		roi.ID,
		roi.ExperimentID,
		roi.Costs,
		roi.Benefits,
		roi.PaybackPeriodMonths,
		roi.DiscountRate,
		roi.NPV,
		roi.Currency,
		roi.ProjectionDate,
	).Scan(&roi.ID, &roi.CreatedAt, &roi.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to upsert ROI projection: %w", err)
	}

	return nil
}

// GetByExperiment retrieves an ROI projection by experiment ID
func (s *ROIStore) GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.ROIProjection, error) {
	query := `
		SELECT
			id, experiment_id, costs, benefits,
			payback_period_months, discount_rate, npv,
			currency, projection_date, created_at, updated_at
		FROM roi_projections
		WHERE experiment_id = $1
	`

	var roi domain.ROIProjection
	err := s.pool.QueryRow(ctx, query, experimentID).Scan(
		&roi.ID,
		&roi.ExperimentID,
		&roi.Costs,
		&roi.Benefits,
		&roi.PaybackPeriodMonths,
		&roi.DiscountRate,
		&roi.NPV,
		&roi.Currency,
		&roi.ProjectionDate,
		&roi.CreatedAt,
		&roi.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get ROI projection: %w", err)
	}

	return &roi, nil
}
