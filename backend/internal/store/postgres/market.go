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

// MarketAnalysisStore provides PostgreSQL-backed storage for market analyses
type MarketAnalysisStore struct {
	pool *pgxpool.Pool
}

// NewMarketAnalysisStore creates a new MarketAnalysisStore
func NewMarketAnalysisStore(pool *pgxpool.Pool) *MarketAnalysisStore {
	return &MarketAnalysisStore{pool: pool}
}

// Upsert creates or updates a market analysis
func (s *MarketAnalysisStore) Upsert(ctx context.Context, ma *domain.MarketAnalysis) error {
	if ma.ID == uuid.Nil {
		ma.ID = uuid.New()
	}

	query := `
		INSERT INTO market_analyses (
			id, experiment_id, tam_value, tam_source, tam_confidence,
			sam_value, sam_source, sam_confidence,
			som_value, som_source, som_confidence,
			currency, assessed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		)
		ON CONFLICT (experiment_id) DO UPDATE SET
			tam_value = EXCLUDED.tam_value,
			tam_source = EXCLUDED.tam_source,
			tam_confidence = EXCLUDED.tam_confidence,
			sam_value = EXCLUDED.sam_value,
			sam_source = EXCLUDED.sam_source,
			sam_confidence = EXCLUDED.sam_confidence,
			som_value = EXCLUDED.som_value,
			som_source = EXCLUDED.som_source,
			som_confidence = EXCLUDED.som_confidence,
			currency = EXCLUDED.currency,
			assessed_at = EXCLUDED.assessed_at,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		ma.ID,
		ma.ExperimentID,
		ma.TAMValue,
		ma.TAMSource,
		ma.TAMConfidence,
		ma.SAMValue,
		ma.SAMSource,
		ma.SAMConfidence,
		ma.SOMValue,
		ma.SOMSource,
		ma.SOMConfidence,
		ma.Currency,
		ma.AssessedAt,
	).Scan(&ma.ID, &ma.CreatedAt, &ma.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to upsert market analysis: %w", err)
	}

	return nil
}

// GetByExperiment retrieves a market analysis by experiment ID
func (s *MarketAnalysisStore) GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.MarketAnalysis, error) {
	query := `
		SELECT
			id, experiment_id, tam_value, tam_source, tam_confidence,
			sam_value, sam_source, sam_confidence,
			som_value, som_source, som_confidence,
			currency, assessed_at, created_at, updated_at
		FROM market_analyses
		WHERE experiment_id = $1
	`

	var ma domain.MarketAnalysis
	err := s.pool.QueryRow(ctx, query, experimentID).Scan(
		&ma.ID,
		&ma.ExperimentID,
		&ma.TAMValue,
		&ma.TAMSource,
		&ma.TAMConfidence,
		&ma.SAMValue,
		&ma.SAMSource,
		&ma.SAMConfidence,
		&ma.SOMValue,
		&ma.SOMSource,
		&ma.SOMConfidence,
		&ma.Currency,
		&ma.AssessedAt,
		&ma.CreatedAt,
		&ma.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get market analysis: %w", err)
	}

	return &ma, nil
}
