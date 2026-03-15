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

// GTMStore provides PostgreSQL-backed storage for GTM strategies
type GTMStore struct {
	pool *pgxpool.Pool
}

// NewGTMStore creates a new GTMStore
func NewGTMStore(pool *pgxpool.Pool) *GTMStore {
	return &GTMStore{pool: pool}
}

// Upsert creates or updates a GTM strategy
func (s *GTMStore) Upsert(ctx context.Context, gtm *domain.GTMStrategy) error {
	if gtm.ID == uuid.Nil {
		gtm.ID = uuid.New()
	}

	query := `
		INSERT INTO gtm_strategies (
			id, experiment_id, target_audience, value_proposition,
			channels, pricing_model, key_partnerships,
			launch_timeline_start, launch_timeline_end, readiness_level
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
		ON CONFLICT (experiment_id) DO UPDATE SET
			target_audience = EXCLUDED.target_audience,
			value_proposition = EXCLUDED.value_proposition,
			channels = EXCLUDED.channels,
			pricing_model = EXCLUDED.pricing_model,
			key_partnerships = EXCLUDED.key_partnerships,
			launch_timeline_start = EXCLUDED.launch_timeline_start,
			launch_timeline_end = EXCLUDED.launch_timeline_end,
			readiness_level = EXCLUDED.readiness_level,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		gtm.ID,
		gtm.ExperimentID,
		gtm.TargetAudience,
		gtm.ValueProposition,
		gtm.Channels,
		gtm.PricingModel,
		gtm.KeyPartnerships,
		gtm.LaunchTimelineStart,
		gtm.LaunchTimelineEnd,
		gtm.ReadinessLevel,
	).Scan(&gtm.ID, &gtm.CreatedAt, &gtm.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to upsert GTM strategy: %w", err)
	}

	return nil
}

// GetByExperiment retrieves a GTM strategy by experiment ID
func (s *GTMStore) GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.GTMStrategy, error) {
	query := `
		SELECT
			id, experiment_id, target_audience, value_proposition,
			channels, pricing_model, key_partnerships,
			launch_timeline_start, launch_timeline_end, readiness_level,
			created_at, updated_at
		FROM gtm_strategies
		WHERE experiment_id = $1
	`

	var gtm domain.GTMStrategy
	err := s.pool.QueryRow(ctx, query, experimentID).Scan(
		&gtm.ID,
		&gtm.ExperimentID,
		&gtm.TargetAudience,
		&gtm.ValueProposition,
		&gtm.Channels,
		&gtm.PricingModel,
		&gtm.KeyPartnerships,
		&gtm.LaunchTimelineStart,
		&gtm.LaunchTimelineEnd,
		&gtm.ReadinessLevel,
		&gtm.CreatedAt,
		&gtm.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get GTM strategy: %w", err)
	}

	return &gtm, nil
}
