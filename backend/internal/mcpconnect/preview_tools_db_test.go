package mcpconnect

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestToolsList_FeaturePreview(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	userID := f.users["member"]
	id := allScopesIdentity(f.orgID, userID)
	if _, err := f.pool.Exec(ctx,
		`INSERT INTO feature_group_features (group_slug, feature_key) VALUES ('dev', 'knowledge_memory'), ('dev', 'interview_prep')`); err != nil {
		t.Fatalf("preview features: %v", err)
	}
	offers := func(tools map[string]map[string]any, tool, action string) bool {
		t.Helper()
		props, _ := tools[tool]["properties"].(map[string]any)
		key := props[actionArg]
		if ops, ok := props["ops"].(map[string]any); ok {
			key = ops["items"].(map[string]any)["properties"].(map[string]any)["op"]
		}
		m, _ := key.(map[string]any)
		enum, _ := m["enum"].([]any)
		for _, v := range enum {
			if v == action {
				return true
			}
		}
		return false
	}

	enabled := map[string]bool{"get/prep_plan": false, "apply/link_concept": false, "apply/knowledge": false, "apply/mistake": true}
	check := func(tools map[string]map[string]any, inGroup bool) {
		t.Helper()
		for k, always := range enabled {
			tool, action, _ := strings.Cut(k, "/")
			if got := offers(tools, tool, action); got != (always || inGroup) {
				t.Errorf("inGroup=%v: %s offered=%v", inGroup, k, got)
			}
		}
	}
	check(listTools(t, f.rt, id), false)
	if _, err := f.rt.callTool(ctx, id, "get", map[string]any{actionArg: "prep_plan"}); !errors.Is(err, errFeatureDisabled) {
		t.Errorf("get prep_plan: err = %v, want errFeatureDisabled", err)
	}

	if _, err := f.pool.Exec(ctx,
		`INSERT INTO feature_group_members (group_slug, user_id) VALUES ('dev', $1)`, userID); err != nil {
		t.Fatalf("join group: %v", err)
	}
	check(listTools(t, f.rt, id), true)
}
