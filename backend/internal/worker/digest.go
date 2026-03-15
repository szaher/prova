package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// DigestWorker sends periodic digest notifications
type DigestWorker struct {
	cron            *cron.Cron
	schedule        string
	notificationSvc *service.NotificationService
	experimentStore service.ExperimentStore
}

// NewDigestWorker creates a new DigestWorker
func NewDigestWorker(
	schedule string,
	notificationSvc *service.NotificationService,
	experimentStore service.ExperimentStore,
) *DigestWorker {
	if schedule == "" {
		// Default to daily at 9 AM
		schedule = "0 9 * * *"
	}

	return &DigestWorker{
		cron:            cron.New(),
		schedule:        schedule,
		notificationSvc: notificationSvc,
		experimentStore: experimentStore,
	}
}

// Start begins the digest worker
func (w *DigestWorker) Start() error {
	_, err := w.cron.AddFunc(w.schedule, func() {
		ctx := context.Background()
		if err := w.sendDigests(ctx); err != nil {
			fmt.Printf("ERROR: failed to send digests: %v\n", err)
		}
	})
	if err != nil {
		return fmt.Errorf("add cron job: %w", err)
	}

	w.cron.Start()
	return nil
}

// Stop gracefully stops the digest worker
func (w *DigestWorker) Stop() {
	w.cron.Stop()
}

// sendDigests sends digest notifications to all users
func (w *DigestWorker) sendDigests(ctx context.Context) error {
	// Get all active experiments
	filters := domain.ExperimentFilters{
		Page:    1,
		PerPage: 1000,
	}

	experiments, _, err := w.experimentStore.List(ctx, filters)
	if err != nil {
		return fmt.Errorf("list experiments: %w", err)
	}

	// Group experiments by owner
	experimentsByOwner := make(map[string][]domain.Experiment)
	for _, exp := range experiments {
		experimentsByOwner[exp.OwnerID] = append(experimentsByOwner[exp.OwnerID], exp)
	}

	// Send digest to each owner with experiments
	for ownerID, ownerExperiments := range experimentsByOwner {
		if err := w.sendUserDigest(ctx, ownerID, ownerExperiments); err != nil {
			fmt.Printf("ERROR: failed to send digest to user %s: %v\n", ownerID, err)
		}
	}

	return nil
}

// sendUserDigest sends a digest notification to a single user
func (w *DigestWorker) sendUserDigest(ctx context.Context, userID string, experiments []domain.Experiment) error {
	// Count experiments by status
	statusCounts := make(map[domain.ExperimentStatus]int)
	var staleExperiments []domain.Experiment

	for _, exp := range experiments {
		statusCounts[exp.Status]++

		// Check for stale experiments (review date passed and not under review or closed)
		if time.Now().After(exp.IntendedReviewDate) &&
			exp.Status != domain.ExperimentStatusUnderReview &&
			exp.Status != domain.ExperimentStatusClosed {
			staleExperiments = append(staleExperiments, exp)
		}
	}

	// Create digest event
	summary := fmt.Sprintf("You have %d experiments: ", len(experiments))
	for status, count := range statusCounts {
		summary += fmt.Sprintf("%d %s, ", count, status)
	}
	if len(staleExperiments) > 0 {
		summary += fmt.Sprintf("%d experiments need review.", len(staleExperiments))
	}

	event := domain.NotificationEvent{
		ExperimentID:    uuid.Nil, // Digest is not specific to one experiment
		ExperimentTitle: "Daily Digest",
		EventType:       "digest",
		ActorID:         "system",
		ActorName:       "AI Experiment Hub",
		Summary:         summary,
		Link:            "/experiments",
	}

	return w.notificationSvc.Dispatch(ctx, event)
}
