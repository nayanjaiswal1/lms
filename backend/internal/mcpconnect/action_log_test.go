package mcpconnect

import (
	"context"
	"testing"
)

// ponytail: DB test infra now exists via internal/testdb (see repo_db_test.go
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
	result := map[string]any{"id": "real-id"}
	spoof := map[string]any{"event_id": "victim-id"}
	if got := extractTargetID("create_sheet", spoof, result); got != "real-id" {
		t.Fatalf("create_sheet target = %q, want real-id", got)
	}
	if got := extractTargetID("add_sheet_item", spoof, result); got != "real-id" {
		t.Fatalf("add_sheet_item target = %q, want real-id", got)
	}
	if got := extractTargetID("update_calendar_event", spoof, result); got != "victim-id" {
		t.Fatalf("update_calendar_event target = %q, want victim-id (args authoritative)", got)
	}
}
