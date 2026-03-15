package worker

import (
	"context"
	"fmt"

	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// NotificationWorker processes notification events asynchronously
type NotificationWorker struct {
	eventCh         chan domain.NotificationEvent
	notificationSvc *service.NotificationService
	stopCh          chan struct{}
}

// NewNotificationWorker creates a new NotificationWorker
func NewNotificationWorker(svc *service.NotificationService, bufferSize int) *NotificationWorker {
	if bufferSize <= 0 {
		bufferSize = 100
	}

	return &NotificationWorker{
		eventCh:         make(chan domain.NotificationEvent, bufferSize),
		notificationSvc: svc,
		stopCh:          make(chan struct{}),
	}
}

// Enqueue adds an event to the notification queue (non-blocking)
func (w *NotificationWorker) Enqueue(event domain.NotificationEvent) {
	select {
	case w.eventCh <- event:
		// Event queued successfully
	default:
		// Channel is full, log warning
		fmt.Printf("WARNING: notification queue is full, dropping event for experiment %s\n", event.ExperimentID)
	}
}

// Start begins processing notification events
func (w *NotificationWorker) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case event := <-w.eventCh:
				// Process the event
				if err := w.notificationSvc.Dispatch(ctx, event); err != nil {
					fmt.Printf("ERROR: failed to dispatch notification for experiment %s: %v\n", event.ExperimentID, err)
				}
			case <-w.stopCh:
				// Worker stopped
				return
			case <-ctx.Done():
				// Context cancelled
				return
			}
		}
	}()
}

// Stop gracefully stops the notification worker
func (w *NotificationWorker) Stop() {
	close(w.stopCh)
	close(w.eventCh)
}
