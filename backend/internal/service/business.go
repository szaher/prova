package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// MarketAnalysisStore defines the interface for market analysis storage
type MarketAnalysisStore interface {
	Upsert(ctx context.Context, ma *domain.MarketAnalysis) error
	GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.MarketAnalysis, error)
}

// GTMStore defines the interface for GTM strategy storage
type GTMStore interface {
	Upsert(ctx context.Context, gtm *domain.GTMStrategy) error
	GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.GTMStrategy, error)
}

// ROIStore defines the interface for ROI projection storage
type ROIStore interface {
	Upsert(ctx context.Context, roi *domain.ROIProjection) error
	GetByExperiment(ctx context.Context, experimentID uuid.UUID) (*domain.ROIProjection, error)
}

// CompetitiveStore defines the interface for competitive entry storage
type CompetitiveStore interface {
	Create(ctx context.Context, entry *domain.CompetitiveEntry) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.CompetitiveEntry, error)
	Update(ctx context.Context, entry *domain.CompetitiveEntry) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// RiskStore defines the interface for risk entry storage
type RiskStore interface {
	Create(ctx context.Context, entry *domain.RiskEntry) error
	ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.RiskEntry, error)
	Update(ctx context.Context, entry *domain.RiskEntry) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// BusinessService provides business analysis operations
type BusinessService struct {
	market      MarketAnalysisStore
	gtm         GTMStore
	roi         ROIStore
	competitive CompetitiveStore
	risk        RiskStore
}

// NewBusinessService creates a new BusinessService
func NewBusinessService(
	market MarketAnalysisStore,
	gtm GTMStore,
	roi ROIStore,
	competitive CompetitiveStore,
	risk RiskStore,
) *BusinessService {
	return &BusinessService{
		market:      market,
		gtm:         gtm,
		roi:         roi,
		competitive: competitive,
		risk:        risk,
	}
}

// Market Analysis operations

// GetMarketAnalysis retrieves market analysis for an experiment
func (s *BusinessService) GetMarketAnalysis(ctx context.Context, experimentID uuid.UUID) (*domain.MarketAnalysis, error) {
	return s.market.GetByExperiment(ctx, experimentID)
}

// UpsertMarketAnalysis creates or updates market analysis
func (s *BusinessService) UpsertMarketAnalysis(ctx context.Context, ma *domain.MarketAnalysis) error {
	return s.market.Upsert(ctx, ma)
}

// GTM Strategy operations

// GetGTMStrategy retrieves GTM strategy for an experiment
func (s *BusinessService) GetGTMStrategy(ctx context.Context, experimentID uuid.UUID) (*domain.GTMStrategy, error) {
	return s.gtm.GetByExperiment(ctx, experimentID)
}

// UpsertGTMStrategy creates or updates GTM strategy
func (s *BusinessService) UpsertGTMStrategy(ctx context.Context, gtm *domain.GTMStrategy) error {
	return s.gtm.Upsert(ctx, gtm)
}

// ROI Projection operations

// GetROIProjection retrieves ROI projection for an experiment
func (s *BusinessService) GetROIProjection(ctx context.Context, experimentID uuid.UUID) (*domain.ROIProjection, error) {
	return s.roi.GetByExperiment(ctx, experimentID)
}

// UpsertROIProjection creates or updates ROI projection
func (s *BusinessService) UpsertROIProjection(ctx context.Context, roi *domain.ROIProjection) error {
	return s.roi.Upsert(ctx, roi)
}

// Competitive Entry operations

// ListCompetitiveEntries retrieves all competitive entries for an experiment
func (s *BusinessService) ListCompetitiveEntries(ctx context.Context, experimentID uuid.UUID) ([]domain.CompetitiveEntry, error) {
	return s.competitive.ListByExperiment(ctx, experimentID)
}

// CreateCompetitiveEntry creates a new competitive entry
func (s *BusinessService) CreateCompetitiveEntry(ctx context.Context, entry *domain.CompetitiveEntry) error {
	return s.competitive.Create(ctx, entry)
}

// UpdateCompetitiveEntry updates an existing competitive entry
func (s *BusinessService) UpdateCompetitiveEntry(ctx context.Context, entry *domain.CompetitiveEntry) error {
	return s.competitive.Update(ctx, entry)
}

// DeleteCompetitiveEntry deletes a competitive entry
func (s *BusinessService) DeleteCompetitiveEntry(ctx context.Context, id uuid.UUID) error {
	return s.competitive.Delete(ctx, id)
}

// Risk Entry operations

// ListRiskEntries retrieves all risk entries for an experiment with summary
func (s *BusinessService) ListRiskEntries(ctx context.Context, experimentID uuid.UUID) ([]domain.RiskEntry, *domain.RiskSummary, error) {
	entries, err := s.risk.ListByExperiment(ctx, experimentID)
	if err != nil {
		return nil, nil, err
	}

	// Compute risk summary
	summary := &domain.RiskSummary{
		Total: len(entries),
	}

	for _, entry := range entries {
		switch {
		case entry.RiskScore >= 20:
			summary.Critical++
		case entry.RiskScore >= 12:
			summary.High++
		case entry.RiskScore >= 6:
			summary.Medium++
		default:
			summary.Low++
		}
	}

	return entries, summary, nil
}

// CreateRiskEntry creates a new risk entry
func (s *BusinessService) CreateRiskEntry(ctx context.Context, entry *domain.RiskEntry) error {
	return s.risk.Create(ctx, entry)
}

// UpdateRiskEntry updates an existing risk entry
func (s *BusinessService) UpdateRiskEntry(ctx context.Context, entry *domain.RiskEntry) error {
	return s.risk.Update(ctx, entry)
}

// DeleteRiskEntry deletes a risk entry
func (s *BusinessService) DeleteRiskEntry(ctx context.Context, id uuid.UUID) error {
	return s.risk.Delete(ctx, id)
}
