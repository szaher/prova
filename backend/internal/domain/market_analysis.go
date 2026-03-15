package domain

import (
	"time"

	"github.com/google/uuid"
)

// MarketAnalysis represents TAM/SAM/SOM market sizing for an experiment
type MarketAnalysis struct {
	ID            uuid.UUID  `json:"id"`
	ExperimentID  uuid.UUID  `json:"experiment_id"`
	TAMValue      *float64   `json:"tam_value,omitempty"`
	TAMSource     string     `json:"tam_source,omitempty"`
	TAMConfidence string     `json:"tam_confidence,omitempty"`
	SAMValue      *float64   `json:"sam_value,omitempty"`
	SAMSource     string     `json:"sam_source,omitempty"`
	SAMConfidence string     `json:"sam_confidence,omitempty"`
	SOMValue      *float64   `json:"som_value,omitempty"`
	SOMSource     string     `json:"som_source,omitempty"`
	SOMConfidence string     `json:"som_confidence,omitempty"`
	Currency      string     `json:"currency"`
	AssessedAt    *time.Time `json:"assessed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
