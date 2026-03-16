package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ActivityEventType represents the type of activity event
type ActivityEventType string

const (
	ActivityEventExperimentCreated  ActivityEventType = "experiment_created"
	ActivityEventStatusChanged     ActivityEventType = "status_changed"
	ActivityEventDecisionRecorded  ActivityEventType = "decision_recorded"
	ActivityEventSpendAdded        ActivityEventType = "spend_added"
	ActivityEventArtifactAdded     ActivityEventType = "artifact_added"
	ActivityEventOwnerChanged      ActivityEventType = "owner_changed"
	ActivityEventIdeaSubmitted     ActivityEventType = "idea_submitted"
	ActivityEventIdeaStageTransition ActivityEventType = "idea_stage_transition"
	ActivityEventIdeaVoteMilestone ActivityEventType = "idea_vote_milestone"
	ActivityEventMetricUpdated     ActivityEventType = "metric_updated"
)

func (t ActivityEventType) String() string {
	return string(t)
}

func (t ActivityEventType) IsValid() bool {
	switch t {
	case ActivityEventExperimentCreated, ActivityEventStatusChanged, ActivityEventDecisionRecorded,
		ActivityEventSpendAdded, ActivityEventArtifactAdded, ActivityEventOwnerChanged,
		ActivityEventIdeaSubmitted, ActivityEventIdeaStageTransition, ActivityEventIdeaVoteMilestone,
		ActivityEventMetricUpdated:
		return true
	default:
		return false
	}
}

// ActivityEntityType represents the entity type for an activity event
type ActivityEntityType string

const (
	ActivityEntityExperiment ActivityEntityType = "experiment"
	ActivityEntityIdea       ActivityEntityType = "idea"
)

// ActivityEvent represents a persisted activity event in the portfolio timeline
type ActivityEvent struct {
	ID          uuid.UUID         `json:"id"`
	EventType   ActivityEventType `json:"event_type"`
	EntityType  ActivityEntityType `json:"entity_type"`
	EntityID    uuid.UUID         `json:"entity_id"`
	EntityTitle string            `json:"entity_title"`
	ActorID     string            `json:"actor_id"`
	ActorName   string            `json:"actor_name"`
	Summary     string            `json:"summary"`
	Metadata    json.RawMessage   `json:"metadata"`
	CreatedAt   time.Time         `json:"created_at"`
}

// ActivityEventFilters holds query parameters for listing activity events
type ActivityEventFilters struct {
	EventType  *string
	EntityType *string
	From       *time.Time
	To         *time.Time
	Page       int
	PerPage    int
}

// ActivityEventListResponse is the API response for paginated activity events
type ActivityEventListResponse struct {
	Events  []ActivityEvent `json:"events"`
	Page    int             `json:"page"`
	PerPage int             `json:"per_page"`
	Total   int             `json:"total"`
}

// LifecycleSegment represents a period when an experiment was in a particular status
type LifecycleSegment struct {
	Status    string     `json:"status"`
	StartedAt time.Time  `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
}

// LifecycleExperiment represents an experiment with its lifecycle segments for Gantt rendering
type LifecycleExperiment struct {
	ID              uuid.UUID          `json:"id"`
	Title           string             `json:"title"`
	OwnerName       string             `json:"owner_name"`
	Team            string             `json:"team"`
	Status          string             `json:"status"`
	CreatedAt       time.Time          `json:"created_at"`
	DecidedAt       *time.Time         `json:"decided_at"`
	DecisionOutcome *string            `json:"decision_outcome"`
	DurationDays    int                `json:"duration_days"`
	Segments        []LifecycleSegment `json:"segments"`
}

// LifecycleResponse is the API response for the lifecycle timeline
type LifecycleResponse struct {
	Experiments []LifecycleExperiment `json:"experiments"`
	Total       int                   `json:"total"`
}

// LifecycleFilters holds query parameters for lifecycle timeline
type LifecycleFilters struct {
	Status *string
	Team   *string
	Sort   string
	Order  string
}

// StageDwell represents an idea's time in a particular pipeline stage
type StageDwell struct {
	Stage     string     `json:"stage"`
	EnteredAt time.Time  `json:"entered_at"`
	ExitedAt  *time.Time `json:"exited_at"`
	DwellDays int        `json:"dwell_days"`
	IsStalled bool       `json:"is_stalled"`
}

// PipelineIdea represents an idea with its stage progression for the pipeline timeline
type PipelineIdea struct {
	ID                    uuid.UUID    `json:"id"`
	Title                 string       `json:"title"`
	CategoryName          string       `json:"category_name"`
	CurrentStage          string       `json:"current_stage"`
	IsLeadershipSponsored bool         `json:"is_leadership_sponsored"`
	CreatedAt             time.Time    `json:"created_at"`
	Stages                []StageDwell `json:"stages"`
}

// PipelineAggregate holds aggregate statistics for the pipeline timeline
type PipelineAggregate struct {
	AvgDwellDays          map[string]float64 `json:"avg_dwell_days"`
	CountPerStage         map[string]int     `json:"count_per_stage"`
	ThroughputP4Last90Days int               `json:"throughput_p4_last_90_days"`
}

// PipelineResponse is the API response for the pipeline timeline
type PipelineResponse struct {
	Ideas     []PipelineIdea    `json:"ideas"`
	Aggregate PipelineAggregate `json:"aggregate"`
	Total     int               `json:"total"`
}

// PipelineFilters holds query parameters for pipeline timeline
type PipelineFilters struct {
	CategoryID      *uuid.UUID
	IncludeArchived bool
}
