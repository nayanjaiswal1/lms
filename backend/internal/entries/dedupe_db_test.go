package entries

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/dedupe"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestDedupe_InterviewReviewRewrite(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	svc := dedupe.NewService(pool, dedupe.NewMatcher(pool, nil, dedupe.Config{DupThreshold: 0.88, RelThreshold: 0.78, TermOverlap: 0.4}))
	userID := seedUser(t, ctx, pool, "review@"+testdomain.Domain)
	nov12, nov23 := "2026-11-12", "2026-11-23"

	orig, err := repo.CreateEntry(ctx, userID, CreateEntryRequest{EntryDate: &nov12, Category: "Interview Prep", Subcategory: "Reviews",
		Title: "Razorpay interview review", Content: "Asked about idempotency keys."})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	hits, err := svc.M.Find(ctx, userID, []string{dedupe.KindJournalEntry}, []string{"Razorpay Interview Review"}, []string{"Rewritten."}, nil)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	dup := dedupe.TopDuplicate(hits[0], dedupe.KindJournalEntry)
	if dup == nil || dup.ID != orig.ID || !dup.Certain {
		t.Fatalf("duplicate = %+v, want the 12 Nov entry", dup)
	}

	rewrite := "Asked about idempotency keys and retries. Should have mentioned outbox."
	if _, err := repo.UpdateEntry(ctx, userID, orig.ID, UpdateEntryRequest{Content: &rewrite}); err != nil {
		t.Fatalf("update: %v", err)
	}
	versions, err := repo.ListVersions(ctx, userID, orig.ID)
	if err != nil || len(versions) != 1 {
		t.Fatalf("versions = %+v, %v; want one", versions, err)
	}
	var snap struct{ Content string }
	if err := json.Unmarshal(versions[0].Snapshot, &snap); err != nil || snap.Content != "Asked about idempotency keys." {
		t.Fatalf("version snapshot = %s", versions[0].Snapshot)
	}
	restored, err := repo.RestoreVersion(ctx, userID, orig.ID, versions[0].ID)
	if err != nil || restored.Content != "Asked about idempotency keys." {
		t.Fatalf("restore = %+v, %v", restored, err)
	}
	if versions, _ = repo.ListVersions(ctx, userID, orig.ID); len(versions) != 2 || versions[0].Action != "restore" {
		t.Fatalf("after restore versions = %+v, want the rewrite kept as a restore version", versions)
	}

	legacy, err := repo.CreateEntry(ctx, userID, CreateEntryRequest{EntryDate: &nov23, Category: "Interview Prep", Subcategory: "Reviews",
		Title: "Razorpay interview review", Content: "Second write-up: system design round went well."})
	if err != nil {
		t.Fatalf("legacy create: %v", err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO tasks (user_id, title, source_entry_id) VALUES ($1, 'Read about outbox', $2) RETURNING id`, userID, legacy.ID).Scan(&taskID); err != nil {
		t.Fatalf("seed task: %v", err)
	}
	if _, err := svc.M.Scan(ctx, userID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	list, _, err := dedupe.List(ctx, pool, userID, []string{dedupe.CandEntry}, 0)
	if err != nil || len(list) != 1 || list[0].Reason != dedupe.ReasonSameTitle {
		t.Fatalf("suggestions = %+v, %v", list, err)
	}
	keep := "a"
	if list[0].A.ID != orig.ID {
		keep = "b"
	}
	res, err := svc.Merge(ctx, userID, list[0].ID, keep)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	kept, err := repo.GetEntry(ctx, userID, orig.ID)
	if err != nil || !strings.Contains(kept.Content, "idempotency") || !strings.Contains(kept.Content, "system design round") || !strings.Contains(kept.Content, nov23) {
		t.Fatalf("kept = %q, %v", kept.Content, err)
	}
	var source string
	if err := pool.QueryRow(ctx, `SELECT source_entry_id::text FROM tasks WHERE id = $1`, taskID).Scan(&source); err != nil || source != orig.ID {
		t.Fatalf("task source = %s, %v; want moved to the kept entry", source, err)
	}

	if err := svc.Undo(ctx, userID, res.Batch); err != nil {
		t.Fatalf("undo: %v", err)
	}
	back, err := repo.GetEntry(ctx, userID, legacy.ID)
	if err != nil || back.Content != legacy.Content || back.EntryDate != nov23 {
		t.Fatalf("restored legacy = %+v, %v", back, err)
	}
	if kept, _ = repo.GetEntry(ctx, userID, orig.ID); kept.Content != "Asked about idempotency keys." {
		t.Fatalf("kept after undo = %q", kept.Content)
	}
	if err := pool.QueryRow(ctx, `SELECT source_entry_id::text FROM tasks WHERE id = $1`, taskID).Scan(&source); err != nil || source != legacy.ID {
		t.Fatalf("task source after undo = %s, %v", source, err)
	}
	if n, _ := dedupe.Count(ctx, pool, userID, []string{dedupe.CandEntry}); n != 1 {
		t.Errorf("after undo the pair is pending again: got %d", n)
	}
}

func TestDedupe_CategoryVariants(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	svc := dedupe.NewService(pool, dedupe.NewMatcher(pool, nil, dedupe.Config{DupThreshold: 0.88, RelThreshold: 0.78, TermOverlap: 0.4}))
	userID := seedUser(t, ctx, pool, "cats@"+testdomain.Domain)
	create := func(cat, title string) Entry {
		t.Helper()
		e, err := repo.CreateEntry(ctx, userID, CreateEntryRequest{Category: cat, Subcategory: "General", Title: title, Content: title + " notes"})
		if err != nil {
			t.Fatalf("create %s: %v", cat, err)
		}
		return e
	}
	create("Project", "Shiplog launch")
	create("Project", "Kit release")
	if e := create("projects", "LMS refactor"); e.Category != "Project" {
		t.Errorf("projects stored as %q, want Project", e.Category)
	}
	create("Interview Prep", "Mock round")
	create("Interview Preparation", "System design drill")
	create("Finance", "Budget")
	create("Personal Finance", "Tax filing")

	if _, err := svc.M.Scan(ctx, userID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	list, _, err := dedupe.List(ctx, pool, userID, []string{dedupe.CandCategory}, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	got := map[string]string{}
	for _, c := range list {
		got[c.A.Title+"|"+c.B.Title] = c.ID
	}
	ip, ok := got["Interview Prep|Interview Preparation"]
	if !ok || len(list) != 2 {
		t.Fatalf("category suggestions = %v, want Interview Prep/Preparation and Finance/Personal Finance", got)
	}
	if _, ok := got["Finance|Personal Finance"]; !ok {
		t.Fatalf("category suggestions = %v, missing Finance/Personal Finance", got)
	}

	res, err := svc.Merge(ctx, userID, ip, "a")
	if err != nil {
		t.Fatalf("merge categories: %v", err)
	}
	cats, err := repo.ListCategories(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		if c.Category == "Interview Preparation" {
			t.Errorf("Interview Preparation still listed after merge: %+v", cats)
		}
	}
	if e := create("interview preparation", "Behavioural round"); e.Category != "Interview Prep" {
		t.Errorf("variant after merge stored as %q, want Interview Prep", e.Category)
	}

	if err := svc.Undo(ctx, userID, res.Batch); err != nil {
		t.Fatalf("undo: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM entries WHERE user_id = $1 AND category = 'Interview Preparation'`, userID).Scan(&n); err != nil || n != 1 {
		t.Errorf("after undo %d entries in Interview Preparation, want the original 1", n)
	}
	if c, _ := dedupe.CanonicalCategory(ctx, pool, userID, "Interview Preparation"); c != "Interview Preparation" {
		t.Errorf("alias survived undo: %q", c)
	}
}
