package domain

import (
	"time"

	"github.com/google/uuid"
)

// ArtifactType represents the type of an artifact
type ArtifactType string

const (
	ArtifactTypeDocument   ArtifactType = "document"
	ArtifactTypeDemo       ArtifactType = "demo"
	ArtifactTypeRepository ArtifactType = "repository"
	ArtifactTypeDashboard  ArtifactType = "dashboard"
	ArtifactTypeReport     ArtifactType = "report"
)

// String returns the string representation of ArtifactType
func (a ArtifactType) String() string {
	return string(a)
}

// IsValid checks if the ArtifactType is valid
func (a ArtifactType) IsValid() bool {
	switch a {
	case ArtifactTypeDocument, ArtifactTypeDemo, ArtifactTypeRepository,
		ArtifactTypeDashboard, ArtifactTypeReport:
		return true
	default:
		return false
	}
}

// Artifact represents an artifact associated with an experiment
type Artifact struct {
	ID           uuid.UUID    `json:"id"`
	ExperimentID uuid.UUID    `json:"experiment_id"`
	Title        string       `json:"title"`
	ArtifactType ArtifactType `json:"artifact_type"`
	URL          string       `json:"url"`
	AddedBy      string       `json:"added_by"`
	CreatedAt    time.Time    `json:"created_at"`
}
