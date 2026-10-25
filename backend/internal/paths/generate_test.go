package paths

import (
	"context"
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
	      {"title":"Intro to Go","description":"learn the basics","module_type":"course","estimated_minutes":45},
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
