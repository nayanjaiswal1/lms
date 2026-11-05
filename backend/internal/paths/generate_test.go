package paths

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestDefaultTitle(t *testing.T) {
	cases := []struct{ name, role, goal, want string }{
		{"uses target role when set", "Backend Engineer", "get good at go", "Roadmap: Backend Engineer"},
		{"truncates long goal", "", "this is a very long goal description that definitely exceeds sixty characters in length", "Roadmap: this is a very long goal description that definitely exceed…"},
		{"uses short goal verbatim", "", "learn DSA", "Roadmap: learn DSA"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := defaultTitle(tc.role, tc.goal); got != tc.want {
				t.Errorf("defaultTitle(%q, %q) = %q, want %q", tc.role, tc.goal, got, tc.want)
			}
		})
	}
}

// The AI-output sanitization ladder runs before anything touches the catalog tables; a nil org skips matching,
// so this needs no DB.
func TestParseGeneratedSanitizes(t *testing.T) {
	raw := `{"phases":[
	  {"title":"Basics / Setup","description":"d","estimated_weeks":2,"milestones":[
	    {"title":"M","estimated_hours":4,"modules":[
	      {"title":"Intro to Go","description":"learn the basics","module_type":"course","estimated_minutes":45,"day":3},
	      {"title":"  ","module_type":"course"},
	      {"title":"Weird Type","module_type":"not_a_real_type"}]}]},
	  {"title":"Basics / Setup","milestones":[{"title":"M","modules":[{"title":"Again","module_type":"quiz"}]}]}]}`
	tree, err := ParseAndMatchGenerated(context.Background(), nil, nil, []byte(raw))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(tree.Items) != 3 {
		t.Fatalf("want 3 items (blank title dropped), got %d", len(tree.Items))
	}
	first, weird, again := tree.Items[0], tree.Items[1], tree.Items[2]
	if first.GroupPath[0] != "Basics - Setup" || first.GroupPath[1] != "M" || first.ItemType != ItemTypeCourse {
		t.Errorf("first = %+v", first)
	}
	if first.DayOffset == nil || *first.DayOffset != 2 {
		t.Errorf("day 3 must become day_offset 2: %+v", first.DayOffset)
	}
	if first.EstimatedMinutes == nil || *first.EstimatedMinutes != 45 || first.Description == nil || first.ResourceType != nil {
		t.Errorf("first fields = %+v", first)
	}
	if weird.ItemType != ItemTypeReading || weird.Description != nil || weird.EstimatedMinutes != nil {
		t.Errorf("invalid type must fall back to reading with empty extras: %+v", weird)
	}
	// duplicate phase titles stay distinct group_meta keys, and "/" never appears inside a key part
	if again.GroupPath[0] != "Basics - Setup (2)" {
		t.Errorf("duplicate phase title = %q", again.GroupPath[0])
	}
	if m := tree.GroupMeta["Basics - Setup"]; m.EstimatedWeeks == nil || *m.EstimatedWeeks != 2 {
		t.Errorf("phase meta = %+v", m)
	}
	if m := tree.GroupMeta["Basics - Setup/M"]; m.EstimatedHours == nil || *m.EstimatedHours != 4 {
		t.Errorf("milestone meta = %+v", m)
	}
	if _, err := ParseAndMatchGenerated(context.Background(), nil, nil, []byte(`{"phases":[]}`)); err == nil {
		t.Error("empty phases must fail")
	}
}

func TestTruncateKeepsRunes(t *testing.T) {
	if got := truncate("short", 200); got != "short" {
		t.Errorf("unchanged expected, got %q", got)
	}
	if got := truncate("ééé", 3); got != "é" { // 2 bytes each: cutting at 3 would split the second rune
		t.Errorf("truncate split a rune: %q", got)
	}
}

func TestValidateGenerateRequest(t *testing.T) {
	long := func(n int) string { return strings.Repeat("x", n) }
	ok := GenerateRequest{GoalDescription: "learn go"}
	cases := []struct {
		name  string
		mod   func(*GenerateRequest)
		field string // "" = valid
	}{
		{"minimal is valid", func(*GenerateRequest) {}, ""},
		{"blank goal", func(r *GenerateRequest) { r.GoalDescription = "   " }, "goal_description"},
		{"goal too long", func(r *GenerateRequest) { r.GoalDescription = long(maxGoalLen + 1) }, "goal_description"},
		{"title too long", func(r *GenerateRequest) { r.Title = long(maxItemTitleLen + 1) }, "title"},
		{"role too long", func(r *GenerateRequest) { r.TargetRole = long(maxRoleLen + 1) }, "target_role"},
		{"unknown skill level", func(r *GenerateRequest) { r.SkillLevel = "guru" }, "skill_level"},
		{"known skill level", func(r *GenerateRequest) { r.SkillLevel = "advanced" }, ""},
		{"negative weeks", func(r *GenerateRequest) { r.TimeframeWeeks = -3 }, "timeframe_weeks"},
		{"too many weeks", func(r *GenerateRequest) { r.TimeframeWeeks = MaxTimeframeWeeks + 1 }, "timeframe_weeks"},
		{"max weeks", func(r *GenerateRequest) { r.TimeframeWeeks = MaxTimeframeWeeks }, ""},
		{"too many focus areas", func(r *GenerateRequest) { r.FocusAreas = make([]string, maxFocusAreas+1) }, "focus_areas"},
		{"focus area too long", func(r *GenerateRequest) { r.FocusAreas = []string{long(maxFocusAreaLen + 1)} }, "focus_areas"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := ok
			tc.mod(&req)
			fields := validateGenerateRequest(req)
			if tc.field == "" {
				if len(fields) != 0 {
					t.Fatalf("want valid, got %v", fields)
				}
				return
			}
			if _, bad := fields[tc.field]; !bad || len(fields) != 1 {
				t.Fatalf("want only %q flagged, got %v", tc.field, fields)
			}
		})
	}
}

// AI output is capped so one runaway response can't bloat the tree or fan out into thousands of lookups.
func TestParseGeneratedCapsItemsAndDescriptions(t *testing.T) {
	var mods []string
	for i := 0; i < maxGeneratedItems+50; i++ {
		mods = append(mods, fmt.Sprintf(`{"title":"m%d","module_type":"reading"}`, i))
	}
	raw := fmt.Sprintf(`{"phases":[{"title":"P","description":%q,"milestones":[{"title":"M","modules":[%s]}]}]}`,
		strings.Repeat("d", maxGeneratedDescLen*3), strings.Join(mods, ","))
	tree, err := ParseAndMatchGenerated(context.Background(), nil, nil, []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Items) != maxGeneratedItems {
		t.Errorf("items = %d, want %d", len(tree.Items), maxGeneratedItems)
	}
	if d := tree.GroupMeta["P"].Description; d == nil || len(*d) != maxGeneratedDescLen {
		t.Errorf("phase description not capped: %v", d)
	}
	if _, err := ParseAndMatchGenerated(context.Background(), nil, nil, []byte(`nope`)); !errors.Is(err, ErrGeneratedInvalid) {
		t.Errorf("bad JSON must wrap ErrGeneratedInvalid, got %v", err)
	}
}

// A concurrent generation start is retryable, so it must map to 409 with a message, not a 500.
func TestGenerationBusyIsConflict(t *testing.T) {
	spec, ok := domainErrors[ErrGenerationBusy]
	if !ok || spec.Status != http.StatusConflict || spec.Message == "" {
		t.Fatalf("ErrGenerationBusy spec = %+v (mapped %v), want 409 with a message", spec, ok)
	}
}

func TestValidateItemPlacement(t *testing.T) {
	long := strings.Repeat("x", maxItemTitleLen+1)
	cases := []struct {
		name  string
		typ   string
		group []string
		bad   string
	}{
		{"ok", "lab", []string{"Phase", "Milestone"}, ""},
		{"clear group", "", []string{}, ""},
		{"bad type", "video", nil, "item_type"},
		{"three levels", "", []string{"a", "b", "c"}, "group_path"},
		{"slash", "", []string{"a/b"}, "group_path"},
		{"blank", "", []string{" "}, "group_path"},
		{"too long", "", []string{long}, "group_path"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var typ *string
			if tc.typ != "" {
				typ = &tc.typ
			}
			var group *[]string
			if tc.group != nil {
				group = &tc.group
			}
			fields := map[string]string{}
			validateItemPlacement(fields, typ, group)
			if (tc.bad == "") != (len(fields) == 0) || (tc.bad != "" && fields[tc.bad] == "") {
				t.Fatalf("fields = %v, want error on %q", fields, tc.bad)
			}
		})
	}
}
