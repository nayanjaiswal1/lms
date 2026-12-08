package mcpconnect

import "testing"

func TestApplyNeverReachesDestructiveOps(t *testing.T) {
	s, _ := findSpec("apply")
	for _, a := range s.Actions {
		if op, _ := findTool(a.Op); op.Destructive {
			t.Errorf("apply %s reaches destructive %s", a.Key, a.Op)
		}
	}
}

func TestParseApplyOpsRejectsBadPayloads(t *testing.T) {
	good := map[string]any{"op": "knowledge", "args": map[string]any{}}
	cases := map[string]map[string]any{
		"no ops":       {},
		"unknown op":   {"ops": []any{good, map[string]any{"op": "path", "args": map[string]any{}}}},
		"missing args": {"ops": []any{map[string]any{"op": "mistake"}}},
		"not object":   {"ops": []any{"mistake"}},
	}
	for name, args := range cases {
		if _, err := parseApplyOps(args); err == nil {
			t.Errorf("%s: want error, got nil", name)
		}
	}
	steps, err := parseApplyOps(map[string]any{"ops": []any{good}})
	if err != nil || len(steps) != 1 || steps[0].tool.Name != "record_knowledge" {
		t.Errorf("valid payload: steps=%v err=%v", steps, err)
	}
}
