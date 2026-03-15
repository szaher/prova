package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IdeaVoteStore provides PostgreSQL-backed storage for idea votes
type IdeaVoteStore struct {
	pool *pgxpool.Pool
}

// NewIdeaVoteStore creates a new IdeaVoteStore
func NewIdeaVoteStore(pool *pgxpool.Pool) *IdeaVoteStore {
	return &IdeaVoteStore{
		pool: pool,
	}
}

// ToggleVote adds or removes a vote for an idea
func (s *IdeaVoteStore) ToggleVote(ctx context.Context, ideaID uuid.UUID, voterID string) (voted bool, newCount int, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Check if vote already exists
	var exists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM idea_votes WHERE idea_id = $1 AND voter_id = $2)`,
		ideaID, voterID).Scan(&exists)
	if err != nil {
		return false, 0, fmt.Errorf("failed to check existing vote: %w", err)
	}

	if exists {
		// Remove vote
		_, err = tx.Exec(ctx,
			`DELETE FROM idea_votes WHERE idea_id = $1 AND voter_id = $2`,
			ideaID, voterID)
		if err != nil {
			return false, 0, fmt.Errorf("failed to remove vote: %w", err)
		}

		err = tx.QueryRow(ctx,
			`UPDATE ideas SET vote_count = vote_count - 1 WHERE id = $1 RETURNING vote_count`,
			ideaID).Scan(&newCount)
		if err != nil {
			return false, 0, fmt.Errorf("failed to decrement vote count: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return false, 0, fmt.Errorf("failed to commit transaction: %w", err)
		}
		return false, newCount, nil
	}

	// Add vote
	_, err = tx.Exec(ctx,
		`INSERT INTO idea_votes (id, idea_id, voter_id) VALUES (gen_random_uuid(), $1, $2)`,
		ideaID, voterID)
	if err != nil {
		return false, 0, fmt.Errorf("failed to insert vote: %w", err)
	}

	err = tx.QueryRow(ctx,
		`UPDATE ideas SET vote_count = vote_count + 1 WHERE id = $1 RETURNING vote_count`,
		ideaID).Scan(&newCount)
	if err != nil {
		return false, 0, fmt.Errorf("failed to increment vote count: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, 0, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return true, newCount, nil
}

// HasVoted checks if a user has voted for an idea
func (s *IdeaVoteStore) HasVoted(ctx context.Context, ideaID uuid.UUID, voterID string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM idea_votes
			WHERE idea_id = $1 AND voter_id = $2
		)
	`

	var exists bool
	err := s.pool.QueryRow(ctx, query, ideaID, voterID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check vote: %w", err)
	}

	return exists, nil
}
