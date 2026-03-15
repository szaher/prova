package domain

// PipelineStage represents the four innovation pipeline stages.
type PipelineStage string

const (
	PipelineStageP1Ideation       PipelineStage = "p1_ideation"
	PipelineStageP2Hypothesis     PipelineStage = "p2_hypothesis"
	PipelineStageP3MVP            PipelineStage = "p3_mvp"
	PipelineStageP4Productization PipelineStage = "p4_productization"
)

func (s PipelineStage) IsValid() bool {
	switch s {
	case PipelineStageP1Ideation, PipelineStageP2Hypothesis, PipelineStageP3MVP, PipelineStageP4Productization:
		return true
	default:
		return false
	}
}

var pipelineStageOrder = map[PipelineStage]int{
	PipelineStageP1Ideation:       1,
	PipelineStageP2Hypothesis:     2,
	PipelineStageP3MVP:            3,
	PipelineStageP4Productization: 4,
}

func (s PipelineStage) Order() int {
	return pipelineStageOrder[s]
}

func (s PipelineStage) IsAfter(other PipelineStage) bool {
	return s.Order() > other.Order()
}

func (s PipelineStage) IsBefore(other PipelineStage) bool {
	return s.Order() < other.Order()
}

func (s PipelineStage) NextStage() (PipelineStage, bool) {
	switch s {
	case PipelineStageP1Ideation:
		return PipelineStageP2Hypothesis, true
	case PipelineStageP2Hypothesis:
		return PipelineStageP3MVP, true
	case PipelineStageP3MVP:
		return PipelineStageP4Productization, true
	default:
		return "", false
	}
}

type StageMetadata struct {
	Name          string
	Description   string
	Order         int
	EntryCriteria string // Advisory only, not enforced
}

var PipelineStages = map[PipelineStage]StageMetadata{
	PipelineStageP1Ideation: {
		Name:          "P1 — Ideation",
		Description:   "Initial idea proposal and community voting",
		Order:         1,
		EntryCriteria: "Any authenticated user can submit an idea with title, problem description, and category.",
	},
	PipelineStageP2Hypothesis: {
		Name:          "P2 — Hypothesis Validation",
		Description:   "Idea becomes a formal experiment with hypothesis and metrics",
		Order:         2,
		EntryCriteria: "Idea should have community support or leadership sponsorship. A formal experiment record is created.",
	},
	PipelineStageP3MVP: {
		Name:          "P3 — MVP",
		Description:   "Minimum viable product development and testing",
		Order:         3,
		EntryCriteria: "Hypothesis validated with initial evidence. MVP scope defined.",
	},
	PipelineStageP4Productization: {
		Name:          "P4 — Productization",
		Description:   "Production-ready delivery and scaling",
		Order:         4,
		EntryCriteria: "MVP proven with measurable results. Business case validated.",
	},
}

// AllPipelineStages returns stages in order.
func AllPipelineStages() []PipelineStage {
	return []PipelineStage{
		PipelineStageP1Ideation,
		PipelineStageP2Hypothesis,
		PipelineStageP3MVP,
		PipelineStageP4Productization,
	}
}
