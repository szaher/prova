package domain

import (
	"time"

	"github.com/google/uuid"
)

// NotificationPreference represents a user's notification preference
type NotificationPreference struct {
	ID        uuid.UUID `json:"id"`
	UserID    string    `json:"user_id"`
	Channel   string    `json:"channel"`    // email, slack, digest
	EventType string    `json:"event_type"` // status_change, decision, comment, metric_update, ownership_change, stale_warning
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NotificationLog represents a notification delivery attempt
type NotificationLog struct {
	ID           uuid.UUID  `json:"id"`
	ExperimentID *uuid.UUID `json:"experiment_id,omitempty"`
	RecipientID  string     `json:"recipient_id"`
	Channel      string     `json:"channel"`
	EventType    string     `json:"event_type"`
	Status       string     `json:"status"` // pending, sent, failed, retrying
	Attempts     int        `json:"attempts"`
	LastError    string     `json:"last_error,omitempty"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// NotificationEvent represents an event that triggers a notification
type NotificationEvent struct {
	ExperimentID    uuid.UUID
	ExperimentTitle string
	EventType       string
	ActorID         string
	ActorName       string
	Summary         string
	Link            string
}

// Valid channels and event types
var ValidNotificationChannels = []string{"email", "slack", "digest"}
var ValidNotificationEventTypes = []string{"status_change", "decision", "comment", "metric_update", "ownership_change", "stale_warning"}
