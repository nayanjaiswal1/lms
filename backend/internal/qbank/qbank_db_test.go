package qbank

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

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
	svc := &Service{pool: pool, repo: NewRepo(pool)}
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
	if err != nil || diff.Duplicate || diff.Question.Topic != "PostgreSQL" {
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
	svc := &Service{pool: pool, repo: NewRepo(pool)}
	u := seedUser(t, pool, "qb-att")
	q, err := svc.Save(ctx, u, nil, SaveInput{Topic: "Django", Title: "Explain the flow of a request in Django."})
	if err != nil {
		t.Fatal(err)
	}
	id := q.Question.ID
	steps := []struct {
		score       int
		wantStatus  string
		wantMastery int
	}{
		{40, StatusNeedsRevision, 40},
		{70, StatusInProgress, 55},
		{100, StatusMastered, 70},
		{100, StatusMastered, 90},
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
	if err != nil || d.AttemptCount != 5 || len(d.Attempts) != 5 {
		t.Fatalf("idem retry counted twice: count=%d attempts=%d %v", d.AttemptCount, len(d.Attempts), err)
	}
	if _, _, err := svc.Attempt(ctx, u, id, AttemptInput{Answer: "x", Score: score(101), Source: SourceClaude}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("score 101 accepted: %v", err)
	}
}

func TestSummarize(t *testing.T) {
	q := func(topic, imp string, mastery, attempts int, kind string) LinkedQuestion {
		return LinkedQuestion{Question: Question{Topic: topic, Importance: imp, Mastery: mastery, AttemptCount: attempts}, Kind: kind}
	}
	d := summarize(Analysis{}, []LinkedQuestion{
		q("Python", "low", 90, 1, KindMatched),
		q("System Design", "critical", 0, 0, KindCreated),
		q("System Design", "medium", 40, 1, KindMatched),
		q("React", "high", 60, 1, KindMatched),
	})
	if d.Readiness != 47 || d.Matched != 3 || d.Created != 1 || len(d.Topics) != 3 {
		t.Fatalf("summary: %+v", d)
	}
	if len(d.Gaps) != 2 || d.Gaps[0].Topic != "System Design" || d.Gaps[0].Coverage != 20 || d.Gaps[0].Missing != 1 ||
		d.Gaps[0].Importance != "critical" || d.Gaps[1].Topic != "React" {
		t.Fatalf("gaps: %+v", d.Gaps)
	}
}
