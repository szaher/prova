package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WebhookSourceType represents the type of webhook source
type WebhookSourceType string

const (
	WebhookSourceTypeGitHub WebhookSourceType = "github"
	WebhookSourceTypeJira   WebhookSourceType = "jira"
)

// String returns the string representation of WebhookSourceType
func (w WebhookSourceType) String() string {
	return string(w)
}

// IsValid checks if the WebhookSourceType is valid
func (w WebhookSourceType) IsValid() bool {
	switch w {
	case WebhookSourceTypeGitHub, WebhookSourceTypeJira:
		return true
	default:
		return false
	}
}

// WebhookMapping represents a mapping between an experiment and a webhook source
type WebhookMapping struct {
	ID               uuid.UUID         `json:"id"`
	ExperimentID     uuid.UUID         `json:"experiment_id"`
	SourceType       WebhookSourceType `json:"source_type"`
	SourceIdentifier string            `json:"source_identifier"`
	FieldMappings    json.RawMessage   `json:"field_mappings"`
	SecretRef        string            `json:"secret_ref"`
	CreatedBy        string            `json:"created_by"`
	IsActive         bool              `json:"is_active"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}
