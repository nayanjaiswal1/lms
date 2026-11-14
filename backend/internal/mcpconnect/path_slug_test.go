package mcpconnect

import "testing"

func TestWithPathSlugMakesPathIDOptional(t *testing.T) {
	in := map[string]any{
		"type":       "object",
		"properties": map[string]any{"path_id": map[string]any{"type": "string"}, "x": map[string]any{"type": "string"}},
		"required":   []string{"path_id", "x"},
	}
	out := withPathSlug(in)
	if _, ok := out["properties"].(map[string]any)["path_slug"]; !ok {
		t.Fatal("path_slug not advertised")
	}
	if req := out["required"].([]string); len(req) != 1 || req[0] != "x" {
		t.Fatalf("required = %v, want [x]", req)
	}
	if _, ok := in["properties"].(map[string]any)["path_slug"]; ok {
		t.Fatal("shared schema was mutated")
	}
}
