package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// IdeaStageTransitionStore provides PostgreSQL-backed storage for idea stage transitions
type IdeaStageTransitionStore struct {
	pool *pgxpool.Pool
}

// NewIdeaStageTransitionStore creates a new IdeaStageTransitionStore
func NewIdeaStageTransitionStore(pool *pgxpool.Pool) *IdeaStageTransitionStore {
	return &IdeaStageTransitionStore{
		pool: pool,
	}
}

// Create inserts a new stage transition into the database
func (s *IdeaStageTransitionStore) Create(ctx context.Context, transition *domain.IdeaStageTransition) error {
	// Generate UUID if not set
	if transition.ID == uuid.Nil {
		transition.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if transition.CreatedAt.IsZero() {
		transition.CreatedAt = time.Now()
	}

	query := `
		INSERT INTO idea_stage_transitions (
			id, idea_id, from_stage, to_stage, rationale, actor_id, actor_name, is_fast_track, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		RETURNING id, created_at
	`

	err := s.pool.QueryRow(ctx, query,
		transition.ID,
		transition.IdeaID,
		transition.FromStage,
		transition.ToStage,
		transition.Rationale,
		transition.ActorID,
		transition.ActorName,
		transition.IsFastTrack,
		transition.CreatedAt,
	).Scan(&transition.ID, &transition.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create stage transition: %w", err)
	}

	return nil
}

// ListByIdea retrieves all stage transitions for an idea ordered by created_at descending
func (s *IdeaStageTransitionStore) ListByIdea(ctx context.Context, ideaID uuid.UUID) ([]domain.IdeaStageTransition, error) {
	query := `
		SELECT id, idea_id, from_stage, to_stage, rationale, actor_id, actor_name, is_fast_track, created_at
		FROM idea_stage_transitions
		WHERE idea_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.pool.Query(ctx, query, ideaID)
	if err != nil {
		return nil, fmt.Errorf("failed to query stage transitions: %w", err)
	}
	defer rows.Close()

	var transitions []domain.IdeaStageTransition
	for rows.Next() {
		var transition domain.IdeaStageTransition
		err := rows.Scan(
			&transition.ID,
			&transition.IdeaID,
			&transition.FromStage,
			&transition.ToStage,
			&transition.Rationale,
			&transition.ActorID,
			&transition.ActorName,
			&transition.IsFastTrack,
			&transition.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan stage transition: %w", err)
		}
		transitions = append(transitions, transition)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating stage transitions: %w", err)
	}

	return transitions, nil
}
