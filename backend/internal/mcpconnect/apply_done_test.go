package mcpconnect

import (
	"context"
	"testing"
)

func TestApplyDone_Validation(t *testing.T) {
	rt := &Router{}
	ctx := context.Background()
	if err := rt.applyDone(ctx, mcpIdentity{}, map[string]any{}); err != nil {
		t.Errorf("no done list must be a no-op: %v", err)
	}
	for _, bad := range []any{
		[]any{"x"},
		[]any{map[string]any{"topic_tag": "a"}},
		[]any{map[string]any{"path_id": "p"}},
	} {
		if err := rt.applyDone(ctx, mcpIdentity{}, map[string]any{"done": bad}); err == nil {
			t.Errorf("done %v: expected a validation error", bad)
		}
	}
}
