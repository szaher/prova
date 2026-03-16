package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// ActivityWriterStore provides PostgreSQL-backed writing of activity events
type ActivityWriterStore struct {
	pool *pgxpool.Pool
}

// NewActivityWriterStore creates a new ActivityWriterStore
func NewActivityWriterStore(pool *pgxpool.Pool) *ActivityWriterStore {
	return &ActivityWriterStore{pool: pool}
}

// WriteEvent inserts a single activity event
func (s *ActivityWriterStore) WriteEvent(ctx context.Context, event *domain.ActivityEvent) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}
	if event.Metadata == nil {
		event.Metadata = []byte("{}")
	}

	query := `
		INSERT INTO activity_events (
			id, event_type, entity_type, entity_id, entity_title,
			actor_id, actor_name, summary, metadata, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
	`

	_, err := s.pool.Exec(ctx, query,
		event.ID, event.EventType, event.EntityType, event.EntityID, event.EntityTitle,
		event.ActorID, event.ActorName, event.Summary, event.Metadata, event.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to write activity event: %w", err)
	}

	return nil
}
