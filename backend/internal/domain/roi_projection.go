package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ROIProjection represents financial ROI projections for an experiment
type ROIProjection struct {
	ID                  uuid.UUID       `json:"id"`
	ExperimentID        uuid.UUID       `json:"experiment_id"`
	Costs               json.RawMessage `json:"costs"`
	Benefits            json.RawMessage `json:"benefits"`
	PaybackPeriodMonths *int            `json:"payback_period_months,omitempty"`
	DiscountRate        *float64        `json:"discount_rate,omitempty"`
	NPV                 *float64        `json:"npv,omitempty"`
	Currency            string          `json:"currency"`
	ProjectionDate      *time.Time      `json:"projection_date,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}
