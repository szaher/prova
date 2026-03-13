package domain

import (
	"time"

	"github.com/google/uuid"
)

// Hypothesis represents a hypothesis for an experiment
type Hypothesis struct {
	ID              uuid.UUID `json:"id"`
	ExperimentID    uuid.UUID `json:"experiment_id"`
	Statement       string    `json:"statement"`
	SuccessCriteria string    `json:"success_criteria"`
	FailureCriteria string    `json:"failure_criteria"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
