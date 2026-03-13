package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// ArtifactStore provides PostgreSQL-backed storage for artifacts
type ArtifactStore struct {
	pool *pgxpool.Pool
}

// NewArtifactStore creates a new ArtifactStore
func NewArtifactStore(pool *pgxpool.Pool) *ArtifactStore {
	return &ArtifactStore{
		pool: pool,
	}
}

// Create inserts a new artifact into the database
func (s *ArtifactStore) Create(ctx context.Context, a *domain.Artifact) error {
	// Generate UUID if not set
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}

	// Set CreatedAt to now if not set
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}

	query := `
		INSERT INTO artifacts (
			id, experiment_id, title, artifact_type, url, added_by, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
	`

	_, err := s.pool.Exec(ctx, query,
		a.ID,
		a.ExperimentID,
		a.Title,
		a.ArtifactType,
		a.URL,
		a.AddedBy,
		a.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create artifact: %w", err)
	}

	return nil
}

// ListByExperiment retrieves all artifacts for a specific experiment
func (s *ArtifactStore) ListByExperiment(ctx context.Context, experimentID uuid.UUID) ([]domain.Artifact, error) {
	query := `
		SELECT
			id, experiment_id, title, artifact_type, url, added_by, created_at
		FROM artifacts
		WHERE experiment_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.pool.Query(ctx, query, experimentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query artifacts: %w", err)
	}
	defer rows.Close()

	var artifacts []domain.Artifact
	for rows.Next() {
		var artifact domain.Artifact
		err := rows.Scan(
			&artifact.ID,
			&artifact.ExperimentID,
			&artifact.Title,
			&artifact.ArtifactType,
			&artifact.URL,
			&artifact.AddedBy,
			&artifact.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan artifact: %w", err)
		}
		artifacts = append(artifacts, artifact)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating artifacts: %w", err)
	}

	return artifacts, nil
}

// Delete removes an artifact from the database
func (s *ArtifactStore) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM artifacts
		WHERE id = $1
	`

	result, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete artifact: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
