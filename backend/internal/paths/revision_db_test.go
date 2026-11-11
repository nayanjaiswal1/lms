package paths

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func sameDay(a *time.Time, b time.Time) bool { return a != nil && dayOf(*a).Equal(dayOf(b)) }

// TestRevisionLifecycle walks one problem through the whole revision feature:
// solve → dated revisions → bounds → completion → undo → reset → new schedule → status changes.
func TestRevisionLifecycle(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('rev@`+testdomain.Domain+`', 'R') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	path, err := repo.CreatePath(ctx, userID, "rev-path", CreatePathRequest{Name: "Rev"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}
	if _, err := repo.AddItem(ctx, path.ID, "two-sum", AddItemRequest{Title: "two-sum"}); err != nil {
		t.Fatalf("add item: %v", err)
	}
	const tag = "two-sum"
	done := "done"
	day := func(n int) time.Time { return time.Now().AddDate(0, 0, n) }

	// no custom schedule yet: the 1, 3, 5, 7 default
	settings, err := repo.GetPathSettings(ctx, userID, path.ID)
	if err != nil || !reflect.DeepEqual(settings.RevisionIntervals, []int{1, 3, 5, 7}) {
		t.Fatalf("default settings = %+v, %v", settings, err)
	}

	// solving dates the 1st revision one day out and starts with no revisions
	item, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID})
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	if item.ReviewCount != 0 || len(item.Reviews) != 0 || !sameDay(item.RevisionAt, day(1)) {
		t.Fatalf("after solve = %+v", item)
	}

	// 1st revision today: counted, dated, next step is +3d from that date
	item, err = repo.RecordReview(ctx, userID, tag, path.ID, nil)
	if err != nil || item.ReviewCount != 1 || len(item.Reviews) != 1 || !sameDay(item.RevisionAt, day(3)) {
		t.Fatalf("1st revision = %+v, %v", item, err)
	}

	// dates must not be in the future or before the previous milestone
	future := day(2)
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, &future); !errors.Is(err, ErrReviewDate) {
		t.Errorf("future revision: want ErrReviewDate, got %v", err)
	}
	past := day(-5)
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, &past); !errors.Is(err, ErrReviewDate) {
		t.Errorf("revision before the solve: want ErrReviewDate, got %v", err)
	}
	if _, err := repo.UpdateReviewDate(ctx, userID, tag, path.ID, 1, future); !errors.Is(err, ErrReviewDate) {
		t.Errorf("edit to a future date: want ErrReviewDate, got %v", err)
	}
	if _, err := repo.UpdateReviewDate(ctx, userID, tag, path.ID, 2, time.Now()); !errors.Is(err, ErrNotFound) {
		t.Errorf("edit a revision that does not exist: want ErrNotFound, got %v", err)
	}

	// complete the schedule (4 steps); the last one leaves nothing due
	for i := 2; i <= 4; i++ {
		if item, err = repo.RecordReview(ctx, userID, tag, path.ID, nil); err != nil {
			t.Fatalf("revision %d: %v", i, err)
		}
	}
	if item.ReviewCount != 4 || len(item.Reviews) != 4 || item.RevisionAt != nil || item.Status != "done" {
		t.Fatalf("schedule complete = %+v", item)
	}
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, nil); !errors.Is(err, ErrScheduleComplete) {
		t.Errorf("5th revision: want ErrScheduleComplete, got %v", err)
	}

	// undo the last revision: the 4th step (+7d) is due again, counted from revision 3
	item, err = repo.UndoLastReview(ctx, userID, tag, path.ID)
	if err != nil || item.ReviewCount != 3 || len(item.Reviews) != 3 || !sameDay(item.RevisionAt, item.Reviews[2].AddDate(0, 0, 7)) {
		t.Fatalf("undo = %+v, %v", item, err)
	}

	// editing the latest revision re-dates the next step
	back := time.Now()
	if item, err = repo.UpdateReviewDate(ctx, userID, tag, path.ID, 3, back); err != nil || !sameDay(item.RevisionAt, back.AddDate(0, 0, 7)) {
		t.Fatalf("edit latest date = %+v, %v", item, err)
	}

	// reset: history cleared, schedule restarts from the solve
	item, err = repo.ResetReviews(ctx, userID, tag, path.ID)
	if err != nil || item.ReviewCount != 0 || len(item.Reviews) != 0 || item.Status != "done" || !sameDay(item.RevisionAt, item.SolvedAt.AddDate(0, 0, 1)) {
		t.Fatalf("reset = %+v, %v", item, err)
	}
	if _, err := repo.UndoLastReview(ctx, userID, tag, path.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("undo with no revisions: want ErrNotFound, got %v", err)
	}

	// a new schedule re-dates the next step of solved problems in the path
	if _, err := repo.UpsertPathSettings(ctx, userID, path.ID, []int{0}); err == nil {
		t.Error("an invalid schedule must be rejected")
	}
	// only problems that appear in the path are re-dated, so put this one in it
	if _, err := pool.Exec(ctx, `INSERT INTO path_items (path_id, title, topic_tag, order_index) VALUES ($1, 'Two Sum', $2, 1)`, path.ID, tag); err != nil {
		t.Fatalf("seed item: %v", err)
	}
	if _, err := repo.UpsertPathSettings(ctx, userID, path.ID, []int{2, 9}); err != nil {
		t.Fatalf("settings: %v", err)
	}
	item, _ = loadProgress(ctx, pool, userID, tag)
	if !sameDay(item.RevisionAt, item.SolvedAt.AddDate(0, 0, 2)) {
		t.Fatalf("re-dated to the new schedule: %+v", item)
	}
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, nil); err != nil {
		t.Fatalf("1st revision on the new schedule: %v", err)
	}
	if item, err = repo.RecordReview(ctx, userID, tag, path.ID, nil); err != nil || item.RevisionAt != nil {
		t.Fatalf("2-step schedule complete = %+v, %v", item, err)
	}

	// revisit keeps the history and is due now; solving again resumes the schedule
	revisit := "revisit"
	item, err = repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &revisit})
	if err != nil || len(item.Reviews) != 2 || item.RevisionAt == nil || item.RevisionAt.After(time.Now().Add(time.Minute)) {
		t.Fatalf("revisit = %+v, %v", item, err)
	}
	if item, err = repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID}); err != nil || len(item.Reviews) != 2 || item.RevisionAt != nil {
		t.Fatalf("done after revisit = %+v, %v", item, err)
	}

	// todo (an un-check) keeps the history and only drops the due date; solving again resumes it
	todo := "todo"
	item, err = repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &todo})
	if err != nil || item.Status != "todo" || item.SolvedAt == nil || item.RevisionAt != nil || len(item.Reviews) != 2 {
		t.Fatalf("todo = %+v, %v", item, err)
	}
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("revising an unsolved problem: want ErrNotFound, got %v", err)
	}
	if item, err = repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID}); err != nil || len(item.Reviews) != 2 || item.RevisionAt != nil {
		t.Fatalf("done after todo = %+v, %v, want the 2 revisions back", item, err)
	}
}

// TestNoRevision: "no revision needed" keeps the history, removes the due date, blocks new revisions and
// is undone by switching it off (the schedule resumes); marking the problem todo and done again keeps it.
func TestNoRevision(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('norev@`+testdomain.Domain+`', 'N') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	path, err := repo.CreatePath(ctx, userID, "norev-path", CreatePathRequest{Name: "NoRev"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}
	if _, err := repo.AddItem(ctx, path.ID, "valid-anagram", AddItemRequest{Title: "valid-anagram"}); err != nil {
		t.Fatalf("add item: %v", err)
	}
	const tag = "valid-anagram"
	done, off, on := "done", true, false

	if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{NoRevision: &off}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no revision on an unsolved problem: want ErrNotFound, got %v", err)
	}

	if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID}); err != nil {
		t.Fatalf("solve: %v", err)
	}
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, nil); err != nil {
		t.Fatalf("revision 1: %v", err)
	}

	item, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{NoRevision: &off})
	if err != nil || !item.NoRevision || item.RevisionAt != nil || len(item.Reviews) != 1 {
		t.Fatalf("switched off = %+v, %v", item, err)
	}
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, nil); !errors.Is(err, ErrNoRevision) {
		t.Errorf("revising a switched-off problem: want ErrNoRevision, got %v", err)
	}
	// a schedule change or an undo must not bring a due date back
	if _, err := repo.UpsertPathSettings(ctx, userID, path.ID, []int{2, 4}); err != nil {
		t.Fatalf("settings: %v", err)
	}
	item, err = repo.UndoLastReview(ctx, userID, tag, path.ID)
	if err != nil || item.RevisionAt != nil || !item.NoRevision {
		t.Fatalf("undo while switched off = %+v, %v", item, err)
	}

	// switching it back on resumes the schedule from the solve (no revisions left)
	item, err = repo.PatchProgress(ctx, userID, tag, ProgressPatch{NoRevision: &on, PathID: path.ID})
	if err != nil || item.NoRevision || !sameDay(item.RevisionAt, item.SolvedAt.AddDate(0, 0, 2)) {
		t.Fatalf("resumed = %+v, %v", item, err)
	}

	// todo keeps the flag with the rest of the history
	if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{NoRevision: &off}); err != nil {
		t.Fatalf("switch off again: %v", err)
	}
	todo := "todo"
	if item, err = repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &todo}); err != nil || !item.NoRevision {
		t.Fatalf("todo = %+v, %v", item, err)
	}
	if item, err = repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID}); err != nil || !item.NoRevision || item.RevisionAt != nil {
		t.Fatalf("solved again = %+v, %v", item, err)
	}
}

// TestBulkProgress: a burst of changes to several problems lands in one transaction, in order, and a bad
// change anywhere leaves nothing behind.
func TestBulkProgress(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('bulk@`+testdomain.Domain+`', 'B') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	path, err := repo.CreatePath(ctx, userID, "bulk-path", CreatePathRequest{Name: "Bulk"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}
	for _, tag := range []string{"a", "b"} {
		if _, err := repo.AddItem(ctx, path.ID, tag, AddItemRequest{Title: tag}); err != nil {
			t.Fatalf("add item: %v", err)
		}
	}
	str := func(v string) *string { return &v }
	flag := func(v bool) *bool { return &v }

	// solve two problems, star one, revise the other twice then undo once, all in one request
	items, err := repo.BulkProgress(ctx, userID, path.ID, []ProgressUpdate{
		{TopicTag: "a", Ops: []ProgressOp{{Type: OpStatus, Status: str("done")}, {Type: OpStarred, Starred: flag(true)}}},
		{TopicTag: "b", Ops: []ProgressOp{
			{Type: OpStatus, Status: str("done")},
			{Type: OpReviewAdd},
			{Type: OpReviewAdd},
			{Type: OpReviewUndo},
		}},
	})
	if err != nil || len(items) != 2 {
		t.Fatalf("bulk = %+v, %v", items, err)
	}
	a, b := items[0], items[1]
	if a.TopicTag != "a" || a.Status != "done" || !a.IsStarred || a.ReviewCount != 0 {
		t.Errorf("a = %+v", a)
	}
	if b.TopicTag != "b" || b.ReviewCount != 1 || len(b.Reviews) != 1 || !sameDay(b.RevisionAt, b.Reviews[0].AddDate(0, 0, 3)) {
		t.Errorf("b = %+v (revise, revise, undo leaves one revision and the 3d step due)", b)
	}

	// ops apply in the order given: revisit then done resumes, done then revisit ends up revisit
	items, err = repo.BulkProgress(ctx, userID, path.ID, []ProgressUpdate{
		{TopicTag: "b", Ops: []ProgressOp{{Type: OpStatus, Status: str("revisit")}, {Type: OpStatus, Status: str("done")}}},
		{TopicTag: "a", Ops: []ProgressOp{{Type: OpStatus, Status: str("done")}, {Type: OpStatus, Status: str("revisit")}}},
	})
	if err != nil || items[0].TopicTag != "b" || items[0].Status != "done" || items[1].Status != "revisit" {
		t.Fatalf("ordered ops = %+v, %v", items, err)
	}

	// all or nothing: the second problem's op is invalid (revising an unsolved problem), so the first one's
	// change must not be saved either
	_, err = repo.BulkProgress(ctx, userID, path.ID, []ProgressUpdate{
		{TopicTag: "a", Ops: []ProgressOp{{Type: OpStarred, Starred: flag(false)}}},
		{TopicTag: "never-solved", Ops: []ProgressOp{{Type: OpReviewAdd}}},
	})
	var bulkErr *BulkError
	if !errors.As(err, &bulkErr) || bulkErr.TopicTag != "never-solved" || !errors.Is(err, ErrNotFound) {
		t.Fatalf("failing bulk: want a BulkError naming never-solved wrapping ErrNotFound, got %v", err)
	}
	after, err := loadProgress(ctx, pool, userID, "a")
	if err != nil || !after.IsStarred {
		t.Errorf("a was changed by a rolled-back bulk: %+v, %v", after, err)
	}
}

func TestValidateBulk(t *testing.T) {
	str := func(v string) *string { return &v }
	ok := BulkProgressRequest{PathID: "s", Updates: []ProgressUpdate{
		{TopicTag: "a", Ops: []ProgressOp{{Type: OpStatus, Status: str("done")}, {Type: OpReviewUndo}}},
	}}
	if got := validateBulk(ok, clickLimits); len(got) != 0 {
		t.Fatalf("a well-formed request was rejected: %v", got)
	}
	tooMany := BulkProgressRequest{PathID: "s"}
	for i := 0; i <= clickLimits.updates; i++ {
		tooMany.Updates = append(tooMany.Updates, ok.Updates[0])
	}
	for name, req := range map[string]BulkProgressRequest{
		"no path":         {Updates: ok.Updates},
		"no updates":      {PathID: "s"},
		"too many":        tooMany,
		"no topic":        {PathID: "s", Updates: []ProgressUpdate{{Ops: ok.Updates[0].Ops}}},
		"no ops":          {PathID: "s", Updates: []ProgressUpdate{{TopicTag: "a"}}},
		"unknown op":      {PathID: "s", Updates: []ProgressUpdate{{TopicTag: "a", Ops: []ProgressOp{{Type: "explode"}}}}},
		"status missing":  {PathID: "s", Updates: []ProgressUpdate{{TopicTag: "a", Ops: []ProgressOp{{Type: OpStatus}}}}},
		"bad status":      {PathID: "s", Updates: []ProgressUpdate{{TopicTag: "a", Ops: []ProgressOp{{Type: OpStatus, Status: str("maybe")}}}}},
		"review date bad": {PathID: "s", Updates: []ProgressUpdate{{TopicTag: "a", Ops: []ProgressOp{{Type: OpReviewDate, ReviewNo: 0}}}}},
	} {
		if len(validateBulk(req, clickLimits)) == 0 {
			t.Errorf("%s: want a validation error", name)
		}
	}
}

// TestPathPreferences: nothing saved reads as nil, saving one field keeps the other, and a user only sees their own.
func TestPathPreferences(t *testing.T) {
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
	me, other := user("prefs@"+testdomain.Domain), user("prefs2@"+testdomain.Domain)
	str := func(v string) *string { return &v }

	if p, err := repo.GetPathPreferences(ctx, me); err != nil || p.View != nil || p.GroupBy != nil {
		t.Fatalf("never saved = %+v, %v", p, err)
	}
	p, err := repo.UpsertPathPreferences(ctx, me, str("table"), nil, nil, nil, nil)
	if err != nil || p.View == nil || *p.View != "table" || p.GroupBy != nil {
		t.Fatalf("save the view = %+v, %v", p, err)
	}
	p, err = repo.UpsertPathPreferences(ctx, me, nil, str("topic"), nil, nil, nil)
	if err != nil || *p.View != "table" || *p.GroupBy != "topic" {
		t.Fatalf("save the grouping keeps the view = %+v, %v", p, err)
	}
	if p, err = repo.UpsertPathPreferences(ctx, me, str("list"), nil, nil, nil, nil); err != nil || *p.View != "list" || *p.GroupBy != "topic" {
		t.Fatalf("change the view keeps the grouping = %+v, %v", p, err)
	}
	if p, err = repo.GetPathPreferences(ctx, other); err != nil || p.View != nil {
		t.Fatalf("another user's preferences leaked = %+v, %v", p, err)
	}
	if _, err := repo.UpsertPathPreferences(ctx, me, str("grid"), nil, nil, nil, nil); err == nil {
		t.Error("a value outside the CHECK constraint must be rejected")
	}
	// A closed notice is added once, keeps the view, and never closes it for someone else.
	for range 2 {
		if p, err = repo.UpsertPathPreferences(ctx, me, nil, nil, nil, str("preview"), nil); err != nil || len(p.DismissedNotices) != 1 || *p.View != "list" {
			t.Fatalf("dismiss notice = %+v, %v; want [preview] once, view kept", p, err)
		}
	}
	if p, err = repo.GetPathPreferences(ctx, other); err != nil || len(p.DismissedNotices) != 0 {
		t.Fatalf("another user's dismissed notices = %+v, %v", p, err)
	}
}

// TestSetSolvedAt: the solve day can be moved to an earlier day, re-dates the next revision from it, can't be in
// the future or after the first revision, and needs a solved problem.
func TestSetSolvedAt(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('solvedat@`+testdomain.Domain+`', 'S') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	path, err := repo.CreatePath(ctx, userID, "solved-at", CreatePathRequest{Name: "S"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}
	const tag = "two-sum"
	if _, err := repo.AddItem(ctx, path.ID, tag, AddItemRequest{Title: tag}); err != nil {
		t.Fatalf("add item: %v", err)
	}
	day := func(n int) time.Time { return time.Now().AddDate(0, 0, n) }
	set := func(at time.Time) ([]PathItem, error) {
		return repo.BulkProgress(ctx, userID, path.ID, []ProgressUpdate{{TopicTag: tag, Ops: []ProgressOp{{Type: OpSolvedAt, SolvedAt: &at}}}})
	}

	if _, err := set(day(-1)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an unsolved problem: want ErrNotFound, got %v", err)
	}
	done := "done"
	if _, err := repo.PatchProgress(ctx, userID, tag, ProgressPatch{Status: &done, PathID: path.ID}); err != nil {
		t.Fatalf("solve: %v", err)
	}

	items, err := set(day(-10))
	if err != nil || !sameDay(items[0].SolvedAt, day(-10)) || !sameDay(items[0].RevisionAt, day(-9)) {
		t.Fatalf("moved back 10 days = %+v, %v, want the 1st revision a day after it", items, err)
	}
	if _, err := set(day(2)); !errors.Is(err, ErrReviewDate) {
		t.Errorf("a future day: want ErrReviewDate, got %v", err)
	}

	review := day(-8)
	if _, err := repo.RecordReview(ctx, userID, tag, path.ID, &review); err != nil {
		t.Fatalf("revision: %v", err)
	}
	if _, err := set(day(-7)); !errors.Is(err, ErrReviewDate) {
		t.Errorf("after the first revision: want ErrReviewDate, got %v", err)
	}
	if items, err = set(day(-9)); err != nil || !sameDay(items[0].SolvedAt, day(-9)) {
		t.Fatalf("before the first revision = %+v, %v", items, err)
	}
}
