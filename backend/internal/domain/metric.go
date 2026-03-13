package domain

import (
	"time"

	"github.com/google/uuid"
)

// Metric represents a metric for an experiment
type Metric struct {
	ID                     uuid.UUID `json:"id"`
	ExperimentID           uuid.UUID `json:"experiment_id"`
	Name                   string    `json:"name"`
	Unit                   string    `json:"unit"`
	BaselineValue          *float64  `json:"baseline_value,omitempty"`
	TargetValue            *float64  `json:"target_value,omitempty"`
	CurrentValue           *float64  `json:"current_value,omitempty"`
	MeasurementDescription *string   `json:"measurement_description,omitempty"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}
