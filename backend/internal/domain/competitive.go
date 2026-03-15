package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CompetitiveEntry represents a competitive analysis entry for an experiment
type CompetitiveEntry struct {
	ID             uuid.UUID       `json:"id"`
	ExperimentID   uuid.UUID       `json:"experiment_id"`
	CompetitorName string          `json:"competitor_name"`
	Description    string          `json:"description,omitempty"`
	FeatureScores  json.RawMessage `json:"feature_scores"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
