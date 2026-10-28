package assessment

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestAcceptInvitation_AssignsMemberRole(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	var orgID, inviter, learner, groupID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ('group-rbac', 'Group RBAC') RETURNING id`,
	).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	for local, id := range map[string]*string{"group-inviter": &inviter, "group-learner": &learner} {
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, local+"@"+testdomain.Domain, local,
		).Scan(id); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1, 'G', 'g', $2) RETURNING id`, orgID, inviter,
	).Scan(&groupID); err != nil {
		t.Fatalf("seed group: %v", err)
	}
	const raw = "group-rbac-token"
	email := "group-learner@" + testdomain.Domain
	if _, err := pool.Exec(ctx,
		`INSERT INTO group_invitations (group_id, org_id, email, invited_by, token_hash, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		groupID, orgID, email, inviter, hashToken(raw), time.Now().Add(time.Hour),
	); err != nil {
		t.Fatalf("seed invitation: %v", err)
	}

	if _, _, err := NewRepo(pool).AcceptInvitation(ctx, raw, learner, email); err != nil {
		t.Fatalf("accept: %v", err)
	}

	rows, err := pool.Query(ctx,
		`SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		 WHERE ur.user_id = $1 AND ur.org_id = $2 ORDER BY r.name`, learner, orgID)
	if err != nil {
		t.Fatalf("list roles: %v", err)
	}
	defer rows.Close()
	got := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got = append(got, n)
	}
	if !slices.Equal(got, []string{"member"}) {
		t.Fatalf("roles = %v, want [member]", got)
	}
}
