//go:build integration

package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

func TestCommentStore_Create(t *testing.T) {
	pool := testPool(t)
	cleanupComments(t, pool)
	store := NewCommentStore(pool)
	ctx := context.Background()

	// Create experiment for FK constraint
	expID := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO experiments (id, title, problem_statement, status, created_by) VALUES ($1, $2, $3, $4, $5)`,
		expID, "Test Experiment", "Test problem", "proposed", "test-user",
	)
	if err != nil {
		t.Fatalf("failed to create test experiment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM experiments WHERE id = $1", expID)
	})

	comment := &domain.Comment{
		ExperimentID: expID,
		AuthorID:     "user1",
		Content:      "This is a test comment",
		IsDeleted:    false,
	}

	err = store.Create(ctx, comment)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if comment.ID == uuid.Nil {
		t.Error("Create() should populate comment ID")
	}
	if comment.CreatedAt.IsZero() {
		t.Error("Create() should populate CreatedAt")
	}
}

func TestCommentStore_Create_ContentTooLong(t *testing.T) {
	pool := testPool(t)
	store := NewCommentStore(pool)

	longContent := make([]byte, 5001)
	for i := range longContent {
		longContent[i] = 'a'
	}

	comment := &domain.Comment{
		ExperimentID: uuid.New(),
		AuthorID:     "user1",
		Content:      string(longContent),
	}

	err := store.Create(context.Background(), comment)
	if err == nil {
		t.Error("Create() should reject content exceeding 5000 characters")
	}
}

func TestCommentStore_ListByExperiment(t *testing.T) {
	pool := testPool(t)
	cleanupComments(t, pool)
	store := NewCommentStore(pool)
	ctx := context.Background()

	// Create experiment
	expID := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO experiments (id, title, problem_statement, status, created_by) VALUES ($1, $2, $3, $4, $5)`,
		expID, "Comment List Test", "Test problem", "proposed", "test-user",
	)
	if err != nil {
		t.Fatalf("failed to create test experiment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM experiments WHERE id = $1", expID)
	})

	// Create top-level comments
	for i := 0; i < 3; i++ {
		c := &domain.Comment{
			ExperimentID: expID,
			AuthorID:     "user1",
			Content:      "Top level comment",
		}
		if err := store.Create(ctx, c); err != nil {
			t.Fatalf("Create() comment %d error = %v", i, err)
		}
	}

	comments, total, err := store.ListByExperiment(ctx, expID, 1, 20)
	if err != nil {
		t.Fatalf("ListByExperiment() error = %v", err)
	}
	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}
	if len(comments) != 3 {
		t.Errorf("len(comments) = %d, want 3", len(comments))
	}
}

func TestCommentStore_ListByExperiment_WithReplies(t *testing.T) {
	pool := testPool(t)
	cleanupComments(t, pool)
	store := NewCommentStore(pool)
	ctx := context.Background()

	// Create experiment
	expID := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO experiments (id, title, problem_statement, status, created_by) VALUES ($1, $2, $3, $4, $5)`,
		expID, "Reply Test", "Test problem", "proposed", "test-user",
	)
	if err != nil {
		t.Fatalf("failed to create test experiment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM experiments WHERE id = $1", expID)
	})

	// Create parent comment
	parent := &domain.Comment{
		ExperimentID: expID,
		AuthorID:     "user1",
		Content:      "Parent comment",
	}
	if err := store.Create(ctx, parent); err != nil {
		t.Fatalf("Create() parent error = %v", err)
	}

	// Create reply
	reply := &domain.Comment{
		ExperimentID: expID,
		AuthorID:     "user2",
		ParentID:     &parent.ID,
		Content:      "Reply to parent",
	}
	if err := store.Create(ctx, reply); err != nil {
		t.Fatalf("Create() reply error = %v", err)
	}

	comments, total, err := store.ListByExperiment(ctx, expID, 1, 20)
	if err != nil {
		t.Fatalf("ListByExperiment() error = %v", err)
	}
	// Total should count only top-level comments
	if total != 1 {
		t.Errorf("total = %d, want 1 (top-level only)", total)
	}
	if len(comments) != 1 {
		t.Fatalf("len(comments) = %d, want 1", len(comments))
	}
	if len(comments[0].Replies) != 1 {
		t.Errorf("len(Replies) = %d, want 1", len(comments[0].Replies))
	}
}

func TestCommentStore_ListByExperiment_Pagination(t *testing.T) {
	pool := testPool(t)
	cleanupComments(t, pool)
	store := NewCommentStore(pool)
	ctx := context.Background()

	// Create experiment
	expID := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO experiments (id, title, problem_statement, status, created_by) VALUES ($1, $2, $3, $4, $5)`,
		expID, "Pagination Test", "Test problem", "proposed", "test-user",
	)
	if err != nil {
		t.Fatalf("failed to create test experiment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM experiments WHERE id = $1", expID)
	})

	// Create 5 comments
	for i := 0; i < 5; i++ {
		c := &domain.Comment{
			ExperimentID: expID,
			AuthorID:     "user1",
			Content:      "Paginated comment",
		}
		if err := store.Create(ctx, c); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	// Page 1, 2 per page
	comments, total, err := store.ListByExperiment(ctx, expID, 1, 2)
	if err != nil {
		t.Fatalf("ListByExperiment() page 1 error = %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(comments) != 2 {
		t.Errorf("page 1 len = %d, want 2", len(comments))
	}

	// Page 3, 2 per page (should have 1 item)
	comments, _, err = store.ListByExperiment(ctx, expID, 3, 2)
	if err != nil {
		t.Fatalf("ListByExperiment() page 3 error = %v", err)
	}
	if len(comments) != 1 {
		t.Errorf("page 3 len = %d, want 1", len(comments))
	}
}

func TestCommentStore_SoftDelete(t *testing.T) {
	pool := testPool(t)
	cleanupComments(t, pool)
	store := NewCommentStore(pool)
	ctx := context.Background()

	// Create experiment
	expID := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO experiments (id, title, problem_statement, status, created_by) VALUES ($1, $2, $3, $4, $5)`,
		expID, "Delete Test", "Test problem", "proposed", "test-user",
	)
	if err != nil {
		t.Fatalf("failed to create test experiment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM experiments WHERE id = $1", expID)
	})

	comment := &domain.Comment{
		ExperimentID: expID,
		AuthorID:     "user1",
		Content:      "Will be deleted",
	}
	if err := store.Create(ctx, comment); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	err = store.SoftDelete(ctx, comment.ID)
	if err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}

	// Verify it's marked as deleted
	got, err := store.GetByID(ctx, comment.ID)
	if err != nil {
		t.Fatalf("GetByID() after delete error = %v", err)
	}
	if !got.IsDeleted {
		t.Error("comment should be marked as deleted")
	}
}

func TestCommentStore_SoftDelete_NotFound(t *testing.T) {
	pool := testPool(t)
	store := NewCommentStore(pool)

	err := store.SoftDelete(context.Background(), uuid.New())
	if err == nil {
		t.Error("SoftDelete() should return error for nonexistent comment")
	}
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestCommentStore_GetByID(t *testing.T) {
	pool := testPool(t)
	cleanupComments(t, pool)
	store := NewCommentStore(pool)
	ctx := context.Background()

	// Create experiment
	expID := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO experiments (id, title, problem_statement, status, created_by) VALUES ($1, $2, $3, $4, $5)`,
		expID, "GetByID Test", "Test problem", "proposed", "test-user",
	)
	if err != nil {
		t.Fatalf("failed to create test experiment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM experiments WHERE id = $1", expID)
	})

	comment := &domain.Comment{
		ExperimentID: expID,
		AuthorID:     "user1",
		Content:      "Retrievable comment",
	}
	if err := store.Create(ctx, comment); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := store.GetByID(ctx, comment.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.Content != "Retrievable comment" {
		t.Errorf("Content = %q, want %q", got.Content, "Retrievable comment")
	}
	if got.ExperimentID != expID {
		t.Errorf("ExperimentID = %v, want %v", got.ExperimentID, expID)
	}
}

func TestCommentStore_GetByID_NotFound(t *testing.T) {
	pool := testPool(t)
	store := NewCommentStore(pool)

	_, err := store.GetByID(context.Background(), uuid.New())
	if err == nil {
		t.Error("GetByID() should return error for nonexistent comment")
	}
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}
