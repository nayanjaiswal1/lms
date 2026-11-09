package presence

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testredis"
)

// fakeKind has one public subject, "pub" (id s1); every other ref is not public.
type fakeKind struct{}

func (fakeKind) Resolve(_ context.Context, ref string) (Subject, error) {
	if ref != "pub" {
		return Subject{}, ErrNotFound
	}
	return Subject{ID: "s1", Ref: "pub", Name: "Public"}, nil
}
func (fakeKind) PublicSubjectIDs(context.Context) ([]string, error) { return []string{"s1"}, nil }
func (fakeKind) Catalog(context.Context) ([]CatalogEntry, error)    { return nil, nil }
func (fakeKind) Detail(context.Context, string) (Detail, error)     { return Detail{}, nil }
func (fakeKind) UserProgress(context.Context, string) (UserProgress, error) {
	return UserProgress{Total: 10}, nil
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	svc := New(testdb.New(t), testredis.New(t), "test-secret-test-secret-test-secret-00")
	svc.Register("thing", fakeKind{})
	return svc
}

func learnerCount(t *testing.T, svc *Service) int {
	t.Helper()
	var n int
	if err := svc.pool.QueryRow(context.Background(), `SELECT count(*) FROM presence_learners`).Scan(&n); err != nil {
		t.Fatalf("count learners: %v", err)
	}
	return n
}

// Stats stay hidden (and unstored) under the k-threshold, a non-public subject is not found, and a visitor who
// came on several days counts once for the month but once per day.
func TestStatsThresholdPublicOnlyAndVisitorRollup(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)
	day := func(d int) time.Time { return time.Date(2026, 3, d, 9, 0, 0, 0, time.UTC) }

	for _, d := range []int{13, 14, 15} {
		if err := svc.countVisit(ctx, "thing", "s1", "a:v1", day(d)); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.countVisit(ctx, "thing", "s1", "a:v2", day(15)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < MinLearners-1; i++ {
		pct := 30
		if err := svc.saveLearner(ctx, "thing", "s1", fmt.Sprintf("a:g%d", i), 2, &pct); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Rollup(ctx, now); err != nil {
		t.Fatalf("rollup: %v", err)
	}

	visitors := func(period string, start time.Time) int {
		var n int
		if err := svc.pool.QueryRow(ctx,
			`SELECT visitors FROM presence_visitor_history WHERE kind='thing' AND subject_id='s1' AND period=$1 AND period_start=$2`,
			period, start).Scan(&n); err != nil {
			t.Fatalf("history %s %v: %v", period, start, err)
		}
		return n
	}
	if got := visitors("month", time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)); got != 2 {
		t.Errorf("month visitors = %d, want 2 (v1 once, v2 once; not the 4 daily sum)", got)
	}
	if got := visitors("day", time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)); got != 2 {
		t.Errorf("today visitors = %d, want 2", got)
	}
	if got := visitors("day", time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)); got != 1 {
		t.Errorf("yesterday visitors = %d, want 1", got)
	}

	st, err := svc.Stats(ctx, "thing", "pub")
	if err != nil || st.Visible {
		t.Fatalf("below k: stats = %+v, err = %v; want hidden", st, err)
	}
	var stored int
	if err := svc.pool.QueryRow(ctx, `SELECT count(*) FROM presence_stats`).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("stats rows below k = %d (err %v), want 0", stored, err)
	}

	// An older client's row has no percent: it counts at its bucket's midpoint.
	if err := svc.saveLearner(ctx, "thing", "s1", "a:g9", 5, nil); err != nil {
		t.Fatal(err)
	}
	if err := svc.Rollup(ctx, now); err != nil {
		t.Fatalf("rollup: %v", err)
	}
	st, err = svc.Stats(ctx, "thing", "pub")
	if err != nil || !st.Visible || st.Learners != MinLearners || st.VisitorsMonth != 2 {
		t.Fatalf("at k: stats = %+v, err = %v; want visible, %d learners, 2 visitors", st, err, MinLearners)
	}
	if st.MedianProgress != 30 {
		t.Errorf("median = %d, want the exact 30 the guests reported, not bucket 2's midpoint 38", st.MedianProgress)
	}
	if n := len(st.DailyVisitors); n == 0 || st.DailyVisitors[n-1].Visitors != 2 || len(st.MonthlyVisitors) != 1 || st.MonthlyVisitors[0].Visitors != 2 {
		t.Errorf("history = daily %+v monthly %+v; want the 2 visitors in the latest day and the one month", st.DailyVisitors, st.MonthlyVisitors)
	}

	if _, err := svc.Stats(ctx, "thing", "private"); !errors.Is(err, ErrNotFound) {
		t.Errorf("non-public subject: err = %v, want ErrNotFound", err)
	}
	if _, err := svc.Stats(ctx, "nope", "pub"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown kind: err = %v, want ErrNotFound", err)
	}
}

// A forged id is rejected, a guest is one learner however often they report, and forgetting needs a valid id.
func TestPingForgedIDAndDistinctLearners(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	b := func(n int) *int { return &n }

	first, err := svc.Ping(ctx, PingRequest{Kind: "thing", Ref: "pub", Bucket: b(2)}, "", "1.2.3.4")
	if err != nil || first.ID == "" {
		t.Fatalf("first ping: %+v, %v", first, err)
	}
	// A percent implies its bucket (80% is bucket 4) and is stored exactly.
	if _, err := svc.Ping(ctx, PingRequest{Kind: "thing", Ref: "pub", ID: first.ID, Percent: b(80)}, "", "1.2.3.4"); err != nil {
		t.Fatalf("second ping: %v", err)
	}
	if got := learnerCount(t, svc); got != 1 {
		t.Fatalf("learners after one guest pinged twice = %d, want 1", got)
	}
	var bucket, percent int
	if err := svc.pool.QueryRow(ctx, `SELECT bucket, percent FROM presence_learners`).Scan(&bucket, &percent); err != nil || bucket != 4 || percent != 80 {
		t.Fatalf("bucket, percent = %d, %d (err %v), want the latest, 4 and 80", bucket, percent, err)
	}
	if _, err := svc.Ping(ctx, PingRequest{Kind: "thing", Ref: "pub", ID: first.ID, Percent: b(101)}, "", "1.2.3.4"); !errors.Is(err, ErrBadBucket) {
		t.Fatalf("percent 101: err = %v, want ErrBadBucket", err)
	}

	forged := first.ID[:len(first.ID)-3] + strings.Repeat("A", 3)
	if _, err := svc.Ping(ctx, PingRequest{Kind: "thing", Ref: "pub", ID: forged, Bucket: b(3)}, "", "1.2.3.4"); !errors.Is(err, ErrBadID) {
		t.Fatalf("forged id: err = %v, want ErrBadID", err)
	}
	if got := learnerCount(t, svc); got != 1 {
		t.Fatalf("forged ping wrote a row: learners = %d, want 1", got)
	}

	// A signed-in visitor is counted by account and gets no learner row.
	if _, err := svc.Ping(ctx, PingRequest{Kind: "thing", Ref: "pub", Bucket: b(3)}, "user-1", "1.2.3.4"); err != nil {
		t.Fatalf("signed-in ping: %v", err)
	}
	if got := learnerCount(t, svc); got != 1 {
		t.Fatalf("signed-in ping wrote a learner row: learners = %d, want 1", got)
	}

	if err := svc.ForgetGuest(ctx, "thing", "s1", forged); err != nil || learnerCount(t, svc) != 1 {
		t.Fatalf("forget with forged id changed data (err %v, learners %d)", err, learnerCount(t, svc))
	}
	if err := svc.ForgetGuest(ctx, "thing", "s1", first.ID); err != nil || learnerCount(t, svc) != 0 {
		t.Fatalf("forget with real id: err %v, learners %d, want 0", err, learnerCount(t, svc))
	}
}

// Online counts distinct viewers (a repeat heartbeat is the same viewer), and drops one that stopped beating.
func TestOnlineCountsDistinctRecentViewers(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	req := PingRequest{Kind: "thing", Ref: "pub"}

	guest, err := svc.Online(ctx, req, "", "1.2.3.4")
	if err != nil || guest.ID == "" || guest.Online != 1 {
		t.Fatalf("guest beat: %+v, %v", guest, err)
	}
	again := req
	again.ID = guest.ID
	if res, err := svc.Online(ctx, again, "", "1.2.3.4"); err != nil || res.Online != 1 {
		t.Fatalf("repeat beat: %+v, %v, want still 1", res, err)
	}
	if res, err := svc.Online(ctx, req, "user-1", "1.2.3.4"); err != nil || res.Online != 2 {
		t.Fatalf("signed-in beat: %+v, %v, want 2", res, err)
	}

	// both earlier beats age out of the window; the next beat leaves only itself
	stale := fmt.Sprintf("(%d", time.Now().Add(time.Second).UnixMilli())
	if err := svc.rdb.ZRemRangeByScore(ctx, "online:thing:pub", "-inf", stale).Err(); err != nil {
		t.Fatalf("age beats: %v", err)
	}
	if res, err := svc.Online(ctx, req, "user-2", "1.2.3.4"); err != nil || res.Online != 1 {
		t.Fatalf("after window: %+v, %v, want 1", res, err)
	}
}
