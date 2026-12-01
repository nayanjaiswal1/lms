package mcpconnect

import (
	"context"
	"errors"
	"testing"
)

// A tool behind a feature in preview is neither listed nor callable outside the
// group, and apply only offers the ops the caller can run.
func TestToolsList_FeaturePreview(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	userID := f.users["member"]
	id := allScopesIdentity(f.orgID, userID)
	if _, err := f.pool.Exec(ctx,
		`INSERT INTO feature_group_features (group_slug, feature_key) VALUES ('dev', 'knowledge_memory')`); err != nil {
		t.Fatalf("preview knowledge_memory: %v", err)
	}
	applyOffers := func(tools map[string]map[string]any, op string) bool {
		t.Helper()
		schema := tools["apply"]
		ops, _ := schema["properties"].(map[string]any)["ops"].(map[string]any)
		items, _ := ops["items"].(map[string]any)
		enum, _ := items["properties"].(map[string]any)["op"].(map[string]any)["enum"].([]any)
		for _, v := range enum {
			if v == op {
				return true
			}
		}
		return false
	}

	gated := []string{"get_interview_prep", "link_concept", "record_knowledge"}
	outside := listTools(t, f.rt, id)
	for _, name := range gated {
		if _, ok := outside[name]; ok {
			t.Errorf("outside the group, tools/list still offers %s", name)
		}
		if _, err := f.rt.callTool(ctx, id, name, map[string]any{actionArg: "plan"}); !errors.Is(err, errFeatureDisabled) {
			t.Errorf("%s: callTool err = %v, want errFeatureDisabled", name, err)
		}
	}
	if applyOffers(outside, "record_knowledge") || !applyOffers(outside, "log_mistake") {
		t.Errorf("outside the group, apply must offer log_mistake but not record_knowledge")
	}

	if _, err := f.pool.Exec(ctx,
		`INSERT INTO feature_group_members (group_slug, user_id) VALUES ('dev', $1)`, userID); err != nil {
		t.Fatalf("join group: %v", err)
	}
	inside := listTools(t, f.rt, id)
	for _, name := range gated {
		if _, ok := inside[name]; !ok {
			t.Errorf("group member does not see %s", name)
		}
	}
	if !applyOffers(inside, "record_knowledge") {
		t.Error("group member: apply must offer record_knowledge")
	}
}
