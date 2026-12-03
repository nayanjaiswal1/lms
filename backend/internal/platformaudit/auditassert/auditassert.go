// Package auditassert is the test helper every platform write site's test uses
// to check the platform_audit_logs rows its actor produced.
package auditassert

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Rows returns "action target_type:target_id" for each row actorID wrote, oldest first.
func Rows(t *testing.T, pool *pgxpool.Pool, actorID string) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT action || ' ' || COALESCE(target_type, '') || ':' || COALESCE(target_id, '')
		   FROM platform_audit_logs WHERE actor_user_id = $1 ORDER BY id`, actorID)
	if err != nil {
		t.Fatalf("auditassert: query: %v", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("auditassert: scan: %v", err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("auditassert: rows: %v", err)
	}
	return out
}
