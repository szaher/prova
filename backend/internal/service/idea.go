package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

var (
	ErrIdeaNotFound       = errors.New("idea not found")
	ErrIdeaNotInP1        = errors.New("idea can only be edited in P1 stage")
	ErrIdeaNotAuthorized  = errors.New("not authorized to perform this action on this idea")
	ErrIdeaAlreadyAtP4    = errors.New("idea is already at the final pipeline stage")
	ErrInvalidTargetStage = errors.New("invalid target stage")
	ErrMissingIdeaFields  = errors.New("title and problem description are required")
	ErrRationaleRequired  = errors.New("rationale is required for stage transitions")
)

// IdeaStore defines persistence for ideas.
type IdeaStore interface {
	Create(ctx context.Context, idea *domain.Idea) error
	GetByID(ctx context.Context, id uuid.UUID, requestingUserID string) (*domain.Idea, error)
	Update(ctx context.Context, idea *domain.Idea) error
	List(ctx context.Context, filters domain.IdeaListFilters, requestingUserID string) ([]domain.Idea, int, error)
	Archive(ctx context.Context, id uuid.UUID) error
	FindSimilar(ctx context.Context, title, problemDescription string, threshold float64) ([]domain.SimilarIdea, error)
}

// IdeaVoteStore defines persistence for votes.
type IdeaVoteStore interface {
	ToggleVote(ctx context.Context, ideaID uuid.UUID, voterID string) (voted bool, newCount int, err error)
}

// IdeaCategoryStore defines persistence for categories.
type IdeaCategoryStore interface {
	List(ctx context.Context) ([]domain.IdeaCategory, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.IdeaCategory, error)
	Create(ctx context.Context, category *domain.IdeaCategory) error
	Update(ctx context.Context, category *domain.IdeaCategory) error
}

// IdeaStageTransitionStore defines persistence for stage transitions.
type IdeaStageTransitionStore interface {
	Create(ctx context.Context, transition *domain.IdeaStageTransition) error
	ListByIdea(ctx context.Context, ideaID uuid.UUID) ([]domain.IdeaStageTransition, error)
}

// IdeaCommentStore defines persistence for idea comments.
type IdeaCommentStore interface {
	Create(ctx context.Context, comment *domain.IdeaComment) error
	ListByIdea(ctx context.Context, ideaID uuid.UUID, page, perPage int) ([]domain.IdeaComment, int, error)
	SoftDelete(ctx context.Context, commentID uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.IdeaComment, error)
}

// ExperimentCreator is the subset of ExperimentService needed for P1→P2 linking.
type ExperimentCreator interface {
	CreateExperiment(ctx context.Context, exp *domain.Experiment, hypothesis *domain.Hypothesis, initialMetrics []domain.Metric) error
}

// IdeaService handles idea business logic.
type IdeaService struct {
	ideas          IdeaStore
	votes          IdeaVoteStore
	categories     IdeaCategoryStore
	transitions    IdeaStageTransitionStore
	comments       IdeaCommentStore
	experiments    ExperimentCreator
	activityWriter *ActivityWriter
}

// SetActivityWriter sets the optional activity writer for timeline events.
func (s *IdeaService) SetActivityWriter(w *ActivityWriter) {
	s.activityWriter = w
}

// NewIdeaService creates a new idea service.
func NewIdeaService(
	ideas IdeaStore,
	votes IdeaVoteStore,
	categories IdeaCategoryStore,
	transitions IdeaStageTransitionStore,
	comments IdeaCommentStore,
	experiments ExperimentCreator,
) *IdeaService {
	return &IdeaService{
		ideas:       ideas,
		votes:       votes,
		categories:  categories,
		transitions: transitions,
		comments:    comments,
		experiments: experiments,
	}
}

// Create creates a new idea with validation.
func (s *IdeaService) Create(ctx context.Context, title, problemDescription, proposedApproach, expectedImpact string, categoryID uuid.UUID, submitterID, submitterName string) (*domain.Idea, error) {
	if title == "" || problemDescription == "" {
		return nil, ErrMissingIdeaFields
	}
	if len(title) > 255 {
		return nil, fmt.Errorf("title exceeds maximum length of 255 characters")
	}

	// Verify category exists
	if _, err := s.categories.GetByID(ctx, categoryID); err != nil {
		return nil, fmt.Errorf("invalid category: %w", err)
	}

	idea := &domain.Idea{
		ID:                 uuid.New(),
		Title:              title,
		ProblemDescription: problemDescription,
		ProposedApproach:   proposedApproach,
		ExpectedImpact:     expectedImpact,
		CategoryID:         categoryID,
		PipelineStage:      domain.PipelineStageP1Ideation,
		Status:             domain.IdeaStatusSubmitted,
		SubmitterID:        submitterID,
		SubmitterName:      submitterName,
		VoteCount:          0,
	}

	if err := s.ideas.Create(ctx, idea); err != nil {
		return nil, fmt.Errorf("failed to create idea: %w", err)
	}

	// Record activity event
	if s.activityWriter != nil {
		s.activityWriter.RecordIdeaSubmitted(ctx, idea, submitterName)
	}

	return idea, nil
}

// Get retrieves an idea by ID with requesting user context.
func (s *IdeaService) Get(ctx context.Context, id uuid.UUID, requestingUserID string) (*domain.Idea, error) {
	idea, err := s.ideas.GetByID(ctx, id, requestingUserID)
	if err != nil {
		return nil, err
	}
	return idea, nil
}

// List returns ideas with filtering, sorting, and pagination.
func (s *IdeaService) List(ctx context.Context, filters domain.IdeaListFilters, requestingUserID string) ([]domain.Idea, int, error) {
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PerPage < 1 || filters.PerPage > 100 {
		filters.PerPage = 20
	}
	if filters.Sort == "" {
		filters.Sort = "created_at"
	}
	if filters.Order == "" {
		filters.Order = "desc"
	}

	return s.ideas.List(ctx, filters, requestingUserID)
}

// Update edits an idea (only in P1, by submitter/editor/admin).
func (s *IdeaService) Update(ctx context.Context, id uuid.UUID, title, problemDescription, proposedApproach, expectedImpact *string, categoryID *uuid.UUID, callerID string, callerRole string) (*domain.Idea, error) {
	idea, err := s.ideas.GetByID(ctx, id, callerID)
	if err != nil {
		return nil, err
	}

	if idea.PipelineStage != domain.PipelineStageP1Ideation {
		return nil, ErrIdeaNotInP1
	}

	if idea.SubmitterID != callerID && callerRole != "admin" && callerRole != "editor" {
		return nil, ErrIdeaNotAuthorized
	}

	if title != nil {
		if *title == "" {
			return nil, ErrMissingIdeaFields
		}
		if len(*title) > 255 {
			return nil, fmt.Errorf("title exceeds maximum length of 255 characters")
		}
		idea.Title = *title
	}
	if problemDescription != nil {
		if *problemDescription == "" {
			return nil, ErrMissingIdeaFields
		}
		idea.ProblemDescription = *problemDescription
	}
	if proposedApproach != nil {
		idea.ProposedApproach = *proposedApproach
	}
	if expectedImpact != nil {
		idea.ExpectedImpact = *expectedImpact
	}
	if categoryID != nil {
		if _, err := s.categories.GetByID(ctx, *categoryID); err != nil {
			return nil, fmt.Errorf("invalid category: %w", err)
		}
		idea.CategoryID = *categoryID
	}

	if err := s.ideas.Update(ctx, idea); err != nil {
		return nil, fmt.Errorf("failed to update idea: %w", err)
	}

	return idea, nil
}

// Archive soft-deletes an idea (submitter/editor/admin).
func (s *IdeaService) Archive(ctx context.Context, id uuid.UUID, callerID, callerRole string) error {
	idea, err := s.ideas.GetByID(ctx, id, callerID)
	if err != nil {
		return err
	}

	if idea.SubmitterID != callerID && callerRole != "admin" && callerRole != "editor" {
		return ErrIdeaNotAuthorized
	}

	return s.ideas.Archive(ctx, id)
}

// CheckDuplicates finds ideas similar to the given title and description.
func (s *IdeaService) CheckDuplicates(ctx context.Context, title, problemDescription string) ([]domain.SimilarIdea, error) {
	return s.ideas.FindSimilar(ctx, title, problemDescription, 0.3)
}

// ToggleVote toggles a vote on an idea.
func (s *IdeaService) ToggleVote(ctx context.Context, ideaID uuid.UUID, voterID string) (bool, int, error) {
	return s.votes.ToggleVote(ctx, ideaID, voterID)
}

// AdvanceStage advances an idea to the next pipeline stage.
func (s *IdeaService) AdvanceStage(ctx context.Context, ideaID uuid.UUID, rationale, actorID, actorName, actorRole string) (*domain.Idea, error) {
	if rationale == "" {
		return nil, ErrRationaleRequired
	}
	if actorRole != "admin" && actorRole != "editor" {
		return nil, ErrIdeaNotAuthorized
	}

	idea, err := s.ideas.GetByID(ctx, ideaID, actorID)
	if err != nil {
		return nil, err
	}

	nextStage, ok := idea.PipelineStage.NextStage()
	if !ok {
		return nil, ErrIdeaAlreadyAtP4
	}

	fromStage := idea.PipelineStage

	// If advancing from P1 to P2, create experiment
	if fromStage == domain.PipelineStageP1Ideation && nextStage == domain.PipelineStageP2Hypothesis {
		exp := &domain.Experiment{
			ID:                 uuid.New(),
			Title:              idea.Title,
			ProblemStatement:   idea.ProblemDescription,
			Team:               "Ideation Pipeline",
			OwnerID:            idea.SubmitterID,
			OwnerName:          idea.SubmitterName,
			Status:             domain.ExperimentStatusProposed,
			ReviewState:        domain.ReviewStateDraft,
			IntendedReviewDate: time.Now().AddDate(0, 0, 30),
		}
		hyp := &domain.Hypothesis{
			ID:              uuid.New(),
			ExperimentID:    exp.ID,
			Statement:       fmt.Sprintf("Based on the idea: %s", idea.Title),
			SuccessCriteria: "To be defined",
			FailureCriteria: "To be defined",
		}

		if err := s.experiments.CreateExperiment(ctx, exp, hyp, nil); err != nil {
			return nil, fmt.Errorf("failed to create experiment for idea: %w", err)
		}
		idea.ExperimentID = &exp.ID
	}

	idea.PipelineStage = nextStage
	if idea.Status == domain.IdeaStatusSubmitted {
		idea.Status = domain.IdeaStatusInProgress
	}

	if err := s.ideas.Update(ctx, idea); err != nil {
		return nil, fmt.Errorf("failed to update idea stage: %w", err)
	}

	transition := &domain.IdeaStageTransition{
		ID:          uuid.New(),
		IdeaID:      ideaID,
		FromStage:   fromStage,
		ToStage:     nextStage,
		Rationale:   rationale,
		ActorID:     actorID,
		ActorName:   actorName,
		IsFastTrack: false,
	}
	if err := s.transitions.Create(ctx, transition); err != nil {
		// Non-critical: log but don't fail
		_ = err
	}

	// Record activity event
	if s.activityWriter != nil {
		s.activityWriter.RecordIdeaStageTransition(ctx, ideaID, idea.Title, string(fromStage), string(nextStage), actorID, actorName)
	}

	return s.ideas.GetByID(ctx, ideaID, actorID)
}

// RegressStage returns an idea to a previous pipeline stage.
func (s *IdeaService) RegressStage(ctx context.Context, ideaID uuid.UUID, targetStage domain.PipelineStage, rationale, actorID, actorName, actorRole string) (*domain.Idea, error) {
	if rationale == "" {
		return nil, ErrRationaleRequired
	}
	if actorRole != "admin" && actorRole != "editor" {
		return nil, ErrIdeaNotAuthorized
	}
	if !targetStage.IsValid() {
		return nil, ErrInvalidTargetStage
	}

	idea, err := s.ideas.GetByID(ctx, ideaID, actorID)
	if err != nil {
		return nil, err
	}

	if !targetStage.IsBefore(idea.PipelineStage) {
		return nil, ErrInvalidTargetStage
	}

	fromStage := idea.PipelineStage
	idea.PipelineStage = targetStage

	if err := s.ideas.Update(ctx, idea); err != nil {
		return nil, fmt.Errorf("failed to regress idea stage: %w", err)
	}

	transition := &domain.IdeaStageTransition{
		ID:          uuid.New(),
		IdeaID:      ideaID,
		FromStage:   fromStage,
		ToStage:     targetStage,
		Rationale:   rationale,
		ActorID:     actorID,
		ActorName:   actorName,
		IsFastTrack: false,
	}
	if err := s.transitions.Create(ctx, transition); err != nil {
		_ = err
	}

	// Record activity event
	if s.activityWriter != nil {
		s.activityWriter.RecordIdeaStageTransition(ctx, ideaID, idea.Title, string(fromStage), string(targetStage), actorID, actorName)
	}

	return s.ideas.GetByID(ctx, ideaID, actorID)
}

// FastTrack advances an idea directly to a target stage (admin only).
func (s *IdeaService) FastTrack(ctx context.Context, ideaID uuid.UUID, targetStage domain.PipelineStage, rationale, actorID, actorName string) (*domain.Idea, error) {
	if rationale == "" {
		return nil, ErrRationaleRequired
	}
	if !targetStage.IsValid() || targetStage == domain.PipelineStageP1Ideation {
		return nil, ErrInvalidTargetStage
	}

	idea, err := s.ideas.GetByID(ctx, ideaID, actorID)
	if err != nil {
		return nil, err
	}

	fromStage := idea.PipelineStage
	idea.IsLeadershipSponsored = true
	idea.PipelineStage = targetStage
	if idea.Status == domain.IdeaStatusSubmitted {
		idea.Status = domain.IdeaStatusInProgress
	}

	// Create experiment if advancing to P2+ and no experiment exists
	if targetStage.Order() >= domain.PipelineStageP2Hypothesis.Order() && idea.ExperimentID == nil {
		exp := &domain.Experiment{
			ID:                 uuid.New(),
			Title:              idea.Title,
			ProblemStatement:   idea.ProblemDescription,
			Team:               "Ideation Pipeline",
			OwnerID:            idea.SubmitterID,
			OwnerName:          idea.SubmitterName,
			Status:             domain.ExperimentStatusProposed,
			ReviewState:        domain.ReviewStateDraft,
			IntendedReviewDate: time.Now().AddDate(0, 0, 30),
		}
		hyp := &domain.Hypothesis{
			ID:              uuid.New(),
			ExperimentID:    exp.ID,
			Statement:       fmt.Sprintf("Based on the idea: %s", idea.Title),
			SuccessCriteria: "To be defined",
			FailureCriteria: "To be defined",
		}

		if err := s.experiments.CreateExperiment(ctx, exp, hyp, nil); err != nil {
			return nil, fmt.Errorf("failed to create experiment for fast-tracked idea: %w", err)
		}
		idea.ExperimentID = &exp.ID
	}

	if err := s.ideas.Update(ctx, idea); err != nil {
		return nil, fmt.Errorf("failed to fast-track idea: %w", err)
	}

	transition := &domain.IdeaStageTransition{
		ID:          uuid.New(),
		IdeaID:      ideaID,
		FromStage:   fromStage,
		ToStage:     targetStage,
		Rationale:   rationale,
		ActorID:     actorID,
		ActorName:   actorName,
		IsFastTrack: true,
	}
	if err := s.transitions.Create(ctx, transition); err != nil {
		_ = err
	}

	// Record activity event
	if s.activityWriter != nil {
		s.activityWriter.RecordIdeaStageTransition(ctx, ideaID, idea.Title, string(fromStage), string(targetStage), actorID, actorName)
	}

	return s.ideas.GetByID(ctx, ideaID, actorID)
}

// ListCategories returns all active idea categories.
func (s *IdeaService) ListCategories(ctx context.Context) ([]domain.IdeaCategory, error) {
	return s.categories.List(ctx)
}

// CreateCategory creates a new idea category.
func (s *IdeaService) CreateCategory(ctx context.Context, name string, displayOrder int) (*domain.IdeaCategory, error) {
	if name == "" {
		return nil, fmt.Errorf("category name is required")
	}
	cat := &domain.IdeaCategory{
		ID:           uuid.New(),
		Name:         name,
		DisplayOrder: displayOrder,
		IsActive:     true,
	}
	if err := s.categories.Create(ctx, cat); err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}
	return cat, nil
}

// UpdateCategory renames or reorders a category.
func (s *IdeaService) UpdateCategory(ctx context.Context, id uuid.UUID, name *string, displayOrder *int) (*domain.IdeaCategory, error) {
	cat, err := s.categories.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		cat.Name = *name
	}
	if displayOrder != nil {
		cat.DisplayOrder = *displayOrder
	}
	if err := s.categories.Update(ctx, cat); err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}
	return cat, nil
}

// CreateComment creates a comment on an idea.
func (s *IdeaService) CreateComment(ctx context.Context, ideaID uuid.UUID, authorID, authorName, content string, parentID *uuid.UUID) (*domain.IdeaComment, error) {
	if content == "" {
		return nil, fmt.Errorf("comment content cannot be empty")
	}
	if len(content) > 5000 {
		return nil, fmt.Errorf("comment content exceeds maximum length of 5000 characters")
	}

	comment := &domain.IdeaComment{
		ID:       uuid.New(),
		IdeaID:   ideaID,
		AuthorID: authorID,
		AuthorName: authorName,
		ParentID: parentID,
		Content:  content,
	}

	if err := s.comments.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return comment, nil
}

// ListComments returns paginated comments for an idea.
func (s *IdeaService) ListComments(ctx context.Context, ideaID uuid.UUID, page, perPage int) ([]domain.IdeaComment, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.comments.ListByIdea(ctx, ideaID, page, perPage)
}

// DeleteComment soft-deletes a comment (author/editor/admin).
func (s *IdeaService) DeleteComment(ctx context.Context, commentID uuid.UUID, callerID, callerRole string) error {
	comment, err := s.comments.GetByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment.AuthorID != callerID && callerRole != "admin" && callerRole != "editor" {
		return ErrIdeaNotAuthorized
	}
	return s.comments.SoftDelete(ctx, commentID)
}

// GetPipelineSummary returns idea counts per pipeline stage for the dashboard.
func (s *IdeaService) GetPipelineSummary(ctx context.Context) (*domain.PipelineSummary, error) {
	// Get all non-archived ideas grouped by stage
	filters := domain.IdeaListFilters{
		Page:    1,
		PerPage: 1, // We only need counts, not data
	}
	_, total, err := s.ideas.List(ctx, filters, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get pipeline summary: %w", err)
	}

	// Build stage counts by querying each stage
	stages := make([]domain.PipelineStageSummary, 0, 4)
	totalVotes := 0
	for _, stage := range domain.AllPipelineStages() {
		stageFilter := stage
		f := domain.IdeaListFilters{
			PipelineStage: &stageFilter,
			Page:          1,
			PerPage:       1,
		}
		_, count, err := s.ideas.List(ctx, f, "")
		if err != nil {
			return nil, fmt.Errorf("failed to count ideas in stage %s: %w", stage, err)
		}
		meta := domain.PipelineStages[stage]
		stages = append(stages, domain.PipelineStageSummary{
			Stage:       stage,
			DisplayName: meta.Name,
			Count:       count,
		})
	}

	return &domain.PipelineSummary{
		Stages:     stages,
		TotalIdeas: total,
		TotalVotes: totalVotes,
	}, nil
}
