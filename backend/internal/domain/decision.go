package domain

import (
	"time"

	"github.com/google/uuid"
)

// DecisionType represents the type of decision made for an experiment
type DecisionType string

const (
	DecisionTypeStop        DecisionType = "stop"
	DecisionTypeContinue    DecisionType = "continue"
	DecisionTypeStandardize DecisionType = "standardize"
	DecisionTypeProductize  DecisionType = "productize"
)

// String returns the string representation of DecisionType
func (d DecisionType) String() string {
	return string(d)
}

// IsValid checks if the DecisionType is valid
func (d DecisionType) IsValid() bool {
	switch d {
	case DecisionTypeStop, DecisionTypeContinue, DecisionTypeStandardize, DecisionTypeProductize:
		return true
	default:
		return false
	}
}

// Decision represents a decision made for an experiment
type Decision struct {
	ID           uuid.UUID    `json:"id"`
	ExperimentID uuid.UUID    `json:"experiment_id"`
	DecisionType DecisionType `json:"decision_type"`
	Rationale    string       `json:"rationale"`
	ReviewerID   string       `json:"reviewer_id"`
	ReviewerName string       `json:"reviewer_name"`
	CreatedAt    time.Time    `json:"created_at"`
}
