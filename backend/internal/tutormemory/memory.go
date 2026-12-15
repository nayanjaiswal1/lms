package tutormemory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/llm"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/jobs"
)

const (
	MaxSummaryChars = 2000
	MaxWeakTopics   = 10
	maxTopicChars   = 80
	maxMergeTurns   = 40
	mergeWindow     = 30 * time.Minute
	TaskMerge       = "tutor_memory_merge"
)

type Memory struct {
	Enabled    bool       `json:"enabled"`
	Summary    string     `json:"summary"`
	WeakTopics []string   `json:"weak_topics"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

type Service struct {
	pool     *pgxpool.Pool
	registry *jobs.Registry
}

func NewService(pool *pgxpool.Pool, registry *jobs.Registry) *Service {
	return &Service{pool: pool, registry: registry}
}

type state struct {
	Memory
	mergedUntil *time.Time
	exists      bool
}

func (s *Service) load(ctx context.Context, orgID, userID string) (state, error) {
	st := state{Memory: Memory{Enabled: true, WeakTopics: []string{}}}
	var updated time.Time
	err := s.pool.QueryRow(ctx,
		`SELECT enabled, summary, weak_topics, merged_until, updated_at FROM tutor_memory WHERE org_id = $1 AND user_id = $2`,
		orgID, userID,
	).Scan(&st.Enabled, &st.Summary, &st.WeakTopics, &st.mergedUntil, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return st, nil
	}
	if err != nil {
		return st, fmt.Errorf("tutormemory: load: %w", err)
	}
	st.exists, st.UpdatedAt = true, &updated
	return st, nil
}

func (s *Service) Get(ctx context.Context, orgID, userID string) (Memory, error) {
	st, err := s.load(ctx, orgID, userID)
	return st.Memory, err
}

func (s *Service) Clear(ctx context.Context, orgID, userID string) error {
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO tutor_memory (org_id, user_id, merged_until) VALUES ($1, $2, now())
		 ON CONFLICT (org_id, user_id) DO UPDATE SET summary = '', weak_topics = '{}', merged_until = now(), updated_at = now()`,
		orgID, userID); err != nil {
		return fmt.Errorf("tutormemory: clear: %w", err)
	}
	return nil
}

func (s *Service) SetEnabled(ctx context.Context, orgID, userID string, enabled bool) error {
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO tutor_memory (org_id, user_id, enabled, merged_until) VALUES ($1, $2, $3, now())
		 ON CONFLICT (org_id, user_id) DO UPDATE SET enabled = $3, merged_until = now(), updated_at = now(),
		   summary = CASE WHEN $3 THEN tutor_memory.summary ELSE '' END,
		   weak_topics = CASE WHEN $3 THEN tutor_memory.weak_topics ELSE '{}' END`,
		orgID, userID, enabled); err != nil {
		return fmt.Errorf("tutormemory: set enabled: %w", err)
	}
	return nil
}

func (s *Service) PromptBlock(ctx context.Context, orgID, userID string) (string, error) {
	st, err := s.load(ctx, orgID, userID)
	if err != nil || !st.Enabled {
		return "", err
	}
	return ai.LearnerMemoryBlock(st.Summary, st.WeakTopics), nil
}

func (s *Service) ScheduleMerge(ctx context.Context, orgID, userID string, now time.Time) error {
	st, err := s.load(ctx, orgID, userID)
	if err != nil || !st.Enabled {
		return err
	}
	runAt := now.Truncate(mergeWindow).Add(mergeWindow)
	key := fmt.Sprintf("%s:%s:%s:%d", TaskMerge, orgID, userID, runAt.Unix())
	_, err = jobs.Enqueue(ctx, s.pool, s.registry, jobs.EnqueueParams{
		Handler:        jobs.HandlerLLM,
		Priority:       jobs.PriorityLow,
		RunAt:          &runAt,
		IdempotencyKey: &key,
		OrgID:          &orgID,
		CreatedBy:      &userID,
		Payload:        map[string]any{"task": TaskMerge, "entity_id": userID, "params": map[string]any{}},
	})
	if err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		return fmt.Errorf("tutormemory: schedule merge: %w", err)
	}
	return nil
}

type turn struct {
	role, content string
	at            time.Time
}

func (s *Service) newTurns(ctx context.Context, orgID, userID string, since *time.Time) ([]turn, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT m.role, m.content, m.created_at
		   FROM system_design_chat_messages m
		   JOIN course_modules cm ON cm.id = m.module_id
		   JOIN courses c ON c.id = cm.course_id
		  WHERE m.user_id = $1 AND c.org_id = $2 AND ($3::timestamptz IS NULL OR m.created_at > $3)
		  ORDER BY m.created_at DESC
		  LIMIT $4`,
		userID, orgID, since, maxMergeTurns)
	if err != nil {
		return nil, fmt.Errorf("tutormemory: turns: %w", err)
	}
	defer rows.Close()
	var out []turn
	for rows.Next() {
		var t turn
		if err := rows.Scan(&t.role, &t.content, &t.at); err != nil {
			return nil, fmt.Errorf("tutormemory: turns: scan: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("tutormemory: turns: %w", err)
	}
	slices.Reverse(out)
	return out, nil
}

func (s *Service) Merge(ctx context.Context, provider llm.LLMProvider, orgID, userID string) error {
	st, err := s.load(ctx, orgID, userID)
	if err != nil || !st.Enabled {
		return err
	}
	turns, err := s.newTurns(ctx, orgID, userID, st.mergedUntil)
	if err != nil || len(turns) == 0 || !provider.Available() {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Current note:\n%s\n\nLatest exchanges (oldest first):\n", noteText(st.Memory))
	for _, t := range turns {
		who := "Learner"
		if t.role == "assistant" {
			who = "Tutor"
		}
		fmt.Fprintf(&b, "%s: %s\n", who, llm.SanitizeTopic(t.content, 1500))
	}
	qctx, _ := llm.WithQuotaUser(ctx, userID)
	resp, err := provider.Complete(qctx, llm.CompletionRequest{
		Feature:      "tutormemory.Merge",
		SystemPrompt: ai.TutorMemoryMergeSystemPrompt,
		UserPrompt:   b.String(),
		MaxTokens:    700,
		Temperature:  0.2,
		JSONMode:     true,
	})
	if errors.Is(err, llm.ErrQuotaExceeded) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tutormemory: merge: %w", err)
	}
	var out struct {
		Summary    string   `json:"summary"`
		WeakTopics []string `json:"weak_topics"`
	}
	if err := json.Unmarshal([]byte(resp.Content), &out); err != nil {
		return jobs.Permanent(fmt.Errorf("tutormemory: merge: parse: %w", err))
	}
	summary, topics := Bound(out.Summary, out.WeakTopics)

	q := `UPDATE tutor_memory SET summary = $3, weak_topics = $4, merged_until = $5, updated_at = now()
	       WHERE org_id = $1 AND user_id = $2 AND enabled AND updated_at = $6`
	args := []any{orgID, userID, summary, topics, turns[len(turns)-1].at, st.UpdatedAt}
	if !st.exists {
		q = `INSERT INTO tutor_memory (org_id, user_id, summary, weak_topics, merged_until)
		     VALUES ($1, $2, $3, $4, $5) ON CONFLICT (org_id, user_id) DO NOTHING`
		args = args[:5]
	}
	if _, err := s.pool.Exec(ctx, q, args...); err != nil {
		return fmt.Errorf("tutormemory: merge: save: %w", err)
	}
	return nil
}

func noteText(m Memory) string {
	if m.Summary == "" && len(m.WeakTopics) == 0 {
		return "(empty)"
	}
	return m.Summary + "\nWeak topics: " + strings.Join(m.WeakTopics, "; ")
}

func Bound(summary string, topics []string) (string, []string) {
	summary = truncateRunes(strings.TrimSpace(summary), MaxSummaryChars)
	out := []string{}
	for _, t := range topics {
		t = truncateRunes(strings.TrimSpace(t), maxTopicChars)
		if t == "" || slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, t) }) {
			continue
		}
		out = append(out, t)
		if len(out) == MaxWeakTopics {
			break
		}
	}
	return summary, out
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
