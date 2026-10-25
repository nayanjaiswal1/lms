package mcpconnect

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testredis"
)

func callPublic(t *testing.T, p *PublicRouter, method string, params any) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	rec := httptest.NewRecorder()
	p.handle(rec, httptest.NewRequest(http.MethodPost, "/mcp/public", bytes.NewReader(body)))
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v (%s)", method, err, rec.Body.String())
	}
	return out
}

// tools/list offers only the public tools; a private roadmap and an unknown kind are "not found"; a public
// roadmap is readable with positions.
func TestPublicMCPExposesOnlyPublicSubjects(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var owner string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('mcp-public@example.test', 'M') RETURNING id`).Scan(&owner); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	for _, rm := range []struct {
		slug   string
		public bool
	}{{"open-road", true}, {"secret-road", false}} {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO paths (name, slug, created_by, kind, mode, status, goal_description, is_public)
			 VALUES ($1, $1, $2, 'roadmap', 'defined', 'active', 'learn <b>things</b>', $3) RETURNING id`,
			rm.slug, owner, rm.public).Scan(&id); err != nil {
			t.Fatalf("seed roadmap: %v", err)
		}
		for i, title := range []string{"first", "second"} {
			if _, err := pool.Exec(ctx,
				`INSERT INTO path_items (path_id, title, topic_tag, order_index) VALUES ($1, $2, 'rm:'||gen_random_uuid(), $3)`,
				id, title, i); err != nil {
				t.Fatalf("seed item: %v", err)
			}
		}
	}
	p := NewPublic(paths.NewPresenceService(pool, testredis.New(t), "test-secret-test-secret-test-secret-00"), testredis.New(t))

	res := callPublic(t, p, "tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	var names []string
	for _, tl := range res {
		names = append(names, tl.(map[string]any)["name"].(string))
	}
	want := PublicToolNames()
	slices.Sort(names)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("tools/list = %v, want exactly %v", names, want)
	}

	call := func(args map[string]any) map[string]any {
		r := callPublic(t, p, "tools/call", map[string]any{"name": "get_public_subject", "arguments": args})
		return r["result"].(map[string]any)
	}
	for name, args := range map[string]map[string]any{
		"private roadmap": {"kind": "path", "ref": "secret-road"},
		"unknown kind":    {"kind": "course", "ref": "open-road"},
	} {
		if r := call(args); r["isError"] != true {
			t.Errorf("%s: want a tool error, got %v", name, r)
		}
	}
	ok := call(map[string]any{"kind": "path", "ref": "open-road"})
	text := ok["content"].([]any)[0].(map[string]any)["text"].(string)
	if ok["isError"] == true || !strings.Contains(text, `"position":2`) || strings.Contains(text, "<b>") {
		t.Errorf("public roadmap = %v, want 2 positioned items and cleaned text", ok)
	}
}
