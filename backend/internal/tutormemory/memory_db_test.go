package tutormemory

import (
	"context"
	"strings"
	"testing"

	"github.com/nayanjaiswal1/kit/llm"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type recordingLLM struct {
	prompts []string
	reply   string
}

func (f *recordingLLM) Available() bool { return true }
func (f *recordingLLM) Complete(_ context.Context, req llm.CompletionRequest) (llm.CompletionResponse, error) {
	f.prompts = append(f.prompts, req.UserPrompt)
	return llm.CompletionResponse{Content: f.reply}, nil
}
func (f *recordingLLM) CountTokens(context.Context, llm.CompletionRequest) (int, error) {
	return 0, nil
}

func TestMergeScopeClearAndDisable(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool, nil)

	id := func(q string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, q, args...).Scan(&v); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
		return v
	}
	user := id(`INSERT INTO users (email, name) VALUES ($1, 'Learner') RETURNING id`, "tutor-mem@"+testdomain.Domain)
	module := func(slug string) (string, string) {
		org := id(`INSERT INTO organizations (slug, name) VALUES ($1, $1) RETURNING id`, slug)
		course := id(`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Course', $3) RETURNING id`, org, user, slug)
		section := id(`INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, course)
		return org, id(`INSERT INTO course_modules (course_id, section_id, title, type) VALUES ($1, $2, 'Q', 'notes') RETURNING id`, course, section)
	}
	orgA, modA := module("tutor-a")
	_, modB := module("tutor-b")
	say := func(mod, text string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO system_design_chat_messages (module_id, user_id, role, content) VALUES ($1, $2, 'user', $3)`, mod, user, text); err != nil {
			t.Fatalf("chat: %v", err)
		}
	}
	say(modA, "how do I shard a cache")
	say(modB, "secret from org B")

	fake := &recordingLLM{reply: `{"summary":"Struggles with sharding.","weak_topics":["sharding","Sharding"]}`}
	if err := svc.Merge(ctx, fake, orgA, user); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(fake.prompts) != 1 || !strings.Contains(fake.prompts[0], "shard a cache") || strings.Contains(fake.prompts[0], "org B") {
		t.Fatalf("merge prompt must hold only this org's turns: %q", fake.prompts)
	}
	m, err := svc.Get(ctx, orgA, user)
	if err != nil || m.Summary != "Struggles with sharding." || len(m.WeakTopics) != 1 {
		t.Fatalf("after merge: %+v err=%v", m, err)
	}

	if err := svc.Merge(ctx, fake, orgA, user); err != nil || len(fake.prompts) != 1 {
		t.Fatalf("no new turns must skip the AI call: calls=%d err=%v", len(fake.prompts), err)
	}

	if err := svc.Clear(ctx, orgA, user); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if err := svc.Merge(ctx, fake, orgA, user); err != nil || len(fake.prompts) != 1 {
		t.Fatalf("cleared turns must not be summarised again: calls=%d err=%v", len(fake.prompts), err)
	}

	if err := svc.SetEnabled(ctx, orgA, user, false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	say(modA, "new question while off")
	if err := svc.Merge(ctx, fake, orgA, user); err != nil || len(fake.prompts) != 1 {
		t.Fatalf("disabled memory must not merge: calls=%d err=%v", len(fake.prompts), err)
	}
	if block, _ := svc.PromptBlock(ctx, orgA, user); block != "" {
		t.Fatalf("disabled memory must not reach the prompt: %q", block)
	}
}
