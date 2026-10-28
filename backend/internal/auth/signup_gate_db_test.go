package auth

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Closed sign-ups admit only allowlisted emails and people holding a live
// invite; an expired or revoked invite no longer counts.
func TestCanCreateAccount_ClosedSignups(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	owner := "owner@" + testdomain.Domain
	cfg := &config.Config{SignupMode: config.SignupModeClosed, SignupAllowedEmails: []string{owner}}

	var orgID, inviterID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('gate-org', 'G') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('inviter@`+testdomain.Domain+`', 'I') RETURNING id`).Scan(&inviterID); err != nil {
		t.Fatalf("seed inviter: %v", err)
	}
	invite := func(email, expires, revoked string) {
		t.Helper()
		if _, err := pool.Exec(ctx,
			`INSERT INTO org_invites (org_id, email, role, invited_by_user_id, token_hash, expires_at, revoked_at)
			 VALUES ($1, $2, 'learner', $3, gen_random_uuid()::text, now() + $4::interval, `+revoked+`)`,
			orgID, email, inviterID, expires); err != nil {
			t.Fatalf("seed invite %s: %v", email, err)
		}
	}
	invite("invited@"+testdomain.Domain, "7 days", "NULL")
	invite("expired@"+testdomain.Domain, "-1 day", "NULL")
	invite("revoked@"+testdomain.Domain, "7 days", "now()")

	for email, want := range map[string]bool{
		"OWNER@" + testdomain.Domain:    true,
		"invited@" + testdomain.Domain:  true,
		"expired@" + testdomain.Domain:  false,
		"revoked@" + testdomain.Domain:  false,
		"stranger@" + testdomain.Domain: false,
	} {
		got, err := CanCreateAccount(ctx, pool, cfg, email)
		if err != nil {
			t.Fatalf("%s: %v", email, err)
		}
		if got != want {
			t.Errorf("CanCreateAccount(%s) = %v, want %v", email, got, want)
		}
	}

	open := &config.Config{SignupMode: config.SignupModeOpen}
	if ok, err := CanCreateAccount(ctx, pool, open, "stranger@"+testdomain.Domain); err != nil || !ok {
		t.Errorf("open sign-ups rejected a stranger: ok=%v err=%v", ok, err)
	}
}
