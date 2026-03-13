package domain

import (
	"time"

	"github.com/google/uuid"
)

// SpendRecord represents a spend record for an experiment
type SpendRecord struct {
	ID           uuid.UUID  `json:"id"`
	ExperimentID uuid.UUID  `json:"experiment_id"`
	Amount       float64    `json:"amount"`
	Currency     string     `json:"currency"`
	Description  *string    `json:"description,omitempty"`
	RecordedDate time.Time  `json:"recorded_date"`
	RecordedBy   string     `json:"recorded_by"`
	CreatedAt    time.Time  `json:"created_at"`
}
