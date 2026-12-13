package qbank

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/testdb"
)

func TestMergeDuplicates_FoldsHistoryAndUndoRestores(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	know := knowledge.NewService(pool)
	svc := &Service{pool: pool, repo: NewRepo(pool), know: know}
	u, other := seedUser(t, pool, "dup-a"), seedUser(t, pool, "dup-b")

	a, err := svc.Save(ctx, u, nil, SaveInput{Topic: "Negation", Title: "Negation needs do does did", Answer: "Use do/does/did.", Importance: "low"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Save(ctx, u, nil, SaveInput{Topic: "Negation", Title: "Verbs in negatives", Importance: "high", Takeaways: []string{"not + base verb"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE learning_questions SET title = 'Negation needs do does did (2)', fp = 'negation needs do does did 2' WHERE id = $1`, b.Question.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{a.Question.ID, b.Question.ID} {
		if _, _, err := svc.Attempt(ctx, u, id, AttemptInput{Answer: "x", Score: score(60), Source: SourceClaude}); err != nil {
			t.Fatal(err)
		}
	}

	groups, err := svc.Duplicates(ctx, u)
	if err != nil || len(groups) != 1 || len(groups[0].Questions) != 2 {
		t.Fatalf("duplicates: %+v %v", groups, err)
	}
	if other, err := svc.Duplicates(ctx, other); err != nil || len(other) != 0 {
		t.Fatalf("another user must see none: %+v %v", other, err)
	}

	got, err := svc.MergeAllDuplicates(ctx, u)
	if err != nil || got.Removed != 1 {
		t.Fatalf("merge: %+v %v", got, err)
	}
	kept, err := svc.Detail(ctx, u, groups[0].Keep)
	if err != nil || kept.AttemptCount != 2 || kept.Importance != "high" || len(kept.Takeaways) != 1 || kept.Answer == "" {
		t.Fatalf("kept question must hold both histories: %+v %v", kept, err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learning_questions WHERE user_id = $1`, u).Scan(&left); err != nil || left != 1 {
		t.Fatalf("one question must remain: %d %v", left, err)
	}
	if again, err := svc.MergeAllDuplicates(ctx, u); err != nil || again.Removed != 0 {
		t.Fatalf("nothing left to merge: %+v %v", again, err)
	}

	if _, err := know.UndoRestructure(ctx, u); err != nil {
		t.Fatalf("undo: %v", err)
	}
	var qs, attempts int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM learning_questions WHERE user_id = $1),
		(SELECT count(*) FROM learning_question_attempts WHERE user_id = $1)`, u).Scan(&qs, &attempts); err != nil || qs != 2 || attempts != 2 {
		t.Fatalf("undo must restore both questions and attempts: q=%d a=%d %v", qs, attempts, err)
	}
	if _, err := svc.MergeQuestions(ctx, other, []QuestionMerge{{Keep: groups[0].Keep, Drop: []string{a.Question.ID}}}); !errors.Is(err, ErrInvalid) && !errors.Is(err, ErrNotFound) {
		t.Fatalf("another user must not merge my questions: %v", err)
	}
}
