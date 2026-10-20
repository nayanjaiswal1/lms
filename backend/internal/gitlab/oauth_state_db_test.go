package gitlab

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

// TestOAuthStateHashedAndBoundToUser covers two properties: the state is
// stored only as a hash, and a callback from a session other than the one
// that started the flow is rejected before any token exchange.
func TestOAuthStateHashedAndBoundToUser(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	orgID := seedTeamTestOrg(t, pool)
	owner := seedTeamTestUser(t, pool)
	attacker := seedTeamTestUser(t, pool)

	base, client := "https://gitlab.example.com", "cid"
	if err := repo.InsertOAuthState(ctx, GitlabOAuthState{
		State: "plain-state", OrgID: orgID, UserID: owner, Purpose: OAuthPurposeConnection,
		CodeVerifier: "v", BaseURL: &base, OAuthClientID: &client,
		ExpiresAt: time.Now().Add(time.Minute),
	}); err != nil {
		t.Fatalf("InsertOAuthState: %v", err)
	}

	var n int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM auth_tokens WHERE purpose='gitlab_oauth_state' AND token_hash = 'plain-state'`,
	).Scan(&n); err != nil || n != 0 {
		t.Fatalf("state stored in plaintext (n=%d, err=%v)", n, err)
	}
	if _, err := repo.GetOAuthState(ctx, "plain-state"); err != nil {
		t.Fatalf("GetOAuthState by raw value: %v", err)
	}

	svc := &Service{repo: repo}
	if _, err := svc.CompleteCallback(ctx, attacker, "plain-state", "code"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("callback from another user: err = %v, want ErrNotFound", err)
	}
}
