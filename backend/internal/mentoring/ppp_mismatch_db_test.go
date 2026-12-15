package mentoring

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/ppp"
)

func TestRegionalPriceRefundedWhenBillingCountryDiffers(t *testing.T) {
	pool := testPool(t)
	svc := webhookTestService(pool)
	ctx := context.Background()

	orgID := seedWebhookOrg(t, pool)
	userID := seedWebhookUser(t, pool)
	courseID := seedWebhookCourse(t, pool, orgID, userID)

	pay := func(purchaseID, providerRef, country string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE purchases SET country = 'IN', applied_ppp_percent = 70, discount_type = 'ppp', original_amount_cents = 1000 WHERE id = $1`, purchaseID); err != nil {
			t.Fatalf("mark regional purchase: %v", err)
		}
		body, _ := json.Marshal(map[string]any{
			"event_id": "evt_" + purchaseID, "provider_ref": providerRef, "status": "succeeded",
			"amount_cents": 300, "currency": "USD", "payer_country": country,
		})
		if err := svc.HandleWebhook(ctx, "stub", body, http.Header{}); err != nil {
			t.Fatalf("webhook: %v", err)
		}
	}
	state := func(purchaseID string) (string, *string, bool) {
		t.Helper()
		var status string
		var reason *string
		if err := pool.QueryRow(ctx, `SELECT status, failure_reason FROM purchases WHERE id = $1`, purchaseID).Scan(&status, &reason); err != nil {
			t.Fatalf("read purchase: %v", err)
		}
		enrolled, err := courses.NewRepo(pool).IsEnrolled(ctx, userID, courseID)
		if err != nil {
			t.Fatalf("enrolled: %v", err)
		}
		return status, reason, enrolled
	}

	mismatch, ref := seedWebhookPendingPurchase(t, pool, orgID, userID, courseID, 300, nil)
	pay(mismatch, ref, "us")
	status, reason, enrolled := state(mismatch)
	if status != PurchaseStatusRefunded || reason == nil || *reason != ppp.FailureCountryChange || enrolled {
		t.Fatalf("billing country US on an India price: status=%s reason=%v enrolled=%v", status, reason, enrolled)
	}

	match, ref := seedWebhookPendingPurchase(t, pool, orgID, userID, courseID, 300, nil)
	pay(match, ref, "IN")
	if status, _, enrolled := state(match); status != PurchaseStatusCompleted || !enrolled {
		t.Fatalf("matching billing country must complete: status=%s enrolled=%v", status, enrolled)
	}
}
