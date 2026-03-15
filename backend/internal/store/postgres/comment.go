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

// CommentStore provides PostgreSQL-backed storage for comments
type CommentStore struct {
	pool *pgxpool.Pool
}

// NewCommentStore creates a new CommentStore
func NewCommentStore(pool *pgxpool.Pool) *CommentStore {
	return &CommentStore{
		pool: pool,
	}
}

// Create inserts a new comment into the database
func (s *CommentStore) Create(ctx context.Context, comment *domain.Comment) error {
	// Validate content length
	if len(comment.Content) > 5000 {
		return fmt.Errorf("comment content exceeds maximum length of 5000 characters")
	}

	query := `
		INSERT INTO comments (
			id, experiment_id, author_id, parent_id, content, is_deleted, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
		RETURNING id, created_at, updated_at
	`

	// Generate UUID if not set
	if comment.ID == uuid.Nil {
		comment.ID = uuid.New()
	}

	// Set timestamps if not set
	if comment.CreatedAt.IsZero() {
		comment.CreatedAt = time.Now()
	}
	if comment.UpdatedAt.IsZero() {
		comment.UpdatedAt = time.Now()
	}

	err := s.pool.QueryRow(ctx, query,
		comment.ID,
		comment.ExperimentID,
		comment.AuthorID,
		comment.ParentID,
		comment.Content,
		comment.IsDeleted,
		comment.CreatedAt,
		comment.UpdatedAt,
	).Scan(&comment.ID, &comment.CreatedAt, &comment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}

	return nil
}

// ListByExperiment retrieves top-level comments with nested replies for an experiment
func (s *CommentStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID, page, perPage int) ([]domain.Comment, int, error) {
	// Set defaults
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}

	// Get total count of top-level comments
	countQuery := `
		SELECT COUNT(*)
		FROM comments
		WHERE experiment_id = $1 AND parent_id IS NULL
	`

	var totalCount int
	err := s.pool.QueryRow(ctx, countQuery, experimentID).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count comments: %w", err)
	}

	// Calculate offset
	offset := (page - 1) * perPage

	// Get top-level comments with author name
	topLevelQuery := `
		SELECT
			c.id, c.experiment_id, c.author_id,
			COALESCE(u.display_name, c.author_id) AS author_name,
			c.parent_id, c.content, c.is_deleted, c.created_at, c.updated_at
		FROM comments c
		LEFT JOIN users u ON c.author_id = u.subject_id
		WHERE c.experiment_id = $1 AND c.parent_id IS NULL
		ORDER BY c.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := s.pool.Query(ctx, topLevelQuery, experimentID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query top-level comments: %w", err)
	}
	defer rows.Close()

	var topLevelComments []domain.Comment
	var topLevelIDs []uuid.UUID

	for rows.Next() {
		var comment domain.Comment
		err := rows.Scan(
			&comment.ID,
			&comment.ExperimentID,
			&comment.AuthorID,
			&comment.AuthorName,
			&comment.ParentID,
			&comment.Content,
			&comment.IsDeleted,
			&comment.CreatedAt,
			&comment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan comment: %w", err)
		}
		topLevelComments = append(topLevelComments, comment)
		topLevelIDs = append(topLevelIDs, comment.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating comments: %w", err)
	}

	// If no top-level comments, return early
	if len(topLevelComments) == 0 {
		return topLevelComments, totalCount, nil
	}

	// Batch-load replies for the top-level comments
	repliesQuery := `
		SELECT
			c.id, c.experiment_id, c.author_id,
			COALESCE(u.display_name, c.author_id) AS author_name,
			c.parent_id, c.content, c.is_deleted, c.created_at, c.updated_at
		FROM comments c
		LEFT JOIN users u ON c.author_id = u.subject_id
		WHERE c.parent_id = ANY($1)
		ORDER BY c.created_at ASC
	`

	replyRows, err := s.pool.Query(ctx, repliesQuery, topLevelIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query replies: %w", err)
	}
	defer replyRows.Close()

	// Group replies by parent_id
	repliesByParent := make(map[uuid.UUID][]domain.Comment)
	for replyRows.Next() {
		var reply domain.Comment
		err := replyRows.Scan(
			&reply.ID,
			&reply.ExperimentID,
			&reply.AuthorID,
			&reply.AuthorName,
			&reply.ParentID,
			&reply.Content,
			&reply.IsDeleted,
			&reply.CreatedAt,
			&reply.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan reply: %w", err)
		}
		if reply.ParentID != nil {
			repliesByParent[*reply.ParentID] = append(repliesByParent[*reply.ParentID], reply)
		}
	}

	if err := replyRows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating replies: %w", err)
	}

	// Attach replies to top-level comments
	for i := range topLevelComments {
		if replies, ok := repliesByParent[topLevelComments[i].ID]; ok {
			topLevelComments[i].Replies = replies
		}
	}

	return topLevelComments, totalCount, nil
}

// SoftDelete marks a comment as deleted
func (s *CommentStore) SoftDelete(ctx context.Context, commentID uuid.UUID) error {
	query := `
		UPDATE comments
		SET is_deleted = true, updated_at = NOW()
		WHERE id = $1
	`

	result, err := s.pool.Exec(ctx, query, commentID)
	if err != nil {
		return fmt.Errorf("failed to soft delete comment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// GetByID retrieves a comment by its ID
func (s *CommentStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	query := `
		SELECT
			c.id, c.experiment_id, c.author_id,
			COALESCE(u.display_name, c.author_id) AS author_name,
			c.parent_id, c.content, c.is_deleted, c.created_at, c.updated_at
		FROM comments c
		LEFT JOIN users u ON c.author_id = u.subject_id
		WHERE c.id = $1
	`

	var comment domain.Comment
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&comment.ID,
		&comment.ExperimentID,
		&comment.AuthorID,
		&comment.AuthorName,
		&comment.ParentID,
		&comment.Content,
		&comment.IsDeleted,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	return &comment, nil
}
