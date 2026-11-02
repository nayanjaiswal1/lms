package db_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/testdb"
)

func runMigrationFile(t *testing.T, pool *pgxpool.Pool, name string) error {
	t.Helper()
	sql, err := os.ReadFile("migrations/" + name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	_, err = pool.Exec(context.Background(), string(sql))
	return err
}

func scalar(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func mustExec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

// TestGroupsMigrationKeepsEveryRow rolls the schema back to batches / cohort
// groups, fills it with the old shape, and applies 010 again: every roster,
// message and assignment must survive with its id, the lead mentor must come
// from batches.mentor_id, and the hidden workspace batch must disappear while
// its project stays. Then the down migration must refuse (a group-less project
// has no batch to go back to) and, once that project is removed, round-trip.
func TestGroupsMigrationKeepsEveryRow(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	if err := runMigrationFile(t, pool, "010_groups.down.sql"); err != nil {
		t.Fatalf("down on an empty database: %v", err)
	}

	var org, owner, mentor, student, parent, child, batch, hidden string
	scanID := func(dst *string, query string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, query, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	scanID(&org, `INSERT INTO organizations (name, slug) VALUES ('Mig Org', 'mig-org') RETURNING id`)
	scanID(&owner, `INSERT INTO users (email, name) VALUES ('mig-owner@mindforge.test', 'owner') RETURNING id`)
	scanID(&mentor, `INSERT INTO users (email, name) VALUES ('mig-mentor@mindforge.test', 'mentor') RETURNING id`)
	scanID(&student, `INSERT INTO users (email, name) VALUES ('mig-student@mindforge.test', 'student') RETURNING id`)
	scanID(&parent, `INSERT INTO cohort_groups (org_id, name, slug, created_by) VALUES ($1, 'Class 10', 'class-10', $2) RETURNING id`, org, owner)
	scanID(&child, `INSERT INTO cohort_groups (org_id, parent_id, name, slug, created_by) VALUES ($1, $2, 'Section A', 'section-a', $3) RETURNING id`, org, parent, owner)
	scanID(&batch, `INSERT INTO batches (org_id, name, slug, created_by, cohort_group_id, mentor_id) VALUES ($1, 'Maths', 'section-a', $2, $3, $4) RETURNING id`, org, owner, child, mentor)
	scanID(&hidden, `INSERT INTO batches (org_id, name, slug, created_by) VALUES ($1, 'Project Workspaces', 'project-workspaces', $2) RETURNING id`, org, owner)
	mustExec(t, pool, `INSERT INTO batch_members (batch_id, user_id, role) VALUES ($1, $2, 'student'), ($1, $3, 'mentor')`, batch, student, mentor)
	mustExec(t, pool, `INSERT INTO batch_messages (batch_id, sender_id, body) VALUES ($1, $2, 'hello')`, batch, student)
	mustExec(t, pool, `INSERT INTO project_assignments (org_id, batch_id, title, slug, created_by) VALUES ($1, $2, 'Real', 'real', $3), ($1, $4, 'Workspace', 'ws', $3)`, org, batch, owner, hidden)
	mustExec(t, pool, `INSERT INTO content_assignments (content_type, content_id, assignee_type, assignee_id)
		VALUES ('assessment', gen_random_uuid(), 'batch', $1), ('assessment', gen_random_uuid(), 'cohort_group', $2)`, batch, parent)

	if err := runMigrationFile(t, pool, "010_groups.sql"); err != nil {
		t.Fatalf("up on old-shape data: %v", err)
	}

	checks := []struct {
		name  string
		query string
		want  int
	}{
		{"groups: 2 cohort groups + 1 batch, hidden batch dropped", `SELECT count(*) FROM groups`, 3},
		{"batch keeps its id and parent", `SELECT count(*) FROM groups WHERE id = '` + batch + `' AND parent_id = '` + child + `'`, 1},
		{"members: student + mentor (mentor_id merged into the roster row)", `SELECT count(*) FROM group_members`, 2},
		{"mentor_id became the lead", `SELECT count(*) FROM group_members WHERE user_id = '` + mentor + `' AND role = 'mentor' AND is_lead`, 1},
		{"messages renamed in place", `SELECT count(*) FROM group_messages WHERE group_id = '` + batch + `'`, 1},
		{"project on the hidden batch is group-less", `SELECT count(*) FROM project_assignments WHERE group_id IS NULL AND slug = 'ws'`, 1},
		{"project on a real batch keeps its group", `SELECT count(*) FROM project_assignments WHERE group_id = '` + batch + `'`, 1},
		{"assignee types folded into 'group'", `SELECT count(*) FROM content_assignments WHERE assignee_type = 'group'`, 2},
		{"old tables are gone", `SELECT count(*) FROM information_schema.tables WHERE table_name IN ('batches', 'cohort_groups', 'batch_members')`, 0},
		{"groups.manage exists", `SELECT count(*) FROM permissions WHERE code = 'groups.manage'`, 1},
	}
	for _, c := range checks {
		if got := scalar(t, pool, c.query); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}

	err := runMigrationFile(t, pool, "010_groups.down.sql")
	if err == nil || !strings.Contains(err.Error(), "without a group") {
		t.Fatalf("down with a group-less project: err = %v, want a refusal", err)
	}
	mustExec(t, pool, `DELETE FROM project_assignments WHERE group_id IS NULL`)
	mustExec(t, pool, `DELETE FROM group_members WHERE group_id IN (SELECT parent_id FROM groups WHERE parent_id IS NOT NULL)`)
	if err := runMigrationFile(t, pool, "010_groups.down.sql"); err != nil {
		t.Fatalf("down after cleanup: %v", err)
	}
	if got := scalar(t, pool, `SELECT count(*) FROM batches`); got != 1 {
		t.Errorf("down: batches = %d, want 1 (leaf group)", got)
	}
	if got := scalar(t, pool, `SELECT count(*) FROM cohort_groups`); got != 2 {
		t.Errorf("down: cohort_groups = %d, want 2 (groups with children)", got)
	}
	if err := runMigrationFile(t, pool, "010_groups.sql"); err != nil {
		t.Fatalf("up after down: %v", err)
	}
	if got := scalar(t, pool, `SELECT count(*) FROM groups`); got != 3 {
		t.Errorf("round trip: groups = %d, want 3", got)
	}
}
