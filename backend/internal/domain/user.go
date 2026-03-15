package domain

import (
	"time"

	"github.com/google/uuid"
)

// UserRole represents the role of a user in the system
type UserRole string

const (
	UserRoleAdmin  UserRole = "admin"
	UserRoleEditor UserRole = "editor"
	UserRoleViewer UserRole = "viewer"
)

// String returns the string representation of UserRole
func (u UserRole) String() string {
	return string(u)
}

// IsValid checks if the UserRole is valid
func (u UserRole) IsValid() bool {
	switch u {
	case UserRoleAdmin, UserRoleEditor, UserRoleViewer:
		return true
	default:
		return false
	}
}

// User represents a user in the system
type User struct {
	ID          uuid.UUID  `json:"id"`
	SubjectID   string     `json:"subject_id"`
	DisplayName string     `json:"display_name"`
	Email       string     `json:"email"`
	Role        UserRole   `json:"role"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// HasPermission checks if the user has the required permission level
// Permission hierarchy: admin >= editor >= viewer
func (u *User) HasPermission(requiredRole UserRole) bool {
	roleLevel := map[UserRole]int{
		UserRoleViewer: 1,
		UserRoleEditor: 2,
		UserRoleAdmin:  3,
	}

	userLevel, userExists := roleLevel[u.Role]
	requiredLevel, requiredExists := roleLevel[requiredRole]

	if !userExists || !requiredExists {
		return false
	}

	return userLevel >= requiredLevel
}
