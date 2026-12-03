package mentoring

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// An operator replay re-runs a stored event that failed, counts a gateway's
// repeat delivery, and refuses an event that already applied cleanly.
func TestReplayEvent(t *testing.T) {
	pool := testPool(t)
	svc := webhookTestService(pool)
	packs := &flakyPacks{failFor: 1}
	svc.packs = packs
	ctx := context.Background()

	body := stubWebhookBodyJSON(t, "evt_replay", "pack_ref_replay", "succeeded", 500)
	if err := svc.HandleWebhook(ctx, "stub", body, http.Header{}); err == nil {
		t.Fatal("first delivery: expected the injected failure")
	}
	var id string
	var count int
	if err := pool.QueryRow(ctx, `SELECT id::text, delivery_count FROM payment_events WHERE event_id = 'evt_replay'`).Scan(&id, &count); err != nil || count != 1 {
		t.Fatalf("event row: id=%q count=%d err=%v", id, count, err)
	}

	outcome, err := svc.ReplayEvent(ctx, id)
	if err != nil || outcome != "" {
		t.Fatalf("replay: outcome=%q err=%v, want applied", outcome, err)
	}
	var processed bool
	var errMsg *string
	if err := pool.QueryRow(ctx, `SELECT processed_at IS NOT NULL, error FROM payment_events WHERE id = $1`, id).Scan(&processed, &errMsg); err != nil || !processed || errMsg != nil {
		t.Fatalf("after replay: processed=%v error=%v err=%v", processed, errMsg, err)
	}

	if _, err := svc.ReplayEvent(ctx, id); !errors.Is(err, ErrNotReplayable) {
		t.Fatalf("replay of an applied event: err=%v, want ErrNotReplayable", err)
	}

	// The gateway redelivers the applied event: deduped, but counted.
	if err := svc.HandleWebhook(ctx, "stub", body, http.Header{}); err != nil {
		t.Fatalf("redelivery: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT delivery_count FROM payment_events WHERE id = $1`, id).Scan(&count); err != nil || count != 2 {
		t.Fatalf("delivery_count = %d (err %v), want 2", count, err)
	}
	if packs.calls != 2 {
		t.Fatalf("confirmer calls = %d, want 2 (first failure + replay; redelivery deduped)", packs.calls)
	}
}
