package paths

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestValidateIcons(t *testing.T) {
	ok, bad := "rocket", "../evil"
	if f := validateIcons(&ok, map[string]string{"Phase 1": "brain", "Phase 2": ""}); len(f) != 0 {
		t.Errorf("allowed icons rejected: %v", f)
	}
	if f := validateIcons(&bad, map[string]string{"P": "nope"}); f["icon"] == "" || f["group_icons"] == "" {
		t.Errorf("unknown names accepted: %v", f)
	}
}

// Icons persist on the path and in group_meta; "" clears; unrelated group_meta fields survive.
func TestUpdatePathIcons(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	var owner string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('ic@x.io', 'U') RETURNING id`).Scan(&owner); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	icon := "rocket"
	p, err := repo.CreatePath(ctx, owner, "icon-path", CreatePathRequest{Name: "Icon path", Icon: &icon})
	if err != nil || p.Icon == nil || *p.Icon != "rocket" {
		t.Fatalf("create with icon: %v %v", p.Icon, err)
	}
	weeks := 3
	if _, err := pool.Exec(ctx, `UPDATE paths SET group_meta = $2 WHERE id = $1`, p.ID,
		map[string]GroupMeta{"Basics": {EstimatedWeeks: &weeks}}); err != nil {
		t.Fatalf("seed group_meta: %v", err)
	}
	p, err = repo.UpdatePath(ctx, p.ID, UpdatePathRequest{GroupIcons: map[string]string{"Basics": "brain", "Arrays": "code"}})
	if err != nil {
		t.Fatalf("update group icons: %v", err)
	}
	if m := p.GroupMeta["Basics"]; m.Icon == nil || *m.Icon != "brain" || m.EstimatedWeeks == nil || *m.EstimatedWeeks != 3 {
		t.Errorf("Basics meta = %+v, want icon brain and weeks kept", m)
	}
	if p.Icon == nil || *p.Icon != "rocket" {
		t.Errorf("path icon changed by a group-only update: %v", p.Icon)
	}
	empty := ""
	p, err = repo.UpdatePath(ctx, p.ID, UpdatePathRequest{Icon: &empty, GroupIcons: map[string]string{"Arrays": ""}})
	if err != nil || p.Icon != nil || p.GroupMeta["Arrays"].Icon != nil {
		t.Errorf("clear: icon=%v arrays=%+v err=%v", p.Icon, p.GroupMeta["Arrays"], err)
	}
}

// Every icon the backfill picks must be one the allow-list (and so the frontend) knows.
func TestBackfillIconsAreAllowed(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO paths (name, slug, category, is_system, kind) VALUES
		('Blind 75', 'ic-blind', 'dsa', true, 'list'), ('Plain', 'ic-plain', NULL, true, 'list')`); err != nil {
		t.Fatalf("seed paths: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO path_items (path_id, title, topic_tag, category, order_index)
		SELECT id, 'x', 'ic-x', 'Dynamic Programming', 0 FROM paths WHERE slug = 'ic-blind'`); err != nil {
		t.Fatalf("seed item: %v", err)
	}
	if _, err := pool.Exec(ctx, `SELECT apply_path_icons()`); err != nil {
		t.Fatalf("backfill: %v", err)
	}
	rows, err := pool.Query(ctx, `SELECT icon FROM paths WHERE slug LIKE 'ic-%'
		UNION ALL SELECT v ->> 'icon' FROM paths, jsonb_each(group_meta) AS e(k, v) WHERE slug LIKE 'ic-%'`)
	if err != nil {
		t.Fatalf("read icons: %v", err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var icon *string
		if err := rows.Scan(&icon); err != nil || icon == nil || !pathIcons[*icon] {
			t.Errorf("icon %v (err %v) is not allowed", icon, err)
		}
		n++
	}
	if n != 3 {
		t.Errorf("got %d icons, want 2 paths + 1 group", n)
	}
}

// A duration written into a title moves to duration_days; titles that merely contain a number are left alone.
func TestApplyPathDurations(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	cases := []struct {
		slug, name, wantName string
		wantDays             int
	}{
		{"d-1", "System Design Mental Models 12-week Roadmap", "System Design Mental Models Roadmap", 84},
		{"d-2", "Backend Basics (90 days)", "Backend Basics", 90},
		{"d-3", "30-Day Sprint", "Sprint", 30},
		{"d-4", "12-Week System Design Roadmap", "System Design Roadmap", 84},
		{"d-5", "30 Days of Code", "30 Days of Code", 0},
		{"d-6", "Blind 75", "Blind 75", 0},
		{"d-7", "System Design Mental Models — 12 Week Roadmap", "System Design Mental Models Roadmap", 84},
	}
	for _, c := range cases {
		if _, err := pool.Exec(ctx, `INSERT INTO paths (name, slug, is_system, kind) VALUES ($1, $2, true, 'list')`, c.name, c.slug); err != nil {
			t.Fatalf("seed %s: %v", c.slug, err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO paths (name, slug, description, is_system, kind) VALUES
		('LeetCode 150 Roadmap', 'd-desc', '90-day plan covering 150 problems.', true, 'list')`); err != nil {
		t.Fatalf("seed d-desc: %v", err)
	}
	cases = append(cases, struct {
		slug, name, wantName string
		wantDays             int
	}{"d-desc", "LeetCode 150 Roadmap", "LeetCode 150 Roadmap", 90})
	if _, err := pool.Exec(ctx, `SELECT apply_path_durations()`); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for _, c := range cases {
		var name string
		var days *int
		if err := pool.QueryRow(ctx, `SELECT name, duration_days FROM paths WHERE slug = $1`, c.slug).Scan(&name, &days); err != nil {
			t.Fatalf("read %s: %v", c.slug, err)
		}
		if name != c.wantName || (c.wantDays == 0) != (days == nil) || (days != nil && *days != c.wantDays) {
			t.Errorf("%s: got %q / %v, want %q / %d", c.slug, name, days, c.wantName, c.wantDays)
		}
	}
}
