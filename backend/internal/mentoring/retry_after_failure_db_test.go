package mentoring

import (
	"context"
	"net/http"
	"testing"

	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/testdb"
)

// Razorpay lets the buyer retry on the same order: payment.failed then
// payment.captured must still complete and enroll, even when a newer checkout
// has since taken the same coupon.
func TestHandleWebhook_SuccessAfterFailureEnrolls(t *testing.T) {
	pool := testdb.New(t)
	svc := webhookTestService(pool)
	ctx := context.Background()

	orgID := seedWebhookOrg(t, pool)
	userID := seedWebhookUser(t, pool)
	courseID := seedWebhookCourse(t, pool, orgID, userID)
	otherCourse := seedWebhookCourse(t, pool, orgID, userID)
	var couponID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO coupons (org_id, code, discount_type, discount_value) VALUES ($1, 'RETRY10', 'percent', 10) RETURNING id`,
		orgID).Scan(&couponID); err != nil {
		t.Fatalf("create coupon: %v", err)
	}
	purchaseID, providerRef := seedWebhookPendingPurchase(t, pool, orgID, userID, courseID, 900, &couponID)

	deliver := func(eventID, status string) {
		t.Helper()
		if err := svc.HandleWebhook(ctx, "stub", stubWebhookBodyJSON(t, eventID, providerRef, status, 900), http.Header{}); err != nil {
			t.Fatalf("%s delivery: %v", status, err)
		}
	}
	deliver("evt_fail", "failed")
	seedWebhookPendingPurchase(t, pool, orgID, userID, otherCourse, 900, &couponID)
	deliver("evt_ok", "succeeded")

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM purchases WHERE id = $1`, purchaseID).Scan(&status); err != nil || status != PurchaseStatusCompleted {
		t.Fatalf("status = %q err=%v, want completed", status, err)
	}
	if enrolled, err := courses.NewRepo(pool).IsEnrolled(ctx, userID, courseID); err != nil || !enrolled {
		t.Fatalf("enrolled = %v err=%v, want true", enrolled, err)
	}
}
