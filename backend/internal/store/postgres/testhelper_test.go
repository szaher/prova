//go:build integration

package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// testPool returns a pgxpool.Pool connected to the test database.
// It reads DATABASE_URL from the environment. If DATABASE_URL is not set, the test is skipped.
// The returned pool is closed when the test finishes.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("failed to ping database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return pool
}

// cleanupUsers removes all users created during a test.
func cleanupUsers(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), "DELETE FROM users")
		if err != nil {
			t.Logf("warning: failed to clean up users table: %v", err)
		}
	})
}

// cleanupComments removes all comments created during a test.
func cleanupComments(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), "DELETE FROM comments")
		if err != nil {
			t.Logf("warning: failed to clean up comments table: %v", err)
		}
	})
}

// uniqueSubjectID generates a unique subject ID for testing to avoid conflicts.
func uniqueSubjectID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, os.Getpid())
}
