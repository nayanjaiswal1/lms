package knowledge

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

const testConcept = "go/concurrency"

func seedUser(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, name+"@"+testdomain.Domain, name).Scan(&id); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return id
}

func rec(user, label string, o Outcome, level, q int, idem string) RecordInput {
	return RecordInput{UserID: user, Concept: testConcept, Point: label, Outcome: o, Level: level, Quality: q,
		Source: SourcePractice, IdemKey: idem}
}

func scheduleCount(t *testing.T, pool *pgxpool.Pool, user string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM srs_items WHERE user_id = $1 AND subject_type = 'point'`, user).Scan(&n); err != nil {
		t.Fatalf("count schedule: %v", err)
	}
	return n
}

func TestRecord_IdempotentAndScheduled(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "idem")

	first, err := svc.Record(ctx, rec(u, "Goroutine leaks", OutcomeMiss, 1, 0, "k1"))
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if first.Duplicate || first.Point.Status != StatusGap || first.Point.Ref != 1 || first.Point.Misses != 1 {
		t.Fatalf("first record: %+v", first)
	}
	again, err := svc.Record(ctx, rec(u, "Goroutine leaks", OutcomeMiss, 1, 0, "k1"))
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !again.Duplicate || again.Point.Misses != 1 {
		t.Fatalf("replay must change nothing: %+v", again)
	}
	if n := scheduleCount(t, pool, u); n != 1 {
		t.Fatalf("a missed point needs one review schedule, got %d", n)
	}
}

func TestRecord_SnapsSimilarLabelsPerUser(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	a, b := seedUser(t, pool, "snapa"), seedUser(t, pool, "snapb")

	p1, _ := svc.Record(ctx, rec(a, "Goroutine leaks", OutcomeHit, 0, 3, ""))
	p2, err := svc.Record(ctx, rec(a, "goroutine leak", OutcomeHit, 1, 3, ""))
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if p2.Point.PointKey != p1.Point.PointKey || p2.Point.Hits != 2 {
		t.Fatalf("similar label must snap to the same point: %+v vs %+v", p1.Point, p2.Point)
	}
	other, err := svc.Record(ctx, rec(b, "Goroutine leaks", OutcomeHit, 0, 3, ""))
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if other.Point.Ref != 1 || other.Point.Hits != 1 {
		t.Fatalf("another user must not see or share the point: %+v", other.Point)
	}
	third, _ := svc.Record(ctx, rec(a, "Mutex vs RWMutex", OutcomeHit, 0, 3, ""))
	if third.Point.Ref != 2 {
		t.Fatalf("second point gets the next ref, got %d", third.Point.Ref)
	}
}

func TestUndo_RebuildsStateAndIsScopedToUser(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u, stranger := seedUser(t, pool, "undo"), seedUser(t, pool, "stranger")

	if _, err := svc.Record(ctx, rec(u, "Channel closing", OutcomeHit, 0, 3, "")); err != nil {
		t.Fatalf("record: %v", err)
	}
	bad, err := svc.Record(ctx, rec(u, "Channel closing", OutcomeMiss, 1, 0, ""))
	if err != nil || bad.Point.Status != StatusGap {
		t.Fatalf("miss: %+v %v", bad.Point, err)
	}
	if _, err := svc.Undo(ctx, stranger, bad.AttemptID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another user must not undo it, got %v", err)
	}
	st, err := svc.Undo(ctx, u, bad.AttemptID)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if st.Status != StatusLearning || st.Misses != 0 {
		t.Fatalf("undo must rebuild without the miss: %+v", st)
	}
	if _, err := svc.Undo(ctx, u, bad.AttemptID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second undo must be not found, got %v", err)
	}
}

func TestMerge_MovesAttemptsAndDropsSource(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "merge")

	a, _ := svc.Record(ctx, rec(u, "Select statement", OutcomeHit, 0, 3, "same"))
	b, _ := svc.Record(ctx, rec(u, "Fan-in with channels", OutcomeMiss, 0, 0, "other"))
	if a.Point.PointKey == b.Point.PointKey {
		t.Fatal("labels were expected to stay separate points")
	}
	if _, err := svc.Merge(ctx, u, testConcept, a.Point.PointKey, a.Point.PointKey); !errors.Is(err, ErrInvalid) {
		t.Fatalf("merging a point into itself: %v", err)
	}
	merged, err := svc.Merge(ctx, u, testConcept, b.Point.PointKey, a.Point.PointKey)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if merged.Hits != 1 || merged.Misses != 1 {
		t.Fatalf("merged point must hold both attempts: %+v", merged)
	}
	if _, err := svc.Recompute(ctx, u, testConcept, b.Point.PointKey); !errors.Is(err, ErrNotFound) {
		t.Fatalf("source point must be gone, got %v", err)
	}
	if n := scheduleCount(t, pool, u); n != 1 {
		t.Fatalf("source schedule must be removed, got %d", n)
	}
}

func TestRecord_ConcurrentWritersKeepEveryAttempt(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "race")
	if _, err := svc.Record(ctx, rec(u, "Context cancellation", OutcomeHit, 0, 3, "seed")); err != nil {
		t.Fatalf("seed point: %v", err)
	}

	const writers = 8
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Record(ctx, rec(u, "Context cancellation", OutcomeHit, 0, 3, fmt.Sprintf("w%d", i)))
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent record: %v", err)
		}
	}
	pts, err := svc.List(ctx, u, PointFilter{Concept: testConcept}, 10, 0)
	if err != nil || len(pts) != 1 || pts[0].Hits != writers+1 {
		t.Fatalf("every attempt must count once: %+v %v", pts, err)
	}
}

func TestRecord_RejectsBadInput(t *testing.T) {
	svc := &Service{}
	base := rec("u", "label", OutcomeHit, 0, 3, "")
	for name, mut := range map[string]func(*RecordInput){
		"no user":     func(in *RecordInput) { in.UserID = "" },
		"no concept":  func(in *RecordInput) { in.Concept = " " },
		"bad outcome": func(in *RecordInput) { in.Outcome = "nope" },
		"bad level":   func(in *RecordInput) { in.Level = 5 },
		"bad quality": func(in *RecordInput) { in.Quality = 4 },
		"bad source":  func(in *RecordInput) { in.Source = "web" },
		"bad err":     func(in *RecordInput) { in.ErrType = "lazy" },
	} {
		in := base
		mut(&in)
		if _, err := svc.Record(context.Background(), in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestEdit_AllOrNothingAndUserScoped(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u, other := seedUser(t, pool, "editor"), seedUser(t, pool, "intruder")

	a, err := svc.Record(ctx, rec(u, "Channels block", OutcomeMiss, 1, 0, ""))
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if _, err := svc.Record(ctx, rec(other, "Mutex copy", OutcomeMiss, 1, 0, "")); err != nil {
		t.Fatalf("record other: %v", err)
	}
	key := a.Point.PointKey

	// The second edit names a point that does not exist: the first must roll back.
	_, err = svc.Edit(ctx, u, []Edit{
		{Concept: testConcept, Point: key, Op: EditSuppress},
		{Concept: testConcept, Point: "no-such-point", Op: EditKnown},
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	pts, _ := svc.List(ctx, u, PointFilter{Concept: testConcept}, 10, 0)
	if len(pts) != 1 || pts[0].Status != StatusGap {
		t.Fatalf("failed batch must change nothing: %+v", pts)
	}

	// Another user's point is invisible to the edit.
	if _, err := svc.Edit(ctx, other, []Edit{{Concept: testConcept, Point: key, Op: EditSuppress}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("editing someone else's point: want ErrNotFound, got %v", err)
	}

	out, err := svc.Edit(ctx, u, []Edit{
		{Concept: testConcept, Point: key, Op: EditRelabel, Label: "Blocking channels"},
		{Concept: testConcept, Point: key, Op: EditSuppress},
	})
	if err != nil || len(out) != 1 || out[0].Label != "Blocking channels" || out[0].Status != StatusSuppressed {
		t.Fatalf("batch edit: %+v, %v", out, err)
	}
}
