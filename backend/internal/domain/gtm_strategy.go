package domain

import (
	"time"

	"github.com/google/uuid"
)

// GTMStrategy represents the go-to-market strategy for an experiment
type GTMStrategy struct {
	ID                  uuid.UUID  `json:"id"`
	ExperimentID        uuid.UUID  `json:"experiment_id"`
	TargetAudience      string     `json:"target_audience,omitempty"`
	ValueProposition    string     `json:"value_proposition,omitempty"`
	Channels            []string   `json:"channels,omitempty"`
	PricingModel        string     `json:"pricing_model,omitempty"`
	KeyPartnerships     []string   `json:"key_partnerships,omitempty"`
	LaunchTimelineStart *time.Time `json:"launch_timeline_start,omitempty"`
	LaunchTimelineEnd   *time.Time `json:"launch_timeline_end,omitempty"`
	ReadinessLevel      string     `json:"readiness_level"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}
