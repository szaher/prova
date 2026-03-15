package domain

import (
	"time"

	"github.com/google/uuid"
)

// MVPFeatureItem represents a feature item in the MVP definition
type MVPFeatureItem struct {
	ID                 uuid.UUID `json:"id"`
	ExperimentID       uuid.UUID `json:"experiment_id"`
	Name               string    `json:"name"`
	Description        string    `json:"description,omitempty"`
	Priority           string    `json:"priority"` // must_have, should_have, nice_to_have
	AcceptanceCriteria string    `json:"acceptance_criteria,omitempty"`
	IsCompleted        bool      `json:"is_completed"`
	IsInScope          bool      `json:"is_in_scope"`
	SortOrder          int       `json:"sort_order"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// MVPSummary represents summary statistics for MVP feature items
type MVPSummary struct {
	Total                int     `json:"total"`
	MustHave             int     `json:"must_have"`
	ShouldHave           int     `json:"should_have"`
	NiceToHave           int     `json:"nice_to_have"`
	Completed            int     `json:"completed"`
	CompletionPercentage float64 `json:"completion_percentage"`
	OutOfScope           int     `json:"out_of_scope"`
}
