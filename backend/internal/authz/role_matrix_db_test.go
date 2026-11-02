package authz

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/testdb"
)

const roleMatrixGolden = "testdata/role_matrix.golden.json"

// systemRoleMatrix loads every system role's granted permission codes.
func systemRoleMatrix(t *testing.T, pool *pgxpool.Pool) map[string][]string {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT r.name, coalesce(array_agg(p.code ORDER BY p.code) FILTER (WHERE p.code IS NOT NULL), '{}')
		 FROM roles r
		 LEFT JOIN role_permissions rp ON rp.role_id = r.id
		 LEFT JOIN permissions p ON p.id = rp.permission_id
		 WHERE r.is_system GROUP BY r.name`)
	if err != nil {
		t.Fatalf("query role matrix: %v", err)
	}
	defer rows.Close()
	got := map[string][]string{}
	for rows.Next() {
		var name string
		var codes []string
		if err := rows.Scan(&name, &codes); err != nil {
			t.Fatalf("scan role matrix: %v", err)
		}
		got[name] = codes
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate role matrix: %v", err)
	}
	return got
}

// TestSystemRoleMatrix_Golden pins the full system role -> permission matrix
// of a fully migrated database. Any grant change in a migration must update
// testdata/role_matrix.golden.json (UPDATE_GOLDEN=1 go test -run
// TestSystemRoleMatrix_Golden ./internal/authz rewrites it) and docs/rbac.md §3.
func TestSystemRoleMatrix_Golden(t *testing.T) {
	got := systemRoleMatrix(t, testdb.New(t))
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		b, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatalf("marshal golden: %v", err)
		}
		if err := os.WriteFile(roleMatrixGolden, append(b, '\n'), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	raw, err := os.ReadFile(roleMatrixGolden)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var want map[string][]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("parse golden: %v", err)
	}
	for _, role := range []string{"viewer", "member", "instructor", "mentor", "tenant_admin", "org_owner", "support_agent"} {
		if _, ok := want[role]; !ok {
			t.Errorf("golden is missing system role %s", role)
		}
	}
	if !reflect.DeepEqual(got, want) {
		b, _ := json.MarshalIndent(got, "", "  ")
		t.Fatalf("system role matrix drifted from %s; got:\n%s", roleMatrixGolden, b)
	}
}
