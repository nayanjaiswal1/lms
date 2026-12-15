package impersonationapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/impersonation"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestViewAsRoutes(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	store := impersonation.NewStore(pool, privacy.DeletionReason)
	r := chi.NewRouter()
	NewRouter(&config.Config{Env: "production"}, pool, store).RegisterRoutes(r)

	seed := func(name, role string) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, platform_role) VALUES ($1, $2, $3) RETURNING id`,
			name+"@"+testdomain.Domain, name, role).Scan(&id); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id
	}
	owner := seed("api-owner", "super_admin")
	staff := seed("api-staff", "platform_admin")
	learner := seed("api-learner", "user")

	send := func(actor, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: actor}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}
	startPath := "/api/admin/platform/users/" + learner + "/view-as"
	viewCookie := func(rec *httptest.ResponseRecorder) *http.Cookie {
		for _, c := range rec.Result().Cookies() {
			if c.Name == impersonation.CookieName {
				return c
			}
		}
		return nil
	}

	t.Run("platform staff below super admin cannot start", func(t *testing.T) {
		rec := send(staff, http.MethodPost, startPath, `{"reason":"ticket 1"}`, nil)
		if rec.Code != http.StatusForbidden || viewCookie(rec) != nil {
			t.Fatalf("code=%d cookie=%v, want 403 and no cookie", rec.Code, viewCookie(rec))
		}
		if list, err := store.ListForUser(ctx, learner); err != nil || len(list) != 0 {
			t.Fatalf("refused start left sessions: %+v err=%v", list, err)
		}
	})

	t.Run("blank reason is a field error", func(t *testing.T) {
		rec := send(owner, http.MethodPost, startPath, `{"reason":"  "}`, nil)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"reason"`) || viewCookie(rec) != nil {
			t.Fatalf("code=%d body=%s, want 422 naming reason and no cookie", rec.Code, rec.Body)
		}
	})

	t.Run("super admin starts and ends a session", func(t *testing.T) {
		rec := send(owner, http.MethodPost, startPath, `{"reason":"ticket 42"}`, nil)
		c := viewCookie(rec)
		if rec.Code != http.StatusOK || c == nil || !c.HttpOnly || !c.Secure || c.MaxAge <= 0 {
			t.Fatalf("start: code=%d cookie=%+v, want 200 and a live HttpOnly Secure cookie", rec.Code, c)
		}
		if a, err := store.Lookup(ctx, owner, c.Value, ""); err != nil || a == nil || a.TargetID != learner {
			t.Fatalf("cookie does not name a live session for the learner: %+v err=%v", a, err)
		}

		rec = send(owner, http.MethodPost, impersonation.EndPath, "", &http.Cookie{Name: impersonation.CookieName, Value: c.Value})
		cleared := viewCookie(rec)
		if rec.Code != http.StatusOK || cleared == nil || cleared.MaxAge >= 0 {
			t.Fatalf("end: code=%d cookie=%+v, want 200 and a cleared cookie", rec.Code, cleared)
		}
		if a, _ := store.Lookup(ctx, owner, c.Value, ""); a != nil {
			t.Fatal("session still resolves after end")
		}
	})
}
