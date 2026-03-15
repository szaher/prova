package domain

import (
	"time"

	"github.com/google/uuid"
)

// IdeaStatus represents the lifecycle status of an idea.
type IdeaStatus string

const (
	IdeaStatusSubmitted  IdeaStatus = "submitted"
	IdeaStatusInProgress IdeaStatus = "in_progress"
	IdeaStatusArchived   IdeaStatus = "archived"
)

func (s IdeaStatus) IsValid() bool {
	switch s {
	case IdeaStatusSubmitted, IdeaStatusInProgress, IdeaStatusArchived:
		return true
	default:
		return false
	}
}

// Idea represents an innovation proposal.
type Idea struct {
	ID                    uuid.UUID     `json:"id"`
	Title                 string        `json:"title"`
	ProblemDescription    string        `json:"problem_description"`
	ProposedApproach      string        `json:"proposed_approach,omitempty"`
	ExpectedImpact        string        `json:"expected_impact,omitempty"`
	CategoryID            uuid.UUID     `json:"category_id"`
	CategoryName          string        `json:"category_name,omitempty"`
	PipelineStage         PipelineStage `json:"pipeline_stage"`
	PipelineStageDisplay  string        `json:"pipeline_stage_display,omitempty"`
	Status                IdeaStatus    `json:"status"`
	SubmitterID           string        `json:"submitter_id"`
	SubmitterName         string        `json:"submitter_name,omitempty"`
	VoteCount             int           `json:"vote_count"`
	HasVoted              bool          `json:"has_voted"`
	ExperimentID          *uuid.UUID    `json:"experiment_id,omitempty"`
	IsLeadershipSponsored bool          `json:"is_leadership_sponsored"`
	CommentCount          int           `json:"comment_count,omitempty"`
	StageHistory          []IdeaStageTransition `json:"stage_history,omitempty"`
	CreatedAt             time.Time     `json:"created_at"`
	UpdatedAt             time.Time     `json:"updated_at"`
	ArchivedAt            *time.Time    `json:"archived_at,omitempty"`
}

// IdeaVote records a user's upvote on an idea.
type IdeaVote struct {
	ID        uuid.UUID `json:"id"`
	IdeaID    uuid.UUID `json:"idea_id"`
	VoterID   string    `json:"voter_id"`
	CreatedAt time.Time `json:"created_at"`
}

// IdeaStageTransition records a pipeline stage change.
type IdeaStageTransition struct {
	ID         uuid.UUID     `json:"id"`
	IdeaID     uuid.UUID     `json:"idea_id"`
	FromStage  PipelineStage `json:"from_stage"`
	ToStage    PipelineStage `json:"to_stage"`
	Rationale  string        `json:"rationale"`
	ActorID    string        `json:"actor_id"`
	ActorName  string        `json:"actor_name"`
	IsFastTrack bool         `json:"is_fast_track"`
	CreatedAt  time.Time     `json:"created_at"`
}

// IdeaCategory is a classification tag for ideas.
type IdeaCategory struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	DisplayOrder int       `json:"display_order"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// IdeaComment is a discussion entry on an idea.
type IdeaComment struct {
	ID        uuid.UUID     `json:"id"`
	IdeaID    uuid.UUID     `json:"idea_id"`
	AuthorID  string        `json:"author_id"`
	AuthorName string       `json:"author_name,omitempty"`
	ParentID  *uuid.UUID    `json:"parent_id,omitempty"`
	Content   string        `json:"content"`
	IsDeleted bool          `json:"is_deleted"`
	Replies   []IdeaComment `json:"replies,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// SimilarIdea is returned by duplicate detection.
type SimilarIdea struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	SimilarityScore float64   `json:"similarity_score"`
}

// IdeaListFilters holds query parameters for listing ideas.
type IdeaListFilters struct {
	CategoryID    *uuid.UUID
	PipelineStage *PipelineStage
	Status        *IdeaStatus
	Sort          string // vote_count, created_at, updated_at
	Order         string // asc, desc
	Page          int
	PerPage       int
}

// PipelineStageSummary holds the count of ideas in a pipeline stage.
type PipelineStageSummary struct {
	Stage       PipelineStage `json:"stage"`
	DisplayName string        `json:"display_name"`
	Count       int           `json:"count"`
}

// PipelineSummary holds the pipeline overview for the dashboard.
type PipelineSummary struct {
	Stages     []PipelineStageSummary `json:"stages"`
	TotalIdeas int                    `json:"total_ideas"`
	TotalVotes int                    `json:"total_votes"`
}
