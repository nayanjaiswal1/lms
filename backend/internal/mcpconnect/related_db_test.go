package mcpconnect

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/paths"
)

// seedRelated gives "member" an enrolled-course lesson, a path item and a journal entry all titled
// "Binary Search Trees"; a non-enrolled course and "mentor"'s journal hold the same title. Returns member's path id.
func seedRelated(t *testing.T, f permFixture) string {
	t.Helper()
	ctx := context.Background()
	me, other := f.users["member"], f.users["mentor"]
	var courseID, otherCourseID, pathID string
	for _, c := range []struct {
		slug string
		id   *string
	}{{"enrolled", &courseID}, {"foreign", &otherCourseID}} {
		if err := f.pool.QueryRow(ctx, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'DSA', $3) RETURNING id`,
			f.orgID, other, c.slug).Scan(c.id); err != nil {
			t.Fatalf("seed course: %v", err)
		}
		var sec string
		if err := f.pool.QueryRow(ctx, `INSERT INTO course_sections (course_id, title) VALUES ($1, 's') RETURNING id`, *c.id).Scan(&sec); err != nil {
			t.Fatalf("seed section: %v", err)
		}
		if _, err := f.pool.Exec(ctx, `INSERT INTO course_modules (course_id, section_id, title, type, "position") VALUES ($1, $2, 'Binary Search Trees', 'notes', 0)`, *c.id, sec); err != nil {
			t.Fatalf("seed module: %v", err)
		}
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, me, courseID); err != nil {
		t.Fatalf("seed enrollment: %v", err)
	}
	if err := f.pool.QueryRow(ctx, `INSERT INTO paths (name, slug, created_by, mode, status) VALUES ('Interview', 'interview-rel', $1, 'defined', 'active') RETURNING id`, me).Scan(&pathID); err != nil {
		t.Fatalf("seed path: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO user_paths (user_id, path_id, role) VALUES ($1, $2, 'owner')`, me, pathID); err != nil {
		t.Fatalf("seed user_path: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO path_items (path_id, title, topic_tag, order_index) VALUES ($1, 'Binary Search Trees', 'rel:'||gen_random_uuid(), 0)`, pathID); err != nil {
		t.Fatalf("seed item: %v", err)
	}
	for _, u := range []string{me, other} {
		if _, err := f.pool.Exec(ctx, `INSERT INTO entries (user_id, entry_type, category, subcategory, title, content) VALUES ($1, 'journal', 'DSA', 'Trees', 'Binary Search Trees', 'c')`, u); err != nil {
			t.Fatalf("seed entry: %v", err)
		}
	}
	return pathID
}

// fakeEmbedder puts every text about binary search trees ("Binary Search Trees", "BST") on one axis and
// everything else on the other, and records the texts of each call.
type fakeEmbedder struct {
	calls [][]string
	err   error
}

func (e *fakeEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	e.calls = append(e.calls, texts)
	if e.err != nil {
		return nil, e.err
	}
	out := make([][]float32, len(texts))
	for i, s := range texts {
		out[i] = []float32{0, 1}
		if strings.Contains(s, "Binary Search Trees") || strings.Contains(s, "BST") {
			out[i] = []float32{1, 0}
		}
	}
	return out, nil
}

func withFakeEmbedder(f permFixture) *fakeEmbedder {
	e := &fakeEmbedder{}
	f.rt.embedder = e
	f.rt.cfg = &config.Config{EmbedModel: "fake", EmbedDupThreshold: 0.88, EmbedRelThreshold: 0.78}
	return e
}

func hitKinds(t *testing.T, f permFixture, id mcpIdentity, title string) map[string]int {
	t.Helper()
	hits, err := relatedContent(context.Background(), f.rt, id, []string{title}, nil, nil, "")
	if err != nil {
		t.Fatalf("relatedContent: %v", err)
	}
	got := map[string]int{}
	for _, h := range hits[0] {
		got[h.Kind+":"+h.Match]++
	}
	return got
}

// A title that resembles the caller's enrolled-course lesson, path item and journal entry is reported for each;
// another user's data, a non-enrolled course and a source outside the connection's scopes are not.
func TestRelatedContent_ScopedToCallerAndScopes(t *testing.T) {
	f := newPermFixture(t)
	seedRelated(t, f)
	me := f.users["member"]
	const title = "Binary Search Trees Explained"

	all := hitKinds(t, f, allScopesIdentity(f.orgID, me), title)
	if len(all) != 3 || all[relatedPathItem+":related"] != 1 || all[relatedCourseModule+":related"] != 1 || all[relatedJournalEntry+":related"] != 1 {
		t.Errorf("all scopes: got %v, want one related path item, enrolled lesson and own journal entry", all)
	}
	pathsOnly := hitKinds(t, f, mcpIdentity{OrgID: f.orgID, UserID: me, Scopes: map[string]bool{ScopePaths: true}}, title)
	if len(pathsOnly) != 1 || pathsOnly[relatedPathItem+":related"] != 1 {
		t.Errorf("paths-only scope: got %v, want only the path item", pathsOnly)
	}
}

// With an embedder, a title sharing no words with the existing content is still found as a duplicate, under the
// same caller and scope gating; vectors are cached until the content changes; an embedder failure degrades to
// the trigram result instead of failing.
func TestRelatedContent_Semantic(t *testing.T) {
	f := newPermFixture(t)
	pathID := seedRelated(t, f)
	e := withFakeEmbedder(f)
	me := f.users["member"]
	const title = "BST fundamentals" // trigram-unrelated to "Binary Search Trees"

	all := hitKinds(t, f, allScopesIdentity(f.orgID, me), title)
	if len(all) != 3 || all[relatedPathItem+":duplicate"] != 1 || all[relatedCourseModule+":duplicate"] != 1 || all[relatedJournalEntry+":duplicate"] != 1 {
		t.Errorf("all scopes: got %v, want one duplicate path item, enrolled lesson and own journal entry", all)
	}
	pathsOnly := hitKinds(t, f, mcpIdentity{OrgID: f.orgID, UserID: me, Scopes: map[string]bool{ScopePaths: true}}, title)
	if len(pathsOnly) != 1 || pathsOnly[relatedPathItem+":duplicate"] != 1 {
		t.Errorf("paths-only scope: got %v, want only the path item", pathsOnly)
	}
	// First call embeds the title and the caller's three rows; the second finds them cached.
	if len(e.calls) != 2 || len(e.calls[0]) != 4 || len(e.calls[1]) != 1 {
		t.Fatalf("embed calls = %v, want [4 texts, 1 text]", e.calls)
	}
	if _, err := f.pool.Exec(context.Background(), `UPDATE path_items SET title = 'Binary Search Trees, revisited' WHERE path_id = $1`, pathID); err != nil {
		t.Fatalf("retitle item: %v", err)
	}
	hitKinds(t, f, allScopesIdentity(f.orgID, me), title)
	if got := e.calls[2]; len(got) != 2 || got[1] != "Binary Search Trees, revisited" {
		t.Errorf("after a retitle the embed call = %v, want the title and the changed item only", got)
	}

	e.err = errors.New("embedder down")
	fallback := hitKinds(t, f, allScopesIdentity(f.orgID, me), "Binary Search Trees Explained")
	if len(fallback) != 3 || fallback[relatedJournalEntry+":related"] != 1 {
		t.Errorf("embedder error: got %v, want the three trigram matches as related", fallback)
	}
}

// add_path_items refuses a batch holding a duplicate and writes nothing; allow_duplicate adds it with a warning.
func TestAddPathItems_DuplicateBlocked(t *testing.T) {
	f := newPermFixture(t)
	pathID := seedRelated(t, f)
	withFakeEmbedder(f)
	f.rt.pathsRepo = paths.NewRepo(f.pool)
	ctx := context.Background()
	id := allScopesIdentity(f.orgID, f.users["member"])
	args := map[string]any{"path_id": pathID, "items": []any{
		map[string]any{"title": "Graph traversal"},
		map[string]any{"title": "BST fundamentals"},
	}}
	count := func() (n int) {
		t.Helper()
		if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM path_items WHERE path_id = $1`, pathID).Scan(&n); err != nil {
			t.Fatalf("count items: %v", err)
		}
		return n
	}

	_, err := addPathItemsTool.Call(ctx, f.rt, id, args)
	if err == nil || !strings.Contains(err.Error(), "items[2]") || !strings.Contains(err.Error(), allowDuplicateArg) {
		t.Fatalf("err = %v, want a duplicate error naming items[2] and %s", err, allowDuplicateArg)
	}
	if n := count(); n != 1 {
		t.Fatalf("refused batch left %d items, want the 1 seeded", n)
	}

	args[allowDuplicateArg] = true
	res, err := addPathItemsTool.Call(ctx, f.rt, id, args)
	if err != nil {
		t.Fatalf("allow_duplicate: %v", err)
	}
	if n := count(); n != 3 {
		t.Errorf("allow_duplicate left %d items, want 3", n)
	}
	if w := res.(pathItemsResult).Warnings; len(w) != 1 || !strings.Contains(w[0], "BST fundamentals") {
		t.Errorf("warnings = %v, want one naming the duplicate", w)
	}
}
