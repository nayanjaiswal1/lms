package paths

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/testdb"
)

func newList(t *testing.T, ctx context.Context, repo *Repo, userID, slug string) Path {
	t.Helper()
	p, err := repo.CreatePath(ctx, userID, slug, CreatePathRequest{Name: slug})
	if err != nil {
		t.Fatalf("create list: %v", err)
	}
	return p
}

func findItem(t *testing.T, ctx context.Context, repo *Repo, pathID, userID, itemID string) PathItem {
	t.Helper()
	items, err := repo.ListItemsWithProgress(ctx, pathID, userID)
	if err != nil {
		t.Fatalf("list items: %v", err)
	}
	for _, it := range items {
		if it.ID == itemID {
			return it
		}
	}
	t.Fatalf("item %s not in %s", itemID, pathID)
	return PathItem{}
}

// Same title in two lists: each item is tagged by its own id, so progress is independent.
func TestSameTitleItemsKeepIndependentProgress(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "auth-indep")
	a, b := newList(t, ctx, repo, u, "auth-indep-a"), newList(t, ctx, repo, u, "auth-indep-b")
	ia, err := repo.AddItem(ctx, a.ID, "", AddItemRequest{Title: "Two Sum"})
	if err != nil {
		t.Fatal(err)
	}
	ib, err := repo.AddItem(ctx, b.ID, "", AddItemRequest{Title: "Two Sum"})
	if err != nil {
		t.Fatal(err)
	}
	if ia.TopicTag == ib.TopicTag || ia.TopicTag != ia.ID {
		t.Fatalf("tags = %q, %q; want each item's own id", ia.TopicTag, ib.TopicTag)
	}
	done := "done"
	if _, err := repo.PatchProgress(ctx, u, ia.TopicTag, ProgressPatch{Status: &done, PathID: a.ID}); err != nil {
		t.Fatal(err)
	}
	if got := findItem(t, ctx, repo, a.ID, u, ia.ID).Status; got != "done" {
		t.Fatalf("list a status = %q", got)
	}
	if got := findItem(t, ctx, repo, b.ID, u, ib.ID).Status; got == "done" {
		t.Fatal("progress leaked into list b")
	}
}

// due_on = day start + offset-cur from the pointer; null when untracked or no offset.
func TestItemDueOn(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "auth-due")
	p := newList(t, ctx, repo, u, "auth-due-list")
	three := 3
	dated, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "dated", DayOffset: &three})
	if err != nil {
		t.Fatal(err)
	}
	undated, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "undated"})
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.SetStartedOn(ctx, u, p.ID, "2999-01-10"); err != nil {
		t.Fatal(err)
	}
	if d := findItem(t, ctx, repo, p.ID, u, dated.ID).DueOn; d == nil || *d != "2999-01-13" {
		t.Fatalf("due_on = %v, want 2999-01-13", d)
	}
	if d := findItem(t, ctx, repo, p.ID, u, undated.ID).DueOn; d != nil {
		t.Fatalf("null day_offset gave due_on %v", *d)
	}
	if _, err := repo.pool.Exec(ctx, `UPDATE user_paths SET started_on = NULL WHERE user_id = $1 AND path_id = $2`, u, p.ID); err != nil {
		t.Fatal(err)
	}
	if d := findItem(t, ctx, repo, p.ID, u, dated.ID).DueOn; d != nil {
		t.Fatalf("null started_on gave due_on %v", *d)
	}
}

// An explicit null clears day_offset; an absent key leaves it alone.
func TestUpdateItemClearsDayOffset(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "auth-clear")
	p := newList(t, ctx, repo, u, "auth-clear-list")
	three := 3
	it, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "dated", DayOffset: &three})
	if err != nil {
		t.Fatal(err)
	}
	title := "renamed"
	got, err := repo.UpdateItem(ctx, p.ID, it.ID, UpdateItemRequest{Title: &title})
	if err != nil || got.DayOffset == nil || *got.DayOffset != 3 {
		t.Fatalf("absent key: day_offset = %v, err %v; want 3", got.DayOffset, err)
	}
	got, err = repo.UpdateItem(ctx, p.ID, it.ID, UpdateItemRequest{DayOffset: Patch[int]{Set: true}})
	if err != nil || got.DayOffset != nil {
		t.Fatalf("null: day_offset = %v, err %v; want nil", got.DayOffset, err)
	}

	// external_url and cue_text clear the same way
	url, cue := "https://x.dev/a", "after lunch"
	if _, err := repo.UpdateItem(ctx, p.ID, it.ID, UpdateItemRequest{
		ExternalURL: Patch[string]{Set: true, Value: &url}, CueText: Patch[string]{Set: true, Value: &cue},
	}); err != nil {
		t.Fatal(err)
	}
	got, err = repo.UpdateItem(ctx, p.ID, it.ID, UpdateItemRequest{ExternalURL: Patch[string]{Set: true}, CueText: Patch[string]{Set: true}})
	if err != nil || got.ExternalURL != nil || got.CueText != nil {
		t.Fatalf("null: url = %v, cue = %v, err %v; want nil", got.ExternalURL, got.CueText, err)
	}
}

// Type and group move together with the rest of the edit; an absent group leaves the item where it is.
func TestUpdateItemTypeAndGroup(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "auth-group")
	p := newList(t, ctx, repo, u, "auth-group-list")
	it, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "grouped"})
	if err != nil {
		t.Fatal(err)
	}
	typ, group := ItemTypeLab, []string{"Phase", "Milestone"}
	got, err := repo.UpdateItem(ctx, p.ID, it.ID, UpdateItemRequest{ItemType: &typ, GroupPath: &group})
	if err != nil || got.ItemType == nil || *got.ItemType != ItemTypeLab || len(got.GroupPath) != 2 || got.GroupPath[1] != "Milestone" {
		t.Fatalf("set: type = %v, group = %v, err %v", got.ItemType, got.GroupPath, err)
	}
	title := "renamed"
	got, err = repo.UpdateItem(ctx, p.ID, it.ID, UpdateItemRequest{Title: &title})
	if err != nil || len(got.GroupPath) != 2 {
		t.Fatalf("absent group: %v, err %v; want unchanged", got.GroupPath, err)
	}
	none := []string{}
	got, err = repo.UpdateItem(ctx, p.ID, it.ID, UpdateItemRequest{GroupPath: &none})
	if err != nil || len(got.GroupPath) != 0 {
		t.Fatalf("empty group: %v, err %v; want none", got.GroupPath, err)
	}
}

// Fork copies items under new tags and carries no progress.
func TestForkListCopiesItemsWithoutProgress(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	src := seedRoadmapUser(t, ctx, repo, "auth-fork-src")
	dst := seedRoadmapUser(t, ctx, repo, "auth-fork-dst")
	p := newList(t, ctx, repo, src, "auth-fork-list")
	two, mins, cue := 2, 30, "morning"
	it, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "Item", DayOffset: &two, EstimatedMinutes: &mins, CueText: &cue})
	if err != nil {
		t.Fatal(err)
	}
	done := "done"
	if _, err := repo.PatchProgress(ctx, src, it.TopicTag, ProgressPatch{Status: &done, PathID: p.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.pool.Exec(ctx, `UPDATE paths SET is_system = true, is_public = true WHERE id = $1`, p.ID); err != nil {
		t.Fatal(err)
	}

	fork, created, err := repo.ForkList(ctx, p.ID, dst)
	if err != nil || !created {
		t.Fatalf("fork: %v created=%v", err, created)
	}
	items, err := repo.ListItemsWithProgress(ctx, fork.ID, dst)
	if err != nil || len(items) != 1 {
		t.Fatalf("fork items = %v, %v", items, err)
	}
	c := items[0]
	if c.TopicTag == it.TopicTag || c.TopicTag != c.ID || c.Status == "done" {
		t.Fatalf("copy = %+v; want fresh tag and no progress", c)
	}
	again, createdAgain, err := repo.ForkList(ctx, p.ID, dst)
	if err != nil || createdAgain || again.ID != fork.ID {
		t.Fatalf("second fork = %v, %v, created=%v; want the existing copy %s", again.ID, err, createdAgain, fork.ID)
	}
	if c.DayOffset == nil || *c.DayOffset != 2 || c.CueText == nil || *c.CueText != "morning" || c.EstimatedMinutes == nil || *c.EstimatedMinutes != 30 {
		t.Fatalf("copy lost schedule fields: %+v", c)
	}
}

// Item writes are owner-only (403); PATCH /start by someone who does not track the path is 404.
func TestAuthoringAuthz(t *testing.T) {
	h := NewHandler(testdb.New(t), nil)
	ctx := context.Background()
	owner := seedRoadmapUser(t, ctx, h.repo, "auth-z-owner")
	other := seedRoadmapUser(t, ctx, h.repo, "auth-z-other")
	p := newList(t, ctx, h.repo, owner, "auth-z-list")
	it, err := h.repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "Item"})
	if err != nil {
		t.Fatal(err)
	}

	call := func(fn http.HandlerFunc, userID, body string) int {
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", p.ID)
		rctx.URLParams.Add("itemID", it.ID)
		c := auth.SetClaims(context.WithValue(req.Context(), chi.RouteCtxKey, rctx), &auth.Claims{UserID: userID})
		w := httptest.NewRecorder()
		fn(w, req.WithContext(c))
		return w.Code
	}
	if c := call(h.AddItem, other, `{"title":"x"}`); c != http.StatusForbidden {
		t.Fatalf("add: %d", c)
	}
	if c := call(h.UpdateItem, other, `{"title":"x"}`); c != http.StatusForbidden {
		t.Fatalf("update: %d", c)
	}
	if c := call(h.DeleteItem, other, ``); c != http.StatusForbidden {
		t.Fatalf("delete: %d", c)
	}
	if c := call(h.Fork, other, ``); c != http.StatusNotFound {
		t.Fatalf("fork of a list the caller cannot view: %d", c)
	}
	if c := call(h.SetStart, other, `{"started_on":"2026-01-01"}`); c != http.StatusNotFound {
		t.Fatalf("start by non-member: %d", c)
	}
	if c := call(h.SetStart, owner, `{"started_on":"2026-01-01"}`); c != http.StatusOK {
		t.Fatalf("start by owner: %d", c)
	}
}

// A combine of one list is not a fork, the fork is race-free, and a source the caller can no longer see
// does not hand back the old copy.
func TestForkListIdempotencyScope(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	src := seedRoadmapUser(t, ctx, repo, "fork-scope-src")
	dst := seedRoadmapUser(t, ctx, repo, "fork-scope-dst")
	p := newList(t, ctx, repo, src, "fork-scope-list")
	if _, err := repo.pool.Exec(ctx, `UPDATE paths SET is_system = true, is_public = true WHERE id = $1`, p.ID); err != nil {
		t.Fatal(err)
	}
	// a pre-existing combine of the same single list (source_path_ids set, forked_from NULL)
	if _, err := repo.pool.Exec(ctx,
		`INSERT INTO paths (name, slug, is_system, created_by, source_path_ids) VALUES ('combo', 'fork-scope-combo', false, $1, ARRAY[$2::uuid])`,
		dst, p.ID); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	ids := make([]string, 4)
	var createdN atomic.Int32
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if f, created, err := repo.ForkList(ctx, p.ID, dst); err == nil {
				ids[i] = f.ID
				if created {
					createdN.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	for _, id := range ids {
		if id == "" || id != ids[0] {
			t.Fatalf("parallel forks = %v; want one shared copy", ids)
		}
	}
	if createdN.Load() != 1 {
		t.Fatalf("created reported %d times, want exactly 1", createdN.Load())
	}
	var n int
	if err := repo.pool.QueryRow(ctx, `SELECT COUNT(*) FROM paths WHERE created_by = $1 AND forked_from = $2`, dst, p.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("fork copies = %d (err %v), want 1", n, err)
	}

	if _, err := repo.pool.Exec(ctx, `UPDATE paths SET is_public = false, is_system = false WHERE id = $1`, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.ForkList(ctx, p.ID, dst); !errors.Is(err, ErrNotFound) {
		t.Fatalf("fork of a hidden source = %v, want ErrNotFound", err)
	}
}

func TestDeleteItemRejectsNonUUID(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	owner := seedRoadmapUser(t, ctx, repo, "del-nonuuid")
	p := newList(t, ctx, repo, owner, "del-nonuuid-list")
	if err := repo.DeleteItem(ctx, p.ID, "not-a-uuid"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete non-uuid = %v, want ErrNotFound", err)
	}
}

func TestAddItemEmptyURLStoresNull(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	owner := seedRoadmapUser(t, ctx, repo, "add-emptyurl")
	p := newList(t, ctx, repo, owner, "add-emptyurl-list")
	empty := ""
	it, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "T", ExternalURL: &empty})
	if err != nil || it.ExternalURL != nil {
		t.Fatalf("empty url stored %v (err %v), want NULL", it.ExternalURL, err)
	}
}

// A bulk edit is all-or-nothing: one unknown item rolls back the others, and a bulk add keeps order and the new fields.
func TestBulkItemsAreAtomic(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "bulk")
	p := newList(t, ctx, repo, u, "bulk-list")
	desc, typ, grp := "why", "reading", []string{"Week 1"}
	added, err := repo.AddItems(ctx, p.ID, []AddItemRequest{
		{Title: "a", Description: &desc, ItemType: &typ, GroupPath: &grp},
		{Title: "b"},
	})
	if err != nil || len(added) != 2 || added[0].Title != "a" || added[1].Title != "b" || added[0].Status != "todo" {
		t.Fatalf("AddItems = %+v, err %v", added, err)
	}
	if got := findItem(t, ctx, repo, p.ID, u, added[0].ID); got.Description == nil || *got.Description != "why" || len(got.GroupPath) != 1 {
		t.Fatalf("new fields not stored: %+v", got)
	}
	renamed := "renamed"
	_, err = repo.UpdateItems(ctx, p.ID, []ItemUpdate{
		{ItemID: added[0].ID, UpdateItemRequest: UpdateItemRequest{Title: &renamed}},
		{ItemID: "00000000-0000-0000-0000-000000000000", UpdateItemRequest: UpdateItemRequest{Title: &renamed}},
	})
	if err == nil {
		t.Fatal("UpdateItems with an unknown item succeeded")
	}
	if got := findItem(t, ctx, repo, p.ID, u, added[0].ID); got.Title != "a" {
		t.Fatalf("failed batch was not rolled back: title %q", got.Title)
	}
	if err := repo.DeleteItems(ctx, p.ID, []string{added[0].ID, "00000000-0000-0000-0000-000000000000"}); err == nil {
		t.Fatal("DeleteItems with an unknown item succeeded")
	}
	findItem(t, ctx, repo, p.ID, u, added[0].ID)
}
