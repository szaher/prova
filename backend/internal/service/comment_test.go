package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

type mockCommentStore struct {
	createFunc         func(ctx context.Context, comment *domain.Comment) error
	listByExpFunc      func(ctx context.Context, experimentID uuid.UUID, page, perPage int) ([]domain.Comment, int, error)
	softDeleteFunc     func(ctx context.Context, commentID uuid.UUID) error
	getByIDFunc        func(ctx context.Context, id uuid.UUID) (*domain.Comment, error)
}

func (m *mockCommentStore) Create(ctx context.Context, comment *domain.Comment) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, comment)
	}
	return nil
}

func (m *mockCommentStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID, page, perPage int) ([]domain.Comment, int, error) {
	if m.listByExpFunc != nil {
		return m.listByExpFunc(ctx, experimentID, page, perPage)
	}
	return nil, 0, nil
}

func (m *mockCommentStore) SoftDelete(ctx context.Context, commentID uuid.UUID) error {
	if m.softDeleteFunc != nil {
		return m.softDeleteFunc(ctx, commentID)
	}
	return nil
}

func (m *mockCommentStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, nil
}

type mockCommentHistoryStore struct {
	createFunc func(ctx context.Context, entry *domain.HistoryEntry) error
	listFunc   func(ctx context.Context, experimentID uuid.UUID, entryType *string, page, perPage int) ([]domain.HistoryEntry, int, error)
}

func (m *mockCommentHistoryStore) Create(ctx context.Context, entry *domain.HistoryEntry) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, entry)
	}
	return nil
}

func (m *mockCommentHistoryStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID, entryType *string, page, perPage int) ([]domain.HistoryEntry, int, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, experimentID, entryType, page, perPage)
	}
	return nil, 0, nil
}

func TestCommentService_Create_Success(t *testing.T) {
	var createdComment *domain.Comment
	store := &mockCommentStore{
		createFunc: func(ctx context.Context, comment *domain.Comment) error {
			createdComment = comment
			return nil
		},
	}
	histStore := &mockCommentHistoryStore{}

	svc := NewCommentService(store, histStore)
	expID := uuid.New()

	result, err := svc.Create(context.Background(), expID, "user1", "Alice", "Great experiment!", nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil comment")
	}
	if createdComment == nil {
		t.Fatal("store.Create was not called")
	}
	if createdComment.ExperimentID != expID {
		t.Errorf("ExperimentID = %v, want %v", createdComment.ExperimentID, expID)
	}
	if createdComment.AuthorID != "user1" {
		t.Errorf("AuthorID = %q, want %q", createdComment.AuthorID, "user1")
	}
	if createdComment.Content != "Great experiment!" {
		t.Errorf("Content = %q, want %q", createdComment.Content, "Great experiment!")
	}
	if createdComment.IsDeleted {
		t.Error("IsDeleted should be false for new comment")
	}
}

func TestCommentService_Create_Reply(t *testing.T) {
	var createdComment *domain.Comment
	store := &mockCommentStore{
		createFunc: func(ctx context.Context, comment *domain.Comment) error {
			createdComment = comment
			return nil
		},
	}
	histStore := &mockCommentHistoryStore{}

	svc := NewCommentService(store, histStore)
	expID := uuid.New()
	parentID := uuid.New()

	result, err := svc.Create(context.Background(), expID, "user2", "Bob", "I agree!", &parentID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil comment")
	}
	if createdComment.ParentID == nil {
		t.Fatal("ParentID should be set for a reply")
	}
	if *createdComment.ParentID != parentID {
		t.Errorf("ParentID = %v, want %v", *createdComment.ParentID, parentID)
	}
}

func TestCommentService_Create_EmptyContent(t *testing.T) {
	store := &mockCommentStore{}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	_, err := svc.Create(context.Background(), uuid.New(), "user1", "Alice", "", nil)
	if err == nil {
		t.Error("Create() should reject empty content")
	}
}

func TestCommentService_Create_ContentTooLong(t *testing.T) {
	store := &mockCommentStore{}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	longContent := make([]byte, 5001)
	for i := range longContent {
		longContent[i] = 'a'
	}

	_, err := svc.Create(context.Background(), uuid.New(), "user1", "Alice", string(longContent), nil)
	if err == nil {
		t.Error("Create() should reject content exceeding 5000 characters")
	}
}

func TestCommentService_Create_StoreError(t *testing.T) {
	store := &mockCommentStore{
		createFunc: func(ctx context.Context, comment *domain.Comment) error {
			return errors.New("database error")
		},
	}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	_, err := svc.Create(context.Background(), uuid.New(), "user1", "Alice", "Hello", nil)
	if err == nil {
		t.Error("Create() should propagate store errors")
	}
}

func TestCommentService_ListByExperiment(t *testing.T) {
	expID := uuid.New()
	comments := []domain.Comment{
		{ID: uuid.New(), ExperimentID: expID, AuthorID: "user1", Content: "First"},
		{ID: uuid.New(), ExperimentID: expID, AuthorID: "user2", Content: "Second"},
	}
	store := &mockCommentStore{
		listByExpFunc: func(ctx context.Context, experimentID uuid.UUID, page, perPage int) ([]domain.Comment, int, error) {
			if experimentID != expID {
				return nil, 0, nil
			}
			return comments, 2, nil
		},
	}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	result, total, err := svc.ListByExperiment(context.Background(), expID, 1, 20)
	if err != nil {
		t.Fatalf("ListByExperiment() error = %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(result) != 2 {
		t.Errorf("len(result) = %d, want 2", len(result))
	}
}

func TestCommentService_ListByExperiment_Pagination(t *testing.T) {
	store := &mockCommentStore{
		listByExpFunc: func(ctx context.Context, experimentID uuid.UUID, page, perPage int) ([]domain.Comment, int, error) {
			if page != 2 || perPage != 10 {
				t.Errorf("pagination params = (%d, %d), want (2, 10)", page, perPage)
			}
			return []domain.Comment{{ID: uuid.New()}}, 15, nil
		},
	}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	result, total, err := svc.ListByExperiment(context.Background(), uuid.New(), 2, 10)
	if err != nil {
		t.Fatalf("ListByExperiment() error = %v", err)
	}
	if total != 15 {
		t.Errorf("total = %d, want 15", total)
	}
	if len(result) != 1 {
		t.Errorf("len(result) = %d, want 1", len(result))
	}
}

func TestCommentService_SoftDelete_Success(t *testing.T) {
	commentID := uuid.New()
	expID := uuid.New()
	store := &mockCommentStore{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
			return &domain.Comment{
				ID:           commentID,
				ExperimentID: expID,
				AuthorID:     "user1",
				Content:      "To be deleted",
			}, nil
		},
		softDeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			if id != commentID {
				t.Errorf("SoftDelete called with %v, want %v", id, commentID)
			}
			return nil
		},
	}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	err := svc.SoftDelete(context.Background(), commentID, "admin1")
	if err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}
}

func TestCommentService_SoftDelete_GetByIDError(t *testing.T) {
	store := &mockCommentStore{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
			return nil, errors.New("not found")
		},
	}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	err := svc.SoftDelete(context.Background(), uuid.New(), "admin1")
	if err == nil {
		t.Error("SoftDelete() should propagate GetByID errors")
	}
}

func TestCommentService_SoftDelete_DeleteError(t *testing.T) {
	store := &mockCommentStore{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
			return &domain.Comment{ID: id, ExperimentID: uuid.New()}, nil
		},
		softDeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			return errors.New("database error")
		},
	}
	histStore := &mockCommentHistoryStore{}
	svc := NewCommentService(store, histStore)

	err := svc.SoftDelete(context.Background(), uuid.New(), "admin1")
	if err == nil {
		t.Error("SoftDelete() should propagate delete errors")
	}
}

func TestCommentService_Create_RecordsHistory(t *testing.T) {
	var historyEntry *domain.HistoryEntry
	store := &mockCommentStore{}
	histStore := &mockCommentHistoryStore{
		createFunc: func(ctx context.Context, entry *domain.HistoryEntry) error {
			historyEntry = entry
			return nil
		},
	}
	svc := NewCommentService(store, histStore)
	expID := uuid.New()

	_, err := svc.Create(context.Background(), expID, "user1", "Alice", "Test comment", nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if historyEntry == nil {
		t.Fatal("history entry should have been created")
	}
	if historyEntry.EntryType != domain.HistoryEntryTypeComment {
		t.Errorf("EntryType = %q, want %q", historyEntry.EntryType, domain.HistoryEntryTypeComment)
	}
	if historyEntry.ExperimentID != expID {
		t.Errorf("ExperimentID = %v, want %v", historyEntry.ExperimentID, expID)
	}
}

func TestCommentService_Create_Reply_RecordsReplyHistory(t *testing.T) {
	var historyEntry *domain.HistoryEntry
	store := &mockCommentStore{}
	histStore := &mockCommentHistoryStore{
		createFunc: func(ctx context.Context, entry *domain.HistoryEntry) error {
			historyEntry = entry
			return nil
		},
	}
	svc := NewCommentService(store, histStore)
	parentID := uuid.New()

	_, err := svc.Create(context.Background(), uuid.New(), "user1", "Alice", "Reply content", &parentID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if historyEntry == nil {
		t.Fatal("history entry should have been created")
	}
	if historyEntry.EntryType != domain.HistoryEntryTypeCommentReply {
		t.Errorf("EntryType = %q, want %q", historyEntry.EntryType, domain.HistoryEntryTypeCommentReply)
	}
}
