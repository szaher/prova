package domain

import (
	"time"

	"github.com/google/uuid"
)

// RiskCategory represents the type of risk
type RiskCategory string

const (
	RiskCategoryTechnical   RiskCategory = "technical"
	RiskCategoryMarket      RiskCategory = "market"
	RiskCategoryRegulatory  RiskCategory = "regulatory"
	RiskCategoryOperational RiskCategory = "operational"
)

// RiskEntry represents a risk entry for an experiment
type RiskEntry struct {
	ID           uuid.UUID    `json:"id"`
	ExperimentID uuid.UUID    `json:"experiment_id"`
	Category     RiskCategory `json:"category"`
	Description  string       `json:"description"`
	Likelihood   int          `json:"likelihood"`  // 1-5
	Impact       int          `json:"impact"`      // 1-5
	RiskScore    int          `json:"risk_score"`  // likelihood * impact (computed)
	Mitigation   string       `json:"mitigation,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// RiskSummary provides aggregated risk counts
type RiskSummary struct {
	Total    int `json:"total"`
	Critical int `json:"critical"` // risk_score >= 20
	High     int `json:"high"`     // risk_score >= 12
	Medium   int `json:"medium"`   // risk_score >= 6
	Low      int `json:"low"`      // risk_score < 6
}
