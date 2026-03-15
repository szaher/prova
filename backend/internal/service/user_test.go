package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// mockUserStore is a simple mock implementation of UserStore for testing
type mockUserStore struct {
	upsertFunc       func(ctx context.Context, subjectID, displayName, email string) (*domain.User, error)
	getBySubjectFunc func(ctx context.Context, subjectID string) (*domain.User, error)
	createFunc       func(ctx context.Context, user *domain.User) error
	listFunc         func(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error)
	updateRoleFunc   func(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error)
	updateActiveFunc func(ctx context.Context, subjectID string, isActive bool) (*domain.User, error)
}

func (m *mockUserStore) Upsert(ctx context.Context, subjectID, displayName, email string) (*domain.User, error) {
	if m.upsertFunc != nil {
		return m.upsertFunc(ctx, subjectID, displayName, email)
	}
	return nil, nil
}

func (m *mockUserStore) GetBySubjectID(ctx context.Context, subjectID string) (*domain.User, error) {
	if m.getBySubjectFunc != nil {
		return m.getBySubjectFunc(ctx, subjectID)
	}
	return nil, nil
}

func (m *mockUserStore) Create(ctx context.Context, user *domain.User) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, user)
	}
	return nil
}

func (m *mockUserStore) List(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, search, role, activeOnly)
	}
	return nil, nil
}

func (m *mockUserStore) UpdateRole(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error) {
	if m.updateRoleFunc != nil {
		return m.updateRoleFunc(ctx, subjectID, role)
	}
	return nil, nil
}

func (m *mockUserStore) UpdateActive(ctx context.Context, subjectID string, isActive bool) (*domain.User, error) {
	if m.updateActiveFunc != nil {
		return m.updateActiveFunc(ctx, subjectID, isActive)
	}
	return nil, nil
}

func TestUserService_AutoRegister(t *testing.T) {
	tests := []struct {
		name        string
		subjectID   string
		displayName string
		email       string
		mockStore   *mockUserStore
		wantUser    *domain.User
		wantErr     bool
	}{
		{
			name:        "successful auto-registration",
			subjectID:   "auth0|12345",
			displayName: "John Doe",
			email:       "john@example.com",
			mockStore: &mockUserStore{
				upsertFunc: func(ctx context.Context, subjectID, displayName, email string) (*domain.User, error) {
					return &domain.User{
						ID:          uuid.New(),
						SubjectID:   subjectID,
						DisplayName: displayName,
						Email:       email,
						Role:        domain.UserRoleViewer,
						IsActive:    true,
						CreatedAt:   time.Now(),
						UpdatedAt:   time.Now(),
					}, nil
				},
			},
			wantUser: &domain.User{
				SubjectID:   "auth0|12345",
				DisplayName: "John Doe",
				Email:       "john@example.com",
				Role:        domain.UserRoleViewer,
				IsActive:    true,
			},
			wantErr: false,
		},
		{
			name:        "upsert error propagation",
			subjectID:   "auth0|12345",
			displayName: "John Doe",
			email:       "john@example.com",
			mockStore: &mockUserStore{
				upsertFunc: func(ctx context.Context, subjectID, displayName, email string) (*domain.User, error) {
					return nil, errors.New("database error")
				},
			},
			wantUser: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewUserService(tt.mockStore)
			got, err := svc.AutoRegister(context.Background(), tt.subjectID, tt.displayName, tt.email)

			if (err != nil) != tt.wantErr {
				t.Errorf("AutoRegister() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantUser != nil && got != nil {
				if got.SubjectID != tt.wantUser.SubjectID {
					t.Errorf("AutoRegister() SubjectID = %v, want %v", got.SubjectID, tt.wantUser.SubjectID)
				}
				if got.DisplayName != tt.wantUser.DisplayName {
					t.Errorf("AutoRegister() DisplayName = %v, want %v", got.DisplayName, tt.wantUser.DisplayName)
				}
				if got.Email != tt.wantUser.Email {
					t.Errorf("AutoRegister() Email = %v, want %v", got.Email, tt.wantUser.Email)
				}
			}
		})
	}
}

func TestUserService_UpdateRole(t *testing.T) {
	tests := []struct {
		name      string
		subjectID string
		role      domain.UserRole
		mockStore *mockUserStore
		wantUser  *domain.User
		wantErr   bool
	}{
		{
			name:      "valid role succeeds",
			subjectID: "auth0|12345",
			role:      domain.UserRoleAdmin,
			mockStore: &mockUserStore{
				updateRoleFunc: func(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error) {
					return &domain.User{
						ID:          uuid.New(),
						SubjectID:   subjectID,
						DisplayName: "John Doe",
						Email:       "john@example.com",
						Role:        role,
						IsActive:    true,
						CreatedAt:   time.Now(),
						UpdatedAt:   time.Now(),
					}, nil
				},
			},
			wantUser: &domain.User{
				SubjectID: "auth0|12345",
				Role:      domain.UserRoleAdmin,
			},
			wantErr: false,
		},
		{
			name:      "invalid role returns error without calling store",
			subjectID: "auth0|12345",
			role:      domain.UserRole("invalid"),
			mockStore: &mockUserStore{
				updateRoleFunc: func(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error) {
					t.Error("UpdateRole should not be called for invalid role")
					return nil, nil
				},
			},
			wantUser: nil,
			wantErr:  true,
		},
		{
			name:      "store error propagation",
			subjectID: "auth0|12345",
			role:      domain.UserRoleEditor,
			mockStore: &mockUserStore{
				updateRoleFunc: func(ctx context.Context, subjectID string, role domain.UserRole) (*domain.User, error) {
					return nil, errors.New("database error")
				},
			},
			wantUser: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewUserService(tt.mockStore)
			got, err := svc.UpdateRole(context.Background(), tt.subjectID, tt.role)

			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateRole() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantUser != nil && got != nil {
				if got.SubjectID != tt.wantUser.SubjectID {
					t.Errorf("UpdateRole() SubjectID = %v, want %v", got.SubjectID, tt.wantUser.SubjectID)
				}
				if got.Role != tt.wantUser.Role {
					t.Errorf("UpdateRole() Role = %v, want %v", got.Role, tt.wantUser.Role)
				}
			}
		})
	}
}

func TestUserService_UpdateActive(t *testing.T) {
	tests := []struct {
		name      string
		subjectID string
		isActive  bool
		mockStore *mockUserStore
		wantUser  *domain.User
		wantErr   bool
	}{
		{
			name:      "activate user passes through to store",
			subjectID: "auth0|12345",
			isActive:  true,
			mockStore: &mockUserStore{
				updateActiveFunc: func(ctx context.Context, subjectID string, isActive bool) (*domain.User, error) {
					return &domain.User{
						ID:          uuid.New(),
						SubjectID:   subjectID,
						DisplayName: "John Doe",
						Email:       "john@example.com",
						Role:        domain.UserRoleViewer,
						IsActive:    isActive,
						CreatedAt:   time.Now(),
						UpdatedAt:   time.Now(),
					}, nil
				},
			},
			wantUser: &domain.User{
				SubjectID: "auth0|12345",
				IsActive:  true,
			},
			wantErr: false,
		},
		{
			name:      "deactivate user passes through to store",
			subjectID: "auth0|12345",
			isActive:  false,
			mockStore: &mockUserStore{
				updateActiveFunc: func(ctx context.Context, subjectID string, isActive bool) (*domain.User, error) {
					return &domain.User{
						ID:          uuid.New(),
						SubjectID:   subjectID,
						DisplayName: "John Doe",
						Email:       "john@example.com",
						Role:        domain.UserRoleViewer,
						IsActive:    isActive,
						CreatedAt:   time.Now(),
						UpdatedAt:   time.Now(),
					}, nil
				},
			},
			wantUser: &domain.User{
				SubjectID: "auth0|12345",
				IsActive:  false,
			},
			wantErr: false,
		},
		{
			name:      "store error propagation",
			subjectID: "auth0|12345",
			isActive:  true,
			mockStore: &mockUserStore{
				updateActiveFunc: func(ctx context.Context, subjectID string, isActive bool) (*domain.User, error) {
					return nil, errors.New("database error")
				},
			},
			wantUser: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewUserService(tt.mockStore)
			got, err := svc.UpdateActive(context.Background(), tt.subjectID, tt.isActive)

			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateActive() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantUser != nil && got != nil {
				if got.SubjectID != tt.wantUser.SubjectID {
					t.Errorf("UpdateActive() SubjectID = %v, want %v", got.SubjectID, tt.wantUser.SubjectID)
				}
				if got.IsActive != tt.wantUser.IsActive {
					t.Errorf("UpdateActive() IsActive = %v, want %v", got.IsActive, tt.wantUser.IsActive)
				}
			}
		})
	}
}

func TestUserService_ListUsers(t *testing.T) {
	activeOnly := true
	inactiveOnly := false

	tests := []struct {
		name       string
		search     string
		role       string
		activeOnly *bool
		mockStore  *mockUserStore
		wantUsers  []domain.User
		wantErr    bool
	}{
		{
			name:       "list all users",
			search:     "",
			role:       "",
			activeOnly: nil,
			mockStore: &mockUserStore{
				listFunc: func(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
					return []domain.User{
						{
							ID:          uuid.New(),
							SubjectID:   "auth0|1",
							DisplayName: "User One",
							Email:       "user1@example.com",
							Role:        domain.UserRoleAdmin,
							IsActive:    true,
						},
						{
							ID:          uuid.New(),
							SubjectID:   "auth0|2",
							DisplayName: "User Two",
							Email:       "user2@example.com",
							Role:        domain.UserRoleViewer,
							IsActive:    true,
						},
					}, nil
				},
			},
			wantUsers: []domain.User{
				{SubjectID: "auth0|1"},
				{SubjectID: "auth0|2"},
			},
			wantErr: false,
		},
		{
			name:       "list with search filter",
			search:     "john",
			role:       "",
			activeOnly: nil,
			mockStore: &mockUserStore{
				listFunc: func(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
					return []domain.User{
						{
							ID:          uuid.New(),
							SubjectID:   "auth0|1",
							DisplayName: "John Doe",
							Email:       "john@example.com",
							Role:        domain.UserRoleEditor,
							IsActive:    true,
						},
					}, nil
				},
			},
			wantUsers: []domain.User{
				{SubjectID: "auth0|1"},
			},
			wantErr: false,
		},
		{
			name:       "list with role filter",
			search:     "",
			role:       "admin",
			activeOnly: nil,
			mockStore: &mockUserStore{
				listFunc: func(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
					return []domain.User{
						{
							ID:          uuid.New(),
							SubjectID:   "auth0|1",
							DisplayName: "Admin User",
							Email:       "admin@example.com",
							Role:        domain.UserRoleAdmin,
							IsActive:    true,
						},
					}, nil
				},
			},
			wantUsers: []domain.User{
				{SubjectID: "auth0|1"},
			},
			wantErr: false,
		},
		{
			name:       "list active users only",
			search:     "",
			role:       "",
			activeOnly: &activeOnly,
			mockStore: &mockUserStore{
				listFunc: func(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
					return []domain.User{
						{
							ID:          uuid.New(),
							SubjectID:   "auth0|1",
							DisplayName: "Active User",
							Email:       "active@example.com",
							Role:        domain.UserRoleViewer,
							IsActive:    true,
						},
					}, nil
				},
			},
			wantUsers: []domain.User{
				{SubjectID: "auth0|1"},
			},
			wantErr: false,
		},
		{
			name:       "list inactive users only",
			search:     "",
			role:       "",
			activeOnly: &inactiveOnly,
			mockStore: &mockUserStore{
				listFunc: func(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
					return []domain.User{
						{
							ID:          uuid.New(),
							SubjectID:   "auth0|1",
							DisplayName: "Inactive User",
							Email:       "inactive@example.com",
							Role:        domain.UserRoleViewer,
							IsActive:    false,
						},
					}, nil
				},
			},
			wantUsers: []domain.User{
				{SubjectID: "auth0|1"},
			},
			wantErr: false,
		},
		{
			name:       "store error propagation",
			search:     "",
			role:       "",
			activeOnly: nil,
			mockStore: &mockUserStore{
				listFunc: func(ctx context.Context, search string, role string, activeOnly *bool) ([]domain.User, error) {
					return nil, errors.New("database error")
				},
			},
			wantUsers: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewUserService(tt.mockStore)
			got, err := svc.ListUsers(context.Background(), tt.search, tt.role, tt.activeOnly)

			if (err != nil) != tt.wantErr {
				t.Errorf("ListUsers() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantUsers != nil {
				if len(got) != len(tt.wantUsers) {
					t.Errorf("ListUsers() returned %d users, want %d", len(got), len(tt.wantUsers))
					return
				}
				for i, wantUser := range tt.wantUsers {
					if got[i].SubjectID != wantUser.SubjectID {
						t.Errorf("ListUsers()[%d] SubjectID = %v, want %v", i, got[i].SubjectID, wantUser.SubjectID)
					}
				}
			}
		})
	}
}

func TestUserService_GetBySubjectID(t *testing.T) {
	tests := []struct {
		name      string
		subjectID string
		mockStore *mockUserStore
		wantUser  *domain.User
		wantErr   bool
	}{
		{
			name:      "get existing user",
			subjectID: "auth0|12345",
			mockStore: &mockUserStore{
				getBySubjectFunc: func(ctx context.Context, subjectID string) (*domain.User, error) {
					return &domain.User{
						ID:          uuid.New(),
						SubjectID:   subjectID,
						DisplayName: "John Doe",
						Email:       "john@example.com",
						Role:        domain.UserRoleViewer,
						IsActive:    true,
						CreatedAt:   time.Now(),
						UpdatedAt:   time.Now(),
					}, nil
				},
			},
			wantUser: &domain.User{
				SubjectID:   "auth0|12345",
				DisplayName: "John Doe",
				Email:       "john@example.com",
			},
			wantErr: false,
		},
		{
			name:      "user not found",
			subjectID: "auth0|nonexistent",
			mockStore: &mockUserStore{
				getBySubjectFunc: func(ctx context.Context, subjectID string) (*domain.User, error) {
					return nil, errors.New("user not found")
				},
			},
			wantUser: nil,
			wantErr:  true,
		},
		{
			name:      "store error propagation",
			subjectID: "auth0|12345",
			mockStore: &mockUserStore{
				getBySubjectFunc: func(ctx context.Context, subjectID string) (*domain.User, error) {
					return nil, errors.New("database error")
				},
			},
			wantUser: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewUserService(tt.mockStore)
			got, err := svc.GetBySubjectID(context.Background(), tt.subjectID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetBySubjectID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantUser != nil && got != nil {
				if got.SubjectID != tt.wantUser.SubjectID {
					t.Errorf("GetBySubjectID() SubjectID = %v, want %v", got.SubjectID, tt.wantUser.SubjectID)
				}
				if got.DisplayName != tt.wantUser.DisplayName {
					t.Errorf("GetBySubjectID() DisplayName = %v, want %v", got.DisplayName, tt.wantUser.DisplayName)
				}
				if got.Email != tt.wantUser.Email {
					t.Errorf("GetBySubjectID() Email = %v, want %v", got.Email, tt.wantUser.Email)
				}
			}
		})
	}
}
