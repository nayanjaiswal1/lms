package handlers

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
)

// Every cleanup statement must be valid SQL: one bad step stops all the later ones.
func TestAnalyticsCleanupRuns(t *testing.T) {
	if err := NewAnalyticsHandler(testdb.New(t)).Handle(context.Background(), jobs.Job{}); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
}
