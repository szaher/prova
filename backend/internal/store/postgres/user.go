package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// UserStore provides PostgreSQL-backed storage for users.
type UserStore struct {
	pool *pgxpool.Pool
}

// NewUserStore creates a new UserStore.
func NewUserStore(pool *pgxpool.Pool) *UserStore {
	return &UserStore{pool: pool}
}

// Upsert creates a new user or updates display_name, email, and last_login_at if the user exists.
// Returns the full user record (with persisted role from DB).
func (s *UserStore) Upsert(ctx context.Context, subjectID, displayName, email string) (*domain.User, error) {
	now := time.Now()
	query := `
		INSERT INTO users (subject_id, display_name, email, last_login_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (subject_id) DO UPDATE
		SET display_name = EXCLUDED.display_name,
		    email = EXCLUDED.email,
		    last_login_at = EXCLUDED.last_login_at
		RETURNING id, subject_id, display_name, email, role, is_active, last_login_at, created_at, updated_at
	`

	var user domain.User
	err := s.pool.QueryRow(ctx, query, subjectID, displayName, email, now).Scan(
		&user.ID,
		&user.SubjectID,
		&user.DisplayName,
		&user.Email,
		&user.Role,
		&user.IsActive,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert user: %w", err)
	}

	return &user, nil
}

// GetBySubjectID retrieves a user by their OIDC subject ID.
func (s *UserStore) GetBySubjectID(ctx context.Context, subjectID string) (*domain.User, error) {
	query := `
		SELECT id, subject_id, display_name, email, role, is_active, last_login_at, created_at, updated_at
		FROM users
		WHERE subject_id = $1
	`

	var user domain.User
	err := s.pool.QueryRow(ctx, query, subjectID).Scan(
		&user.ID,
		&user.SubjectID,
		&user.DisplayName,
		&user.Email,
		&user.Role,
		&user.IsActive,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get user by subject_id: %w", err)
	}

	return &user, nil
}

// Create inserts a new user record.
func (s *UserStore) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (subject_id, display_name, email, role, is_active, last_login_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	now := time.Now()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = now
	}

	err := s.pool.QueryRow(ctx, query,
		user.SubjectID,
		user.DisplayName,
		user.Email,
		user.Role,
		user.IsActive,
		user.LastLoginAt,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID)

	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

// List retrieves all users with optional filtering.
func (s *UserStore) List(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
	var whereClauses []string
	args := []interface{}{}
	argCount := 0

	if search != "" {
		argCount++
		whereClauses = append(whereClauses,
			fmt.Sprintf("(LOWER(display_name) LIKE $%d OR LOWER(email) LIKE $%d)", argCount, argCount))
		args = append(args, "%"+strings.ToLower(search)+"%")
	}

	if role != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("role = $%d", argCount))
		args = append(args, role)
	}

	if activeOnly != nil {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *activeOnly)
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT id, subject_id, display_name, email, role, is_active, last_login_at, created_at, updated_at
		FROM users
		%s
		ORDER BY display_name ASC
	`, whereClause)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(
			&u.ID, &u.SubjectID, &u.DisplayName, &u.Email,
			&u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	if users == nil {
		users = []domain.User{}
	}

	return users, nil
}

// UpdateRole updates a user's role.
func (s *UserStore) UpdateRole(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error) {
	query := `
		UPDATE users SET role = $1 WHERE subject_id = $2
		RETURNING id, subject_id, display_name, email, role, is_active, last_login_at, created_at, updated_at
	`

	var user domain.User
	err := s.pool.QueryRow(ctx, query, role, subjectID).Scan(
		&user.ID, &user.SubjectID, &user.DisplayName, &user.Email,
		&user.Role, &user.IsActive, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update user role: %w", err)
	}

	return &user, nil
}

// UpdateActive activates or deactivates a user.
func (s *UserStore) UpdateActive(ctx context.Context, subjectID string, isActive bool) (*domain.User, error) {
	query := `
		UPDATE users SET is_active = $1 WHERE subject_id = $2
		RETURNING id, subject_id, display_name, email, role, is_active, last_login_at, created_at, updated_at
	`

	var user domain.User
	err := s.pool.QueryRow(ctx, query, isActive, subjectID).Scan(
		&user.ID, &user.SubjectID, &user.DisplayName, &user.Email,
		&user.Role, &user.IsActive, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update user active: %w", err)
	}

	return &user, nil
}
