package mcpconnect

import "testing"

// Every apply op must name a registered tool whose every operation is a non-destructive write, or apply
// could dispatch to nothing or skip the confirm gate that callTool enforces on destructive tools.
func TestApplyOpsAreRegisteredWriteTools(t *testing.T) {
	for _, name := range applyOps {
		spec, ok := findSpec(name)
		if !ok || spec.ReadOnly {
			t.Errorf("apply op %q is not a registered write tool", name)
			continue
		}
		for _, a := range spec.actions() {
			if op, _ := findTool(a.Op); op.Destructive {
				t.Errorf("apply op %q can reach destructive %s", name, a.Op)
			}
		}
	}
	for _, name := range legacyApplyOps {
		if op, ok := findTool(name); !ok || op.Destructive {
			t.Errorf("legacy apply op %q must be a registered non-destructive operation", name)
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
		"no action":    {"ops": []any{good, map[string]any{"op": "save_lesson", "args": map[string]any{}}}},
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
