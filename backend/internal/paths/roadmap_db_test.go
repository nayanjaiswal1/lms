package paths

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func seedRoadmapUser(t *testing.T, ctx context.Context, repo *Repo, name string) string {
	t.Helper()
	var id string
	if err := repo.pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, name+"@"+testdomain.Domain, name).Scan(&id); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return id
}

// seedRoadmap creates an active roadmap of three items (two in phase P1/M1, one in P2/M2) through the same
// generate-persist path the job uses: CreateRoadmap shell -> ReplaceTree.
func seedRoadmap(t *testing.T, ctx context.Context, repo *Repo, userID string) Path {
	t.Helper()
	weeks := 4
	shell, err := repo.CreateRoadmap(ctx, newRoadmap{
		UserID: userID, Name: "Go roadmap", Slug: Slugify("Go roadmap"), Goal: "learn go",
		TimeframeWeeks: &weeks, FocusAreas: []string{"go"}, Mode: ModeGenerated, Status: StatusGenerating,
	}, nil)
	if err != nil {
		t.Fatalf("CreateRoadmap: %v", err)
	}
	mins, bigMins := 120, 240
	tree := roadmapTree{
		Items: []itemDraft{
			{Title: "a", GroupPath: []string{"P1", "M1"}, ItemType: ItemTypeReading, EstimatedMinutes: &mins},
			{Title: "b", GroupPath: []string{"P1", "M1"}, ItemType: ItemTypeProject, EstimatedMinutes: &bigMins},
			{Title: "c", GroupPath: []string{"P2", "M2"}, ItemType: ItemTypeQuiz},
		},
		GroupMeta: map[string]GroupMeta{"P1": {EstimatedWeeks: &weeks}, "P1/M1": {}},
	}
	applied, err := repo.ReplaceTree(ctx, shell.ID, tree)
	if err != nil || !applied {
		t.Fatalf("ReplaceTree: applied=%v err=%v", applied, err)
	}
	return shell
}

func setStatus(t *testing.T, ctx context.Context, repo *Repo, userID, pathID, tag, status string) {
	t.Helper()
	if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &status, PathID: pathID}); err != nil {
		t.Fatalf("patch %s: %v", tag, err)
	}
}

func TestRoadmapGeneratePersist(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	user := seedRoadmapUser(t, ctx, repo, "gen")

	rm := seedRoadmap(t, ctx, repo, user)
	got, err := repo.GetPath(ctx, rm.ID, user)
	if err != nil {
		t.Fatalf("GetPath: %v", err)
	}
	if !got.Generated() || got.Status != StatusActive || got.ItemCount != 3 || got.GeneratedAt == nil {
		t.Fatalf("persisted roadmap = %+v", got)
	}
	if got.GroupMeta["P1"].EstimatedWeeks == nil || *got.GroupMeta["P1"].EstimatedWeeks != 4 {
		t.Fatalf("group_meta lost: %+v", got.GroupMeta)
	}
	items, err := repo.ListItemsWithProgress(ctx, rm.ID, user)
	if err != nil || len(items) != 3 {
		t.Fatalf("items = %v, %v", items, err)
	}
	for i, it := range items {
		if it.OrderIndex != i || it.TopicTag != roadmapTagPrefix+it.ID || it.Status != "todo" {
			t.Fatalf("item %d = %+v", i, it)
		}
	}
	if len(items[0].GroupPath) != 2 || items[0].GroupPath[0] != "P1" || items[2].GroupPath[1] != "M2" {
		t.Fatalf("group paths: %v %v", items[0].GroupPath, items[2].GroupPath)
	}
	if owner, _ := repo.IsOwner(ctx, user, rm.ID); !owner {
		t.Fatal("creator must own the roadmap")
	}

	// A retry after the roadmap finished must not overwrite it.
	if applied, err := repo.ReplaceTree(ctx, rm.ID, roadmapTree{Items: []itemDraft{{Title: "z"}}}); err != nil || applied {
		t.Fatalf("second ReplaceTree: applied=%v err=%v", applied, err)
	}
	// Regenerate: 404 for a stranger, ok for the owner, 409 while generating; failure is recorded.
	if _, err := repo.SetGenerating(ctx, rm.ID, uuid.NewString()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("stranger regenerate: %v", err)
	}
	if _, err := repo.SetGenerating(ctx, rm.ID, user); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	if _, err := repo.SetGenerating(ctx, rm.ID, user); !errors.Is(err, ErrAlreadyGenerating) {
		t.Fatalf("regenerate twice: %v", err)
	}
	if err := repo.MarkFailed(ctx, rm.ID, "boom"); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	failed, _ := repo.GetPath(ctx, rm.ID, user)
	if failed.Status != StatusFailed || failed.GenerationError == nil || *failed.GenerationError != "boom" || failed.ItemCount != 3 {
		t.Fatalf("failed roadmap = %+v", failed)
	}
}

func TestRoadmapCompletionDerivation(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	user := seedRoadmapUser(t, ctx, repo, "derive")
	rm := seedRoadmap(t, ctx, repo, user)
	items, _ := repo.ListItemsWithProgress(ctx, rm.ID, user)

	status := func() string {
		s, err := repo.GetPath(ctx, rm.ID, user)
		if err != nil {
			t.Fatalf("GetPath: %v", err)
		}
		return s.Status
	}
	setStatus(t, ctx, repo, user, rm.ID, items[0].TopicTag, "done")
	if got := status(); got != StatusActive {
		t.Fatalf("one of three done: %s", got)
	}
	// the bulk endpoint (what the UI sends) completes the roadmap...
	done := "done"
	_, err := repo.BulkProgress(ctx, user, rm.ID, []ProgressUpdate{
		{TopicTag: items[1].TopicTag, Ops: []ProgressOp{{Type: OpStatus, Status: &done}}},
		{TopicTag: items[2].TopicTag, Ops: []ProgressOp{{Type: OpStatus, Status: &done}}},
	})
	if err != nil {
		t.Fatalf("bulk: %v", err)
	}
	if got := status(); got != StatusCompleted {
		t.Fatalf("all done: %s", got)
	}
	// ...and un-doing one reopens it.
	setStatus(t, ctx, repo, user, rm.ID, items[2].TopicTag, "todo")
	if got := status(); got != StatusActive {
		t.Fatalf("after undo: %s", got)
	}
	// deleting the only open item completes it again, and the owner flips the roadmap to 'defined'.
	if err := repo.DeleteItem(ctx, rm.ID, items[2].ID); err != nil {
		t.Fatalf("DeleteItem: %v", err)
	}
	s, _ := repo.GetPath(ctx, rm.ID, user)
	if s.Status != StatusCompleted || *s.Mode != ModeDefined || s.ItemCount != 2 {
		t.Fatalf("after delete = %+v", s)
	}
	// an archived roadmap is left alone, and reactivating a fully done one re-derives completed.
	archived := StatusArchived
	if _, err := repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{Status: &archived}); err != nil {
		t.Fatalf("archive: %v", err)
	}
	active := StatusActive
	back, err := repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{Status: &active})
	if err != nil || back.Status != StatusCompleted {
		t.Fatalf("reactivate = %+v, %v", back, err)
	}
	// progress is per-item: the stats count shows in the list.
	list, err := repo.ListUserPaths(ctx, user)
	if err != nil || len(list) != 1 || list[0].Role != "owner" || list[0].SolvedCount != 2 || list[0].ItemCount != 2 {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestRoadmapPublicReadAndFork(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	owner := seedRoadmapUser(t, ctx, repo, "pub-owner")
	other := seedRoadmapUser(t, ctx, repo, "pub-other")
	rm := seedRoadmap(t, ctx, repo, owner)
	items, _ := repo.ListItemsWithProgress(ctx, rm.ID, owner)
	setStatus(t, ctx, repo, owner, rm.ID, items[0].TopicTag, "done")

	// Private: invisible to everyone else, not in Discover, not forkable.
	if ok, _ := repo.UserHasAccess(ctx, other, rm.ID); ok {
		t.Fatal("private roadmap readable by a stranger")
	}
	if _, err := repo.GetPathPreview(ctx, other, rm.Slug); !errors.Is(err, ErrNotFound) {
		t.Fatalf("private preview: %v", err)
	}
	if d, _ := repo.ListDiscover(ctx, 10, 0); len(d) != 0 {
		t.Fatalf("private roadmap in discover: %d", len(d))
	}
	svc := NewService(repo, pool, nil)
	if _, _, err := svc.Fork(ctx, rm.ID, other, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("fork private: %v", err)
	}

	public := true
	if _, err := repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{IsPublic: &public}); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if ok, _ := repo.UserHasAccess(ctx, other, rm.ID); !ok {
		t.Fatal("public roadmap not readable")
	}
	if ok, err := repo.UserHasAccess(ctx, "", rm.ID); err != nil || !ok {
		t.Fatal("public roadmap not readable anonymously")
	}
	view, err := repo.ListItemsWithProgress(ctx, rm.ID, other)
	if err != nil || view[0].Status != "todo" {
		t.Fatalf("other's view must not show the owner's progress: %+v %v", view, err)
	}
	d, err := repo.ListDiscover(ctx, 10, 0)
	if err != nil || len(d) != 1 || d[0].ItemCount != 3 || d[0].OrgID != nil || d[0].CreatedBy != nil {
		t.Fatalf("discover = %+v, %v", d, err)
	}
	if err := repo.Subscribe(ctx, other, rm.ID); err != nil {
		t.Fatalf("subscribe to a public generated path: %v", err)
	}
	if err := repo.Unsubscribe(ctx, other, rm.ID); err != nil {
		t.Fatalf("unsubscribe: %v", err)
	}

	forked, _, err := svc.Fork(ctx, rm.ID, other, nil)
	if err != nil {
		t.Fatalf("Fork: %v", err)
	}
	if forked.ID == rm.ID || forked.IsPublic || forked.Status != StatusActive || *forked.Mode != ModeDefined ||
		forked.CreatedBy == nil || *forked.CreatedBy != other || forked.Slug == rm.Slug {
		t.Fatalf("fork = %+v", forked)
	}
	forkItems, _ := repo.ListItemsWithProgress(ctx, forked.ID, other)
	if len(forkItems) != 3 || forkItems[2].GroupPath[1] != "M2" {
		t.Fatalf("fork items = %+v", forkItems)
	}
	for i, it := range forkItems {
		if it.TopicTag == items[i].TopicTag || it.Status != "todo" || !strings.HasPrefix(it.TopicTag, roadmapTagPrefix) {
			t.Fatalf("fork item %d shares progress/tag: %+v", i, it)
		}
	}
	if got, _ := repo.GetPath(ctx, forked.ID, other); got.GroupMeta["P1"].EstimatedWeeks == nil {
		t.Fatalf("fork lost group_meta: %+v", got.GroupMeta)
	}

	// The owner's soft delete hides it everywhere.
	if err := repo.DeletePath(ctx, rm.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.GetPathBySlug(ctx, rm.Slug); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted roadmap by slug: %v", err)
	}
	if d, _ := repo.ListDiscover(ctx, 10, 0); len(d) != 0 {
		t.Fatalf("deleted roadmap still in discover: %d", len(d))
	}
	if l, _ := repo.ListUserPaths(ctx, owner); len(l) != 0 {
		t.Fatalf("deleted roadmap still listed: %d", len(l))
	}
}

func TestRoadmapKindGuards(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	user := seedRoadmapUser(t, ctx, repo, "guards")
	rm := seedRoadmap(t, ctx, repo, user)
	plain, err := repo.CreatePath(ctx, user, Slugify("plain"), CreatePathRequest{Name: "plain"})
	if err != nil {
		t.Fatalf("CreatePath: %v", err)
	}

	if _, err := repo.AddItem(ctx, rm.ID, "", AddItemRequest{Title: "x"}); err != nil {
		t.Fatalf("AddItem on a generated path: %v", err)
	}
	if got, _ := repo.GetPath(ctx, rm.ID, user); got.Mode == nil || *got.Mode != ModeDefined {
		t.Fatalf("hand edit must flip a generated path to defined: %+v", got.Mode)
	}
	if _, err := repo.CombinePaths(ctx, user, Slugify("c"), CombinePathsRequest{Name: "c", PathIDs: []string{plain.ID, rm.ID}}); !errors.Is(err, ErrGeneratedPath) {
		t.Fatalf("Combine with a generated path: %v", err)
	}
	archived := StatusArchived
	if p, err := repo.UpdatePath(ctx, plain.ID, UpdatePathRequest{Status: &archived}); err != nil || p.Status != StatusArchived {
		t.Fatalf("archive a hand-made path: %+v %v", p.Status, err)
	}
	if _, err := repo.SetGenerating(ctx, plain.ID, user); !errors.Is(err, ErrNotFound) {
		t.Fatalf("regenerate a path: %v", err)
	}
	if _, err := repo.Replan(ctx, plain.ID, user, time.Now()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replan a path: %v", err)
	}
	// a generating roadmap can't be archived
	if _, err := repo.SetGenerating(ctx, rm.ID, user); err != nil {
		t.Fatalf("SetGenerating: %v", err)
	}
	if _, err := repo.UpdatePath(ctx, rm.ID, UpdatePathRequest{Status: &archived}); !errors.Is(err, ErrNotReady) {
		t.Fatalf("archive while generating: %v", err)
	}
	// a hand-made path is soft-deleted too
	if err := repo.DeletePath(ctx, plain.ID); err != nil {
		t.Fatalf("delete path: %v", err)
	}
	if _, err := repo.GetPathBySlug(ctx, plain.Slug); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted path by slug: %v", err)
	}
}

func TestRoadmapReplan(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	user := seedRoadmapUser(t, ctx, repo, "replan")
	rm := seedRoadmap(t, ctx, repo, user) // 4 weeks; a=120min, b=240min, c=60min (default)
	items, _ := repo.ListItemsWithProgress(ctx, rm.ID, user)
	setStatus(t, ctx, repo, user, rm.ID, items[0].TopicTag, "done")

	if _, err := repo.Replan(ctx, rm.ID, uuid.NewString(), time.Now()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("non-owner: %v", err)
	}
	if _, err := repo.Replan(ctx, rm.ID, user, time.Now()); !errors.Is(err, ErrNotBehind) {
		t.Fatalf("fresh roadmap: %v", err)
	}
	// 2.5 weeks in (of 4) with 1 of 3 items done is behind.
	if _, err := pool.Exec(ctx, `UPDATE paths SET generated_at = now() - interval '420 hours' WHERE id = $1`, rm.ID); err != nil {
		t.Fatalf("age: %v", err)
	}
	got, err := repo.Replan(ctx, rm.ID, user, time.Now())
	if err != nil {
		t.Fatalf("Replan: %v", err)
	}
	// 2.5 weeks elapsed (ceil 3), 120 min done -> 120/wk pace floor; 300 min left -> 3 weeks: 6 in total, split 2:1 by remaining minutes.
	if got.TimeframeWeeks == nil || *got.TimeframeWeeks != 6 {
		t.Fatalf("timeframe: %v", got.TimeframeWeeks)
	}
	p1, p2 := got.GroupMeta["P1"].EstimatedWeeks, got.GroupMeta["P2"].EstimatedWeeks
	if p1 == nil || *p1 != 2 || p2 == nil || *p2 != 1 {
		t.Fatalf("phase weeks: %+v", got.GroupMeta)
	}
	if got.SolvedCount != 1 {
		t.Fatalf("progress changed by replan: %d", got.SolvedCount)
	}
	if _, err := repo.Replan(ctx, rm.ID, user, time.Now()); !errors.Is(err, ErrNotBehind) {
		t.Fatalf("second replan: %v", err)
	}
}

// The AI names a path only while it still has the placeholder made from the goal; a title the owner typed stays.
func TestReplaceTreeNamesPath(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	user := seedRoadmapUser(t, ctx, repo, "naming")

	for _, tc := range []struct{ name, startName, want string }{
		{"placeholder", defaultTitle("", "learn english in 2 weeks"), "English in 2 Weeks"},
		{"typed", "My own title", "My own title"},
	} {
		shell, err := repo.CreateRoadmap(ctx, newRoadmap{
			UserID: user, Name: tc.startName, Slug: Slugify(tc.startName + tc.name), Goal: "learn english in 2 weeks",
			Mode: ModeGenerated, Status: StatusGenerating,
		}, nil)
		if err != nil {
			t.Fatalf("%s: CreateRoadmap: %v", tc.name, err)
		}
		tree := roadmapTree{Title: "English in 2 Weeks", GroupMeta: map[string]GroupMeta{}, Items: []itemDraft{{Title: "a", GroupPath: []string{"P", "M"}}}}
		if applied, err := repo.ReplaceTree(ctx, shell.ID, tree); err != nil || !applied {
			t.Fatalf("%s: ReplaceTree: applied=%v err=%v", tc.name, applied, err)
		}
		if got, _ := repo.GetPath(ctx, shell.ID, user); got.Name != tc.want {
			t.Fatalf("%s: name = %q, want %q", tc.name, got.Name, tc.want)
		}
	}
}
