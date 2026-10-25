package paths

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/testdb"
)

// TestGetPathItemsAccess pins the read rules of GET /api/paths/{slug}/items for roadmaps: anonymous
// callers read only published ones, a stranger gets 404 (not 403) on a private one.
func TestGetPathItemsAccess(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	h := NewHandler(pool, nil)
	owner := seedRoadmapUser(t, ctx, h.repo, "items-owner")
	stranger := seedRoadmapUser(t, ctx, h.repo, "items-stranger")
	rm := seedRoadmap(t, ctx, h.repo, owner)

	call := func(slugOrID, userID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/paths/x/items", nil)
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("slug", slugOrID)
		ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
		if userID != "" {
			ctx = auth.SetClaims(ctx, &auth.Claims{UserID: userID})
		}
		w := httptest.NewRecorder()
		h.GetPathItems(w, req.WithContext(ctx))
		return w
	}

	if w := call(rm.Slug, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous on private: %d", w.Code)
	}
	if w := call(rm.Slug, stranger); w.Code != http.StatusNotFound {
		t.Fatalf("stranger on private: %d", w.Code)
	}
	if w := call(rm.Slug, owner); w.Code != http.StatusOK {
		t.Fatalf("owner: %d", w.Code)
	}

	public := true
	if _, err := h.repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{IsPublic: &public}); err != nil {
		t.Fatalf("publish: %v", err)
	}
	w := call(rm.Slug, "")
	if w.Code != http.StatusOK {
		t.Fatalf("anonymous on public: %d", w.Code)
	}
	var env struct {
		Data PathItemsResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	resp := env.Data
	if len(resp.Items) != 3 || resp.Items[0].Status != "todo" || resp.Path.OrgID != nil || resp.Path.CreatedBy != nil || len(resp.RevisionIntervals) == 0 {
		t.Fatalf("anonymous view = %s", w.Body.String())
	}
}
