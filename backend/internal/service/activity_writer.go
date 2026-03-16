package service

import (
	"context"
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// ActivityWriterStore defines persistence for writing activity events
type ActivityWriterStore interface {
	WriteEvent(ctx context.Context, event *domain.ActivityEvent) error
}

// ActivityWriter records activity events for the portfolio timeline
type ActivityWriter struct {
	store ActivityWriterStore
}

// NewActivityWriter creates a new activity writer
func NewActivityWriter(store ActivityWriterStore) *ActivityWriter {
	return &ActivityWriter{store: store}
}

// RecordEvent writes an activity event. Errors are logged but not returned
// to avoid disrupting the primary mutation flow.
func (w *ActivityWriter) RecordEvent(ctx context.Context, event *domain.ActivityEvent) {
	if event.Metadata == nil {
		event.Metadata = []byte("{}")
	}
	if err := w.store.WriteEvent(ctx, event); err != nil {
		log.Printf("WARNING: failed to write activity event: %v", err)
	}
}

// RecordExperimentCreated records an experiment creation event
func (w *ActivityWriter) RecordExperimentCreated(ctx context.Context, exp *domain.Experiment) {
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventExperimentCreated,
		EntityType:  domain.ActivityEntityExperiment,
		EntityID:    exp.ID,
		EntityTitle: exp.Title,
		ActorID:     exp.OwnerID,
		ActorName:   exp.OwnerName,
		Summary:     "Created experiment: " + exp.Title,
	})
}

// RecordStatusChanged records an experiment status change event
func (w *ActivityWriter) RecordStatusChanged(ctx context.Context, exp *domain.Experiment, fromStatus, toStatus string, actorID, actorName string) {
	meta, _ := json.Marshal(map[string]string{"from": fromStatus, "to": toStatus})
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventStatusChanged,
		EntityType:  domain.ActivityEntityExperiment,
		EntityID:    exp.ID,
		EntityTitle: exp.Title,
		ActorID:     actorID,
		ActorName:   actorName,
		Summary:     "Changed status from " + fromStatus + " to " + toStatus,
		Metadata:    meta,
	})
}

// RecordDecisionRecorded records a decision event
func (w *ActivityWriter) RecordDecisionRecorded(ctx context.Context, expID uuid.UUID, expTitle, decisionType, actorID, actorName string) {
	meta, _ := json.Marshal(map[string]string{"outcome": decisionType})
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventDecisionRecorded,
		EntityType:  domain.ActivityEntityExperiment,
		EntityID:    expID,
		EntityTitle: expTitle,
		ActorID:     actorID,
		ActorName:   actorName,
		Summary:     "Recorded decision: " + decisionType + " for " + expTitle,
		Metadata:    meta,
	})
}

// RecordSpendAdded records a spend addition event
func (w *ActivityWriter) RecordSpendAdded(ctx context.Context, expID uuid.UUID, expTitle string, amount float64, currency, actorID, actorName string) {
	meta, _ := json.Marshal(map[string]interface{}{"amount": amount, "currency": currency})
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventSpendAdded,
		EntityType:  domain.ActivityEntityExperiment,
		EntityID:    expID,
		EntityTitle: expTitle,
		ActorID:     actorID,
		ActorName:   actorName,
		Summary:     "Added spend to " + expTitle,
		Metadata:    meta,
	})
}

// RecordArtifactAdded records an artifact addition event
func (w *ActivityWriter) RecordArtifactAdded(ctx context.Context, expID uuid.UUID, expTitle, artifactTitle, actorID, actorName string) {
	meta, _ := json.Marshal(map[string]string{"artifact_title": artifactTitle})
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventArtifactAdded,
		EntityType:  domain.ActivityEntityExperiment,
		EntityID:    expID,
		EntityTitle: expTitle,
		ActorID:     actorID,
		ActorName:   actorName,
		Summary:     "Added artifact: " + artifactTitle + " to " + expTitle,
		Metadata:    meta,
	})
}

// RecordOwnerChanged records an owner change event
func (w *ActivityWriter) RecordOwnerChanged(ctx context.Context, expID uuid.UUID, expTitle, fromOwner, toOwner, actorID, actorName string) {
	meta, _ := json.Marshal(map[string]string{"from_owner": fromOwner, "to_owner": toOwner})
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventOwnerChanged,
		EntityType:  domain.ActivityEntityExperiment,
		EntityID:    expID,
		EntityTitle: expTitle,
		ActorID:     actorID,
		ActorName:   actorName,
		Summary:     "Changed owner of " + expTitle + " from " + fromOwner + " to " + toOwner,
		Metadata:    meta,
	})
}

// RecordIdeaSubmitted records an idea submission event
func (w *ActivityWriter) RecordIdeaSubmitted(ctx context.Context, idea *domain.Idea, actorName string) {
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventIdeaSubmitted,
		EntityType:  domain.ActivityEntityIdea,
		EntityID:    idea.ID,
		EntityTitle: idea.Title,
		ActorID:     idea.SubmitterID,
		ActorName:   actorName,
		Summary:     "Submitted idea: " + idea.Title,
	})
}

// RecordIdeaStageTransition records an idea stage change event
func (w *ActivityWriter) RecordIdeaStageTransition(ctx context.Context, ideaID uuid.UUID, ideaTitle, fromStage, toStage, actorID, actorName string) {
	meta, _ := json.Marshal(map[string]string{"from_stage": fromStage, "to_stage": toStage})
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventIdeaStageTransition,
		EntityType:  domain.ActivityEntityIdea,
		EntityID:    ideaID,
		EntityTitle: ideaTitle,
		ActorID:     actorID,
		ActorName:   actorName,
		Summary:     "Moved " + ideaTitle + " from " + fromStage + " to " + toStage,
		Metadata:    meta,
	})
}

// RecordMetricUpdated records a metric update event
func (w *ActivityWriter) RecordMetricUpdated(ctx context.Context, expID uuid.UUID, expTitle, metricName, actorID, actorName string) {
	meta, _ := json.Marshal(map[string]string{"metric_name": metricName})
	w.RecordEvent(ctx, &domain.ActivityEvent{
		EventType:   domain.ActivityEventMetricUpdated,
		EntityType:  domain.ActivityEntityExperiment,
		EntityID:    expID,
		EntityTitle: expTitle,
		ActorID:     actorID,
		ActorName:   actorName,
		Summary:     "Updated metric: " + metricName + " for " + expTitle,
		Metadata:    meta,
	})
}
