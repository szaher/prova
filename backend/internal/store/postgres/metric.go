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

// MetricStore provides PostgreSQL-backed storage for metrics
type MetricStore struct {
	pool *pgxpool.Pool
}

// NewMetricStore creates a new MetricStore
func NewMetricStore(pool *pgxpool.Pool) *MetricStore {
	return &MetricStore{
		pool: pool,
	}
}

// Create inserts a new metric into the database
func (s *MetricStore) Create(ctx context.Context, m *domain.Metric) error {
	// Generate UUID if not set
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}

	// Set timestamps to now if not set
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = time.Now()
	}

	query := `
		INSERT INTO metrics (
			id, experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
	`

	_, err := s.pool.Exec(ctx, query,
		m.ID,
		m.ExperimentID,
		m.Name,
		m.Unit,
		m.BaselineValue,
		m.TargetValue,
		m.CurrentValue,
		m.MeasurementDescription,
		m.CreatedAt,
		m.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create metric: %w", err)
	}

	return nil
}

// ListByExperiment retrieves all metrics for a specific experiment
func (s *MetricStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.Metric, error) {
	query := `
		SELECT
			id, experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description, created_at, updated_at
		FROM metrics
		WHERE experiment_id = $1
		ORDER BY created_at ASC
	`

	rows, err := s.pool.Query(ctx, query, experimentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query metrics: %w", err)
	}
	defer rows.Close()

	var metrics []domain.Metric
	for rows.Next() {
		var metric domain.Metric
		err := rows.Scan(
			&metric.ID,
			&metric.ExperimentID,
			&metric.Name,
			&metric.Unit,
			&metric.BaselineValue,
			&metric.TargetValue,
			&metric.CurrentValue,
			&metric.MeasurementDescription,
			&metric.CreatedAt,
			&metric.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan metric: %w", err)
		}
		metrics = append(metrics, metric)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating metrics: %w", err)
	}

	return metrics, nil
}

// Update updates an existing metric in the database
func (s *MetricStore) Update(ctx context.Context, m *domain.Metric) error {
	query := `
		UPDATE metrics
		SET name = $1, unit = $2, baseline_value = $3, target_value = $4, current_value = $5, measurement_description = $6, updated_at = NOW()
		WHERE id = $7
	`

	result, err := s.pool.Exec(ctx, query,
		m.Name,
		m.Unit,
		m.BaselineValue,
		m.TargetValue,
		m.CurrentValue,
		m.MeasurementDescription,
		m.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update metric: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// GetByID retrieves a metric by its ID
func (s *MetricStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Metric, error) {
	query := `
		SELECT
			id, experiment_id, name, unit, baseline_value, target_value, current_value, measurement_description, created_at, updated_at
		FROM metrics
		WHERE id = $1
	`

	var metric domain.Metric
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&metric.ID,
		&metric.ExperimentID,
		&metric.Name,
		&metric.Unit,
		&metric.BaselineValue,
		&metric.TargetValue,
		&metric.CurrentValue,
		&metric.MeasurementDescription,
		&metric.CreatedAt,
		&metric.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get metric: %w", err)
	}

	return &metric, nil
}
