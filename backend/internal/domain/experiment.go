package domain

import (
	"time"

	"github.com/google/uuid"
)

// ExperimentStatus represents the current state of an experiment
type ExperimentStatus string

const (
	ExperimentStatusProposed     ExperimentStatus = "proposed"
	ExperimentStatusActive       ExperimentStatus = "active"
	ExperimentStatusPaused       ExperimentStatus = "paused"
	ExperimentStatusUnderReview  ExperimentStatus = "under_review"
	ExperimentStatusClosed       ExperimentStatus = "closed"
)

// String returns the string representation of ExperimentStatus
func (s ExperimentStatus) String() string {
	return string(s)
}

// IsValid checks if the ExperimentStatus is valid
func (s ExperimentStatus) IsValid() bool {
	switch s {
	case ExperimentStatusProposed, ExperimentStatusActive, ExperimentStatusPaused,
		ExperimentStatusUnderReview, ExperimentStatusClosed:
		return true
	default:
		return false
	}
}

// ReviewState represents the review state of an experiment
type ReviewState string

const (
	ReviewStateDraft         ReviewState = "draft"
	ReviewStateReadyForReview ReviewState = "ready_for_review"
	ReviewStateReviewed      ReviewState = "reviewed"
)

// String returns the string representation of ReviewState
func (r ReviewState) String() string {
	return string(r)
}

// IsValid checks if the ReviewState is valid
func (r ReviewState) IsValid() bool {
	switch r {
	case ReviewStateDraft, ReviewStateReadyForReview, ReviewStateReviewed:
		return true
	default:
		return false
	}
}

// Experiment represents an experiment in the system
type Experiment struct {
	ID                 uuid.UUID        `json:"id"`
	Title              string           `json:"title"`
	ProblemStatement   string           `json:"problem_statement"`
	Team               string           `json:"team"`
	OwnerID            string           `json:"owner_id"`
	OwnerName          string           `json:"owner_name"`
	Status             ExperimentStatus `json:"status"`
	ReviewState        ReviewState      `json:"review_state"`
	IntendedReviewDate time.Time        `json:"intended_review_date"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
	ClosedAt           *time.Time       `json:"closed_at,omitempty"`
}

// ValidStatusTransitions defines the allowed status transitions
var ValidStatusTransitions = map[ExperimentStatus][]ExperimentStatus{
	ExperimentStatusProposed:    {ExperimentStatusActive},
	ExperimentStatusActive:      {ExperimentStatusUnderReview, ExperimentStatusPaused},
	ExperimentStatusUnderReview: {ExperimentStatusClosed, ExperimentStatusPaused},
	ExperimentStatusPaused:      {ExperimentStatusActive, ExperimentStatusUnderReview},
	ExperimentStatusClosed:      {ExperimentStatusProposed},
}

// ExperimentFilters contains filtering options for listing experiments.
type ExperimentFilters struct {
	Team        *string
	OwnerID     *string
	Status      *string
	ReviewState *string
	Sort        string
	Order       string
	Page        int
	PerPage     int
}

// SimilarExperiment represents an experiment with a similarity score.
type SimilarExperiment struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	SimilarityScore float64   `json:"similarity_score"`
}

// IsValidTransition checks if a status transition is valid
func (e *Experiment) IsValidTransition(newStatus ExperimentStatus) bool {
	allowedTransitions, exists := ValidStatusTransitions[e.Status]
	if !exists {
		return false
	}

	for _, allowed := range allowedTransitions {
		if allowed == newStatus {
			return true
		}
	}

	return false
}
