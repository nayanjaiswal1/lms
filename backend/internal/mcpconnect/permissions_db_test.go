package mcpconnect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

var systemRoles = []string{"viewer", "member", "instructor", "mentor", "tenant_admin", "support_agent"}

type permFixture struct {
	pool  *pgxpool.Pool
	rt    *Router
	orgID string
	users map[string]string
}

func seedPermUser(t *testing.T, pool *pgxpool.Pool, orgID, tag, status string, roles ...string) string {
	t.Helper()
	ctx := context.Background()
	var id string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		"mcp-perm-"+tag+"@"+testdomain.Domain, tag).Scan(&id); err != nil {
		t.Fatalf("seed user %s: %v", tag, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', $3)`,
		orgID, id, status); err != nil {
		t.Fatalf("seed member %s: %v", tag, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id, org_id)
		SELECT $1, id, $2 FROM roles WHERE is_system AND name = ANY($3)`, id, orgID, roles); err != nil {
		t.Fatalf("seed roles %s: %v", tag, err)
	}
	return id
}

func newPermFixture(t *testing.T) permFixture {
	t.Helper()
	pool := testdb.New(t)

	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	f := permFixture{
		pool: pool,
		rt: &Router{pool: pool, repo: NewRepo(pool), perms: authz.NewService(authz.NewRepo(pool), authz.NewCache(rdb)),
			features: features.NewService(features.NewRepo(pool), entitlements.NewService(entitlements.NewRepo(pool), ""), rdb)},
		users: map[string]string{},
	}
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO organizations (name, slug) VALUES ('MCP Perm Org', 'mcp-perm-org') RETURNING id`).Scan(&f.orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	for _, role := range systemRoles {
		f.users[role] = seedPermUser(t, pool, f.orgID, role, "active", role)
	}

	if err := f.rt.features.SetOrgFeatureFlag(context.Background(), f.orgID, "wiki", true, f.users["tenant_admin"]); err != nil {
		t.Fatalf("enable wiki: %v", err)
	}
	if err := f.rt.features.SetOrgFeatureFlag(context.Background(), f.orgID, "knowledge_memory", true, f.users["tenant_admin"]); err != nil {
		t.Fatalf("enable knowledge_memory: %v", err)
	}
	return f
}

func allScopesIdentity(orgID, userID string) mcpIdentity {
	scopes := map[string]bool{}
	for _, s := range AllScopes {
		scopes[s] = true
	}
	return mcpIdentity{OrgID: orgID, UserID: userID, ConnectionID: "conn", Scopes: scopes}
}

func TestToolPermissionsAreLiveCodes(t *testing.T) {
	pool := testdb.New(t)
	for _, tool := range tools {
		if tool.Permission == permActiveMember {
			continue
		}
		var exists bool
		if err := pool.QueryRow(context.Background(),
			`SELECT EXISTS(SELECT 1 FROM permissions WHERE code = $1 AND is_active)`, tool.Permission).Scan(&exists); err != nil {
			t.Fatalf("lookup %s: %v", tool.Permission, err)
		}
		if !exists {
			t.Errorf("tool %s declares unknown permission %q", tool.Name, tool.Permission)
		}
	}
}

func TestToolGate_MatchesRESTGate(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	all := systemRoles
	learners := []string{"member", "instructor", "mentor"}

	wikiRoles := []string{"instructor", "mentor", "tenant_admin"}

	cases := []struct {
		tool, action string
		allowed      []string
	}{
		{"get", "courses", all},
		{"apply", "lesson_note", all},
		{"apply", "understanding", all},
		{"get", "calendar", all},
		{"get", "timeline", all},
		{"get", "habits", all},
		{"apply", "habit_check", all},
		{"delete", "habit", all},
		{"apply", "mistake", learners},
		{"get", "prep_plan", learners},
		{"apply", "prep_answer", learners},
		{"get", "revisions_due", learners},
		{"apply", "knowledge", learners},
		{"get", "paths", learners},
		{"apply", "path_create", learners},
		{"apply", "path_items_add", learners},
		{"delete", "path_items", learners},
		{"apply", "problem_progress", learners},
		{"get", "journal", learners},
		{"apply", "journal", learners},
		{"apply", "study_day", learners},
		{"delete", "journal_entry", learners},
		{"get", "wiki_spaces", wikiRoles},
	}
	args := func(action string) map[string]any {
		if action == "" {
			return map[string]any{}
		}
		return map[string]any{actionArg: action}
	}
	for _, c := range cases {
		tool, ok := specOp(c.tool, c.action)
		var err error
		if !ok {
			tool, err = resolveOp(c.tool, args(c.action))
		}
		if err != nil {
			t.Fatalf("%s %s: %v", c.tool, c.action, err)
		}
		for _, role := range systemRoles {
			id := allScopesIdentity(f.orgID, f.users[role])
			codes, err := f.rt.callerPermissions(ctx, id)
			if err != nil {
				t.Fatalf("%s callerPermissions: %v", role, err)
			}
			got, err := f.rt.toolPermitted(ctx, id, codes, tool)
			if err != nil {
				t.Fatalf("%s %s/%s: %v", c.tool, c.action, role, err)
			}
			if want := slices.Contains(c.allowed, role); got != want {
				t.Errorf("%s %s as %s: allowed=%v, want %v", c.tool, c.action, role, got, want)
			}
			if !got {
				call := args(c.action)
				if c.tool == "apply" {
					call = map[string]any{"ops": []any{map[string]any{"op": c.action, "args": map[string]any{}}}}
				}
				if _, err := f.rt.callTool(ctx, id, c.tool, call); !errors.Is(err, errMissingPermission) {
					t.Errorf("%s %s as %s: callTool err = %v, want errMissingPermission", c.tool, c.action, role, err)
				}
			}
		}
	}
}

func TestGroupedTool_PerActionScopeAndConfirm(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	id := mcpIdentity{OrgID: f.orgID, UserID: f.users["member"], Scopes: map[string]bool{ScopeCoursesRead: true}}

	schema, ok := listTools(t, f.rt, id)["get"]
	if !ok {
		t.Fatal("courses:read connection is not offered get")
	}
	enum, _ := schema["properties"].(map[string]any)[actionArg].(map[string]any)["enum"].([]any)
	if slices.Contains(enum, any("lesson_note")) || !slices.Contains(enum, any("lesson")) {
		t.Errorf("get actions = %v, want lesson offered and lesson_note withheld", enum)
	}
	if _, err := f.rt.callTool(ctx, id, "get", map[string]any{actionArg: "lesson_note", "module_id": "x"}); !errors.Is(err, errMissingScope) {
		t.Errorf("note without notes:write: err = %v, want errMissingScope", err)
	}

	all := allScopesIdentity(f.orgID, f.users["member"])
	if _, err := f.rt.callTool(ctx, all, "delete", map[string]any{actionArg: "habit", "habit_id": "x"}); !errors.Is(err, errConfirmationRequired) {
		t.Errorf("delete without confirm: err = %v, want errConfirmationRequired", err)
	}

	if _, err := f.rt.callTool(ctx, all, "delete", map[string]any{actionArg: "path", "path_id": "x"}); !errors.Is(err, errConfirmationRequired) {
		t.Errorf("delete_habit without confirm: err = %v, want errConfirmationRequired", err)
	}
}

func TestToolGate_WikiProjectMember(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	uid := f.users["support_agent"]
	id := allScopesIdentity(f.orgID, uid)
	tool, _ := findTool("get_wiki_space")

	codes, err := f.rt.callerPermissions(ctx, id)
	if err != nil {
		t.Fatalf("callerPermissions: %v", err)
	}
	if ok, err := f.rt.toolPermitted(ctx, id, codes, tool); err != nil || ok {
		t.Fatalf("before project membership: ok=%v err=%v, want denied", ok, err)
	}
	var projectID string
	if err := f.pool.QueryRow(ctx, `INSERT INTO workspace_projects (org_id, title, requirement, team_size_min, team_size_max, key_prefix, project_status, share_token, created_by)
		VALUES ($1, 'MCP Wiki Project', repeat('r', 60), 2, 5, 'MCW', 'recruiting', 'mcp-wiki-token-aaaaaaaaaaaaaaaa', $2) RETURNING id`, f.orgID, uid).Scan(&projectID); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO project_members (project_id, user_id, role, status) VALUES ($1, $2, 'member', 'active')`,
		projectID, uid); err != nil {
		t.Fatalf("seed project member: %v", err)
	}
	if ok, err := f.rt.toolPermitted(ctx, id, codes, tool); err != nil || !ok {
		t.Fatalf("project member: ok=%v err=%v, want allowed", ok, err)
	}
}

func TestToolGate_FeatureFlagOffHidesTool(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	admin := f.users["tenant_admin"]
	id := allScopesIdentity(f.orgID, admin)
	if err := f.rt.features.SetOrgFeatureFlag(ctx, f.orgID, "wiki", false, admin); err != nil {
		t.Fatalf("disable wiki: %v", err)
	}
	if _, err := f.rt.callTool(ctx, id, "get", map[string]any{actionArg: "wiki_spaces"}); !errors.Is(err, errFeatureDisabled) {
		t.Fatalf("err = %v, want errFeatureDisabled", err)
	}
	entitled, err := f.rt.callerEntitlements(ctx, id)
	if err != nil {
		t.Fatalf("callerEntitlements: %v", err)
	}
	if tool, _ := findTool("get_wiki_space"); toolFeatureOn(entitled, tool) {
		t.Error("get_wiki_space still enabled with wiki flag off")
	}
}

func TestToolGate_InactiveMemberDenied(t *testing.T) {
	f := newPermFixture(t)
	uid := seedPermUser(t, f.pool, f.orgID, "suspended", "suspended", "member")
	_, err := f.rt.callTool(context.Background(), allScopesIdentity(f.orgID, uid), "get", map[string]any{actionArg: "habits"})
	if !errors.Is(err, errNotOrgMember) {
		t.Fatalf("err = %v, want errNotOrgMember", err)
	}
}

func TestToolsList_FiltersByPermissionAndScope(t *testing.T) {
	f := newPermFixture(t)
	list := func(id mcpIdentity) []string {
		var out []string
		for name, schema := range listTools(t, f.rt, id) {
			props, _ := schema["properties"].(map[string]any)
			key, _ := props[actionArg].(map[string]any)
			if ops, ok := props["ops"].(map[string]any); ok {
				key = ops["items"].(map[string]any)["properties"].(map[string]any)["op"].(map[string]any)
			}
			enum, _ := key["enum"].([]any)
			for _, a := range enum {
				out = append(out, name+"/"+a.(string))
			}
		}
		return out
	}

	admin := list(allScopesIdentity(f.orgID, f.users["tenant_admin"]))
	if slices.Contains(admin, "get/journal") || slices.Contains(admin, "apply/mistake") || slices.Contains(admin, "apply/journal") {
		t.Errorf("tenant_admin sees journal/practice tools: %v", admin)
	}
	if !slices.Contains(admin, "get/wiki_spaces") || !slices.Contains(admin, "get/habits") {
		t.Errorf("tenant_admin missing wiki/habit tools: %v", admin)
	}
	member := list(allScopesIdentity(f.orgID, f.users["member"]))
	if !slices.Contains(member, "get/journal") || !slices.Contains(member, "apply/journal") {
		t.Errorf("member missing journal tools: %v", member)
	}
	coursesOnly := listTools(t, f.rt, mcpIdentity{OrgID: f.orgID, UserID: f.users["member"], Scopes: map[string]bool{ScopeCoursesRead: true}})
	for name, schema := range coursesOnly {
		actions := []any{""}
		if p, ok := schema["properties"].(map[string]any)[actionArg].(map[string]any); ok {
			actions, _ = p["enum"].([]any)
		}
		for _, a := range actions {
			tool, ok := specOp(name, fmt.Sprint(a))
			if !ok {
				tool, _ = resolveOp(name, map[string]any{})
			}
			if tool.Scope != ScopeCoursesRead {
				t.Errorf("courses:read-only connection offers %s %v (scope %s)", name, a, tool.Scope)
			}
		}
	}
	if len(coursesOnly) == 0 {
		t.Error("courses:read-only connection lists no tools")
	}
}

func listTools(t *testing.T, rt *Router, id mcpIdentity) map[string]map[string]any {
	t.Helper()
	body, _ := json.Marshal(rpcRequest{JSONRPC: jsonRPCVersion, ID: json.RawMessage(`1`), Method: "tools/list"})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), connectionContextKey, id))
	rec := httptest.NewRecorder()
	rt.HandleMCP(rec, req)
	var resp struct {
		Result struct {
			Tools []struct {
				Name        string         `json:"name"`
				InputSchema map[string]any `json:"inputSchema"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode tools/list: %v (%s)", err, rec.Body.String())
	}
	out := make(map[string]map[string]any, len(resp.Result.Tools))
	for _, tl := range resp.Result.Tools {
		out[tl.Name] = tl.InputSchema
	}
	return out
}
