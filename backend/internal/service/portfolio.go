package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

const staleDays = 30

// PortfolioKPIs holds aggregated portfolio metrics.
type PortfolioKPIs struct {
	TotalExperiments         int                    `json:"total_experiments"`
	ActiveExperiments        int                    `json:"active_experiments"`
	ExperimentsMissingBaseline int                  `json:"experiments_missing_baseline"`
	ExperimentsMissingOwner  int                    `json:"experiments_missing_owner"`
	TotalRecordedSpend       float64                `json:"total_recorded_spend"`
	SpendCurrency            string                 `json:"spend_currency"`
	DecisionBreakdown        map[string]int         `json:"decision_breakdown"`
	MedianCycleTimeDays      *int                   `json:"median_cycle_time_days"`
	StaleExperiments         int                    `json:"stale_experiments"`
	IncompleteExperiments    int                    `json:"incomplete_experiments"`
}

// PortfolioExperimentItem is a summary item for the portfolio view.
type PortfolioExperimentItem struct {
	ID             uuid.UUID `json:"id"`
	Title          string    `json:"title"`
	OwnerName      string    `json:"owner_name"`
	Team           string    `json:"team"`
	Status         string    `json:"status"`
	CompositeScore *float64  `json:"composite_score"`
	TotalSpend     float64   `json:"total_spend"`
	LatestDecision *string   `json:"latest_decision"`
	IsStale        bool      `json:"is_stale"`
	IsIncomplete   bool      `json:"is_incomplete"`
	Flags          []string  `json:"flags"`
}

// PortfolioSummary is the full portfolio summary response.
type PortfolioSummary struct {
	GeneratedAt time.Time                 `json:"generated_at"`
	KPIs        PortfolioKPIs             `json:"kpis"`
	Experiments []PortfolioExperimentItem `json:"experiments"`
}

// SpendStore defines the persistence interface for spend records.
type SpendStore interface {
	Create(ctx context.Context, record *domain.SpendRecord) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.SpendRecord, error)
	TotalByExperiment(ctx context.Context, experimentID uuid.UUID) (float64, error)
}

// DecisionStore defines the persistence interface for decisions.
type DecisionStore interface {
	Create(ctx context.Context, d *domain.Decision) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.Decision, error)
}

// ArtifactStore defines the persistence interface for artifacts.
type ArtifactStore interface {
	Create(ctx context.Context, a *domain.Artifact) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.Artifact, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// ScoreStore defines the persistence interface for scores.
type ScoreStore interface {
	Upsert(ctx context.Context, s *domain.Score) error
	GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.Score, error)
}

// PortfolioService handles portfolio aggregation and KPI computation.
type PortfolioService struct {
	experiments ExperimentStore
	hypotheses  HypothesisStore
	metrics     MetricStore
	spend       SpendStore
	decisions   DecisionStore
	artifacts   ArtifactStore
	scores      ScoreStore
}

// NewPortfolioService creates a new portfolio service.
func NewPortfolioService(
	experiments ExperimentStore,
	hypotheses HypothesisStore,
	metrics MetricStore,
	spend SpendStore,
	decisions DecisionStore,
	artifacts ArtifactStore,
	scores ScoreStore,
) *PortfolioService {
	return &PortfolioService{
		experiments: experiments,
		hypotheses:  hypotheses,
		metrics:     metrics,
		spend:       spend,
		decisions:   decisions,
		artifacts:   artifacts,
		scores:      scores,
	}
}

// GetSummary computes the full portfolio summary with KPIs.
func (s *PortfolioService) GetSummary(ctx context.Context) (*PortfolioSummary, error) {
	// Fetch all experiments
	allExps, _, err := s.experiments.List(ctx, domain.ExperimentFilters{
		Page:    1,
		PerPage: 200,
		Sort:    "updated_at",
		Order:   "desc",
	})
	if err != nil {
		return nil, err
	}

	now := time.Now()
	staleThreshold := now.AddDate(0, 0, -staleDays)

	kpis := PortfolioKPIs{
		SpendCurrency: "USD",
		DecisionBreakdown: map[string]int{
			"stop":        0,
			"continue":    0,
			"standardize": 0,
			"productize":  0,
			"pending":     0,
		},
	}

	items := make([]PortfolioExperimentItem, 0, len(allExps))

	for _, exp := range allExps {
		kpis.TotalExperiments++

		if exp.Status == domain.ExperimentStatusActive {
			kpis.ActiveExperiments++
		}

		// Check metrics for baseline
		metrics, _ := s.metrics.ListByExperiment(ctx, exp.ID)
		hasBaseline := false
		hasTarget := false
		hasCurrent := false
		for _, m := range metrics {
			if m.BaselineValue != nil {
				hasBaseline = true
			}
			if m.TargetValue != nil {
				hasTarget = true
			}
			if m.CurrentValue != nil {
				hasCurrent = true
			}
		}
		if !hasBaseline {
			kpis.ExperimentsMissingBaseline++
		}

		// Check owner
		if exp.OwnerID == "" {
			kpis.ExperimentsMissingOwner++
		}

		// Total spend
		total, _ := s.spend.TotalByExperiment(ctx, exp.ID)
		kpis.TotalRecordedSpend += total

		// Latest decision
		decisions, _ := s.decisions.ListByExperiment(ctx, exp.ID)
		var latestDecision *string
		if len(decisions) > 0 {
			d := string(decisions[0].DecisionType)
			latestDecision = &d
			kpis.DecisionBreakdown[d]++
		} else {
			kpis.DecisionBreakdown["pending"]++
		}

		// Check hypothesis
		hypothesis, _ := s.hypotheses.GetByExperimentID(ctx, exp.ID)
		hasHypothesis := hypothesis != nil

		// Check artifacts
		artifacts, _ := s.artifacts.ListByExperiment(ctx, exp.ID)
		hasArtifacts := len(artifacts) > 0

		// Composite score
		var compositeScore *float64
		score, _ := s.scores.GetByExperiment(ctx, exp.ID)
		if score != nil {
			compositeScore = &score.CompositeScore
		}

		// Stale detection
		isStale := exp.UpdatedAt.Before(staleThreshold) && exp.Status != domain.ExperimentStatusClosed

		// Incomplete detection
		isIncomplete := !hasHypothesis || !hasBaseline || !hasTarget || exp.OwnerID == ""

		if isStale {
			kpis.StaleExperiments++
		}
		if isIncomplete {
			kpis.IncompleteExperiments++
		}

		// Flags
		var flags []string
		if !hasBaseline {
			flags = append(flags, "missing_baseline")
		}
		if exp.OwnerID == "" {
			flags = append(flags, "missing_owner")
		}
		if !hasHypothesis {
			flags = append(flags, "missing_hypothesis")
		}
		if isStale {
			flags = append(flags, "stale")
		}

		items = append(items, PortfolioExperimentItem{
			ID:             exp.ID,
			Title:          exp.Title,
			OwnerName:      exp.OwnerName,
			Team:           exp.Team,
			Status:         string(exp.Status),
			CompositeScore: compositeScore,
			TotalSpend:     total,
			LatestDecision: latestDecision,
			IsStale:        isStale,
			IsIncomplete:   isIncomplete,
			Flags:          flags,
		})

		_ = hasCurrent
		_ = hasArtifacts
	}

	return &PortfolioSummary{
		GeneratedAt: now,
		KPIs:        kpis,
		Experiments: items,
	}, nil
}
