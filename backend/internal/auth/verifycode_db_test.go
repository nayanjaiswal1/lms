package auth

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdomain"
)

func TestVerifyCodeHappyPathIsSingleUse(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	uid := seedAccount(t, pool, "otp-happy")
	email := "otp-happy@" + testdomain.Domain

	_, code, err := issueEmailVerification(ctx, pool, uid, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	evID, gotUID, ok, err := checkVerifyCode(ctx, pool, email, code)
	if err != nil || !ok || gotUID != uid {
		t.Fatalf("right code: ok=%v uid=%q err=%v", ok, gotUID, err)
	}
	if err := h.completeEmailVerification(ctx, evID, uid); err != nil {
		t.Fatal(err)
	}
	var verified bool
	if err := pool.QueryRow(ctx, `SELECT email_verified FROM users WHERE id=$1`, uid).Scan(&verified); err != nil || !verified {
		t.Fatalf("email_verified=%v err=%v, want true", verified, err)
	}
	if _, _, ok, _ := checkVerifyCode(ctx, pool, email, code); ok {
		t.Fatal("a consumed code must not verify twice")
	}
}

func TestVerifyCodeLocksAfterMaxWrongGuesses(t *testing.T) {
	_, pool := accountsHandler(t)
	ctx := context.Background()
	uid := seedAccount(t, pool, "otp-lock")
	email := "otp-lock@" + testdomain.Domain

	_, code, err := issueEmailVerification(ctx, pool, uid, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < maxVerifyCodeAttempts; i++ {
		if _, _, ok, err := checkVerifyCode(ctx, pool, email, wrong); ok || err != nil {
			t.Fatalf("guess %d: ok=%v err=%v, want rejected", i, ok, err)
		}
	}
	// The correct code is now refused: the row is burned out, not just the guesses.
	if _, _, ok, _ := checkVerifyCode(ctx, pool, email, code); ok {
		t.Fatal("correct code accepted after the attempt cap was reached")
	}
}

func TestVerifyCodeSupersededAndExpired(t *testing.T) {
	_, pool := accountsHandler(t)
	ctx := context.Background()
	uid := seedAccount(t, pool, "otp-resend")
	email := "otp-resend@" + testdomain.Domain

	_, oldCode, _ := issueEmailVerification(ctx, pool, uid, time.Hour)
	_, newCode, err := issueEmailVerification(ctx, pool, uid, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if oldCode != newCode { // a collision is a 1-in-a-million coincidence, not a failure
		if _, _, ok, _ := checkVerifyCode(ctx, pool, email, oldCode); ok {
			t.Fatal("a superseded code must not verify")
		}
	}

	if _, err := pool.Exec(ctx,
		`UPDATE auth_tokens SET payload = jsonb_set(payload, '{code_exp}', to_jsonb($2::bigint))
		 WHERE user_id = $1 AND consumed_at IS NULL`, uid, time.Now().Add(-time.Minute).Unix()); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, _ := checkVerifyCode(ctx, pool, email, newCode); ok {
		t.Fatal("an expired code must not verify")
	}
	if _, _, ok, err := checkVerifyCode(ctx, pool, "nobody@"+testdomain.Domain, newCode); ok || err != nil {
		t.Fatalf("unknown email: ok=%v err=%v, want quiet rejection", ok, err)
	}
}
