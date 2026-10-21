package mcpconnect

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestAuthCodeStoredHashed: the code is only ever at rest as a hash, yet
// round-trips through ConsumeAuthCode by its raw value, once.
func TestAuthCodeStoredHashed(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var orgID, userID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('MCP Hash Org', 'mcp-hash-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("insert org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('mcphash@`+testdomain.Domain+`', 'U') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if err := repo.InsertAuthCode(ctx, AuthCode{Code: "raw-code", ClientID: "c", OrgID: orgID, UserID: userID, ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatalf("InsertAuthCode: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM auth_tokens WHERE purpose='mcp_auth_code' AND token_hash='raw-code'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("code stored in plaintext (n=%d, err=%v)", n, err)
	}
	got, err := repo.ConsumeAuthCode(ctx, "raw-code")
	if err != nil || got.Code != "raw-code" {
		t.Fatalf("ConsumeAuthCode = %+v, %v", got, err)
	}
	if _, err := repo.ConsumeAuthCode(ctx, "raw-code"); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("second consume err = %v, want ErrInvalidGrant", err)
	}
}
