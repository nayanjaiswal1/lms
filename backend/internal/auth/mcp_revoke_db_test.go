package auth

import (
	"context"
	"testing"
)

func seedMCPConnection(t *testing.T, h *Handler, userID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := h.pool.Exec(ctx,
		`INSERT INTO mcp_clients (client_id, client_name, redirect_uris) VALUES ('c1', 'C', '{}')
		 ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed mcp client: %v", err)
	}
	if _, err := h.pool.Exec(ctx,
		`INSERT INTO mcp_connections (org_id, user_id, client_id, refresh_token_hash, refresh_token_expires_at)
		 VALUES ((SELECT id FROM organizations LIMIT 1), $1, 'c1', 'h', now() + interval '1 day')`, userID); err != nil {
		t.Fatalf("seed mcp connection: %v", err)
	}
}

func activeMCP(t *testing.T, h *Handler, userID string) int {
	t.Helper()
	var n int
	if err := h.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM mcp_connections WHERE user_id = $1 AND status = 'active'`, userID).Scan(&n); err != nil {
		t.Fatalf("count mcp: %v", err)
	}
	return n
}

func TestCredentialChangeRevokesMCPConnections(t *testing.T) {
	ctx := context.Background()
	for name, revoke := range map[string]func(*Handler, string) error{
		"password change": func(h *Handler, id string) error { _, err := h.applyPasswordChange(ctx, id, "x"); return err },
		"logout all":      func(h *Handler, id string) error { return revokeAllSessions(ctx, h.pool, id) },
	} {
		t.Run(name, func(t *testing.T) {
			h, userID := newMFAHandler(t)
			if _, err := h.pool.Exec(ctx, `INSERT INTO organizations (slug, name) VALUES ('org-one', 'O')`); err != nil {
				t.Fatalf("seed org: %v", err)
			}
			seedMCPConnection(t, h, userID)
			if err := revoke(h, userID); err != nil {
				t.Fatalf("revoke: %v", err)
			}
			if n := activeMCP(t, h, userID); n != 0 {
				t.Fatalf("active mcp connections = %d, want 0", n)
			}
		})
	}
}
