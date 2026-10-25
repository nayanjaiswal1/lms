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

// TestResetPathProgress: a reset wipes status, revisions and stars on the sheet's problems only, keeps notes,
// and refuses a sheet the user does not track.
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
	if _, err := repo.AddItem(ctx, path.ID, "two-sum", AddItemRequest{Title: "Two Sum"}); err != nil {
		t.Fatalf("add item: %v", err)
	}
	done, starred, notes := "done", true, json.RawMessage(`{"type":"doc"}`)
	for _, tag := range []string{"two-sum", "outside"} {
		if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID, Starred: &starred, Notes: &notes}); err != nil {
			t.Fatalf("seed progress %s: %v", tag, err)
		}
	}
	if _, err := repo.RecordReview(ctx, userID, "two-sum", path.ID, nil); err != nil {
		t.Fatalf("review: %v", err)
	}

	if err := repo.ResetPathProgress(ctx, otherID, path.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("untracked reset: want ErrNotFound, got %v", err)
	}
	if err := repo.ResetPathProgress(ctx, userID, path.ID); err != nil {
		t.Fatalf("reset: %v", err)
	}

	items, err := repo.ListItemsWithProgress(ctx, path.ID, userID)
	if err != nil || len(items) != 1 {
		t.Fatalf("items = %+v, %v", items, err)
	}
	it := items[0]
	if it.Status != "todo" || it.SolvedAt != nil || it.RevisionAt != nil || it.ReviewCount != 0 || len(it.Reviews) != 0 || it.IsStarred || string(it.Notes) == "{}" {
		t.Fatalf("after reset = %+v", it)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM user_problem_progress WHERE user_id = $1 AND topic_tag = 'outside'`, userID).Scan(&status); err != nil || status != "done" {
		t.Fatalf("problem outside the sheet = %q, %v", status, err)
	}
}
