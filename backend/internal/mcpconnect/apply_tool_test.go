package mcpconnect

import "testing"

// Every apply op must name a registered, non-destructive tool, or apply could dispatch to nothing
// or skip the confirm gate that callTool enforces on destructive tools.
func TestApplyOpsAreRegisteredWriteTools(t *testing.T) {
	for _, name := range applyOps {
		tool, ok := findTool(name)
		if !ok {
			t.Errorf("apply op %q is not a registered tool", name)
			continue
		}
		if tool.Destructive {
			t.Errorf("apply op %q is destructive and must not be batchable", name)
		}
	}
}

// A malformed op anywhere must reject the whole call before any op runs.
func TestParseApplyOpsRejectsBadPayloads(t *testing.T) {
	good := map[string]any{"op": "record_knowledge", "args": map[string]any{}}
	cases := map[string]map[string]any{
		"no ops":       {},
		"unknown op":   {"ops": []any{good, map[string]any{"op": "delete_path", "args": map[string]any{}}}},
		"missing args": {"ops": []any{map[string]any{"op": "log_mistake"}}},
		"not object":   {"ops": []any{"log_mistake"}},
	}
	for name, args := range cases {
		if _, err := parseApplyOps(args); err == nil {
			t.Errorf("%s: want error, got nil", name)
		}
	}
	steps, err := parseApplyOps(map[string]any{"ops": []any{good}})
	if err != nil || len(steps) != 1 || steps[0].op != "record_knowledge" {
		t.Errorf("valid payload: steps=%v err=%v", steps, err)
	}
}
