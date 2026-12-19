package mcpconnect

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdomain"

	"github.com/mindforge/backend/internal/testdb"
)

func TestRegisterAndGetClient(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	redirectURIs := []string{"https://client." + testdomain.Domain + "/callback"}
	created, err := repo.RegisterClient(ctx, "client-abc123", "Example MCP Client", redirectURIs)
	if err != nil {
		t.Fatalf("RegisterClient: %v", err)
	}
	if created.ClientID != "client-abc123" || created.ClientName != "Example MCP Client" {
		t.Fatalf("unexpected client returned: %+v", created)
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be populated by RETURNING")
	}

	got, err := repo.GetClient(ctx, "client-abc123")
	if err != nil {
		t.Fatalf("GetClient: %v", err)
	}
	if got.ClientName != "Example MCP Client" {
		t.Errorf("expected client_name %q, got %q", "Example MCP Client", got.ClientName)
	}
	if len(got.RedirectURIs) != 1 || got.RedirectURIs[0] != redirectURIs[0] {
		t.Errorf("expected redirect_uris %v, got %v", redirectURIs, got.RedirectURIs)
	}

	if _, err := repo.GetClient(ctx, "does-not-exist"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unregistered client, got %v", err)
	}
}

func TestRefreshRotationCASAndReuse(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var orgID, userID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('MCP Org', 'mcp-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("insert org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('mcp@`+testdomain.Domain+`', 'MCP User') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', 'active')`, orgID, userID); err != nil {
		t.Fatalf("insert member: %v", err)
	}
	if _, err := repo.RegisterClient(ctx, "cid", "Client", []string{"https://client." + testdomain.Domain + "/cb"}); err != nil {
		t.Fatalf("RegisterClient: %v", err)
	}
	exp := time.Now().Add(time.Hour)
	connID, err := repo.UpsertConnection(ctx, orgID, userID, "cid", []string{ScopeCoursesRead}, "h1", exp)
	if err != nil {
		t.Fatalf("UpsertConnection: %v", err)
	}

	if err := repo.RotateRefreshToken(ctx, connID, "h1", "h2", exp); err != nil {
		t.Fatalf("first rotation: %v", err)
	}

	if err := repo.RotateRefreshToken(ctx, connID, "h1", "h3", exp); err != nil {
		t.Fatalf("rotation inside the grace: %v", err)
	}
	if _, err := repo.GetConnectionByRefreshHash(ctx, "h2"); err != nil {
		t.Fatalf("previous token inside the grace must resolve: %v", err)
	}

	if _, err := pool.Exec(ctx, `UPDATE mcp_connections SET last_used_at = refresh_rotated_at + interval '1 second' WHERE id = $1`, connID); err != nil {
		t.Fatalf("mark used: %v", err)
	}
	if err := repo.RotateRefreshToken(ctx, connID, "h2", "h4", exp); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("stale rotation after use: want ErrInvalidGrant, got %v", err)
	}

	revoked, err := repo.RevokeOnRefreshReuse(ctx, "h2")
	if err != nil || !revoked {
		t.Fatalf("RevokeOnRefreshReuse: revoked=%v err=%v", revoked, err)
	}
	if _, err := repo.GetConnectionByRefreshHash(ctx, "h3"); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("revoked connection must not resolve, got %v", err)
	}
}

func TestConnectionLookupRequiresActiveUserAndMember(t *testing.T) {
	cases := []struct {
		name         string
		userStatus   string
		memberStatus string
		wantErr      error
	}{
		{"active user and member", "active", "active", nil},
		{"deactivated user", "deactivated", "active", ErrInvalidGrant},
		{"inactive org member", "active", "suspended", ErrInvalidGrant},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testdb.New(t)
			ctx := context.Background()
			repo := NewRepo(pool)

			var orgID, userID string
			if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('H01 Org', 'h01-org') RETURNING id`).Scan(&orgID); err != nil {
				t.Fatalf("insert org: %v", err)
			}
			if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, status) VALUES ('h01@`+testdomain.Domain+`', 'H01 User', $1) RETURNING id`, tc.userStatus).Scan(&userID); err != nil {
				t.Fatalf("insert user: %v", err)
			}
			if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', $3)`, orgID, userID, tc.memberStatus); err != nil {
				t.Fatalf("insert member: %v", err)
			}
			if _, err := repo.RegisterClient(ctx, "cid", "Client", []string{"https://client." + testdomain.Domain + "/cb"}); err != nil {
				t.Fatalf("RegisterClient: %v", err)
			}
			if _, err := repo.UpsertConnection(ctx, orgID, userID, "cid", []string{ScopeCoursesRead}, "rh", time.Now().Add(time.Hour)); err != nil {
				t.Fatalf("UpsertConnection: %v", err)
			}

			got, err := repo.GetConnectionByRefreshHash(ctx, "rh")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("want err %v, got %v", tc.wantErr, err)
			}
			if tc.wantErr == nil && got.UserID != userID {
				t.Fatalf("resolved wrong connection: %+v", got)
			}
		})
	}
}

func TestRevokeConnectionsOwnerScoped(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Rev Org', 'rev-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("insert org: %v", err)
	}
	users := make([]string, 2)
	for i := range users {
		email := "rev" + string(rune('a'+i)) + "@" + testdomain.Domain
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, email).Scan(&users[i]); err != nil {
			t.Fatalf("insert user: %v", err)
		}
	}
	conns := make([]string, 2)
	for i, u := range users {
		cid := "rev-client-" + string(rune('a'+i))
		if _, err := repo.RegisterClient(ctx, cid, "Client", []string{"https://client." + testdomain.Domain + "/cb"}); err != nil {
			t.Fatalf("RegisterClient: %v", err)
		}
		id, err := repo.UpsertConnection(ctx, orgID, u, cid, []string{"courses:read"}, "rev-hash-"+cid, time.Now().Add(time.Hour))
		if err != nil {
			t.Fatalf("UpsertConnection: %v", err)
		}
		conns[i] = id
	}

	n, err := repo.RevokeConnections(ctx, users[0], conns)
	if err != nil || n != 1 {
		t.Fatalf("RevokeConnections = %d, %v; want 1 (only own connection)", n, err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM mcp_connections WHERE id = $1`, conns[1]).Scan(&status); err != nil || status != "active" {
		t.Fatalf("foreign connection status = %q, %v; want active", status, err)
	}
}

func TestRevokeByTokenHash(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var orgID, userID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Revoke Org', 'revoke-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("insert org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('revoke@`+testdomain.Domain+`', 'Revoke User') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', 'active')`, orgID, userID); err != nil {
		t.Fatalf("insert member: %v", err)
	}
	if _, err := repo.RegisterClient(ctx, "rcid", "Client", []string{"https://client." + testdomain.Domain + "/cb"}); err != nil {
		t.Fatalf("RegisterClient: %v", err)
	}
	exp := time.Now().Add(time.Hour)
	connID, err := repo.UpsertConnection(ctx, orgID, userID, "rcid", []string{ScopeCoursesRead}, "refresh-h", exp)
	if err != nil {
		t.Fatalf("UpsertConnection: %v", err)
	}
	if err := repo.InsertAccessToken(ctx, connID, "access-h", exp); err != nil {
		t.Fatalf("InsertAccessToken: %v", err)
	}

	if err := repo.RevokeByTokenHash(ctx, "access-h"); err != nil {
		t.Fatalf("revoke access token: %v", err)
	}
	if _, err := repo.GetConnectionByAccessHash(ctx, "access-h"); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("revoked access token must not resolve, got %v", err)
	}
	if _, err := repo.GetConnectionByRefreshHash(ctx, "refresh-h"); err != nil {
		t.Fatalf("revoking an access token must leave the connection: %v", err)
	}

	if err := repo.RevokeByTokenHash(ctx, "refresh-h"); err != nil {
		t.Fatalf("revoke refresh token: %v", err)
	}
	if _, err := repo.GetConnectionByRefreshHash(ctx, "refresh-h"); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("revoked refresh token must end the connection, got %v", err)
	}
	if err := repo.RevokeByTokenHash(ctx, "unknown"); err != nil {
		t.Fatalf("unknown token is not an error (RFC 7009): %v", err)
	}
}
