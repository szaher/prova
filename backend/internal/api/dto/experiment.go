package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// CreateExperimentRequest is the request body for creating an experiment.
type CreateExperimentRequest struct {
	Title              string              `json:"title"`
	ProblemStatement   string              `json:"problem_statement"`
	Team               string              `json:"team"`
	Hypothesis         *HypothesisRequest  `json:"hypothesis"`
	IntendedReviewDate *string             `json:"intended_review_date,omitempty"`
	Metrics            []CreateMetricInput `json:"metrics,omitempty"`
}

// HypothesisRequest is the nested hypothesis in experiment creation.
type HypothesisRequest struct {
	Statement       string `json:"statement"`
	SuccessCriteria string `json:"success_criteria"`
	FailureCriteria string `json:"failure_criteria"`
}

// CreateMetricInput is a metric included in experiment creation.
type CreateMetricInput struct {
	Name                   string   `json:"name"`
	Unit                   string   `json:"unit"`
	BaselineValue          *float64 `json:"baseline_value,omitempty"`
	TargetValue            *float64 `json:"target_value,omitempty"`
	CurrentValue           *float64 `json:"current_value,omitempty"`
	MeasurementDescription *string  `json:"measurement_description,omitempty"`
}

// Validate checks the create experiment request.
func (r *CreateExperimentRequest) Validate() []string {
	var errs []string
	if r.Title == "" {
		errs = append(errs, "title is required")
	}
	if len(r.Title) > 255 {
		errs = append(errs, "title must be 255 characters or less")
	}
	if r.ProblemStatement == "" {
		errs = append(errs, "problem_statement is required")
	}
	if r.Team == "" {
		errs = append(errs, "team is required")
	}
	if r.Hypothesis != nil {
		if r.Hypothesis.Statement == "" {
			errs = append(errs, "hypothesis.statement is required")
		}
		if r.Hypothesis.SuccessCriteria == "" {
			errs = append(errs, "hypothesis.success_criteria is required")
		}
		if r.Hypothesis.FailureCriteria == "" {
			errs = append(errs, "hypothesis.failure_criteria is required")
		}
	}
	return errs
}

// ToDomain converts the request to domain types.
func (r *CreateExperimentRequest) ToDomain(ownerID, ownerName string) (*domain.Experiment, *domain.Hypothesis, []domain.Metric) {
	exp := &domain.Experiment{
		Title:            r.Title,
		ProblemStatement: r.ProblemStatement,
		Team:             r.Team,
		OwnerID:          ownerID,
		OwnerName:        ownerName,
	}

	if r.IntendedReviewDate != nil {
		if t, err := time.Parse("2006-01-02", *r.IntendedReviewDate); err == nil {
			exp.IntendedReviewDate = t
		}
	}

	var hypothesis *domain.Hypothesis
	if r.Hypothesis != nil {
		hypothesis = &domain.Hypothesis{
			Statement:       r.Hypothesis.Statement,
			SuccessCriteria: r.Hypothesis.SuccessCriteria,
			FailureCriteria: r.Hypothesis.FailureCriteria,
		}
	}

	var metrics []domain.Metric
	for _, m := range r.Metrics {
		metrics = append(metrics, domain.Metric{
			Name:                   m.Name,
			Unit:                   m.Unit,
			BaselineValue:          m.BaselineValue,
			TargetValue:            m.TargetValue,
			CurrentValue:           m.CurrentValue,
			MeasurementDescription: m.MeasurementDescription,
		})
	}

	return exp, hypothesis, metrics
}

// UpdateExperimentRequest is the request body for patching an experiment.
type UpdateExperimentRequest struct {
	Title              *string `json:"title,omitempty"`
	ProblemStatement   *string `json:"problem_statement,omitempty"`
	Team               *string `json:"team,omitempty"`
	OwnerID            *string `json:"owner_id,omitempty"`
	Status             *string `json:"status,omitempty"`
	ReviewState        *string `json:"review_state,omitempty"`
	IntendedReviewDate *string `json:"intended_review_date,omitempty"`
	ReopenRationale    *string `json:"reopen_rationale,omitempty"`
}

// ExperimentResponse is the API response for an experiment.
type ExperimentResponse struct {
	ID                 uuid.UUID              `json:"id"`
	Title              string                 `json:"title"`
	ProblemStatement   string                 `json:"problem_statement"`
	Team               string                 `json:"team"`
	OwnerID            string                 `json:"owner_id"`
	OwnerName          string                 `json:"owner_name"`
	Status             string                 `json:"status"`
	ReviewState        string                 `json:"review_state"`
	IntendedReviewDate string                 `json:"intended_review_date"`
	Hypothesis         *HypothesisResponse    `json:"hypothesis,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
	ClosedAt           *time.Time             `json:"closed_at,omitempty"`
}

// HypothesisResponse is the API response for a hypothesis.
type HypothesisResponse struct {
	ID              uuid.UUID `json:"id"`
	Statement       string    `json:"statement"`
	SuccessCriteria string    `json:"success_criteria"`
	FailureCriteria string    `json:"failure_criteria"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// FromExperiment converts a domain experiment to a response.
func FromExperiment(exp *domain.Experiment, hypothesis *domain.Hypothesis) ExperimentResponse {
	resp := ExperimentResponse{
		ID:                 exp.ID,
		Title:              exp.Title,
		ProblemStatement:   exp.ProblemStatement,
		Team:               exp.Team,
		OwnerID:            exp.OwnerID,
		OwnerName:          exp.OwnerName,
		Status:             string(exp.Status),
		ReviewState:        string(exp.ReviewState),
		IntendedReviewDate: exp.IntendedReviewDate.Format("2006-01-02"),
		CreatedAt:          exp.CreatedAt,
		UpdatedAt:          exp.UpdatedAt,
		ClosedAt:           exp.ClosedAt,
	}

	if hypothesis != nil {
		resp.Hypothesis = &HypothesisResponse{
			ID:              hypothesis.ID,
			Statement:       hypothesis.Statement,
			SuccessCriteria: hypothesis.SuccessCriteria,
			FailureCriteria: hypothesis.FailureCriteria,
			CreatedAt:       hypothesis.CreatedAt,
			UpdatedAt:       hypothesis.UpdatedAt,
		}
	}

	return resp
}

// ExperimentDetailResponse is the full experiment detail including all sub-resources.
type ExperimentDetailResponse struct {
	ExperimentResponse
	Metrics      []domain.Metric       `json:"metrics"`
	SpendRecords []domain.SpendRecord  `json:"spend_records"`
	Artifacts    []domain.Artifact     `json:"artifacts"`
	Decisions    []domain.Decision     `json:"decisions"`
	Score        *domain.Score         `json:"score"`
	History      []domain.HistoryEntry `json:"history"`
}

// ExperimentListResponse is the paginated list response.
type ExperimentListResponse struct {
	Experiments []ExperimentListItem `json:"experiments"`
	Total       int                  `json:"total"`
	Page        int                  `json:"page"`
	PerPage     int                  `json:"per_page"`
}

// ExperimentListItem is a summary item in the portfolio list.
type ExperimentListItem struct {
	ID                   uuid.UUID            `json:"id"`
	Title                string               `json:"title"`
	OwnerName            string               `json:"owner_name"`
	Team                 string               `json:"team"`
	Status               string               `json:"status"`
	ReviewState          string               `json:"review_state"`
	CompositeScore       *float64             `json:"composite_score"`
	TotalSpend           float64              `json:"total_spend"`
	EvidenceCompleteness EvidenceCompleteness `json:"evidence_completeness"`
	LatestDecision       *string              `json:"latest_decision"`
	IsStale              bool                 `json:"is_stale"`
	IsIncomplete         bool                 `json:"is_incomplete"`
	UpdatedAt            time.Time            `json:"updated_at"`
}

// EvidenceCompleteness tracks completeness of experiment evidence.
type EvidenceCompleteness struct {
	HasHypothesis     bool `json:"has_hypothesis"`
	HasBaselineMetric bool `json:"has_baseline_metric"`
	HasTargetMetric   bool `json:"has_target_metric"`
	HasCurrentMetric  bool `json:"has_current_metric"`
	HasArtifacts      bool `json:"has_artifacts"`
	HasDecision       bool `json:"has_decision"`
}

// DuplicateCheckResponse is the response for duplicate detection.
type DuplicateCheckResponse struct {
	SimilarExperiments []SimilarExperimentItem `json:"similar_experiments"`
}

// SimilarExperimentItem represents a potential duplicate.
type SimilarExperimentItem struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	SimilarityScore float64   `json:"similarity_score"`
}
