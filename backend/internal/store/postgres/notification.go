package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// NotificationStore handles notification-related database operations
type NotificationStore struct {
	pool *pgxpool.Pool
}

// NewNotificationStore creates a new NotificationStore
func NewNotificationStore(pool *pgxpool.Pool) *NotificationStore {
	return &NotificationStore{pool: pool}
}

// GetPreferences retrieves all notification preferences for a user
func (s *NotificationStore) GetPreferences(ctx context.Context, userID string) ([]domain.NotificationPreference, error) {
	query := `
		SELECT id, user_id, channel, event_type, enabled, created_at, updated_at
		FROM notification_preferences
		WHERE user_id = $1
		ORDER BY channel, event_type
	`

	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query preferences: %w", err)
	}
	defer rows.Close()

	var prefs []domain.NotificationPreference
	for rows.Next() {
		var p domain.NotificationPreference
		err := rows.Scan(
			&p.ID,
			&p.UserID,
			&p.Channel,
			&p.EventType,
			&p.Enabled,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan preference: %w", err)
		}
		prefs = append(prefs, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return prefs, nil
}

// UpsertPreferences inserts or updates notification preferences for a user
func (s *NotificationStore) UpsertPreferences(ctx context.Context, userID string, prefs []domain.NotificationPreference) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO notification_preferences (user_id, channel, event_type, enabled)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, channel, event_type)
		DO UPDATE SET
			enabled = EXCLUDED.enabled,
			updated_at = NOW()
	`

	for _, pref := range prefs {
		_, err := tx.Exec(ctx, query, userID, pref.Channel, pref.EventType, pref.Enabled)
		if err != nil {
			return fmt.Errorf("upsert preference: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// CreateLog creates a new notification log entry
func (s *NotificationStore) CreateLog(ctx context.Context, log *domain.NotificationLog) error {
	if log.ID == uuid.Nil {
		log.ID = uuid.New()
	}

	query := `
		INSERT INTO notification_logs (
			id, experiment_id, recipient_id, channel, event_type,
			status, attempts, last_error, sent_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at
	`

	err := s.pool.QueryRow(
		ctx,
		query,
		log.ID,
		log.ExperimentID,
		log.RecipientID,
		log.Channel,
		log.EventType,
		log.Status,
		log.Attempts,
		log.LastError,
		log.SentAt,
	).Scan(&log.CreatedAt)

	if err != nil {
		return fmt.Errorf("create notification log: %w", err)
	}

	return nil
}

// UpdateLogStatus updates the status of a notification log
func (s *NotificationStore) UpdateLogStatus(ctx context.Context, logID uuid.UUID, status string, lastError string) error {
	query := `
		UPDATE notification_logs
		SET status = $2,
		    last_error = $3,
		    attempts = attempts + 1,
		    sent_at = CASE WHEN $2 = 'sent' THEN NOW() ELSE sent_at END
		WHERE id = $1
	`

	result, err := s.pool.Exec(ctx, query, logID, status, lastError)
	if err != nil {
		return fmt.Errorf("update log status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
