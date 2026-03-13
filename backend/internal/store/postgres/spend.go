package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// SpendStore provides PostgreSQL-backed storage for spend records
type SpendStore struct {
	pool *pgxpool.Pool
}

// NewSpendStore creates a new SpendStore
func NewSpendStore(pool *pgxpool.Pool) *SpendStore {
	return &SpendStore{
		pool: pool,
	}
}

// Create inserts a new spend record into the database
func (s *SpendStore) Create(ctx context.Context, record *domain.SpendRecord) error {
	// Generate UUID if not set
	if record.ID == uuid.Nil {
		record.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now()
	}

	query := `
		INSERT INTO spend_records (
			id, experiment_id, amount, currency, description, recorded_date, recorded_by, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
	`

	_, err := s.pool.Exec(ctx, query,
		record.ID,
		record.ExperimentID,
		record.Amount,
		record.Currency,
		record.Description,
		record.RecordedDate,
		record.RecordedBy,
		record.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create spend record: %w", err)
	}

	return nil
}

// ListByExperiment retrieves all spend records for a specific experiment
func (s *SpendStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.SpendRecord, error) {
	query := `
		SELECT
			id, experiment_id, amount, currency, description, recorded_date, recorded_by, created_at
		FROM spend_records
		WHERE experiment_id = $1
		ORDER BY recorded_date DESC
	`

	rows, err := s.pool.Query(ctx, query, experimentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query spend records: %w", err)
	}
	defer rows.Close()

	var records []domain.SpendRecord
	for rows.Next() {
		var record domain.SpendRecord
		err := rows.Scan(
			&record.ID,
			&record.ExperimentID,
			&record.Amount,
			&record.Currency,
			&record.Description,
			&record.RecordedDate,
			&record.RecordedBy,
			&record.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan spend record: %w", err)
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating spend records: %w", err)
	}

	return records, nil
}

// TotalByExperiment calculates the total spend amount for a specific experiment
func (s *SpendStore) TotalByExperiment(ctx context.Context, experimentID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0)
		FROM spend_records
		WHERE experiment_id = $1
	`

	var total float64
	err := s.pool.QueryRow(ctx, query, experimentID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate total spend: %w", err)
	}

	return total, nil
}
