package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

type mockNotificationStore struct {
	getPrefsFunc    func(ctx context.Context, userID string) ([]domain.NotificationPreference, error)
	upsertPrefsFunc func(ctx context.Context, userID string, prefs []domain.NotificationPreference) error
	createLogFunc   func(ctx context.Context, log *domain.NotificationLog) error
	updateLogFunc   func(ctx context.Context, logID uuid.UUID, status string, lastError string) error
}

func (m *mockNotificationStore) GetPreferences(ctx context.Context, userID string) ([]domain.NotificationPreference, error) {
	if m.getPrefsFunc != nil {
		return m.getPrefsFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockNotificationStore) UpsertPreferences(ctx context.Context, userID string, prefs []domain.NotificationPreference) error {
	if m.upsertPrefsFunc != nil {
		return m.upsertPrefsFunc(ctx, userID, prefs)
	}
	return nil
}

func (m *mockNotificationStore) CreateLog(ctx context.Context, log *domain.NotificationLog) error {
	if m.createLogFunc != nil {
		return m.createLogFunc(ctx, log)
	}
	return nil
}

func (m *mockNotificationStore) UpdateLogStatus(ctx context.Context, logID uuid.UUID, status string, lastError string) error {
	if m.updateLogFunc != nil {
		return m.updateLogFunc(ctx, logID, status, lastError)
	}
	return nil
}

func TestNotificationService_GetPreferences_ReturnsStored(t *testing.T) {
	prefs := []domain.NotificationPreference{
		{ID: uuid.New(), UserID: "user1", Channel: "email", EventType: "status_change", Enabled: true},
	}
	store := &mockNotificationStore{
		getPrefsFunc: func(ctx context.Context, userID string) ([]domain.NotificationPreference, error) {
			return prefs, nil
		},
	}

	svc := NewNotificationService(store, nil, nil, nil, nil)
	result, err := svc.GetPreferences(context.Background(), "user1")
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}
	if len(result) != 1 {
		t.Errorf("GetPreferences() returned %d prefs, want 1", len(result))
	}
}

func TestNotificationService_GetPreferences_ReturnsDefaultsWhenEmpty(t *testing.T) {
	store := &mockNotificationStore{
		getPrefsFunc: func(ctx context.Context, userID string) ([]domain.NotificationPreference, error) {
			return nil, nil
		},
	}

	svc := NewNotificationService(store, nil, nil, nil, nil)
	result, err := svc.GetPreferences(context.Background(), "user1")
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}

	// Should return defaults: 3 channels x 6 event types = 18
	expectedCount := len(domain.ValidNotificationChannels) * len(domain.ValidNotificationEventTypes)
	if len(result) != expectedCount {
		t.Errorf("GetPreferences() returned %d defaults, want %d", len(result), expectedCount)
	}

	// All defaults should be enabled
	for _, pref := range result {
		if !pref.Enabled {
			t.Errorf("Default pref %s/%s should be enabled", pref.Channel, pref.EventType)
		}
	}
}

func TestNotificationService_GetPreferences_StoreError(t *testing.T) {
	store := &mockNotificationStore{
		getPrefsFunc: func(ctx context.Context, userID string) ([]domain.NotificationPreference, error) {
			return nil, errors.New("database error")
		},
	}

	svc := NewNotificationService(store, nil, nil, nil, nil)
	_, err := svc.GetPreferences(context.Background(), "user1")
	if err == nil {
		t.Error("GetPreferences() should propagate store errors")
	}
}

func TestNotificationService_UpdatePreferences_ValidChannels(t *testing.T) {
	var upsertedPrefs []domain.NotificationPreference
	store := &mockNotificationStore{
		upsertPrefsFunc: func(ctx context.Context, userID string, prefs []domain.NotificationPreference) error {
			upsertedPrefs = prefs
			return nil
		},
	}

	svc := NewNotificationService(store, nil, nil, nil, nil)
	prefs := []domain.NotificationPreference{
		{Channel: "email", EventType: "status_change", Enabled: true},
		{Channel: "slack", EventType: "decision", Enabled: false},
		{Channel: "digest", EventType: "comment", Enabled: true},
	}

	err := svc.UpdatePreferences(context.Background(), "user1", prefs)
	if err != nil {
		t.Fatalf("UpdatePreferences() error = %v", err)
	}
	if len(upsertedPrefs) != 3 {
		t.Errorf("UpdatePreferences() upserted %d prefs, want 3", len(upsertedPrefs))
	}
}

func TestNotificationService_UpdatePreferences_InvalidChannel(t *testing.T) {
	store := &mockNotificationStore{}
	svc := NewNotificationService(store, nil, nil, nil, nil)

	prefs := []domain.NotificationPreference{
		{Channel: "invalid_channel", EventType: "status_change", Enabled: true},
	}

	err := svc.UpdatePreferences(context.Background(), "user1", prefs)
	if err == nil {
		t.Error("UpdatePreferences() should reject invalid channel")
	}
}

func TestNotificationService_UpdatePreferences_InvalidEventType(t *testing.T) {
	store := &mockNotificationStore{}
	svc := NewNotificationService(store, nil, nil, nil, nil)

	prefs := []domain.NotificationPreference{
		{Channel: "email", EventType: "invalid_event", Enabled: true},
	}

	err := svc.UpdatePreferences(context.Background(), "user1", prefs)
	if err == nil {
		t.Error("UpdatePreferences() should reject invalid event type")
	}
}

func TestNotificationService_UpdatePreferences_StoreError(t *testing.T) {
	store := &mockNotificationStore{
		upsertPrefsFunc: func(ctx context.Context, userID string, prefs []domain.NotificationPreference) error {
			return errors.New("database error")
		},
	}

	svc := NewNotificationService(store, nil, nil, nil, nil)
	prefs := []domain.NotificationPreference{
		{Channel: "email", EventType: "status_change", Enabled: true},
	}

	err := svc.UpdatePreferences(context.Background(), "user1", prefs)
	if err == nil {
		t.Error("UpdatePreferences() should propagate store errors")
	}
}
