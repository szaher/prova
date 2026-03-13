package domain

import (
	"time"

	"github.com/google/uuid"
)

// ScoreDimension represents a dimension of scoring
type ScoreDimension string

const (
	ScoreDimensionImpact              ScoreDimension = "impact"
	ScoreDimensionFeasibility         ScoreDimension = "feasibility"
	ScoreDimensionEvidenceStrength    ScoreDimension = "evidence_strength"
	ScoreDimensionStrategicAlignment  ScoreDimension = "strategic_alignment"
	ScoreDimensionCostEfficiency      ScoreDimension = "cost_efficiency"
)

// String returns the string representation of ScoreDimension
func (s ScoreDimension) String() string {
	return string(s)
}

// IsValid checks if the ScoreDimension is valid
func (s ScoreDimension) IsValid() bool {
	switch s {
	case ScoreDimensionImpact, ScoreDimensionFeasibility, ScoreDimensionEvidenceStrength,
		ScoreDimensionStrategicAlignment, ScoreDimensionCostEfficiency:
		return true
	default:
		return false
	}
}

// Score represents a multi-dimensional score for an experiment
type Score struct {
	ID                  uuid.UUID `json:"id"`
	ExperimentID        uuid.UUID `json:"experiment_id"`
	Impact              int       `json:"impact"`
	Feasibility         int       `json:"feasibility"`
	EvidenceStrength    int       `json:"evidence_strength"`
	StrategicAlignment  int       `json:"strategic_alignment"`
	CostEfficiency      int       `json:"cost_efficiency"`
	CompositeScore      float64   `json:"composite_score"`
	ScoredBy            string    `json:"scored_by"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// ScoreWeight represents the weight for a score dimension
type ScoreWeight struct {
	ID        uuid.UUID      `json:"id"`
	Dimension ScoreDimension `json:"dimension"`
	Weight    float64        `json:"weight"`
	UpdatedBy string         `json:"updated_by"`
	UpdatedAt time.Time      `json:"updated_at"`
}
