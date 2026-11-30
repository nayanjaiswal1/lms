package mcpconnect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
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
	users map[string]string // system role -> user id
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
	// Unreachable Redis: the permission cache misses and falls through to the DB.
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
	// wiki is off by default per org; the permission tests exercise the tools, so switch it on.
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

// Every tool declares a Permission that is either the active-member
// sentinel or a live permission code, so a typo can never silently deny (or
// a missing value silently allow) a tool.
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

// TestToolGate_MatchesRESTGate: one representative tool per REST gate, each
// system role's expected allow/deny copied from the REST route's
// RequirePermission (or its absence) and the golden role matrix.
func TestToolGate_MatchesRESTGate(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	all := systemRoles
	learners := []string{"member", "instructor", "mentor"}
	learnersAndAdmin := []string{"member", "instructor", "mentor", "tenant_admin"}
	// content.wiki is invite-only for the member role (migration 005).
	wikiRoles := []string{"instructor", "mentor", "tenant_admin"}

	// Grouped tools are called by tool and action: each action keeps its own operation's gate.
	cases := []struct {
		tool, action string
		allowed      []string
	}{
		{"get_courses", "list", all},                       // /api/enrollments/me: any member
		{"save_lesson", "note", all},                       // PUT /api/modules/{id}/notes: any member
		{"save_lesson", "understanding", all},              // POST /api/modules/{id}/reflection: any member
		{"get_calendar", "events", all},                    // /api/calendar/events: any member
		{"get_calendar", "timeline", all},                  // /api/timeline: any member
		{"list_habits", "", all},                           // /api/habits: any member
		{"track_habits", "check", all},                     // /api/habits: any member
		{"delete", "habit", all},                           // /api/habits: any member
		{"log_mistake", "", learners},                      // /api/mistakes: practice.use
		{"get_interview_prep", "plan", learners},           // /api/interview-prep: practice.use
		{"run_interview_prep", "create", learners},         // practice.use
		{"get_due_revisions", "", learners},                // /api/srs/due: content.srs
		{"record_knowledge", "", learners},                 // content.srs, behind the knowledge_memory flag
		{"get_paths", "list", learners},                    // /api/user/paths: content.paths
		{"save_path", "create", learners},                  // content.paths
		{"save_path_items", "add", learners},               // content.paths
		{"delete", "path_items", learners},                 // content.paths
		{"update_problem_progress", "", learners},          // /api/progress/{tag}: content.paths
		{"list_journal_entries", "", learners},             // /api/entries: content.entries (tenant_admin lost it in 010)
		{"save_journal", "entry", learners},                // content.entries
		{"save_journal", "study_day", learners},            // content.entries
		{"delete", "journal_entry", learners},              // content.entries
		{"get_system_design", "attempt", learnersAndAdmin}, // content.system_design
		{"run_system_design", "scene", learnersAndAdmin},
		{"get_wiki", "spaces", wikiRoles}, // content.wiki
		{"save_wiki", "page", wikiRoles},
	}
	args := func(action string) map[string]any {
		if action == "" {
			return map[string]any{}
		}
		return map[string]any{actionArg: action}
	}
	for _, c := range cases {
		tool, err := resolveOp(c.tool, args(c.action))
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
				if _, err := f.rt.callTool(ctx, id, c.tool, args(c.action)); !errors.Is(err, errMissingPermission) {
					t.Errorf("%s %s as %s: callTool err = %v, want errMissingPermission", c.tool, c.action, role, err)
				}
			}
		}
	}
}

// A grouped tool checks each action's own scope: a connection without notes:write is offered get_courses
// without its note action and refused it on call, and a delete still needs confirm.
func TestGroupedTool_PerActionScopeAndConfirm(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	id := mcpIdentity{OrgID: f.orgID, UserID: f.users["member"], Scopes: map[string]bool{ScopeCoursesRead: true}}

	schema, ok := listTools(t, f.rt, id)["get_courses"]
	if !ok {
		t.Fatal("courses:read connection is not offered get_courses")
	}
	enum, _ := schema["properties"].(map[string]any)[actionArg].(map[string]any)["enum"].([]any)
	if slices.Contains(enum, any("note")) || !slices.Contains(enum, any("lesson")) {
		t.Errorf("get_courses actions = %v, want lesson offered and note withheld", enum)
	}
	if _, err := f.rt.callTool(ctx, id, "get_courses", map[string]any{actionArg: "note", "module_id": "x"}); !errors.Is(err, errMissingScope) {
		t.Errorf("note without notes:write: err = %v, want errMissingScope", err)
	}

	all := allScopesIdentity(f.orgID, f.users["member"])
	if _, err := f.rt.callTool(ctx, all, "delete", map[string]any{actionArg: "habit", "habit_id": "x"}); !errors.Is(err, errConfirmationRequired) {
		t.Errorf("delete without confirm: err = %v, want errConfirmationRequired", err)
	}
	// A pre-grouping name is still served, behind the same gate.
	if _, err := f.rt.callTool(ctx, all, "delete_habit", map[string]any{"habit_id": "x"}); !errors.Is(err, errConfirmationRequired) {
		t.Errorf("delete_habit without confirm: err = %v, want errConfirmationRequired", err)
	}
}

// A project-workspace member without content.wiki passes the wiki gate, the
// same as requireWikiOrProjectAccess admits them over REST.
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

// A tool whose feature flag is off for the org is neither listed nor callable.
func TestToolGate_FeatureFlagOffHidesTool(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	admin := f.users["tenant_admin"]
	id := allScopesIdentity(f.orgID, admin)
	if err := f.rt.features.SetOrgFeatureFlag(ctx, f.orgID, "wiki", false, admin); err != nil {
		t.Fatalf("disable wiki: %v", err)
	}
	if _, err := f.rt.callTool(ctx, id, "get_wiki", map[string]any{actionArg: "spaces"}); !errors.Is(err, errFeatureDisabled) {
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

// A suspended member's still-valid token reaches no tool at all.
func TestToolGate_InactiveMemberDenied(t *testing.T) {
	f := newPermFixture(t)
	uid := seedPermUser(t, f.pool, f.orgID, "suspended", "suspended", "member")
	_, err := f.rt.callTool(context.Background(), allScopesIdentity(f.orgID, uid), "list_habits", map[string]any{})
	if !errors.Is(err, errNotOrgMember) {
		t.Fatalf("err = %v, want errNotOrgMember", err)
	}
}

// tools/list hides tools the caller's role cannot call and tools whose scope
// the connection lacks.
func TestToolsList_FiltersByPermissionAndScope(t *testing.T) {
	f := newPermFixture(t)
	list := func(id mcpIdentity) []string { return slices.Collect(maps.Keys(listTools(t, f.rt, id))) }

	admin := list(allScopesIdentity(f.orgID, f.users["tenant_admin"]))
	if slices.Contains(admin, "list_journal_entries") || slices.Contains(admin, "log_mistake") || slices.Contains(admin, "save_journal") {
		t.Errorf("tenant_admin sees journal/practice tools: %v", admin)
	}
	if !slices.Contains(admin, "get_wiki") || !slices.Contains(admin, "list_habits") {
		t.Errorf("tenant_admin missing wiki/habit tools: %v", admin)
	}
	member := list(allScopesIdentity(f.orgID, f.users["member"]))
	if !slices.Contains(member, "list_journal_entries") || !slices.Contains(member, "save_journal") {
		t.Errorf("member missing journal tools: %v", member)
	}
	coursesOnly := listTools(t, f.rt, mcpIdentity{OrgID: f.orgID, UserID: f.users["member"], Scopes: map[string]bool{ScopeCoursesRead: true}})
	for name, schema := range coursesOnly {
		actions := []any{""}
		if p, ok := schema["properties"].(map[string]any)[actionArg].(map[string]any); ok {
			actions, _ = p["enum"].([]any)
		}
		for _, a := range actions {
			if tool, _ := resolveOp(name, map[string]any{actionArg: a}); tool.Scope != ScopeCoursesRead {
				t.Errorf("courses:read-only connection offers %s %v (scope %s)", name, a, tool.Scope)
			}
		}
	}
	if len(coursesOnly) == 0 {
		t.Error("courses:read-only connection lists no tools")
	}
}

// listTools runs tools/list for id and returns each offered tool's input schema by name.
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
