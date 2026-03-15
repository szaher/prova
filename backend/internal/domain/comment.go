package domain

import (
	"time"

	"github.com/google/uuid"
)

// Comment represents a comment on an experiment
type Comment struct {
	ID           uuid.UUID  `json:"id"`
	ExperimentID uuid.UUID  `json:"experiment_id"`
	AuthorID     string     `json:"author_id"`
	AuthorName   string     `json:"author_name"` // populated via JOIN
	ParentID     *uuid.UUID `json:"parent_id,omitempty"`
	Content      string     `json:"content"`
	IsDeleted    bool       `json:"is_deleted"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Replies      []Comment  `json:"replies,omitempty"` // populated for top-level comments
}
