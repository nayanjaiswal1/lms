package paths

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestPatchProgressAppliesAllFields(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('progress@`+testdomain.Domain+`', 'P') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	done, starred := "known", true
	due := time.Now().Add(72 * time.Hour).Truncate(time.Second)
	notes := json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"use a map"}]}]}`)
	item, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &done, RevisionAt: &due, Notes: &notes, Starred: &starred})
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if item.Status != "known" || !item.IsStarred || string(item.Notes) == "" || item.RevisionAt == nil || !item.RevisionAt.Equal(due) {
		t.Fatalf("patched item = %+v", item)
	}

	later := due.Add(48 * time.Hour)
	item, err = repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{RevisionAt: &later})
	if err != nil || item.RevisionAt == nil || !item.RevisionAt.Equal(later) || !item.IsStarred {
		t.Fatalf("reschedule = %+v, %v", item, err)
	}
}

func TestPatchProgressBatchIsAtomic(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('batch@`+testdomain.Domain+`', 'B') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	star, off := true, false
	items, err := repo.PatchProgressBatch(ctx, userID, []TopicPatch{
		{TopicTag: "a", Patch: ProgressPatch{Starred: &star}},
		{TopicTag: "b", Patch: ProgressPatch{Starred: &star}},
	})
	if err != nil || len(items) != 2 || !items[0].IsStarred || !items[1].IsStarred {
		t.Fatalf("batch = %+v, %v", items, err)
	}
	unstar := false
	if _, err := repo.PatchProgressBatch(ctx, userID, []TopicPatch{
		{TopicTag: "a", Patch: ProgressPatch{Starred: &unstar}},
		{TopicTag: "never-touched", Patch: ProgressPatch{NoRevision: &off}},
	}); err == nil {
		t.Fatal("untouched topic must fail")
	}
	if got, err := repo.GetProgress(ctx, userID, "a"); err != nil || !got.IsStarred {
		t.Fatalf("first entry not rolled back: %+v, %v", got, err)
	}
}

func TestResetPathProgress(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID, otherID string
	for email, dst := range map[string]*string{"reset@": &userID, "reset-other@": &otherID} {
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('`+email+testdomain.Domain+`', 'R') RETURNING id`).Scan(dst); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}
	path, err := repo.CreatePath(ctx, userID, "reset-path", CreatePathRequest{Name: "Reset"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}
	sibling, err := repo.CreatePath(ctx, userID, "reset-sibling", CreatePathRequest{Name: "Sibling"})
	if err != nil {
		t.Fatalf("create sibling: %v", err)
	}
	for _, tag := range []string{"two-sum", "shared"} {
		if _, err := repo.AddItem(ctx, path.ID, tag, AddItemRequest{Title: tag}); err != nil {
			t.Fatalf("add item: %v", err)
		}
	}
	if _, err := repo.AddItem(ctx, sibling.ID, "shared", AddItemRequest{Title: "shared"}); err != nil {
		t.Fatalf("add sibling item: %v", err)
	}
	done, starred, notes := "known", true, json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"use a map"}]}]}`)
	for _, tag := range []string{"two-sum", "shared", "outside"} {
		if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID, Starred: &starred, Notes: &notes}); err != nil {
			t.Fatalf("seed progress %s: %v", tag, err)
		}
	}
	if _, err := repo.RecordReview(ctx, userID, "two-sum", path.ID, nil); err != nil {
		t.Fatalf("review: %v", err)
	}
	if _, err := repo.ResetPathProgress(ctx, otherID, path.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("untracked reset: want ErrNotFound, got %v", err)
	}
	kept, err := repo.ResetPathProgress(ctx, userID, path.ID)
	if err != nil || kept != 1 {
		t.Fatalf("reset: kept=%d err=%v", kept, err)
	}

	items, err := repo.ListItemsWithProgress(ctx, path.ID, userID)
	if err != nil || len(items) != 2 {
		t.Fatalf("items = %+v, %v", items, err)
	}
	for _, it := range items {
		switch it.TopicTag {
		case "two-sum":
			if it.Status != "new" || it.SolvedAt != nil || it.RevisionAt != nil || it.ReviewCount != 0 || len(it.Reviews) != 0 || it.IsStarred || string(it.Notes) == "{}" {
				t.Fatalf("after reset = %+v", it)
			}
		case "shared":
			if it.Status != "known" || it.SolvedAt == nil || !it.IsStarred {
				t.Fatalf("a topic another path holds keeps its one status: %+v", it)
			}
		}
	}
	if got, err := repo.GetPath(ctx, path.ID, userID); err != nil || got.SolvedCount != 1 {
		t.Fatalf("solved count after reset = %d, %v", got.SolvedCount, err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM user_topics WHERE user_id = $1 AND topic_key = 'outside'`, userID).Scan(&status); err != nil || status != "known" {
		t.Fatalf("topic outside the path = %q, %v", status, err)
	}
}

func TestTopicStatusIsSharedAcrossPaths(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID, otherID string
	for email, dst := range map[string]*string{"shared-a@": &userID, "shared-b@": &otherID} {
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('`+email+testdomain.Domain+`', 'S') RETURNING id`).Scan(dst); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}
	sheet := func(slug string) Path {
		p, err := repo.CreatePath(ctx, userID, slug, CreatePathRequest{Name: slug})
		if err != nil {
			t.Fatalf("create path: %v", err)
		}
		if _, err := repo.AddItem(ctx, p.ID, "two-sum", AddItemRequest{Title: "two-sum"}); err != nil {
			t.Fatalf("add item: %v", err)
		}
		return p
	}
	a, b := sheet("shared-a"), sheet("shared-b")
	item := func(p Path) PathItem {
		items, err := repo.ListItemsWithProgress(ctx, p.ID, userID)
		if err != nil || len(items) != 1 {
			t.Fatalf("items = %+v, %v", items, err)
		}
		return items[0]
	}
	solved := func(p Path) int {
		got, err := repo.GetPath(ctx, p.ID, userID)
		if err != nil {
			t.Fatalf("get path: %v", err)
		}
		return got.SolvedCount
	}

	known, fresh := "known", "new"
	if _, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &known, PathID: a.ID}); err != nil {
		t.Fatalf("tick on a: %v", err)
	}
	for _, p := range []Path{a, b} {
		if it := item(p); it.Status != "known" || it.SolvedAt == nil || solved(p) != 1 {
			t.Fatalf("a tick is the topic's one status on every path: %+v", it)
		}
	}
	if _, err := repo.GetProgress(ctx, otherID, "two-sum"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another user must not see this user's topic: %v", err)
	}
	if _, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &fresh, PathID: b.ID}); err != nil {
		t.Fatalf("untick on b: %v", err)
	}
	for _, p := range []Path{a, b} {
		if it := item(p); it.Status != "new" || solved(p) != 0 {
			t.Fatalf("an untick reopens the topic everywhere: %+v", it)
		}
	}
}

func TestRestoreProgress(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('restore@`+testdomain.Domain+`', 'R') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	path, err := repo.CreatePath(ctx, userID, "restore-progress", CreatePathRequest{Name: "Restore progress"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}
	done := "known"
	if _, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &done, PathID: path.ID}); err != nil {
		t.Fatalf("solve: %v", err)
	}
	reviewed := time.Now().Truncate(time.Second)
	if _, err := repo.RecordReview(ctx, userID, "two-sum", path.ID, &reviewed); err != nil {
		t.Fatalf("review: %v", err)
	}
	before, err := repo.GetProgress(ctx, userID, "two-sum")
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}

	if _, err := repo.UpsertProgress(ctx, userID, "two-sum", "new", "", nil); err != nil {
		t.Fatalf("reset to todo: %v", err)
	}
	got, err := repo.RestoreProgress(ctx, userID, "two-sum", &before)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if got.Status != "known" || got.ReviewCount != 1 || len(got.Reviews) != 1 || !got.Reviews[0].Equal(reviewed) ||
		got.SolvedAt == nil || !got.SolvedAt.Equal(*before.SolvedAt) || !equalTimePtr(got.RevisionAt, before.RevisionAt) {
		t.Fatalf("restored = %+v, want %+v", got, before)
	}

	notes := json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"use a map"}]}]}`)
	if _, err := repo.UpsertNotes(ctx, userID, "two-sum", "", notes); err != nil {
		t.Fatalf("notes: %v", err)
	}
	got, err = repo.RestoreProgress(ctx, userID, "two-sum", nil)
	if err != nil {
		t.Fatalf("restore to untouched: %v", err)
	}
	if got.Status != "new" || got.SolvedAt != nil || got.RevisionAt != nil || len(got.Reviews) != 0 || len(got.Notes) == 0 {
		t.Fatalf("restored to untouched = %+v", got)
	}
}

func equalTimePtr(a, b *time.Time) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && a.Equal(*b))
}

func TestRestorePath(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	user := func(email string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, email).Scan(&id); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		return id
	}
	owner, sub := user("rp-own@"+testdomain.Domain), user("rp-sub@"+testdomain.Domain)
	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('restore-path-org', 'restore-path-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	for _, u := range []string{owner, sub} {
		if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, orgID, u); err != nil {
			t.Fatalf("seed member: %v", err)
		}
	}

	path, err := repo.CreatePath(ctx, owner, "restore-me", CreatePathRequest{Name: "Restore me"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}
	item, err := repo.AddItem(ctx, path.ID, "two-sum", AddItemRequest{Title: "Two Sum"})
	if err != nil {
		t.Fatalf("add item: %v", err)
	}
	if err := repo.Subscribe(ctx, sub, path.ID); err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	if _, err := repo.UpsertPathSettings(ctx, sub, path.ID, []int{2, 4}); err != nil {
		t.Fatalf("settings: %v", err)
	}

	snap, err := repo.SnapshotPath(ctx, path.ID)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := repo.DeletePath(ctx, path.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := repo.RestorePath(ctx, snap); err != nil {
		t.Fatalf("restore: %v", err)
	}

	items, err := repo.ListItemsWithProgress(ctx, path.ID, owner)
	if err != nil || len(items) != 1 || items[0].ID != item.ID {
		t.Fatalf("restored items = %+v, %v", items, err)
	}
	settings, err := repo.GetPathSettings(ctx, sub, path.ID)
	if err != nil || len(settings.RevisionIntervals) != 2 || settings.RevisionIntervals[0] != 2 {
		t.Fatalf("restored subscriber settings = %+v, %v", settings, err)
	}
	if ok, err := repo.IsOwner(ctx, owner, path.ID); err != nil || !ok {
		t.Fatalf("restored owner = %v, %v", ok, err)
	}
}
