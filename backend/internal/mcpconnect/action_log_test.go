package mcpconnect

import (
	"context"
	"testing"
)

// DB test infra now exists via internal/testdb (see repo_db_test.go
// in this package) — this file predates it and stays pure-Go on purpose,
// covering the one non-DB branch worth a check: isRevertible must never let
// a matched-existing result (a tool call resolving to a pre-existing row
// instead of a new one) come back as revertible, since Revert would
// otherwise delete/soft-delete a row the call didn't create.

type fakeMatchedResult struct{ matched bool }

func (r fakeMatchedResult) IsMatchedExisting() bool { return r.matched }

func TestIsRevertible(t *testing.T) {
	toolWithRevert := mcpTool{Revert: func(_ context.Context, _ *Router, _ mcpIdentity, _ ActionLogEntry) error { return nil }}
	toolWithoutRevert := mcpTool{}

	cases := []struct {
		name   string
		tool   mcpTool
		result any
		want   bool
	}{
		{"no revert closure at all", toolWithoutRevert, "anything", false},
		{"revert closure, plain result", toolWithRevert, "some-course-json", true},
		{"revert closure, freshly created", toolWithRevert, fakeMatchedResult{matched: false}, true},
		{"revert closure, matched existing", toolWithRevert, fakeMatchedResult{matched: true}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isRevertible(c.tool, c.result); got != c.want {
				t.Errorf("isRevertible() = %v, want %v", got, c.want)
			}
		})
	}
}

// A caller-supplied event_id/module_id arg must not redirect the revert target
// of a create tool; update tools still take the target from their args.
func TestExtractTargetID_CreateToolsUseResultID(t *testing.T) {
	const victimID = "11111111-1111-1111-1111-111111111111"
	result := map[string]any{"id": "real-id"}
	spoof := map[string]any{"event_id": victimID}
	if got := extractTargetID("create_path", spoof, result); got != "real-id" {
		t.Fatalf("create_path target = %q, want real-id", got)
	}
	if got := extractTargetID("add_path_items", spoof, result); got != "real-id" {
		t.Fatalf("add_path_items target = %q, want real-id", got)
	}
	if got := extractTargetID("update_calendar_event", spoof, result); got != victimID {
		t.Fatalf("update_calendar_event target = %q, want victimID (args authoritative)", got)
	}
}

// target_id is a uuid column: a topic_tag slug must not become the target, or
// the whole audit-log insert fails.
func TestExtractTargetID_SkipsNonUUIDArgs(t *testing.T) {
	if got := extractTargetID("log_mistake", map[string]any{"topic_tag": "min-stack"}, map[string]any{}); got != "" {
		t.Fatalf("target = %q, want empty", got)
	}
}
