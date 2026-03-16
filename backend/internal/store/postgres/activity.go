package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// ActivityEventStore provides PostgreSQL-backed storage for activity events
type ActivityEventStore struct {
	pool *pgxpool.Pool
}

// NewActivityEventStore creates a new ActivityEventStore
func NewActivityEventStore(pool *pgxpool.Pool) *ActivityEventStore {
	return &ActivityEventStore{pool: pool}
}

// ListEvents retrieves paginated activity events with optional filtering
func (s *ActivityEventStore) ListEvents(ctx context.Context, filters domain.ActivityEventFilters) ([]domain.ActivityEvent, int, error) {
	var conditions []string
	var args []interface{}
	argIdx := 0

	if filters.EventType != nil && *filters.EventType != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("event_type = $%d", argIdx))
		args = append(args, *filters.EventType)
	}
	if filters.EntityType != nil && *filters.EntityType != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("entity_type = $%d", argIdx))
		args = append(args, *filters.EntityType)
	}
	if filters.From != nil {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filters.From)
	}
	if filters.To != nil {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filters.To)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM activity_events %s", whereClause)
	var total int
	if err := s.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count activity events: %w", err)
	}

	// Pagination
	page := filters.Page
	if page < 1 {
		page = 1
	}
	perPage := filters.PerPage
	if perPage < 1 {
		perPage = 25
	}
	if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	argIdx++
	limitArg := argIdx
	argIdx++
	offsetArg := argIdx
	args = append(args, perPage, offset)

	listQuery := fmt.Sprintf(`
		SELECT id, event_type, entity_type, entity_id, entity_title,
		       actor_id, actor_name, summary, metadata, created_at
		FROM activity_events
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, limitArg, offsetArg)

	rows, err := s.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query activity events: %w", err)
	}
	defer rows.Close()

	var events []domain.ActivityEvent
	for rows.Next() {
		var e domain.ActivityEvent
		if err := rows.Scan(
			&e.ID, &e.EventType, &e.EntityType, &e.EntityID, &e.EntityTitle,
			&e.ActorID, &e.ActorName, &e.Summary, &e.Metadata, &e.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan activity event: %w", err)
		}
		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating activity events: %w", err)
	}

	return events, total, nil
}
