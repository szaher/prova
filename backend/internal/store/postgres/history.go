package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// HistoryStore provides PostgreSQL-backed storage for history entries
type HistoryStore struct {
	pool *pgxpool.Pool
}

// NewHistoryStore creates a new HistoryStore
func NewHistoryStore(pool *pgxpool.Pool) *HistoryStore {
	return &HistoryStore{
		pool: pool,
	}
}

// Create inserts a new history entry into the database
func (s *HistoryStore) Create(ctx context.Context, entry *domain.HistoryEntry) error {
	// Generate UUID if not set
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now()
	}

	query := `
		INSERT INTO history_entries (
			id, experiment_id, entry_type, previous_value, new_value, changed_by, rationale, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
	`

	_, err := s.pool.Exec(ctx, query,
		entry.ID,
		entry.ExperimentID,
		entry.EntryType,
		entry.PreviousValue,
		entry.NewValue,
		entry.ChangedBy,
		entry.Rationale,
		entry.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create history entry: %w", err)
	}

	return nil
}

// ListByExperiment retrieves history entries for a specific experiment with optional filtering and pagination
func (s *HistoryStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID, entryType *string, page, perPage int) ([]domain.HistoryEntry, int, error) {
	// Build the WHERE clause
	whereClause := "WHERE experiment_id = $1"
	args := []interface{}{experimentID}
	argCount := 1

	if entryType != nil && *entryType != "" {
		argCount++
		whereClause += fmt.Sprintf(" AND entry_type = $%d", argCount)
		args = append(args, *entryType)
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) 
		FROM history_entries 
		%s
	`, whereClause)

	var totalCount int
	err := s.pool.QueryRow(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count history entries: %w", err)
	}

	// Calculate offset
	offset := (page - 1) * perPage

	// Get paginated results
	listQuery := fmt.Sprintf(`
		SELECT 
			id, experiment_id, entry_type, previous_value, new_value, changed_by, rationale, created_at
		FROM history_entries 
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argCount+1, argCount+2)

	args = append(args, perPage, offset)

	rows, err := s.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query history entries: %w", err)
	}
	defer rows.Close()

	var entries []domain.HistoryEntry
	for rows.Next() {
		var entry domain.HistoryEntry
		err := rows.Scan(
			&entry.ID,
			&entry.ExperimentID,
			&entry.EntryType,
			&entry.PreviousValue,
			&entry.NewValue,
			&entry.ChangedBy,
			&entry.Rationale,
			&entry.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan history entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating history entries: %w", err)
	}

	return entries, totalCount, nil
}
