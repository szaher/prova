package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

var ErrIdeaNotFound = errors.New("idea not found")

// IdeaStore provides PostgreSQL-backed storage for ideas
type IdeaStore struct {
	pool *pgxpool.Pool
}

// NewIdeaStore creates a new IdeaStore
func NewIdeaStore(pool *pgxpool.Pool) *IdeaStore {
	return &IdeaStore{
		pool: pool,
	}
}

// Create inserts a new idea into the database
func (s *IdeaStore) Create(ctx context.Context, idea *domain.Idea) error {
	// Generate UUID if not set
	if idea.ID == uuid.Nil {
		idea.ID = uuid.New()
	}

	// Set timestamps if not set
	if idea.CreatedAt.IsZero() {
		idea.CreatedAt = time.Now()
	}
	if idea.UpdatedAt.IsZero() {
		idea.UpdatedAt = time.Now()
	}

	// Set default values if not set
	if idea.Status == "" {
		idea.Status = domain.IdeaStatusSubmitted
	}
	if idea.PipelineStage == "" {
		idea.PipelineStage = domain.PipelineStageP1Ideation
	}

	query := `
		INSERT INTO ideas (
			id, title, problem_description, proposed_approach, expected_impact,
			category_id, pipeline_stage, status, submitter_id, vote_count,
			experiment_id, is_leadership_sponsored, created_at, updated_at, archived_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		)
		RETURNING id, created_at, updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		idea.ID,
		idea.Title,
		idea.ProblemDescription,
		idea.ProposedApproach,
		idea.ExpectedImpact,
		idea.CategoryID,
		idea.PipelineStage,
		idea.Status,
		idea.SubmitterID,
		idea.VoteCount,
		idea.ExperimentID,
		idea.IsLeadershipSponsored,
		idea.CreatedAt,
		idea.UpdatedAt,
		idea.ArchivedAt,
	).Scan(&idea.ID, &idea.CreatedAt, &idea.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create idea: %w", err)
	}

	return nil
}

// GetByID retrieves an idea by its ID
func (s *IdeaStore) GetByID(ctx context.Context, id uuid.UUID, requestingUserID string) (*domain.Idea, error) {
	query := `
		SELECT
			i.id, i.title, i.problem_description, i.proposed_approach, i.expected_impact,
			i.category_id,
			COALESCE(ic.name, '') AS category_name,
			i.pipeline_stage, i.status,
			i.submitter_id,
			COALESCE(u.display_name, i.submitter_id) AS submitter_name,
			i.vote_count,
			EXISTS(
				SELECT 1 FROM idea_votes
				WHERE idea_id = i.id AND voter_id = $2
			) AS has_voted,
			i.experiment_id, i.is_leadership_sponsored,
			COALESCE((
				SELECT COUNT(*)
				FROM idea_comments
				WHERE idea_id = i.id AND is_deleted = FALSE
			), 0) AS comment_count,
			i.created_at, i.updated_at, i.archived_at
		FROM ideas i
		LEFT JOIN idea_categories ic ON i.category_id = ic.id
		LEFT JOIN users u ON i.submitter_id = u.subject_id
		WHERE i.id = $1
	`

	var idea domain.Idea
	err := s.pool.QueryRow(ctx, query, id, requestingUserID).Scan(
		&idea.ID,
		&idea.Title,
		&idea.ProblemDescription,
		&idea.ProposedApproach,
		&idea.ExpectedImpact,
		&idea.CategoryID,
		&idea.CategoryName,
		&idea.PipelineStage,
		&idea.Status,
		&idea.SubmitterID,
		&idea.SubmitterName,
		&idea.VoteCount,
		&idea.HasVoted,
		&idea.ExperimentID,
		&idea.IsLeadershipSponsored,
		&idea.CommentCount,
		&idea.CreatedAt,
		&idea.UpdatedAt,
		&idea.ArchivedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIdeaNotFound
		}
		return nil, fmt.Errorf("failed to get idea: %w", err)
	}

	// Set pipeline stage display name
	if meta, ok := domain.PipelineStages[idea.PipelineStage]; ok {
		idea.PipelineStageDisplay = meta.Name
	}

	// Load stage history
	stageHistory, err := s.loadStageHistory(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to load stage history: %w", err)
	}
	idea.StageHistory = stageHistory

	return &idea, nil
}

// loadStageHistory retrieves the stage transition history for an idea
func (s *IdeaStore) loadStageHistory(ctx context.Context, ideaID uuid.UUID) ([]domain.IdeaStageTransition, error) {
	query := `
		SELECT
			id, idea_id, from_stage, to_stage, rationale,
			actor_id, actor_name, is_fast_track, created_at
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
		var t domain.IdeaStageTransition
		err := rows.Scan(
			&t.ID,
			&t.IdeaID,
			&t.FromStage,
			&t.ToStage,
			&t.Rationale,
			&t.ActorID,
			&t.ActorName,
			&t.IsFastTrack,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan stage transition: %w", err)
		}
		transitions = append(transitions, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating stage transitions: %w", err)
	}

	return transitions, nil
}

// Update updates an existing idea
func (s *IdeaStore) Update(ctx context.Context, idea *domain.Idea) error {
	query := `
		UPDATE ideas
		SET title = $1,
		    problem_description = $2,
		    proposed_approach = $3,
		    expected_impact = $4,
		    category_id = $5,
		    pipeline_stage = $6,
		    status = $7,
		    experiment_id = $8,
		    is_leadership_sponsored = $9,
		    archived_at = $10,
		    updated_at = NOW()
		WHERE id = $11
		RETURNING updated_at
	`

	err := s.pool.QueryRow(ctx, query,
		idea.Title,
		idea.ProblemDescription,
		idea.ProposedApproach,
		idea.ExpectedImpact,
		idea.CategoryID,
		idea.PipelineStage,
		idea.Status,
		idea.ExperimentID,
		idea.IsLeadershipSponsored,
		idea.ArchivedAt,
		idea.ID,
	).Scan(&idea.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrIdeaNotFound
		}
		return fmt.Errorf("failed to update idea: %w", err)
	}

	return nil
}

// List retrieves ideas with filtering and pagination
func (s *IdeaStore) List(ctx context.Context, filters domain.IdeaListFilters, requestingUserID string) ([]domain.Idea, int, error) {
	// Set defaults
	if filters.Sort == "" {
		filters.Sort = "created_at"
	}
	if filters.Order == "" {
		filters.Order = "desc"
	}
	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.PerPage <= 0 {
		filters.PerPage = 20
	}
	if filters.PerPage > 100 {
		filters.PerPage = 100
	}

	// Build WHERE clause
	var whereClauses []string
	args := []interface{}{}
	argCount := 0

	// Default: exclude archived unless explicitly filtering for archived
	if filters.Status == nil || *filters.Status != domain.IdeaStatusArchived {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("i.status != $%d", argCount))
		args = append(args, domain.IdeaStatusArchived)
	}

	if filters.CategoryID != nil {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("i.category_id = $%d", argCount))
		args = append(args, *filters.CategoryID)
	}

	if filters.PipelineStage != nil {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("i.pipeline_stage = $%d", argCount))
		args = append(args, *filters.PipelineStage)
	}

	if filters.Status != nil {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("i.status = $%d", argCount))
		args = append(args, *filters.Status)
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM ideas i
		%s
	`, whereClause)

	var totalCount int
	err := s.pool.QueryRow(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count ideas: %w", err)
	}

	// Calculate offset
	offset := (filters.Page - 1) * filters.PerPage

	// Validate sort column to prevent SQL injection
	validSortColumns := map[string]bool{
		"vote_count": true,
		"created_at": true,
		"updated_at": true,
	}

	if !validSortColumns[filters.Sort] {
		filters.Sort = "created_at"
	}

	// Validate order
	if filters.Order != "asc" && filters.Order != "desc" {
		filters.Order = "desc"
	}

	// Get paginated results
	listQuery := fmt.Sprintf(`
		SELECT
			i.id, i.title, i.problem_description, i.proposed_approach, i.expected_impact,
			i.category_id,
			COALESCE(ic.name, '') AS category_name,
			i.pipeline_stage, i.status,
			i.submitter_id,
			COALESCE(u.display_name, i.submitter_id) AS submitter_name,
			i.vote_count,
			EXISTS(
				SELECT 1 FROM idea_votes
				WHERE idea_id = i.id AND voter_id = $%d
			) AS has_voted,
			i.experiment_id, i.is_leadership_sponsored,
			COALESCE((
				SELECT COUNT(*)
				FROM idea_comments
				WHERE idea_id = i.id AND is_deleted = FALSE
			), 0) AS comment_count,
			i.created_at, i.updated_at, i.archived_at
		FROM ideas i
		LEFT JOIN idea_categories ic ON i.category_id = ic.id
		LEFT JOIN users u ON i.submitter_id = u.subject_id
		%s
		ORDER BY i.%s %s
		LIMIT $%d OFFSET $%d
	`, argCount+1, whereClause, filters.Sort, strings.ToUpper(filters.Order), argCount+2, argCount+3)

	args = append(args, requestingUserID, filters.PerPage, offset)

	rows, err := s.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query ideas: %w", err)
	}
	defer rows.Close()

	var ideas []domain.Idea
	for rows.Next() {
		var idea domain.Idea
		err := rows.Scan(
			&idea.ID,
			&idea.Title,
			&idea.ProblemDescription,
			&idea.ProposedApproach,
			&idea.ExpectedImpact,
			&idea.CategoryID,
			&idea.CategoryName,
			&idea.PipelineStage,
			&idea.Status,
			&idea.SubmitterID,
			&idea.SubmitterName,
			&idea.VoteCount,
			&idea.HasVoted,
			&idea.ExperimentID,
			&idea.IsLeadershipSponsored,
			&idea.CommentCount,
			&idea.CreatedAt,
			&idea.UpdatedAt,
			&idea.ArchivedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan idea: %w", err)
		}

		// Set pipeline stage display name
		if meta, ok := domain.PipelineStages[idea.PipelineStage]; ok {
			idea.PipelineStageDisplay = meta.Name
		}

		ideas = append(ideas, idea)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating ideas: %w", err)
	}

	return ideas, totalCount, nil
}

// Archive marks an idea as archived
func (s *IdeaStore) Archive(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE ideas
		SET status = $1, archived_at = NOW()
		WHERE id = $2
	`

	result, err := s.pool.Exec(ctx, query, domain.IdeaStatusArchived, id)
	if err != nil {
		return fmt.Errorf("failed to archive idea: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrIdeaNotFound
	}

	return nil
}

// FindSimilar finds ideas similar to the given title and problem description
func (s *IdeaStore) FindSimilar(ctx context.Context, title, problemDescription string, threshold float64) ([]domain.SimilarIdea, error) {
	// Combine title and problem description for comparison
	searchText := title + " " + problemDescription

	query := `
		SELECT
			id,
			title,
			similarity(title || ' ' || problem_description, $1) as score
		FROM ideas
		WHERE similarity(title || ' ' || problem_description, $1) > $2
		ORDER BY score DESC
		LIMIT 10
	`

	rows, err := s.pool.Query(ctx, query, searchText, threshold)
	if err != nil {
		return nil, fmt.Errorf("failed to find similar ideas: %w", err)
	}
	defer rows.Close()

	var similar []domain.SimilarIdea
	for rows.Next() {
		var sim domain.SimilarIdea
		err := rows.Scan(
			&sim.ID,
			&sim.Title,
			&sim.SimilarityScore,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan similar idea: %w", err)
		}
		similar = append(similar, sim)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating similar ideas: %w", err)
	}

	return similar, nil
}
