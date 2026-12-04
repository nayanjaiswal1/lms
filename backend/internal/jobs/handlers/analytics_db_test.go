package handlers

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
)

func TestAnalyticsCleanupRuns(t *testing.T) {
	if err := NewAnalyticsHandler(testdb.New(t)).Handle(context.Background(), jobs.Job{}); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
}
