package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// WebhookMappingStore implements persistence for webhook mappings.
type WebhookMappingStore struct {
	pool *pgxpool.Pool
}

// NewWebhookMappingStore creates a new WebhookMappingStore.
func NewWebhookMappingStore(pool *pgxpool.Pool) *WebhookMappingStore {
	return &WebhookMappingStore{pool: pool}
}

// Create inserts a new webhook mapping.
func (s *WebhookMappingStore) Create(ctx context.Context, m *domain.WebhookMapping) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	now := time.Now()
	m.CreatedAt = now
	m.UpdatedAt = now
	if !m.IsActive {
		m.IsActive = true
	}

	_, err := s.pool.Exec(ctx,
		`INSERT INTO webhook_mappings (id, experiment_id, source_type, source_identifier, field_mappings, secret_ref, created_by, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		m.ID, m.ExperimentID, m.SourceType, m.SourceIdentifier, m.FieldMappings, m.SecretRef, m.CreatedBy, m.IsActive, m.CreatedAt, m.UpdatedAt,
	)
	return err
}

// ListByExperiment returns all webhook mappings for an experiment.
func (s *WebhookMappingStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.WebhookMapping, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, experiment_id, source_type, source_identifier, field_mappings, secret_ref, created_by, is_active, created_at, updated_at
		FROM webhook_mappings WHERE experiment_id = $1 ORDER BY created_at DESC`, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mappings []domain.WebhookMapping
	for rows.Next() {
		var m domain.WebhookMapping
		if err := rows.Scan(&m.ID, &m.ExperimentID, &m.SourceType, &m.SourceIdentifier, &m.FieldMappings, &m.SecretRef, &m.CreatedBy, &m.IsActive, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		mappings = append(mappings, m)
	}
	return mappings, rows.Err()
}

// ListBySource returns active webhook mappings matching a source type and identifier.
func (s *WebhookMappingStore) ListBySource(ctx context.Context, sourceType domain.WebhookSourceType, sourceIdentifier string) ([]domain.WebhookMapping, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, experiment_id, source_type, source_identifier, field_mappings, secret_ref, created_by, is_active, created_at, updated_at
		FROM webhook_mappings WHERE source_type = $1 AND source_identifier = $2 AND is_active = true`, sourceType, sourceIdentifier)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mappings []domain.WebhookMapping
	for rows.Next() {
		var m domain.WebhookMapping
		if err := rows.Scan(&m.ID, &m.ExperimentID, &m.SourceType, &m.SourceIdentifier, &m.FieldMappings, &m.SecretRef, &m.CreatedBy, &m.IsActive, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		mappings = append(mappings, m)
	}
	return mappings, rows.Err()
}

// Deactivate soft-deletes a webhook mapping by setting is_active to false.
func (s *WebhookMappingStore) Deactivate(ctx context.Context, id uuid.UUID) error {
	result, err := s.pool.Exec(ctx,
		`UPDATE webhook_mappings SET is_active = false, updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
