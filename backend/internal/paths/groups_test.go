package paths

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestUpdateGroupRequestValidate(t *testing.T) {
	two, name, bad := 2, "New", "a/b"
	cases := []struct {
		name string
		req  UpdateGroupRequest
		bad  string
	}{
		{"phase ok", UpdateGroupRequest{Path: []string{"P"}, Name: &name, EstimatedWeeks: &two}, ""},
		{"milestone hours", UpdateGroupRequest{Path: []string{"P", "M"}, EstimatedHours: &two}, ""},
		{"empty path", UpdateGroupRequest{}, "path"},
		{"slash in name", UpdateGroupRequest{Path: []string{"P"}, Name: &bad}, "name"},
		{"weeks on milestone", UpdateGroupRequest{Path: []string{"P", "M"}, EstimatedWeeks: &two}, "estimated_weeks"},
		{"hours on phase", UpdateGroupRequest{Path: []string{"P"}, EstimatedHours: &two}, "estimated_hours"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.req.validate()
			if (tc.bad == "") != (len(f) == 0) || (tc.bad != "" && f[tc.bad] == "") {
				t.Fatalf("fields = %v, want error on %q", f, tc.bad)
			}
		})
	}
}

// Renaming a phase moves its items and every group_meta key below it; a sibling's name is refused.
func TestUpdateGroupRenamesPhase(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	user := seedRoadmapUser(t, ctx, repo, "group-edit")
	rm := seedRoadmap(t, ctx, repo, user) // items a, b in P1/M1; c in P2/M2

	name, desc, weeks := "Basics", "Start here", 6
	meta, err := repo.UpdateGroup(ctx, rm.ID, UpdateGroupRequest{Path: []string{"P1"}, Name: &name, Description: &desc, EstimatedWeeks: &weeks})
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if _, old := meta["P1"]; old || meta["Basics/M1"].Description != nil || meta["Basics"].Description == nil || *meta["Basics"].EstimatedWeeks != 6 {
		t.Fatalf("meta not rekeyed: %+v", meta)
	}
	if _, ok := meta["Basics/M1"]; !ok {
		t.Fatalf("milestone key lost: %+v", meta)
	}
	items, _ := repo.ListItemsWithProgress(ctx, rm.ID, user)
	if items[0].GroupPath[0] != "Basics" || items[0].GroupPath[1] != "M1" || items[2].GroupPath[0] != "P2" {
		t.Fatalf("items = %v %v", items[0].GroupPath, items[2].GroupPath)
	}

	p2 := "P2"
	if _, err := repo.UpdateGroup(ctx, rm.ID, UpdateGroupRequest{Path: []string{"Basics"}, Name: &p2}); !errors.Is(err, ErrGroupExists) {
		t.Fatalf("sibling name: %v", err)
	}
	if _, err := repo.UpdateGroup(ctx, rm.ID, UpdateGroupRequest{Path: []string{"Nope"}, Description: &desc}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing group: %v", err)
	}
}

// target_role and skill_level set, keep (absent key) and clear ("").
func TestUpdatePathRoleAndSkill(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	user := seedRoadmapUser(t, ctx, repo, "role-edit")
	rm := seedRoadmap(t, ctx, repo, user)

	role, level, empty := "Backend Engineer", "advanced", ""
	got, err := repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{TargetRole: &role, SkillLevel: &level})
	if err != nil || got.TargetRole == nil || *got.TargetRole != role || got.SkillLevel == nil || *got.SkillLevel != level {
		t.Fatalf("set: %v %v err %v", got.TargetRole, got.SkillLevel, err)
	}
	name := "Renamed"
	if got, err = repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{Name: &name}); err != nil || got.TargetRole == nil {
		t.Fatalf("absent key must keep the role: %v err %v", got.TargetRole, err)
	}
	if got, err = repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{TargetRole: &empty, SkillLevel: &empty}); err != nil || got.TargetRole != nil || got.SkillLevel != nil {
		t.Fatalf("clear: %v %v err %v", got.TargetRole, got.SkillLevel, err)
	}
}
