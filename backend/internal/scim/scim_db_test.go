package scim

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testredis"
)

type org struct{ id, owner, token string }

type world struct {
	pool   *pgxpool.Pool
	tokens *Tokens
	srv    http.Handler
	a, b   org
}

func seed(t *testing.T) *world {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	w := &world{pool: pool, tokens: NewTokens(pool)}
	svc := NewService(pool, nil, nil, "https://x.test/scim/v2")
	r := chi.NewRouter()
	NewHandler(svc, w.tokens, ratelimit.New(testredis.New(t))).RegisterRoutes(r)
	w.srv = r

	mk := func(slug string) org {
		var o org
		must(t, pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ($1, $1) RETURNING id`, slug).Scan(&o.id))
		must(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Owner') RETURNING id`, "owner@"+slug+".test").Scan(&o.owner))
		_, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'owner')`, o.id, o.owner)
		must(t, err)
		_, err = pool.Exec(ctx, `INSERT INTO org_domains (org_id, domain, verified, verification_method, verification_token) VALUES ($1, $2, true, 'dns_txt', 'x')`, o.id, slug+".test")
		must(t, err)
		o.token, _, err = w.tokens.Issue(ctx, o.id, o.owner)
		must(t, err)
		return o
	}
	w.a, w.b = mk("acme"), mk("globex")
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// call sends a SCIM request and decodes the JSON body (nil for 204).
func (w *world) call(t *testing.T, token, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, Root+path, strings.NewReader(body))
	req.Header.Set("Content-Type", MediaType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	w.srv.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		must(t, json.Unmarshal(rec.Body.Bytes(), &out))
	}
	return rec.Code, out
}

func (w *world) newUser(t *testing.T, o org, local, orgSlug string) string {
	t.Helper()
	code, u := w.call(t, o.token, "POST", "/Users", `{"userName":"`+local+`@`+orgSlug+`.test","name":{"givenName":"Ada","familyName":"L"},"externalId":"ext-`+local+`"}`)
	if code != 201 {
		t.Fatalf("create user = %d %v", code, u)
	}
	return u["id"].(string)
}

func (w *world) memberStatus(t *testing.T, id string) string {
	t.Helper()
	var s string
	must(t, w.pool.QueryRow(context.Background(), `SELECT status FROM org_members WHERE id = $1`, id).Scan(&s))
	return s
}

func TestBearerAuth(t *testing.T) {
	w := seed(t)
	for name, tok := range map[string]string{"missing": "", "unknown": "mfscim_" + strings.Repeat("a", 43), "wrong prefix": "abc"} {
		if code, _ := w.call(t, tok, "GET", "/Users", ""); code != 401 {
			t.Errorf("%s token = %d, want 401", name, code)
		}
	}
	// Rotation revokes the old token at once; only a hash is stored.
	old := w.a.token
	fresh, _, err := w.tokens.Issue(context.Background(), w.a.id, w.a.owner)
	must(t, err)
	if code, _ := w.call(t, old, "GET", "/Users", ""); code != 401 {
		t.Errorf("rotated-out token = %d, want 401", code)
	}
	if code, _ := w.call(t, fresh, "GET", "/Users", ""); code != 200 {
		t.Errorf("new token = %d, want 200", code)
	}
	var n int
	must(t, w.pool.QueryRow(context.Background(), `SELECT count(*) FROM scim_tokens WHERE token_hash = $1 OR token_prefix = $1`, fresh).Scan(&n))
	if n != 0 {
		t.Error("plaintext token is stored")
	}
	if revoked, err := w.tokens.Revoke(context.Background(), w.a.id, w.a.owner); err != nil || !revoked {
		t.Fatalf("revoke = %v, %v", revoked, err)
	}
	if code, _ := w.call(t, fresh, "GET", "/Users", ""); code != 401 {
		t.Errorf("revoked token = %d, want 401", code)
	}
}

func TestUserLifecycle(t *testing.T) {
	w := seed(t)
	id := w.newUser(t, w.a, "ada", "acme")

	// Lookup by the filter IdPs use.
	code, res := w.call(t, w.a.token, "GET", `/Users?filter=userName%20eq%20%22ADA@acme.test%22`, "")
	if code != 200 || res["totalResults"].(float64) != 1 {
		t.Fatalf("filter = %d %v", code, res)
	}
	// A domain the org has not verified is refused: a token cannot pull in arbitrary platform users.
	if code, _ := w.call(t, w.a.token, "POST", "/Users", `{"userName":"x@other.test"}`); code != 400 {
		t.Errorf("unverified domain = %d, want 400", code)
	}
	// Re-creating an existing member is a conflict (IdPs then look it up and PATCH).
	if code, _ := w.call(t, w.a.token, "POST", "/Users", `{"userName":"ada@acme.test"}`); code != 409 {
		t.Errorf("duplicate = %d, want 409", code)
	}
	// Entra deactivates with a string "False" and a capitalised op.
	code, u := w.call(t, w.a.token, "PATCH", "/Users/"+id, `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"Replace","path":"active","value":"False"}]}`)
	if code != 200 || u["active"] != false || w.memberStatus(t, id) != "suspended" {
		t.Fatalf("deactivate = %d %v status=%s", code, u, w.memberStatus(t, id))
	}
	// Reactivate by PUT, then delete: deprovisioning suspends and never removes the row.
	if code, u = w.call(t, w.a.token, "PUT", "/Users/"+id, `{"userName":"ada@acme.test","active":true}`); code != 200 || u["active"] != true {
		t.Fatalf("reactivate = %d %v", code, u)
	}
	if code, _ = w.call(t, w.a.token, "DELETE", "/Users/"+id, ""); code != 204 {
		t.Fatalf("delete = %d", code)
	}
	if s := w.memberStatus(t, id); s != "suspended" {
		t.Errorf("after DELETE status = %s, want suspended", s)
	}
	// The owner cannot be deprovisioned away: an org must keep one.
	var ownerMember string
	must(t, w.pool.QueryRow(context.Background(), `SELECT id FROM org_members WHERE org_id=$1 AND user_id=$2`, w.a.id, w.a.owner).Scan(&ownerMember))
	if code, _ = w.call(t, w.a.token, "DELETE", "/Users/"+ownerMember, ""); code != 409 {
		t.Errorf("deactivate last owner = %d, want 409", code)
	}
}

func TestGroupMapsToOrgGroup(t *testing.T) {
	w := seed(t)
	u1, u2 := w.newUser(t, w.a, "one", "acme"), w.newUser(t, w.a, "two", "acme")
	code, g := w.call(t, w.a.token, "POST", "/Groups", `{"displayName":"Eng","externalId":"g1","members":[{"value":"`+u1+`"}]}`)
	if code != 201 {
		t.Fatalf("create group = %d %v", code, g)
	}
	gid := g["id"].(string)
	count := func() int {
		var n int
		must(t, w.pool.QueryRow(context.Background(), `SELECT count(*) FROM group_members WHERE group_id = $1 AND role = 'student'`, gid).Scan(&n))
		return n
	}
	if count() != 1 {
		t.Fatalf("members after create = %d", count())
	}
	if code, _ = w.call(t, w.a.token, "PATCH", "/Groups/"+gid, `{"Operations":[{"op":"add","path":"members","value":[{"value":"`+u2+`"}]}]}`); code != 200 || count() != 2 {
		t.Fatalf("add member = %d, count %d", code, count())
	}
	if code, _ = w.call(t, w.a.token, "PATCH", "/Groups/"+gid, `{"Operations":[{"op":"remove","path":"members[value eq \"`+u1+`\"]"}]}`); code != 200 || count() != 1 {
		t.Fatalf("remove member = %d, count %d", code, count())
	}
	// A member id from another org is rejected, not silently linked.
	other := w.newUser(t, w.b, "bob", "globex")
	if code, _ = w.call(t, w.a.token, "PATCH", "/Groups/"+gid, `{"Operations":[{"op":"add","path":"members","value":[{"value":"`+other+`"}]}]}`); code != 400 {
		t.Errorf("foreign member = %d, want 400", code)
	}
	if code, _ = w.call(t, w.a.token, "DELETE", "/Groups/"+gid, ""); code != 204 {
		t.Fatalf("delete group = %d", code)
	}
	var status string
	must(t, w.pool.QueryRow(context.Background(), `SELECT status FROM groups WHERE id = $1`, gid).Scan(&status))
	if status == "active" {
		t.Error("group still active after DELETE")
	}
}

// A token sees and can change only its own org.
func TestTenantIsolation(t *testing.T) {
	w := seed(t)
	aUser := w.newUser(t, w.a, "ada", "acme")
	w.newUser(t, w.b, "bob", "globex")
	_, g := w.call(t, w.a.token, "POST", "/Groups", `{"displayName":"A-only"}`)
	aGroup := g["id"].(string)

	_, res := w.call(t, w.b.token, "GET", "/Users", "")
	for _, r := range res["Resources"].([]any) {
		if email := r.(map[string]any)["userName"].(string); !strings.HasSuffix(email, "@globex.test") {
			t.Errorf("org B listing leaked %s", email)
		}
	}
	_, res = w.call(t, w.b.token, "GET", "/Groups", "")
	if res["totalResults"].(float64) != 0 {
		t.Errorf("org B sees %v groups", res["totalResults"])
	}
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/Users/" + aUser, ""},
		{"PUT", "/Users/" + aUser, `{"userName":"ada@globex.test"}`},
		{"PATCH", "/Users/" + aUser, `{"Operations":[{"op":"replace","path":"active","value":false}]}`},
		{"DELETE", "/Users/" + aUser, ""},
		{"GET", "/Groups/" + aGroup, ""},
		{"PATCH", "/Groups/" + aGroup, `{"Operations":[{"op":"replace","path":"displayName","value":"pwned"}]}`},
		{"DELETE", "/Groups/" + aGroup, ""},
	} {
		if code, _ := w.call(t, w.b.token, c.method, c.path, c.body); code != 404 {
			t.Errorf("org B %s %s = %d, want 404", c.method, c.path, code)
		}
	}
	if s := w.memberStatus(t, aUser); s != "active" {
		t.Errorf("org A user status = %s after org B attacks", s)
	}
}

func TestDiscovery(t *testing.T) {
	w := seed(t)
	code, cfg := w.call(t, w.a.token, "GET", "/ServiceProviderConfig", "")
	if code != 200 || cfg["patch"].(map[string]any)["supported"] != true {
		t.Errorf("ServiceProviderConfig = %d %v", code, cfg)
	}
	for _, p := range []string{"/Schemas", "/ResourceTypes"} {
		if code, res := w.call(t, w.a.token, "GET", p, ""); code != 200 || res["totalResults"].(float64) != 2 {
			t.Errorf("%s = %d %v", p, code, res)
		}
	}
	if code, _ := w.call(t, "", "GET", "/ServiceProviderConfig", ""); code != 401 {
		t.Errorf("unauthenticated discovery = %d, want 401", code)
	}
}
