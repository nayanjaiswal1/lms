package paths

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/dedupe"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type dedupeFixture struct {
	t    *testing.T
	ctx  context.Context
	pool *pgxpool.Pool
	repo *Repo
	svc  *dedupe.Service
	user string
}

func newDedupeFixture(t *testing.T, email string) dedupeFixture {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	f := dedupeFixture{t: t, ctx: ctx, pool: pool, repo: NewRepo(pool)}
	f.svc = dedupe.NewService(pool, dedupe.NewMatcher(pool, nil, dedupe.Config{DupThreshold: 0.88, RelThreshold: 0.78, AutoLink: true, TermOverlap: 0.4}))
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'D') RETURNING id`, email+"@"+testdomain.Domain).Scan(&f.user); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return f
}

func (f dedupeFixture) path(slug string) Path {
	f.t.Helper()
	p, err := f.repo.CreatePath(f.ctx, f.user, slug, CreatePathRequest{Name: slug})
	if err != nil {
		f.t.Fatalf("create path: %v", err)
	}
	return p
}

func (f dedupeFixture) add(pathID string, reqs ...AddItemRequest) []AddOutcome {
	f.t.Helper()
	out, err := f.repo.AddItemsResolved(f.ctx, f.svc.M, f.user, pathID, reqs, nil)
	if err != nil {
		f.t.Fatalf("add items: %v", err)
	}
	return out
}

func (f dedupeFixture) legacy(pathID, title, desc string) PathItem {
	f.t.Helper()
	out, err := f.repo.AddItem(f.ctx, pathID, "", AddItemRequest{Title: title, Description: &desc})
	if err != nil {
		f.t.Fatalf("legacy add: %v", err)
	}
	return out
}

func (f dedupeFixture) studied(pathID, tag, note string) {
	f.t.Helper()
	done := "done"
	notes := json.RawMessage(fmt.Sprintf(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":%q}]}]}`, note))
	if _, err := f.repo.PatchProgress(f.ctx, f.user, tag, ProgressPatch{Status: &done, PathID: pathID, Notes: &notes}); err != nil {
		f.t.Fatalf("mark done: %v", err)
	}
	if _, err := f.repo.RecordReview(f.ctx, f.user, tag, pathID, nil); err != nil {
		f.t.Fatalf("review: %v", err)
	}
}

func (f dedupeFixture) scan() []dedupe.Candidate {
	f.t.Helper()
	if _, err := f.svc.M.Scan(f.ctx, f.user); err != nil {
		f.t.Fatalf("scan: %v", err)
	}
	list, _, err := dedupe.List(f.ctx, f.pool, f.user, []string{dedupe.CandPathItem, dedupe.CandEntry, dedupe.CandCategory}, 0)
	if err != nil {
		f.t.Fatalf("list: %v", err)
	}
	return list
}

func (f dedupeFixture) items(pathID string) []PathItem {
	f.t.Helper()
	items, err := f.repo.ListItemsWithProgress(f.ctx, pathID, f.user)
	if err != nil {
		f.t.Fatalf("list items: %v", err)
	}
	return items
}

func (f dedupeFixture) reviews(tag string) int {
	f.t.Helper()
	var n int
	if err := f.pool.QueryRow(f.ctx, `SELECT count(*) FROM completions WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`, f.user, tag).Scan(&n); err != nil {
		f.t.Fatalf("count reviews: %v", err)
	}
	return n
}

func fillers(n int) []AddItemRequest {
	out := make([]AddItemRequest, n)
	for i := range out {
		out[i] = AddItemRequest{Title: fmt.Sprintf("Problem %d", i)}
	}
	return out
}

func TestDedupe_JWTSplitItemsMergeAndUndo(t *testing.T) {
	f := newDedupeFixture(t, "jwt")
	p := f.path("backend")
	f.add(p.ID, fillers(40)...)
	sec1, sec2 := []string{"Auth"}, []string{"Security"}
	a := f.add(p.ID, AddItemRequest{Title: "JWT access and refresh tokens", Description: ptr("Signing, expiry."), GroupPath: &sec1})[0].Item
	b := f.add(p.ID, AddItemRequest{Title: "Auth with JWT", Description: ptr("Storing tokens safely."), GroupPath: &sec2})[0].Item
	if a.TopicTag == b.TopicTag {
		t.Fatal("different titles must not be auto-linked without embeddings")
	}
	f.studied(p.ID, a.TopicTag, "Access tokens are short lived.")
	f.studied(p.ID, b.TopicTag, "Keep refresh tokens in httpOnly cookies.")
	before := len(f.items(p.ID))

	var cand *dedupe.Candidate
	for _, c := range f.scan() {
		if c.Kind == dedupe.CandPathItem && ((c.A.ID == a.ID && c.B.ID == b.ID) || (c.A.ID == b.ID && c.B.ID == a.ID)) {
			cand = &c
		}
	}
	if cand == nil || cand.Reason != dedupe.ReasonSharedTerms || !strings.Contains(cand.Detail, "jwt") {
		t.Fatalf("want a shared_terms suggestion for the JWT pair, got %+v", cand)
	}
	keep := "a"
	if cand.B.ID == a.ID {
		keep = "b"
	}
	res, err := f.svc.Merge(f.ctx, f.user, cand.ID, keep)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}

	items := f.items(p.ID)
	if len(items) != before-1 {
		t.Fatalf("items after merge = %d, want %d", len(items), before-1)
	}
	var kept PathItem
	for _, it := range items {
		if it.ID == a.ID {
			kept = it
		}
		if it.ID == b.ID {
			t.Fatal("merged-away item is still listed")
		}
	}
	notes := string(kept.Notes)
	if !strings.Contains(notes, "short lived") || !strings.Contains(notes, "httpOnly") || !strings.Contains(notes, "Merged from") {
		t.Errorf("kept notes = %s, want both notes", notes)
	}
	if kept.Description == nil || !strings.Contains(*kept.Description, "Signing") || !strings.Contains(*kept.Description, "Storing tokens") {
		t.Errorf("kept description = %v, want both", kept.Description)
	}
	if n := f.reviews(kept.TopicTag); n != 2 {
		t.Errorf("reviews on the merged topic = %d, want both (2)", n)
	}
	due, err := f.repo.DueRevisions(f.ctx, f.user, nil, time.Now().AddDate(0, 1, 0))
	if err != nil {
		t.Fatalf("due: %v", err)
	}
	jwtDue := 0
	for _, d := range due {
		if strings.Contains(d.Title, "JWT") {
			jwtDue++
		}
	}
	if jwtDue != 1 {
		t.Errorf("JWT revisions due = %d, want one", jwtDue)
	}

	if err := f.svc.Undo(f.ctx, f.user, res.Batch); err != nil {
		t.Fatalf("undo: %v", err)
	}
	items = f.items(p.ID)
	if len(items) != before {
		t.Fatalf("items after undo = %d, want %d", len(items), before)
	}
	for _, it := range items {
		switch it.ID {
		case a.ID:
			if s := string(it.Notes); !strings.Contains(s, "short lived") || strings.Contains(s, "httpOnly") {
				t.Errorf("undo: a notes = %s", s)
			}
			if f.reviews(it.TopicTag) != 1 {
				t.Errorf("undo: a reviews = %d, want 1", f.reviews(it.TopicTag))
			}
		case b.ID:
			if it.TopicTag != b.TopicTag || !strings.Contains(string(it.Notes), "httpOnly") || it.Status != "done" {
				t.Errorf("undo: b = %+v", it)
			}
			if f.reviews(it.TopicTag) != 1 {
				t.Errorf("undo: b reviews = %d, want 1", f.reviews(it.TopicTag))
			}
		}
	}
	if err := f.svc.Undo(f.ctx, f.user, res.Batch); err == nil {
		t.Error("a second undo of the same merge must fail")
	}
}

func TestDedupe_PathCountsDistinctTopicsAfterMerge(t *testing.T) {
	f := newDedupeFixture(t, "count")
	p := f.path("dsa")
	for _, title := range []string{"Two Sum", "Binary Search", "Merge Intervals", "Top K Frequent", "LRU Cache", "Trie", "Dijkstra"} {
		f.legacy(p.ID, title, "")
	}
	for _, title := range []string{"two sum", "Binary search", "LRU cache"} {
		f.legacy(p.ID, title, "")
	}
	if n := len(f.items(p.ID)); n != 10 {
		t.Fatalf("seeded %d rows, want 10", n)
	}
	merged := 0
	for _, c := range f.scan() {
		if c.Kind != dedupe.CandPathItem {
			continue
		}
		if c.Reason != dedupe.ReasonSameTitle {
			t.Errorf("unexpected suggestion %s %q / %q", c.Reason, c.A.Title, c.B.Title)
			continue
		}
		if _, err := f.svc.Merge(f.ctx, f.user, c.ID, "a"); err != nil {
			t.Fatalf("merge %q: %v", c.A.Title, err)
		}
		merged++
	}
	if merged != 3 {
		t.Fatalf("merged %d pairs, want 3", merged)
	}
	paths, err := f.repo.ListUserPaths(f.ctx, f.user)
	if err != nil {
		t.Fatalf("list paths: %v", err)
	}
	for _, up := range paths {
		if up.ID == p.ID && up.ItemCount != 7 {
			t.Errorf("item_count = %d, want 7 distinct topics", up.ItemCount)
		}
	}
	if c := f.scan(); len(c) != 0 {
		t.Errorf("after merging, %d suggestions remain: %+v", len(c), c)
	}
}

func TestDedupe_AddResolvesRepeatsAndLinks(t *testing.T) {
	f := newDedupeFixture(t, "resolve")
	p1, p2 := f.path("p1"), f.path("p2")
	first := f.add(p1.ID, AddItemRequest{Title: "Graphs: BFS", Description: ptr("Queue based.")})[0]
	again := f.add(p1.ID, AddItemRequest{Title: "graphs bfs", Description: ptr("Shortest path in unweighted graphs.")})[0]
	if again.Outcome != OutcomeMerged || again.Item.ID != first.Item.ID || !strings.Contains(*again.Item.Description, "unweighted") {
		t.Fatalf("same path repeat = %+v, want merged into %s", again, first.Item.ID)
	}
	if n := len(f.items(p1.ID)); n != 1 {
		t.Fatalf("p1 has %d items, want 1", n)
	}

	f.studied(p1.ID, first.Item.TopicTag, "BFS notes")
	linked := f.add(p2.ID, AddItemRequest{Title: "Graphs - BFS"})[0]
	if linked.Outcome != OutcomeLinked || linked.Item.TopicTag != first.Item.TopicTag || !linked.Item.SolvedElsewhere {
		t.Fatalf("other path = %+v, want linked to the same topic, solved elsewhere", linked)
	}
	p2items := f.items(p2.ID)
	if len(p2items[0].AlsoIn) != 1 || p2items[0].AlsoIn[0].Slug != p1.Slug {
		t.Errorf("also_in = %+v, want p1", p2items[0].AlsoIn)
	}
	if !p2items[0].SolvedElsewhere {
		t.Errorf("linked item in p2 = %+v, want solved elsewhere", p2items[0])
	}
	done := "done"
	if _, err := f.repo.PatchProgress(f.ctx, f.user, first.Item.TopicTag, ProgressPatch{Status: &done, PathID: p2.ID}); err != nil {
		t.Fatalf("confirm in p2: %v", err)
	}
	if _, err := f.repo.RecordReview(f.ctx, f.user, first.Item.TopicTag, p2.ID, nil); err != nil {
		t.Fatalf("review from p2: %v", err)
	}
	if f.reviews(first.Item.TopicTag) != 2 {
		t.Errorf("reviews = %d, want 2 on the one topic", f.reviews(first.Item.TopicTag))
	}
	due, err := f.repo.DueRevisions(f.ctx, f.user, nil, time.Now().AddDate(0, 1, 0))
	if err != nil {
		t.Fatalf("due: %v", err)
	}
	if len(due) != 1 {
		t.Errorf("due = %+v, want the topic once, not once per path", due)
	}

	if err := f.repo.DeleteItem(f.ctx, p1.ID, first.Item.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	p2items = f.items(p2.ID)
	if p2items[0].Status != "done" || !strings.Contains(string(p2items[0].Notes), "BFS notes") {
		t.Errorf("after deleting the p1 copy, p2 = %+v, want progress kept", p2items[0])
	}
}

func TestDedupe_PossibleDuplicateIsQueuedNotMerged(t *testing.T) {
	f := newDedupeFixture(t, "possible")
	p := f.path("p")
	f.add(p.ID, AddItemRequest{Title: "Kubernetes networking basics"})
	out := f.add(p.ID, AddItemRequest{Title: "Kubernetes networking basic concepts"})[0]
	if out.Outcome != OutcomeAdded {
		t.Fatalf("outcome = %s, want added", out.Outcome)
	}
	if n := len(f.items(p.ID)); n != 2 {
		t.Fatalf("items = %d, want 2", n)
	}
	n, err := dedupe.Count(f.ctx, f.pool, f.user, []string{dedupe.CandPathItem})
	if err != nil || n != 1 {
		t.Fatalf("pending suggestions = %d, %v; want 1", n, err)
	}
	list, _, _ := dedupe.List(f.ctx, f.pool, f.user, []string{dedupe.CandPathItem}, 0)
	if err := dedupe.Dismiss(f.ctx, f.pool, f.user, list[0].ID); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	if c := f.scan(); len(c) != 0 {
		t.Errorf("a dismissed pair came back: %+v", c)
	}
}

func ptr[T any](v T) *T { return &v }

func TestDedupe_UndoOutOfOrderRefused(t *testing.T) {
	f := newDedupeFixture(t, "order")
	p := f.path("p")
	a := f.legacy(p.ID, "Heaps", "a")
	f.legacy(p.ID, "heaps", "b")
	f.legacy(p.ID, "HEAPS", "c")
	var batches []string
	for range 2 {
		var next *dedupe.Candidate
		for _, c := range f.scan() {
			if c.A.ID == a.ID || c.B.ID == a.ID {
				next = &c
				break
			}
		}
		if next == nil {
			t.Fatal("no suggestion involving the first Heaps item")
		}
		keep := "a"
		if next.B.ID == a.ID {
			keep = "b"
		}
		res, err := f.svc.Merge(f.ctx, f.user, next.ID, keep)
		if err != nil {
			t.Fatalf("merge: %v", err)
		}
		batches = append(batches, res.Batch)
	}
	if err := f.svc.Undo(f.ctx, f.user, batches[0]); err != dedupe.ErrUndoLater {
		t.Fatalf("undo first merge = %v, want ErrUndoLater", err)
	}
	for i := len(batches) - 1; i >= 0; i-- {
		if err := f.svc.Undo(f.ctx, f.user, batches[i]); err != nil {
			t.Fatalf("undo %d: %v", i, err)
		}
	}
	if n := len(f.items(p.ID)); n != 3 {
		t.Errorf("items after undoing both = %d, want 3", n)
	}
}
