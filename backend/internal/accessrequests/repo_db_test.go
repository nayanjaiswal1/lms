package accessrequests

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/platformsettings"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestSubmitNotifiesActiveSuperAdminsOnce: only active super_admins who have not
// opted out get the notice, and a refresh of the same pending request does not re-notify them.
func TestSubmitNotifiesActiveSuperAdminsOnce(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	for _, u := range []struct{ email, role, status string }{
		{"ar-admin@" + testdomain.Domain, "super_admin", "active"},
		{"ar-muted@" + testdomain.Domain, "super_admin", "active"},
		{"ar-gone@" + testdomain.Domain, "super_admin", "suspended"},
		{"ar-user@" + testdomain.Domain, "user", "active"},
	} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO users (email, name, platform_role, status) VALUES ($1, 'U', $2, $3)`,
			u.email, u.role, u.status); err != nil {
			t.Fatalf("seed user %s: %v", u.email, err)
		}
	}

	var mutedID string
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, "ar-muted@"+testdomain.Domain).Scan(&mutedID); err != nil {
		t.Fatalf("muted id: %v", err)
	}
	if err := repo.SetNotify(ctx, mutedID, false); err != nil {
		t.Fatalf("set notify: %v", err)
	}

	for range 2 {
		if err := repo.Submit(ctx, "https://app.test", "new@"+testdomain.Domain, "New Person", "keen"); err != nil {
			t.Fatalf("submit: %v", err)
		}
	}

	rows, err := pool.Query(ctx,
		`SELECT payload->>'to' FROM jobs WHERE idempotency_key LIKE 'access_request_admin:%'`)
	if err != nil {
		t.Fatalf("query jobs: %v", err)
	}
	defer rows.Close()
	var to []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("scan: %v", err)
		}
		to = append(to, s)
	}
	if len(to) != 1 || to[0] != "ar-admin@"+testdomain.Domain {
		t.Fatalf("notified = %v, want only the active, opted-in super_admin, once", to)
	}
}

// TestSignupModeSavedValueWinsOverEnv: SIGNUP_MODE is only the starting value;
// a mode saved from the UI replaces it, and the CHECK rejects anything else.
func TestSignupModeSavedValueWinsOverEnv(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	got, err := platformsettings.SignupMode(ctx, pool, config.SignupModeClosed)
	if err != nil || got != config.SignupModeClosed {
		t.Fatalf("unsaved mode = %q, %v; want the env fallback", got, err)
	}
	var adminID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name, platform_role) VALUES ($1, 'A', 'super_admin') RETURNING id`,
		"mode-admin@"+testdomain.Domain).Scan(&adminID); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	if err := platformsettings.SetSignupMode(ctx, pool, config.SignupModeOpen, adminID); err != nil {
		t.Fatalf("set open: %v", err)
	}
	closed, err := platformsettings.SignupClosed(ctx, pool, config.SignupModeClosed)
	if err != nil || closed {
		t.Fatalf("closed = %v, %v after saving open over a closed env", closed, err)
	}
	if err := platformsettings.SetSignupMode(ctx, pool, "wide-open", adminID); err == nil {
		t.Fatal("an unknown mode should be rejected by the CHECK")
	}
	// Only the accepted change is audited, with the mode it replaced.
	if got, want := auditassert.Rows(t, pool, adminID), []string{"signup_mode.set setting:signup_mode"}; !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}

// Approving and declining a request are audited with the reviewer as actor; the
// approve also needs the reviewer to be able to invite into the default org.
func TestReviewIsAudited(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var orgID, owner string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, status) VALUES ('AR Org', 'ar-org', 'active') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role) VALUES ($1, 'O', 'super_admin') RETURNING id`, "ar-rev@"+testdomain.Domain).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'owner', 'active')`, orgID, owner); err != nil {
		t.Fatal(err)
	}
	var approve, decline string
	for email, id := range map[string]*string{"ar-yes@" + testdomain.Domain: &approve, "ar-no@" + testdomain.Domain: &decline} {
		if err := pool.QueryRow(ctx, `INSERT INTO access_requests (email, name) VALUES ($1, 'Requester') RETURNING id`, email).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Approve(ctx, orgID, approve, owner); err != nil {
		t.Fatal(err)
	}
	if err := repo.Decline(ctx, decline, owner); err != nil {
		t.Fatal(err)
	}
	if err := repo.Decline(ctx, decline, owner); !errors.Is(err, ErrNotFound) { // already decided: no second row
		t.Fatalf("repeat decline: %v", err)
	}
	want := []string{"access_request.approved access_request:" + approve, "access_request.declined access_request:" + decline}
	if got := auditassert.Rows(t, pool, owner); !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}
