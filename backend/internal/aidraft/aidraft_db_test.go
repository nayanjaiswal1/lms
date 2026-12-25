package aidraft

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/llm"
)

type fakeAI struct{ replies []string }

func (f *fakeAI) Available() bool { return true }

func (f *fakeAI) Complete(context.Context, llm.CompletionRequest) (llm.CompletionResponse, error) {
	next := f.replies[0]
	f.replies = f.replies[1:]
	return llm.CompletionResponse{Content: next}, nil
}

func (f *fakeAI) CountTokens(context.Context, llm.CompletionRequest) (int, error) { return 0, nil }

type fakeExec struct{ passed int }

func (fakeExec) Available() bool { return true }

func (f fakeExec) Run(_ context.Context, _, _ string, c assessment.CodingContent) (assessment.RunResult, error) {
	return assessment.RunResult{TestsPassed: f.passed, TestsTotal: len(c.TestCases)}, nil
}

const (
	safe    = `{"flagged":false}`
	unsafe  = `{"flagged":true,"reasons":["personal data"]}`
	oneMCQ  = `{"questions":[{"title":"T","prompt":"P","difficulty":"beginner","options":[{"text":"a","is_correct":true},{"text":"b"}],"explanation":"E","tags":["go"]}]}`
	twoTrue = `{"questions":[{"title":"T","prompt":"P","difficulty":"beginner","options":[{"text":"a","is_correct":true},{"text":"b","is_correct":true},{"text":"c"}],"explanation":"E"}]}`
	coding  = `{"title":"Sum","prompt":"P","difficulty":"beginner","language":"python","solution":"print(1)","test_cases":[{"stdin":"","expected":"1"},{"stdin":"2","expected":"1","hidden":true}]}`
	plan    = `{"title":"Go basics","description":"D","difficulty":"beginner","sections":[{"title":"Start","lessons":[{"title":"Hello","summary":"S","estimated_minutes":10}]}]}`
)

func TestDraftLifecycle(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var org, user, other string
	for _, q := range []struct {
		dst *string
		sql string
	}{
		{&org, `INSERT INTO organizations (slug, name) VALUES ('aidraft', 'A') RETURNING id`},
		{&user, `INSERT INTO users (email, name) VALUES ('author@` + testdomain.Domain + `', 'A') RETURNING id`},
		{&other, `INSERT INTO users (email, name) VALUES ('other@` + testdomain.Domain + `', 'B') RETURNING id`},
	} {
		if err := pool.QueryRow(ctx, q.sql).Scan(q.dst); err != nil {
			t.Fatal(err)
		}
	}
	count := func(sql string) (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	ai := &fakeAI{}
	svc := NewService(pool, ai, fakeExec{passed: 1})
	questions := Request{Kind: KindQuestions, Topic: "Go", Count: 1}

	ai.replies = []string{twoTrue}
	if _, err := svc.Create(ctx, org, user, questions); !errors.Is(err, ErrBadOutput) || count(`SELECT count(*) FROM ai_drafts`) != 0 {
		t.Fatalf("invalid output was kept: %v", err)
	}
	ai.replies = []string{oneMCQ, unsafe}
	d, err := svc.Create(ctx, org, user, questions)
	if err != nil || !d.Flagged {
		t.Fatalf("draft = %+v, %v", d, err)
	}
	if _, err := svc.Get(ctx, org, other, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another author read the draft: %v", err)
	}
	if _, err := svc.Publish(ctx, org, user, d.ID, false); !errors.Is(err, ErrFlagged) || count(`SELECT count(*) FROM questions`) != 0 {
		t.Fatalf("flagged content was published: %v", err)
	}
	ai.replies = []string{twoTrue}
	if _, err := svc.Refine(ctx, org, user, d.ID, "harder"); !errors.Is(err, ErrBadOutput) {
		t.Fatalf("a broken refinement was accepted: %v", err)
	}
	ai.replies = []string{strings.Replace(oneMCQ, `"P"`, `"Better"`, 1), safe}
	if d, err = svc.Refine(ctx, org, user, d.ID, "harder"); err != nil || !strings.Contains(string(d.Content), "Better") || !d.CanUndo {
		t.Fatalf("refine = %s, %v", d.Content, err)
	}
	ai.replies = []string{safe}
	if d, err = svc.Undo(ctx, org, user, d.ID); err != nil || strings.Contains(string(d.Content), "Better") {
		t.Fatalf("undo = %s, %v", d.Content, err)
	}
	if _, err = svc.Publish(ctx, org, user, d.ID, false); err != nil || count(`SELECT count(*) FROM questions`) != 1 {
		t.Fatalf("publish: %v", err)
	}
	if _, err = svc.Publish(ctx, org, user, d.ID, true); !errors.Is(err, ErrPublished) {
		t.Fatalf("published twice: %v", err)
	}

	ai.replies = []string{coding, safe}
	d, err = svc.Create(ctx, org, user, Request{Kind: KindCoding, Topic: "Sum", Language: "python"})
	if err != nil || len(d.Warnings) != 1 {
		t.Fatalf("a wrong solution gave no warning: %+v, %v", d.Warnings, err)
	}
	if _, err := svc.Publish(ctx, org, user, d.ID, false); !errors.Is(err, ErrUnverified) {
		t.Fatalf("published an unproven solution: %v", err)
	}

	ai.replies = []string{plan, safe}
	d, err = svc.Create(ctx, org, user, Request{Kind: KindOutline, Topic: "Go", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, org, user, d.ID, false); err != nil {
		t.Fatal(err)
	}
	if count(`SELECT count(*) FROM course_modules cm JOIN courses c ON c.id = cm.course_id WHERE c.status = 'draft'`) != 1 {
		t.Fatal("the outline did not become a draft course with its lesson")
	}
}
