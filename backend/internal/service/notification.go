package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// NotificationStore defines the persistence interface for notifications
type NotificationStore interface {
	GetPreferences(ctx context.Context, userID string) ([]domain.NotificationPreference, error)
	UpsertPreferences(ctx context.Context, userID string, prefs []domain.NotificationPreference) error
	CreateLog(ctx context.Context, log *domain.NotificationLog) error
	UpdateLogStatus(ctx context.Context, logID uuid.UUID, status string, lastError string) error
}

// NotificationService handles notification business logic
type NotificationService struct {
	store       NotificationStore
	slackSender *SlackSender
	emailSender *EmailSender
	userStore   UserStore
	expStore    ExperimentStore
}

// NewNotificationService creates a new NotificationService
func NewNotificationService(
	store NotificationStore,
	slackSender *SlackSender,
	emailSender *EmailSender,
	userStore UserStore,
	expStore ExperimentStore,
) *NotificationService {
	return &NotificationService{
		store:       store,
		slackSender: slackSender,
		emailSender: emailSender,
		userStore:   userStore,
		expStore:    expStore,
	}
}

// GetPreferences retrieves notification preferences for a user
func (s *NotificationService) GetPreferences(ctx context.Context, userID string) ([]domain.NotificationPreference, error) {
	prefs, err := s.store.GetPreferences(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get preferences: %w", err)
	}

	// If no preferences exist, return defaults (all enabled)
	if len(prefs) == 0 {
		prefs = s.getDefaultPreferences(userID)
	}

	return prefs, nil
}

// UpdatePreferences updates notification preferences for a user
func (s *NotificationService) UpdatePreferences(ctx context.Context, userID string, prefs []domain.NotificationPreference) error {
	// Validate preferences
	for _, pref := range prefs {
		if !s.isValidChannel(pref.Channel) {
			return fmt.Errorf("invalid channel: %s", pref.Channel)
		}
		if !s.isValidEventType(pref.EventType) {
			return fmt.Errorf("invalid event type: %s", pref.EventType)
		}
	}

	if err := s.store.UpsertPreferences(ctx, userID, prefs); err != nil {
		return fmt.Errorf("update preferences: %w", err)
	}

	return nil
}

// Dispatch sends notifications for an event to relevant users
func (s *NotificationService) Dispatch(ctx context.Context, event domain.NotificationEvent) error {
	// Get the experiment to find relevant users
	exp, err := s.expStore.GetByID(ctx, event.ExperimentID)
	if err != nil {
		return fmt.Errorf("get experiment: %w", err)
	}

	// Determine recipients based on event type
	recipients := s.getRecipients(event, exp)

	// Send notifications to each recipient
	for _, recipientID := range recipients {
		if err := s.sendToRecipient(ctx, recipientID, event); err != nil {
			// Log error but continue sending to other recipients
			fmt.Printf("failed to send notification to %s: %v\n", recipientID, err)
		}
	}

	return nil
}

// sendToRecipient sends notifications to a single recipient based on their preferences
func (s *NotificationService) sendToRecipient(ctx context.Context, recipientID string, event domain.NotificationEvent) error {
	prefs, err := s.store.GetPreferences(ctx, recipientID)
	if err != nil {
		return fmt.Errorf("get preferences: %w", err)
	}

	// Use defaults if no preferences exist
	if len(prefs) == 0 {
		prefs = s.getDefaultPreferences(recipientID)
	}

	// Filter preferences for this event type
	var enabledChannels []string
	for _, pref := range prefs {
		if pref.EventType == event.EventType && pref.Enabled {
			enabledChannels = append(enabledChannels, pref.Channel)
		}
	}

	// Send via each enabled channel
	for _, channel := range enabledChannels {
		log := &domain.NotificationLog{
			ExperimentID: &event.ExperimentID,
			RecipientID:  recipientID,
			Channel:      channel,
			EventType:    event.EventType,
			Status:       "pending",
			Attempts:     0,
		}

		// Create log entry
		if err := s.store.CreateLog(ctx, log); err != nil {
			return fmt.Errorf("create log: %w", err)
		}

		// Send notification
		var sendErr error
		switch channel {
		case "email":
			sendErr = s.sendEmail(ctx, recipientID, event)
		case "slack":
			sendErr = s.sendSlack(ctx, recipientID, event)
		case "digest":
			// Digest notifications are sent by the digest worker, just log it
			sendErr = nil
		default:
			sendErr = fmt.Errorf("unknown channel: %s", channel)
		}

		// Update log status
		status := "sent"
		lastError := ""
		if sendErr != nil {
			status = "failed"
			lastError = sendErr.Error()
		}

		if err := s.store.UpdateLogStatus(ctx, log.ID, status, lastError); err != nil {
			return fmt.Errorf("update log status: %w", err)
		}
	}

	return nil
}

// sendEmail sends an email notification
func (s *NotificationService) sendEmail(ctx context.Context, recipientID string, event domain.NotificationEvent) error {
	// Get recipient user info
	user, err := s.userStore.GetBySubjectID(ctx, recipientID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	if user.Email == "" {
		return fmt.Errorf("user has no email address")
	}

	subject := fmt.Sprintf("AI Experiment Hub: %s", event.EventType)
	htmlBody := fmt.Sprintf(`
		<h2>%s</h2>
		<p><strong>Experiment:</strong> %s</p>
		<p><strong>Summary:</strong> %s</p>
		<p><strong>Actor:</strong> %s</p>
		<p><a href="%s">View Experiment</a></p>
	`, event.EventType, event.ExperimentTitle, event.Summary, event.ActorName, event.Link)

	return s.emailSender.Send(ctx, user.Email, subject, htmlBody)
}

// sendSlack sends a Slack notification
func (s *NotificationService) sendSlack(ctx context.Context, recipientID string, event domain.NotificationEvent) error {
	// For now, send to default channel
	// In a real implementation, we'd look up the user's Slack handle
	return s.slackSender.Send(ctx, "", event)
}

// getRecipients determines who should receive notifications for an event
func (s *NotificationService) getRecipients(event domain.NotificationEvent, exp *domain.Experiment) []string {
	recipients := make(map[string]bool)

	// Always notify the experiment owner
	recipients[exp.OwnerID] = true

	// For ownership changes, also notify the new owner
	if event.EventType == "ownership_change" {
		recipients[event.ActorID] = true
	}

	// Convert map to slice
	var result []string
	for id := range recipients {
		result = append(result, id)
	}

	return result
}

// getDefaultPreferences returns default notification preferences (all enabled)
func (s *NotificationService) getDefaultPreferences(userID string) []domain.NotificationPreference {
	var prefs []domain.NotificationPreference
	now := time.Now()

	for _, channel := range domain.ValidNotificationChannels {
		for _, eventType := range domain.ValidNotificationEventTypes {
			prefs = append(prefs, domain.NotificationPreference{
				ID:        uuid.New(),
				UserID:    userID,
				Channel:   channel,
				EventType: eventType,
				Enabled:   true,
				CreatedAt: now,
				UpdatedAt: now,
			})
		}
	}

	return prefs
}

// isValidChannel checks if a channel is valid
func (s *NotificationService) isValidChannel(channel string) bool {
	for _, valid := range domain.ValidNotificationChannels {
		if channel == valid {
			return true
		}
	}
	return false
}

// isValidEventType checks if an event type is valid
func (s *NotificationService) isValidEventType(eventType string) bool {
	for _, valid := range domain.ValidNotificationEventTypes {
		if eventType == valid {
			return true
		}
	}
	return false
}
