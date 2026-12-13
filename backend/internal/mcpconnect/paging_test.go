package mcpconnect

import (
	"strings"
	"testing"
)

func TestPageArgs(t *testing.T) {
	limit, offset, err := pageArgs(map[string]any{}, 20, 100)
	if err != nil || limit != 20 || offset != 0 {
		t.Fatalf("defaults: %d %d %v", limit, offset, err)
	}
	if limit, offset, err = pageArgs(map[string]any{"limit": float64(3), "offset": "6"}, 20, 100); err != nil || limit != 3 || offset != 6 {
		t.Fatalf("given: %d %d %v", limit, offset, err)
	}
	for _, bad := range []map[string]any{{"limit": float64(0)}, {"limit": float64(101)}, {"limit": 2.5}, {"limit": "many"}, {"offset": float64(-1)}, {"offset": true}} {
		if _, _, err := pageArgs(bad, 20, 100); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
	p := pageOf([]int{1, 2, 3, 4}, 3, 6)
	if len(p.Items) != 3 || p.NextOffset == nil || *p.NextOffset != 9 {
		t.Fatalf("page with more: %+v", p)
	}
	if p := pageOf([]int{1, 2}, 3, 6); p.NextOffset != nil {
		t.Fatalf("last page must have no next_offset: %+v", p)
	}
	if n := nextOffset(0, 20, 20); n != nil {
		t.Fatalf("exact fit must end: %v", *n)
	}
	if _, err := resolveOp("get", map[string]any{actionArg: "mistakes", "limit": 3, "offset": 3}); err != nil {
		t.Fatalf("mistakes must take paging: %v", err)
	}
	if _, err := resolveOp("get", map[string]any{actionArg: "mistakes", "page": 2}); err == nil || !strings.Contains(err.Error(), "page") {
		t.Fatalf("unknown argument must be named: %v", err)
	}
}
