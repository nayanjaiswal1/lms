package auditapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestListFiltersAndPages(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	seed := func(name string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role) VALUES ($1, $2, 'super_admin') RETURNING id`,
			name+"@"+testdomain.Domain, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	alice, bob := seed("al-audit"), seed("bo-audit")
	for _, e := range []platformaudit.Entry{
		{ActorID: alice, Action: "pricing_tier.updated", TargetType: platformaudit.TargetPricingTier, TargetID: "p1", Before: map[string]int{"n": 1}, After: map[string]int{"n": 2}},
		{ActorID: alice, Action: "job.cancelled", TargetType: platformaudit.TargetJob, TargetID: "j1"},
		{ActorID: bob, Action: "job.cancelled", TargetType: platformaudit.TargetJob, TargetID: "j2"},
		{ActorID: bob, Action: "user_tier_changed", TargetType: platformaudit.TargetUser, TargetID: alice},
	} {
		if err := platformaudit.Record(ctx, pool, e); err != nil {
			t.Fatal(err)
		}
	}

	r := chi.NewRouter()
	New(pool).RegisterPlatformRoutes(r)
	get := func(as, query string) (int, pagination.Page[platformaudit.Row]) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/admin/audit-log/"+query, nil)
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: as}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var page pagination.Page[platformaudit.Row]
		if rec.Code == http.StatusOK {
			var env struct {
				Data pagination.Page[platformaudit.Row] `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				t.Fatalf("decode: %v", err)
			}
			page = env.Data
		}
		return rec.Code, page
	}
	actions := func(p pagination.Page[platformaudit.Row]) (out []string) {
		for _, x := range p.Items {
			out = append(out, x.Action+":"+*x.TargetID)
		}
		return out
	}

	for q, want := range map[string]string{
		"":                                       "user_tier_changed:" + alice + " job.cancelled:j2 job.cancelled:j1 pricing_tier.updated:p1",
		"?actor=" + alice:                        "job.cancelled:j1 pricing_tier.updated:p1",
		"?action=job.cancelled":                  "job.cancelled:j2 job.cancelled:j1",
		"?target_type=job&target_id=j1":          "job.cancelled:j1",
		"?target_type=user&target_id=" + alice:   "user_tier_changed:" + alice,
		"?from=2999-01-01":                       "",
		"?to=2000-01-01":                         "",
		"?from=2000-01-01&to=2999-01-01&limit=1": "user_tier_changed:" + alice,
	} {
		code, page := get(alice, q)
		got := ""
		for i, a := range actions(page) {
			if i > 0 {
				got += " "
			}
			got += a
		}
		if code != http.StatusOK || got != want {
			t.Errorf("query %q = %d %q, want %q", q, code, got, want)
		}
	}

	// Keyset paging walks every row exactly once, newest first.
	seen, cursor := 0, ""
	for range 10 {
		code, page := get(alice, "?limit=3&cursor="+cursor)
		if code != http.StatusOK {
			t.Fatalf("page status %d", code)
		}
		seen += len(page.Items)
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if seen != 4 {
		t.Fatalf("paged %d rows, want 4", seen)
	}

	// Before/after state reaches the viewer.
	if _, page := get(alice, "?action=pricing_tier.updated"); string(page.Items[0].After) != `{"n":2}` {
		t.Fatalf("after_state = %s", page.Items[0].After)
	}

	// Malformed filters are rejected at the boundary, before the DB.
	for _, q := range []string{"?actor=nope", "?from=yesterday", "?to=2020-13-45", "?from=2024-02-01&to=2024-01-01", "?cursor=!!"} {
		if code, _ := get(alice, q); code != http.StatusBadRequest {
			t.Errorf("query %q = %d, want 400", q, code)
		}
	}
	// Actions endpoint for the filter dropdown.
	req := httptest.NewRequest(http.MethodGet, "/api/admin/audit-log/actions", nil)
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: alice}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var body struct{ Data struct{ Actions []string } }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Data.Actions) != 3 {
		t.Fatalf("actions = %s (%v)", rec.Body.String(), err)
	}
}
