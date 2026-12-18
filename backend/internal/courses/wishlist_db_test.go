package courses

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestWishlistIsTenantScopedAndToggles(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	h := &Handler{repo: NewRepo(pool)}
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)

	var learner, otherOrg string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('wish@`+testdomain.Domain+`', 'W') RETURNING id`).Scan(&learner); err != nil {
		t.Fatalf("seed learner: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('wish-other', 'Other') RETURNING id`).Scan(&otherOrg); err != nil {
		t.Fatalf("seed org: %v", err)
	}

	put := func(org string, on bool) {
		body := `{"changes":{"` + courseID + `":` + map[bool]string{true: "true", false: "false"}[on] + `}}`
		req := httptest.NewRequest(http.MethodPut, "/api/wishlist", strings.NewReader(body))
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: learner, OrgID: org}))
		rec := httptest.NewRecorder()
		h.SetWishlist(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT status %d: %s", rec.Code, rec.Body)
		}
	}
	count := func() int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM course_wishlist WHERE user_id = $1`, learner).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	put(otherOrg, true)
	if count() != 0 {
		t.Fatal("wishlisted a course from another org")
	}
	put(orgID, true)
	put(orgID, true)
	if count() != 1 {
		t.Fatalf("count after double add = %d, want 1", count())
	}
	put(orgID, false)
	if count() != 0 {
		t.Fatal("remove did not delete")
	}
}
