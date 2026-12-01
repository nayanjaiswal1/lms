package handlers

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/jobs"
)

func TestDeferThrottled(t *testing.T) {
	var deferred *jobs.RetryAfterError
	for retryAfter, want := range map[time.Duration]time.Duration{
		0:              llmThrottleDelay,
		48 * time.Hour: llmMaxThrottleDelay,
	} {
		err := fmt.Errorf("wrap: %w", &ai.APIError{StatusCode: 429, RetryAfter: retryAfter})
		if !errors.As(deferThrottled(err), &deferred) || deferred.After != want || deferred.Limit != llmThrottleRuns {
			t.Fatalf("Retry-After %s: got %+v", retryAfter, deferred)
		}
	}
	for name, err := range map[string]error{"bad request": &ai.APIError{StatusCode: 400}, "other": errors.New("x")} {
		if errors.As(deferThrottled(err), &deferred) {
			t.Fatalf("%s must not be deferred", name)
		}
	}
	if deferThrottled(nil) != nil {
		t.Fatal("success must stay nil")
	}
}
