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

// TestPatchProgressAppliesAllFields: one PATCH sets status, notes and the star
// together; revision_at alone then reschedules the done item.
func TestPatchProgressAppliesAllFields(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('progress@`+testdomain.Domain+`', 'P') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	done, starred := "done", true
	due := time.Now().Add(72 * time.Hour).Truncate(time.Second)
	notes := json.RawMessage(`{"type":"doc"}`)
	item, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &done, RevisionAt: &due, Notes: &notes, Starred: &starred})
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if item.Status != "done" || !item.IsStarred || string(item.Notes) == "" || item.RevisionAt == nil || !item.RevisionAt.Equal(due) {
		t.Fatalf("patched item = %+v", item)
	}

	later := due.Add(48 * time.Hour)
	item, err = repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{RevisionAt: &later})
	if err != nil || item.RevisionAt == nil || !item.RevisionAt.Equal(later) || !item.IsStarred {
		t.Fatalf("reschedule = %+v, %v", item, err)
	}
}

// TestPatchProgressBatchIsAtomic: a bad entry (no-revision toggle on an untouched topic) rolls back
// the entries before it.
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

// TestResetPathProgress: a reset wipes status, revisions and stars on the sheet's own problems, only drops this
// sheet's confirmation of the ones shared with another sheet (which keeps them and its own confirmation), keeps
// notes, and refuses a sheet the user does not track.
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
	done, starred, notes := "done", true, json.RawMessage(`{"type":"doc"}`)
	for _, tag := range []string{"two-sum", "shared", "outside"} {
		if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID, Starred: &starred, Notes: &notes}); err != nil {
			t.Fatalf("seed progress %s: %v", tag, err)
		}
	}
	if _, err := repo.RecordReview(ctx, userID, "two-sum", path.ID, nil); err != nil {
		t.Fatalf("review: %v", err)
	}
	if _, err := repo.PatchProgress(ctx, userID, "shared", ProgressPatch{Status: &done, PathID: sibling.ID}); err != nil {
		t.Fatalf("confirm on sibling: %v", err)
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
			if it.Status != "todo" || it.SolvedAt != nil || it.RevisionAt != nil || it.ReviewCount != 0 || len(it.Reviews) != 0 || it.IsStarred || string(it.Notes) == "{}" {
				t.Fatalf("after reset = %+v", it)
			}
		case "shared":
			if it.Status != "todo" || it.SolvedAt != nil || it.RevisionAt != nil || !it.IsStarred || !it.SolvedElsewhere {
				t.Fatalf("problem shared with another sheet must show as solved elsewhere on the reset sheet: %+v", it)
			}
		}
	}
	if got, err := repo.GetPath(ctx, path.ID, userID); err != nil || got.SolvedCount != 0 {
		t.Fatalf("solved count after reset = %d, %v", got.SolvedCount, err)
	}
	sib, err := repo.ListItemsWithProgress(ctx, sibling.ID, userID)
	if err != nil || len(sib) != 1 || sib[0].Status != "done" || sib[0].SolvedElsewhere || sib[0].SolvedAt == nil || sib[0].RevisionAt == nil {
		t.Fatalf("other sheet lost the shared problem: %+v, %v", sib, err)
	}

	// confirming it again on the reset sheet shows it there
	if _, err := repo.PatchProgress(ctx, userID, "shared", ProgressPatch{Status: &done, PathID: path.ID}); err != nil {
		t.Fatalf("re-solve: %v", err)
	}
	items, err = repo.ListItemsWithProgress(ctx, path.ID, userID)
	if err != nil {
		t.Fatalf("items after re-solve: %v", err)
	}
	for _, it := range items {
		if it.TopicTag == "shared" && (it.Status != "done" || it.SolvedElsewhere || it.SolvedAt == nil) {
			t.Fatalf("re-solved on reset sheet = %+v", it)
		}
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM user_problem_progress WHERE user_id = $1 AND topic_tag = 'outside'`, userID).Scan(&status); err != nil || status != "done" {
		t.Fatalf("problem outside the sheet = %q, %v", status, err)
	}
}

// TestPerSheetConfirmation: progress is shared, but a sheet counts a problem as done only once it was confirmed
// there. A completion with no sheet shows as solved elsewhere, confirming it is idempotent and keeps the shared row,
// and un-ticking removes only that sheet's confirmation.
func TestPerSheetConfirmation(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('confirm@`+testdomain.Domain+`', 'C') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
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
	a, b := sheet("confirm-a"), sheet("confirm-b")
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

	done, todo := "done", "todo"
	if _, err := repo.UpsertProgress(ctx, userID, "two-sum", done, "", nil); err != nil {
		t.Fatalf("complete without a sheet: %v", err)
	}
	for _, p := range []Path{a, b} {
		if it := item(p); !it.SolvedElsewhere || it.Status != "todo" || solved(p) != 0 {
			t.Fatalf("unconfirmed completion must show as solved elsewhere, not done: %+v", it)
		}
	}

	var solvedAt time.Time
	if err := pool.QueryRow(ctx, `SELECT solved_at FROM user_problem_progress WHERE user_id = $1 AND topic_tag = 'two-sum'`, userID).Scan(&solvedAt); err != nil {
		t.Fatalf("solved_at: %v", err)
	}
	for range 2 { // confirming twice is a no-op the second time
		if _, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &done, PathID: a.ID}); err != nil {
			t.Fatalf("confirm on a: %v", err)
		}
	}
	var acks int
	var after time.Time
	if err := pool.QueryRow(ctx, `SELECT (SELECT COUNT(*) FROM path_item_acks WHERE user_id = $1), solved_at FROM user_problem_progress WHERE user_id = $1 AND topic_tag = 'two-sum'`, userID).Scan(&acks, &after); err != nil {
		t.Fatalf("acks: %v", err)
	}
	if acks != 1 || !after.Equal(solvedAt) {
		t.Fatalf("confirming must add one ack and keep the shared solve date: acks=%d solved_at %v -> %v", acks, solvedAt, after)
	}
	if it := item(a); it.SolvedElsewhere || it.Status != "done" || solved(a) != 1 {
		t.Fatalf("confirmed sheet = %+v", it)
	}
	if it := item(b); !it.SolvedElsewhere || solved(b) != 0 {
		t.Fatalf("other sheet must stay unconfirmed: %+v", it)
	}

	if _, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &done, PathID: b.ID}); err != nil {
		t.Fatalf("confirm on b: %v", err)
	}
	got, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &todo, PathID: a.ID})
	if err != nil {
		t.Fatalf("untick on a: %v", err)
	}
	if !got.SolvedElsewhere || got.Status != "todo" {
		t.Fatalf("the un-tick answer must be a's view, not the shared done row: %+v", got)
	}
	if it := item(b); it.SolvedElsewhere || it.Status != "done" {
		t.Fatalf("un-ticking on a must not touch b: %+v", it)
	}
	if it := item(a); !it.SolvedElsewhere || solved(a) != 0 {
		t.Fatalf("a must show the still-confirmed b as solved elsewhere: %+v", it)
	}

	if _, err := repo.PatchProgress(ctx, userID, "two-sum", ProgressPatch{Status: &todo, PathID: b.ID}); err != nil {
		t.Fatalf("untick on b: %v", err)
	}
	for _, p := range []Path{a, b} {
		if it := item(p); it.SolvedElsewhere || it.Status != "todo" {
			t.Fatalf("with no confirmation left the problem is plainly todo: %+v", it)
		}
	}
}

// TestRestoreProgress: a GetProgress snapshot taken before a status change puts status,
// solve date and every dated revision back; a nil snapshot clears to "todo" but keeps notes.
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
	done := "done"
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

	if _, err := repo.UpsertProgress(ctx, userID, "two-sum", "todo", "", nil); err != nil {
		t.Fatalf("reset to todo: %v", err)
	}
	got, err := repo.RestoreProgress(ctx, userID, "two-sum", &before)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if got.Status != "done" || got.ReviewCount != 1 || len(got.Reviews) != 1 || !got.Reviews[0].Equal(reviewed) ||
		got.SolvedAt == nil || !got.SolvedAt.Equal(*before.SolvedAt) || !equalTimePtr(got.RevisionAt, before.RevisionAt) {
		t.Fatalf("restored = %+v, want %+v", got, before)
	}

	notes := json.RawMessage(`{"type":"doc"}`)
	if _, err := repo.UpsertNotes(ctx, userID, "two-sum", notes); err != nil {
		t.Fatalf("notes: %v", err)
	}
	got, err = repo.RestoreProgress(ctx, userID, "two-sum", nil)
	if err != nil {
		t.Fatalf("restore to untouched: %v", err)
	}
	if got.Status != "todo" || got.SolvedAt != nil || got.RevisionAt != nil || len(got.Reviews) != 0 || len(got.Notes) == 0 {
		t.Fatalf("restored to untouched = %+v", got)
	}
}

func equalTimePtr(a, b *time.Time) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && a.Equal(*b))
}

// TestRestorePath: a deleted plain path comes back from its snapshot with the same
// item ids and every subscriber's custom revision schedule.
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
