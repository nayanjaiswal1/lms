package mentoring

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/courses"
)

func seedCheckoutCoupon(t *testing.T, pool *pgxpool.Pool, orgID string, percent int) (id, code string) {
	t.Helper()
	code = fmt.Sprintf("CHECKOUTTEST%d", time.Now().UnixNano())
	err := pool.QueryRow(context.Background(),
		`INSERT INTO coupons (org_id, code, discount_type, discount_value) VALUES ($1, $2, 'percent', $3) RETURNING id`,
		orgID, code, percent,
	).Scan(&id)
	if err != nil {
		t.Fatalf("create coupon: %v", err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), `DELETE FROM coupons WHERE id = $1`, id) }) //nolint:errcheck
	return id, code
}

func TestStartCheckout_CouponHeldByOpenCheckout(t *testing.T) {
	pool := testPool(t)
	svc := webhookTestService(pool)
	ctx := context.Background()

	orgID := seedWebhookOrg(t, pool)
	userID := seedWebhookUser(t, pool)
	courseA := seedWebhookCourse(t, pool, orgID, userID)
	courseB := seedWebhookCourse(t, pool, orgID, userID)
	_, code := seedCheckoutCoupon(t, pool, orgID, 50)

	req := courses.CheckoutRequest{OrgID: orgID, UserID: userID, CourseID: courseA, CouponCode: code}
	if _, err := svc.StartCheckout(ctx, req); err != nil {
		t.Fatalf("first checkout: %v", err)
	}
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM purchases WHERE user_id = $1`, userID) }) //nolint:errcheck

	req.CourseID = courseB
	_, err := svc.StartCheckout(ctx, req)
	if !errors.Is(err, coupons.ErrAlreadyUsed) {
		t.Fatalf("expected the second checkout to be refused with ErrAlreadyUsed, got %v", err)
	}
}

func TestStartCheckout_ZeroTotalCompletesImmediately(t *testing.T) {
	pool := testPool(t)
	svc := webhookTestService(pool)
	ctx := context.Background()

	orgID := seedWebhookOrg(t, pool)
	userID := seedWebhookUser(t, pool)
	courseID := seedWebhookCourse(t, pool, orgID, userID)
	_, code := seedCheckoutCoupon(t, pool, orgID, 100)

	session, err := svc.StartCheckout(ctx, courses.CheckoutRequest{
		OrgID: orgID, UserID: userID, CourseID: courseID, CouponCode: code,
	})
	if err != nil {
		t.Fatalf("zero-total checkout: %v", err)
	}
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM purchases WHERE user_id = $1`, userID) }) //nolint:errcheck

	if session.Status != PurchaseStatusCompleted || session.AmountCents != 0 {
		t.Fatalf("expected a completed zero-total session, got status %q amount %d", session.Status, session.AmountCents)
	}

	enrolled, err := courses.NewRepo(pool).IsEnrolled(ctx, userID, courseID)
	if err != nil {
		t.Fatalf("check enrollment: %v", err)
	}
	if !enrolled {
		t.Fatal("expected a fully-discounted purchase to enroll the student")
	}
}
