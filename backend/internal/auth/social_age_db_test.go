package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSocialSignupRequiresAgeDeclaration(t *testing.T) {
	ctx := context.Background()
	h, pool := accountsHandler(t)
	h.cfg.SignupMode = config.SignupModeOpen
	email := "minor@" + testdomain.Domain
	p := &providerUser{ProviderUID: "g-age-1", Email: email, EmailVerified: true, Name: "M"}

	if _, _, err := h.findOrCreateSocialUser(ctx, "google", p, false); !errors.Is(err, errAgeDeclarationRequired) {
		t.Fatalf("undeclared sign-up err = %v, want errAgeDeclarationRequired", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE email = $1`, email).Scan(&n); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if n != 0 {
		t.Fatalf("undeclared sign-up wrote %d user rows", n)
	}

	userID, _, err := h.findOrCreateSocialUser(ctx, "google", p, true)
	if err != nil {
		t.Fatalf("declared sign-up: %v", err)
	}
	var declared bool
	if err := pool.QueryRow(ctx, `SELECT age_declared_at IS NOT NULL FROM users WHERE id = $1`, userID).Scan(&declared); err != nil {
		t.Fatalf("read age_declared_at: %v", err)
	}
	if !declared {
		t.Error("declared sign-up did not stamp age_declared_at")
	}

	again, _, err := h.findOrCreateSocialUser(ctx, "google", p, false)
	if err != nil || again != userID {
		t.Errorf("returning sign-in = %q, %v; want %q without a new declaration", again, err, userID)
	}
}
