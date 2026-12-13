package qbank

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func seedUser(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, name+"@"+testdomain.Domain, name).Scan(&id); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return id
}

func score(n int) *int { return &n }

func TestSave_DedupesAndEnriches(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := &Service{pool: pool, repo: NewRepo(pool), know: knowledge.NewService(pool)}
	u, other := seedUser(t, pool, "qb-a"), seedUser(t, pool, "qb-b")

	first, err := svc.Save(ctx, u, nil, SaveInput{Topic: "PostgreSQL", Title: "What is database indexing? How does it work in PostgreSQL?"})
	if err != nil || first.Duplicate {
		t.Fatalf("first save: %+v %v", first, err)
	}
	again, err := svc.Save(ctx, u, nil, SaveInput{Topic: "postgresql", Title: "what is database indexing, how does it work in postgresql",
		Answer: "B-tree by default.", Takeaways: []string{"EXPLAIN shows index use"}, Importance: "high"})
	if err != nil || !again.Duplicate || again.Question.ID != first.Question.ID {
		t.Fatalf("exact-fingerprint repeat not matched: %+v %v", again, err)
	}
	if again.Question.Answer != "B-tree by default." || again.Question.Importance != "high" || len(again.Question.Takeaways) != 1 {
		t.Fatalf("existing question not enriched: %+v", again.Question)
	}
	near, err := svc.Save(ctx, u, nil, SaveInput{Topic: "PostgreSQL", Title: "What is database indexing and how does it work in PostgreSQL?",
		Answer: "other", Importance: "low"})
	if err != nil || !near.Duplicate || near.Question.Answer != "B-tree by default." || near.Question.Importance != "high" {
		t.Fatalf("near duplicate: %+v %v", near, err)
	}
	diff, err := svc.Save(ctx, u, nil, SaveInput{Topic: "postgresql", Title: "Explain MVCC and VACUUM."})
	if err != nil || diff.Duplicate || diff.Question.Concept != "PostgreSQL" {
		t.Fatalf("distinct question: %+v %v", diff, err)
	}
	theirs, err := svc.Save(ctx, other, nil, SaveInput{Topic: "PostgreSQL", Title: "What is database indexing? How does it work in PostgreSQL?"})
	if err != nil || theirs.Duplicate {
		t.Fatalf("other user matched across banks: %+v %v", theirs, err)
	}
	if _, err := svc.Detail(ctx, other, first.Question.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other user read my question: %v", err)
	}
	if _, _, err := svc.Attempt(ctx, other, first.Question.ID, AttemptInput{Answer: "x", Score: score(90), Source: SourceClaude}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other user attempted my question: %v", err)
	}
}

func TestAttempt_MasteryStatusAndIdempotency(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := &Service{pool: pool, repo: NewRepo(pool), know: knowledge.NewService(pool)}
	u := seedUser(t, pool, "qb-att")
	q, err := svc.Save(ctx, u, nil, SaveInput{Topic: "Django", Title: "Explain the flow of a request in Django."})
	if err != nil {
		t.Fatal(err)
	}
	id := q.Question.ID
	if q.Question.Status != knowledge.StatusNew || q.Question.PointKey == "" {
		t.Fatalf("new question not linked to a fresh point: %+v", q.Question)
	}
	steps := []struct {
		score       int
		wantStatus  knowledge.Status
		wantMastery int
	}{
		{40, knowledge.StatusGap, 0},
		{70, knowledge.StatusGap, 25},
		{100, knowledge.StatusFixed, 50},
		{100, knowledge.StatusFixed, 75},
	}
	for i, s := range steps {
		got, _, err := svc.Attempt(ctx, u, id, AttemptInput{Answer: "answer", Score: score(s.score), Source: SourceClaude})
		if err != nil {
			t.Fatalf("attempt %d: %v", i, err)
		}
		if got.Status != s.wantStatus || got.Mastery != s.wantMastery || got.AttemptCount != i+1 {
			t.Fatalf("attempt %d: status=%s mastery=%d count=%d, want %s %d %d", i, got.Status, got.Mastery, got.AttemptCount, s.wantStatus, s.wantMastery, i+1)
		}
	}
	for range 2 {
		if _, _, err := svc.Attempt(ctx, u, id, AttemptInput{Answer: "retry", Score: score(10), Source: SourceClaudeCode, IdemKey: "k1"}); err != nil {
			t.Fatal(err)
		}
	}
	d, err := svc.Detail(ctx, u, id)
	if err != nil || d.AttemptCount != 5 || len(d.Attempts) != 5 || d.Status != knowledge.StatusGap {
		t.Fatalf("idem retry counted twice: count=%d attempts=%d status=%s %v", d.AttemptCount, len(d.Attempts), d.Status, err)
	}
	var linked int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learning_question_attempts a JOIN concept_attempts c ON c.id = a.concept_attempt_id
		WHERE a.question_id = $1 AND c.concept_key = $2 AND c.point_key = $3`, id, d.Concept, d.PointKey).Scan(&linked); err != nil || linked != 5 {
		t.Fatalf("attempts not mirrored to knowledge: %d %v", linked, err)
	}
	if _, _, err := svc.Attempt(ctx, u, id, AttemptInput{Answer: "x", Score: score(101), Source: SourceClaude}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("score 101 accepted: %v", err)
	}
	if _, _, err := svc.Attempt(ctx, u, id, AttemptInput{Answer: "x", Source: SourceClaude}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Claude attempt without score accepted: %v", err)
	}
	self, _, err := svc.Attempt(ctx, u, id, AttemptInput{Score: score(90), Source: SourceSelf})
	if err != nil || self.AttemptCount != 6 {
		t.Fatalf("self-rated attempt without answer: %+v %v", self, err)
	}
	weak, err := svc.List(ctx, u, ListFilter{State: StateWeak, Limit: 10})
	if err != nil || len(weak) != 1 || weak[0].ID != id {
		t.Fatalf("weak filter: %+v %v", weak, err)
	}
	if _, err := svc.List(ctx, u, ListFilter{State: "bogus", Limit: 10}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bogus state accepted: %v", err)
	}
}

func TestMergePoints_MovesQuestions(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	know := knowledge.NewService(pool)
	svc := &Service{pool: pool, repo: NewRepo(pool), know: know}
	u := seedUser(t, pool, "qb-merge")
	a, err := svc.Save(ctx, u, nil, SaveInput{Topic: "PostgreSQL", Title: "Explain MVCC and VACUUM."})
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Save(ctx, u, nil, SaveInput{Topic: "PostgreSQL", Title: "What is the write-ahead log?"})
	if err != nil || a.Question.PointKey == b.Question.PointKey {
		t.Fatalf("distinct questions share a point: %+v %+v %v", a.Question, b.Question, err)
	}
	if _, err := know.Merge(ctx, u, "PostgreSQL", a.Question.PointKey, b.Question.PointKey); err != nil {
		t.Fatal(err)
	}
	got, err := svc.repo.Get(ctx, u, a.Question.ID)
	if err != nil || got.PointKey != b.Question.PointKey {
		t.Fatalf("question left on a merged-away point: %+v %v", got, err)
	}
	d, err := know.Concept(ctx, u, "PostgreSQL")
	if err != nil || len(d.Points) != 1 || d.Points[0].QuestionID == "" {
		t.Fatalf("point does not link its question: %+v %v", d.Points, err)
	}
}

func TestSummarize(t *testing.T) {
	q := func(concept, imp string, mastery int, status knowledge.Status, kind string) LinkedQuestion {
		return LinkedQuestion{Question: Question{Concept: concept, Importance: imp, Mastery: mastery, Status: status}, Kind: kind}
	}
	d := summarize(Analysis{}, []LinkedQuestion{
		q("Python", "low", 100, knowledge.StatusMastered, KindMatched),
		q("System Design", "critical", 0, knowledge.StatusNew, KindCreated),
		q("System Design", "medium", 50, knowledge.StatusGap, KindMatched),
		q("React", "high", 50, knowledge.StatusLearning, KindMatched),
	})
	if d.Readiness != 50 || d.Matched != 3 || d.Created != 1 || len(d.Topics) != 3 {
		t.Fatalf("summary: %+v", d)
	}
	if d.Questions[0].Importance != "critical" {
		t.Fatalf("questions not ordered by importance: %+v", d.Questions)
	}
	if len(d.Gaps) != 2 || d.Gaps[0].Concept != "System Design" || d.Gaps[0].Coverage != 25 || d.Gaps[0].Missing != 1 ||
		d.Gaps[0].Importance != "critical" || d.Gaps[1].Concept != "React" {
		t.Fatalf("gaps: %+v", d.Gaps)
	}
}

func TestList_IncludesPointsWithoutQuestionAndHidesSuppressed(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	know := knowledge.NewService(pool)
	svc := &Service{pool: pool, repo: NewRepo(pool), know: know}
	u := seedUser(t, pool, "qb-points")
	saved, err := svc.Save(ctx, u, nil, SaveInput{Topic: "Go", Title: "How do channels work?"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := know.Record(ctx, knowledge.RecordInput{UserID: u, Concept: "Go", Point: "nil map write panics", Outcome: knowledge.OutcomeMiss, Level: 1, Source: knowledge.SourceMCP}); err != nil {
		t.Fatal(err)
	}
	all, err := svc.List(ctx, u, ListFilter{Limit: 10})
	if err != nil || len(all) != 2 {
		t.Fatalf("want the question and the bare point: %+v %v", all, err)
	}
	var bare Question
	for _, q := range all {
		if q.ID == "" {
			bare = q
		}
	}
	if bare.Title != "nil map write panics" || bare.Importance != "medium" || bare.Takeaways == nil {
		t.Fatalf("bare point row: %+v", bare)
	}
	if _, err := pool.Exec(ctx, `UPDATE user_concept_state SET status = 'suppressed' WHERE user_id = $1 AND point_key = $2`, u, bare.PointKey); err != nil {
		t.Fatal(err)
	}
	if vis, _ := svc.List(ctx, u, ListFilter{Limit: 10}); len(vis) != 1 || vis[0].ID != saved.Question.ID {
		t.Fatalf("hidden point listed by default: %+v", vis)
	}
	if hid, _ := svc.List(ctx, u, ListFilter{State: StateHidden, Limit: 10}); len(hid) != 1 || hid[0].ID != "" {
		t.Fatalf("hidden filter: %+v", hid)
	}
	if o, _ := svc.repo.Counts(ctx, u); o.Total != 1 {
		t.Fatalf("hidden point counted: %+v", o)
	}
}

func TestList_FiltersBySubject(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	know := knowledge.NewService(pool)
	svc := &Service{pool: pool, repo: NewRepo(pool), know: know}
	u := seedUser(t, pool, "subjectfilter")
	for _, c := range []struct{ cluster, concept, point string }{
		{"English", "Grammar", "articles"},
		{"DSA", "Car Fleet", "sort key"},
	} {
		if _, err := know.Record(ctx, knowledge.RecordInput{UserID: u, Concept: c.concept, Cluster: c.cluster, Point: c.point, Outcome: knowledge.OutcomeMiss, Level: 1, Source: knowledge.SourceMCP}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.List(ctx, u, ListFilter{Subject: "english", Limit: 10})
	if err != nil || len(got) != 1 || got[0].Concept != "Grammar" {
		t.Fatalf("subject filter: %+v %v", got, err)
	}
}

func TestOverview_CountsRealAttemptsAndKeepsFirstSeen(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	know := knowledge.NewService(pool)
	svc := &Service{pool: pool, repo: NewRepo(pool), know: know}
	u := seedUser(t, pool, "qb-overview")
	record := func(point string, outcome knowledge.Outcome, daysAgo int) {
		t.Helper()
		if _, err := know.Record(ctx, knowledge.RecordInput{UserID: u, Concept: "Go", Point: point, Outcome: outcome, Level: 2, Quality: 3,
			Source: knowledge.SourceBackfill, OccurredAt: time.Now().Add(-time.Duration(daysAgo) * 24 * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	record("How do channels work?", knowledge.OutcomeTaught, 0)
	record("What is a goroutine leak?", knowledge.OutcomeKnown, 0)
	record("When does a nil map panic?", knowledge.OutcomeHit, 10)
	saved, err := svc.Save(ctx, u, nil, SaveInput{Topic: "Go", Title: "When does a nil map panic?"})
	if err != nil || saved.Duplicate || saved.Question.LastSeenAt == nil || saved.Question.CreatedAt.After(*saved.Question.LastSeenAt) {
		t.Fatalf("a question saved for a point seen earlier must not read as created after it was seen: %+v %v", saved.Question, err)
	}
	o, err := svc.Overview(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if o.Total != 3 || o.Attempted != 1 || o.Mastered != 1 || o.AddedThisWeek != 0 {
		t.Fatalf("taught-only points are not attempts and known points are mastered: %+v", o)
	}
	if o.Readiness != 42 || len(o.Topics) != 1 || o.Topics[0].Mastery != 42 || o.Topics[0].Attempted != 1 {
		t.Fatalf("readiness must count known points as 100: %+v %+v", o, o.Topics)
	}
}
