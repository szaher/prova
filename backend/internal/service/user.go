package service

import (
	"context"
	"fmt"

	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// UserStore defines the persistence interface for users.
type UserStore interface {
	Upsert(ctx context.Context, subjectID, displayName, email string) (*domain.User, error)
	GetBySubjectID(ctx context.Context, subjectID string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
	List(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error)
	UpdateRole(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error)
	UpdateActive(ctx context.Context, subjectID string, isActive bool) (*domain.User, error)
}

// UserService handles user business logic.
type UserService struct {
	store UserStore
}

// NewUserService creates a new user service.
func NewUserService(store UserStore) *UserService {
	return &UserService{store: store}
}

// AutoRegister upserts a user record on authentication.
// Creates the user with viewer role on first login, updates display_name/email/last_login on subsequent logins.
func (s *UserService) AutoRegister(ctx context.Context, subjectID, displayName, email string) (*domain.User, error) {
	user, err := s.store.Upsert(ctx, subjectID, displayName, email)
	if err != nil {
		return nil, fmt.Errorf("auto-register user: %w", err)
	}
	return user, nil
}

// GetBySubjectID retrieves a user by OIDC subject ID.
func (s *UserService) GetBySubjectID(ctx context.Context, subjectID string) (*domain.User, error) {
	return s.store.GetBySubjectID(ctx, subjectID)
}

// ListUsers lists all users with optional filtering.
func (s *UserService) ListUsers(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
	return s.store.List(ctx, search, role, activeOnly)
}

// UpdateRole changes a user's role.
func (s *UserService) UpdateRole(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error) {
	if !role.IsValid() {
		return nil, fmt.Errorf("invalid role: %s", role)
	}
	return s.store.UpdateRole(ctx, subjectID, role)
}

// UpdateActive activates or deactivates a user.
func (s *UserService) UpdateActive(ctx context.Context, subjectID string, isActive bool) (*domain.User, error) {
	return s.store.UpdateActive(ctx, subjectID, isActive)
}
