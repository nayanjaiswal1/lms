package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/impersonation"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/testredis"
)

// TestRequireAuthViewAs: while a live view_as session is on the request the
// handler sees the viewed account, every write is refused except ending the
// view, and an ended or foreign cookie changes nothing.
func TestRequireAuthViewAs(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	cfg := &config.Config{JWTSecret: "view-as-test-secret-view-as-test-secret", AccessTokenTTL: time.Hour}
	store := impersonation.NewStore(pool, "erased")
	mw := RequireAuth(cfg, session.NewCache(testredis.New(t), pool), pool, store)

	seed := func(name, role string) (id string, version int) {
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, platform_role) VALUES ($1, $3, $2) RETURNING id, session_version`,
			name+"@"+testdomain.Domain, role, name).Scan(&id, &version); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id, version
	}
	owner, ownerV := seed("mw-owner", "super_admin")
	other, otherV := seed("mw-owner2", "super_admin")
	learner, _ := seed("mw-learner", "user")

	var gotUser string
	var gotViewAs bool
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := auth.GetClaims(r.Context())
		gotUser, gotViewAs = c.UserID, c.ViewAs != nil
		w.WriteHeader(http.StatusOK)
	}))
	send := func(userID string, version int, method, path, viewAs string) int {
		tok, err := auth.CreateAccessToken(cfg, auth.Claims{UserID: userID, SessionVersion: version})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: tok})
		if viewAs != "" {
			req.AddCookie(&http.Cookie{Name: impersonation.CookieName, Value: viewAs})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	sess, err := store.Start(ctx, owner, learner, "support ticket")
	if err != nil {
		t.Fatal(err)
	}

	if code := send(owner, ownerV, http.MethodGet, "/api/courses", sess.ID); code != 200 || gotUser != learner || !gotViewAs {
		t.Errorf("GET while viewing: code=%d user=%s viewAs=%v, want 200 as the learner", code, gotUser, gotViewAs)
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		gotUser = ""
		if code := send(owner, ownerV, m, "/api/courses", sess.ID); code != http.StatusForbidden || gotUser != "" {
			t.Errorf("%s while viewing: code=%d reached handler=%v, want 403 without reaching it", m, code, gotUser != "")
		}
	}
	if code := send(owner, ownerV, http.MethodPost, impersonation.EndPath, sess.ID); code != 200 {
		t.Errorf("ending the view was blocked: %d", code)
	}

	// Someone else's cookie value: the caller stays themselves and may write.
	if code := send(other, otherV, http.MethodPost, "/api/courses", sess.ID); code != 200 || gotUser != other || gotViewAs {
		t.Errorf("foreign cookie: code=%d user=%s viewAs=%v", code, gotUser, gotViewAs)
	}

	// Once ended, the cookie is inert.
	if err := store.End(ctx, owner, sess.ID); err != nil {
		t.Fatal(err)
	}
	if code := send(owner, ownerV, http.MethodPost, "/api/courses", sess.ID); code != 200 || gotUser != owner || gotViewAs {
		t.Errorf("after end: code=%d user=%s viewAs=%v", code, gotUser, gotViewAs)
	}

	// An expired session is inert too.
	s2, _ := store.Start(ctx, owner, learner, "again")
	if _, err := pool.Exec(ctx, `UPDATE impersonation_sessions SET started_at = now() - interval '2 hours', expires_at = now() - interval '1 hour' WHERE id = $1`, s2.ID); err != nil {
		t.Fatal(err)
	}
	if code := send(owner, ownerV, http.MethodPost, "/api/courses", s2.ID); code != 200 || gotUser != owner || gotViewAs {
		t.Errorf("expired: code=%d user=%s viewAs=%v", code, gotUser, gotViewAs)
	}
}
