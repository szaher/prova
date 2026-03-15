//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

func TestUserStore_Upsert_CreateAndUpdate(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)
	ctx := context.Background()
	subjectID := uniqueSubjectID("upsert-test")

	// First upsert should create the user
	user, err := store.Upsert(ctx, subjectID, "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Upsert() create error = %v", err)
	}
	if user.SubjectID != subjectID {
		t.Errorf("SubjectID = %q, want %q", user.SubjectID, subjectID)
	}
	if user.DisplayName != "Alice" {
		t.Errorf("DisplayName = %q, want %q", user.DisplayName, "Alice")
	}
	if user.Role != "viewer" {
		t.Errorf("default Role = %q, want %q", user.Role, "viewer")
	}
	if !user.IsActive {
		t.Error("default IsActive should be true")
	}

	// Second upsert should update display_name and email
	updated, err := store.Upsert(ctx, subjectID, "Alice Smith", "alice.smith@example.com")
	if err != nil {
		t.Fatalf("Upsert() update error = %v", err)
	}
	if updated.DisplayName != "Alice Smith" {
		t.Errorf("updated DisplayName = %q, want %q", updated.DisplayName, "Alice Smith")
	}
	if updated.Email != "alice.smith@example.com" {
		t.Errorf("updated Email = %q, want %q", updated.Email, "alice.smith@example.com")
	}
	// Role should remain unchanged (viewer) after upsert
	if updated.Role != "viewer" {
		t.Errorf("Role after upsert = %q, want %q (should preserve existing role)", updated.Role, "viewer")
	}
}

func TestUserStore_GetBySubjectID(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)
	ctx := context.Background()
	subjectID := uniqueSubjectID("get-test")

	// Create user first
	_, err := store.Upsert(ctx, subjectID, "Bob", "bob@example.com")
	if err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}

	// Retrieve by subject ID
	user, err := store.GetBySubjectID(ctx, subjectID)
	if err != nil {
		t.Fatalf("GetBySubjectID() error = %v", err)
	}
	if user.SubjectID != subjectID {
		t.Errorf("SubjectID = %q, want %q", user.SubjectID, subjectID)
	}
}

func TestUserStore_GetBySubjectID_NotFound(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)

	_, err := store.GetBySubjectID(context.Background(), "nonexistent-subject")
	if err == nil {
		t.Error("GetBySubjectID() should return error for nonexistent user")
	}
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUserStore_Create(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)
	ctx := context.Background()

	user := &domain.User{
		SubjectID:   uniqueSubjectID("create-test"),
		DisplayName: "Charlie",
		Email:       "charlie@example.com",
		Role:        "editor",
		IsActive:    true,
		LastLoginAt: timePtr(time.Now()),
	}

	err := store.Create(ctx, user)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if user.ID == (uuid.UUID{}) {
		t.Error("Create() should populate ID")
	}

	// Verify it was persisted
	got, err := store.GetBySubjectID(ctx, user.SubjectID)
	if err != nil {
		t.Fatalf("GetBySubjectID() after Create error = %v", err)
	}
	if got.DisplayName != "Charlie" {
		t.Errorf("DisplayName = %q, want %q", got.DisplayName, "Charlie")
	}
	if got.Role != "editor" {
		t.Errorf("Role = %q, want %q", got.Role, "editor")
	}
}

func TestUserStore_List(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)
	ctx := context.Background()

	// Create multiple users
	_, _ = store.Upsert(ctx, uniqueSubjectID("list-1"), "Alice", "alice@example.com")
	_, _ = store.Upsert(ctx, uniqueSubjectID("list-2"), "Bob", "bob@example.com")
	_, _ = store.Upsert(ctx, uniqueSubjectID("list-3"), "Charlie", "charlie@example.com")

	// List all
	users, err := store.List(ctx, "", "", nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(users) < 3 {
		t.Errorf("List() returned %d users, want at least 3", len(users))
	}
}

func TestUserStore_List_SearchFilter(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)
	ctx := context.Background()

	_, _ = store.Upsert(ctx, uniqueSubjectID("search-1"), "Alice Wonder", "alice@example.com")
	_, _ = store.Upsert(ctx, uniqueSubjectID("search-2"), "Bob Builder", "bob@example.com")

	// Search by name
	users, err := store.List(ctx, "alice", "", nil)
	if err != nil {
		t.Fatalf("List() with search error = %v", err)
	}
	if len(users) != 1 {
		t.Errorf("List() with search 'alice' returned %d users, want 1", len(users))
	}
}

func TestUserStore_UpdateRole(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)
	ctx := context.Background()
	subjectID := uniqueSubjectID("role-test")

	_, _ = store.Upsert(ctx, subjectID, "Admin User", "admin@example.com")

	updated, err := store.UpdateRole(ctx, subjectID, "admin")
	if err != nil {
		t.Fatalf("UpdateRole() error = %v", err)
	}
	if updated.Role != "admin" {
		t.Errorf("Role = %q, want %q", updated.Role, "admin")
	}
}

func TestUserStore_UpdateRole_NotFound(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)

	_, err := store.UpdateRole(context.Background(), "nonexistent", "admin")
	if err == nil {
		t.Error("UpdateRole() should return error for nonexistent user")
	}
}

func TestUserStore_UpdateActive(t *testing.T) {
	pool := testPool(t)
	cleanupUsers(t, pool)
	store := NewUserStore(pool)
	ctx := context.Background()
	subjectID := uniqueSubjectID("active-test")

	_, _ = store.Upsert(ctx, subjectID, "Deactivate Me", "deactivate@example.com")

	// Deactivate
	deactivated, err := store.UpdateActive(ctx, subjectID, false)
	if err != nil {
		t.Fatalf("UpdateActive(false) error = %v", err)
	}
	if deactivated.IsActive {
		t.Error("IsActive should be false after deactivation")
	}

	// Reactivate
	reactivated, err := store.UpdateActive(ctx, subjectID, true)
	if err != nil {
		t.Fatalf("UpdateActive(true) error = %v", err)
	}
	if !reactivated.IsActive {
		t.Error("IsActive should be true after reactivation")
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}
