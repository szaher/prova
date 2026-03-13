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

// ExperimentStore provides PostgreSQL-backed storage for experiments
type ExperimentStore struct {
	pool *pgxpool.Pool
}

// NewExperimentStore creates a new ExperimentStore
func NewExperimentStore(pool *pgxpool.Pool) *ExperimentStore {
	return &ExperimentStore{
		pool: pool,
	}
}

// Create inserts a new experiment into the database
func (s *ExperimentStore) Create(ctx context.Context, exp *domain.Experiment) error {
	// Generate UUID if not set
	if exp.ID == uuid.Nil {
		exp.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if exp.CreatedAt.IsZero() {
		exp.CreatedAt = time.Now()
	}

	// Set UpdatedAt to now if not set
	if exp.UpdatedAt.IsZero() {
		exp.UpdatedAt = time.Now()
	}

	// Set default Status if not set
	if exp.Status == "" {
		exp.Status = domain.ExperimentStatusProposed
	}

	// Set default ReviewState if not set
	if exp.ReviewState == "" {
		exp.ReviewState = domain.ReviewStateDraft
	}

	query := `
		INSERT INTO experiments (
			id, title, problem_statement, team, owner_id, owner_name,
			status, review_state, intended_review_date, created_at, updated_at, closed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		)
	`

	_, err := s.pool.Exec(ctx, query,
		exp.ID,
		exp.Title,
		exp.ProblemStatement,
		exp.Team,
		exp.OwnerID,
		exp.OwnerName,
		exp.Status,
		exp.ReviewState,
		exp.IntendedReviewDate,
		exp.CreatedAt,
		exp.UpdatedAt,
		exp.ClosedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create experiment: %w", err)
	}

	return nil
}

// GetByID retrieves an experiment by its ID
func (s *ExperimentStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Experiment, error) {
	query := `
		SELECT
			id, title, problem_statement, team, owner_id, owner_name,
			status, review_state, intended_review_date, created_at, updated_at, closed_at
		FROM experiments
		WHERE id = $1
	`

	var exp domain.Experiment
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&exp.ID,
		&exp.Title,
		&exp.ProblemStatement,
		&exp.Team,
		&exp.OwnerID,
		&exp.OwnerName,
		&exp.Status,
		&exp.ReviewState,
		&exp.IntendedReviewDate,
		&exp.CreatedAt,
		&exp.UpdatedAt,
		&exp.ClosedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get experiment: %w", err)
	}

	return &exp, nil
}

// Update updates an existing experiment
func (s *ExperimentStore) Update(ctx context.Context, exp *domain.Experiment) error {
	// Set UpdatedAt to now
	exp.UpdatedAt = time.Now()

	query := `
		UPDATE experiments
		SET title = $1,
		    problem_statement = $2,
		    team = $3,
		    owner_id = $4,
		    owner_name = $5,
		    status = $6,
		    review_state = $7,
		    intended_review_date = $8,
		    updated_at = $9,
		    closed_at = $10
		WHERE id = $11
	`

	result, err := s.pool.Exec(ctx, query,
		exp.Title,
		exp.ProblemStatement,
		exp.Team,
		exp.OwnerID,
		exp.OwnerName,
		exp.Status,
		exp.ReviewState,
		exp.IntendedReviewDate,
		exp.UpdatedAt,
		exp.ClosedAt,
		exp.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update experiment: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// List retrieves experiments with filtering and pagination
func (s *ExperimentStore) List(ctx context.Context, filters domain.ExperimentFilters) ([]domain.Experiment, int, error) {
	// Set defaults
	if filters.Sort == "" {
		filters.Sort = "updated_at"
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

	// Build WHERE clause
	var whereClauses []string
	args := []interface{}{}
	argCount := 0

	if filters.Team != nil && *filters.Team != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("team = $%d", argCount))
		args = append(args, *filters.Team)
	}

	if filters.OwnerID != nil && *filters.OwnerID != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("owner_id = $%d", argCount))
		args = append(args, *filters.OwnerID)
	}

	if filters.Status != nil && *filters.Status != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filters.Status)
	}

	if filters.ReviewState != nil && *filters.ReviewState != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("review_state = $%d", argCount))
		args = append(args, *filters.ReviewState)
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM experiments
		%s
	`, whereClause)

	var totalCount int
	err := s.pool.QueryRow(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count experiments: %w", err)
	}

	// Calculate offset
	offset := (filters.Page - 1) * filters.PerPage

	// Validate sort column to prevent SQL injection
	validSortColumns := map[string]bool{
		"id":                   true,
		"title":                true,
		"team":                 true,
		"owner_id":             true,
		"status":               true,
		"review_state":         true,
		"intended_review_date": true,
		"created_at":           true,
		"updated_at":           true,
		"closed_at":            true,
	}

	if !validSortColumns[filters.Sort] {
		filters.Sort = "updated_at"
	}

	// Validate order
	if filters.Order != "asc" && filters.Order != "desc" {
		filters.Order = "desc"
	}

	// Get paginated results
	listQuery := fmt.Sprintf(`
		SELECT
			id, title, problem_statement, team, owner_id, owner_name,
			status, review_state, intended_review_date, created_at, updated_at, closed_at
		FROM experiments
		%s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereClause, filters.Sort, strings.ToUpper(filters.Order), argCount+1, argCount+2)

	args = append(args, filters.PerPage, offset)

	rows, err := s.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query experiments: %w", err)
	}
	defer rows.Close()

	var experiments []domain.Experiment
	for rows.Next() {
		var exp domain.Experiment
		err := rows.Scan(
			&exp.ID,
			&exp.Title,
			&exp.ProblemStatement,
			&exp.Team,
			&exp.OwnerID,
			&exp.OwnerName,
			&exp.Status,
			&exp.ReviewState,
			&exp.IntendedReviewDate,
			&exp.CreatedAt,
			&exp.UpdatedAt,
			&exp.ClosedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan experiment: %w", err)
		}
		experiments = append(experiments, exp)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating experiments: %w", err)
	}

	return experiments, totalCount, nil
}

// FindSimilar finds experiments similar to the given title and problem statement
func (s *ExperimentStore) FindSimilar(ctx context.Context, title, problemStatement string, threshold float64) ([]domain.SimilarExperiment, error) {
	// Combine title and problem statement for comparison
	searchText := title + " " + problemStatement

	query := `
		SELECT
			id,
			title,
			similarity(title || ' ' || problem_statement, $1) as score
		FROM experiments
		WHERE similarity(title || ' ' || problem_statement, $1) > $2
		ORDER BY score DESC
		LIMIT 10
	`

	rows, err := s.pool.Query(ctx, query, searchText, threshold)
	if err != nil {
		return nil, fmt.Errorf("failed to find similar experiments: %w", err)
	}
	defer rows.Close()

	var similar []domain.SimilarExperiment
	for rows.Next() {
		var sim domain.SimilarExperiment
		err := rows.Scan(
			&sim.ID,
			&sim.Title,
			&sim.SimilarityScore,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan similar experiment: %w", err)
		}
		similar = append(similar, sim)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating similar experiments: %w", err)
	}

	return similar, nil
}
