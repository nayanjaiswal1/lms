package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type fakeLLM struct {
	content string
	err     error
	calls   int
}

func (f *fakeLLM) Available() bool { return true }
func (f *fakeLLM) Complete(context.Context, ai.CompletionRequest) (ai.CompletionResponse, error) {
	f.calls++
	return ai.CompletionResponse{Content: f.content, Model: "fake"}, f.err
}
func (f *fakeLLM) CountTokens(context.Context, ai.CompletionRequest) (int, error) { return 0, nil }

const roadmapJSON = `{"phases":[{"name":"P1","milestones":[{"name":"M1","modules":[{"name":"Mod","items":[{"title":"Learn Go","item_type":"custom"}]}]}]}]}`

// seedGeneratingRoadmap inserts a roadmap in "generating" owned by a new user, scoped to a new org.
func seedGeneratingRoadmap(t *testing.T, pool *pgxpool.Pool) (roadmapID, orgID string) {
	t.Helper()
	ctx := context.Background()
	var userID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('rm-job@`+testdomain.Domain+`', 'rm-job') RETURNING id`).Scan(&userID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO organizations (name, slug) VALUES ('rm-job-org', 'rm-job-org') RETURNING id`).Scan(&orgID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO paths (name, slug, is_system, created_by, kind, org_id, mode, status, goal_description, focus_areas)
		 VALUES ('R', 'rm-job-r', false, $1, 'roadmap', $2, 'generated', 'generating', 'learn go', '[]') RETURNING id`,
		userID, orgID).Scan(&roadmapID))
	return roadmapID, orgID
}

func roadmapJob(t *testing.T, roadmapID string, orgID *string) (jobs.Job, LLMPayload) {
	t.Helper()
	p := LLMPayload{Task: "roadmap_generate", EntityID: roadmapID}
	raw, err := json.Marshal(p)
	require.NoError(t, err)
	return jobs.Job{Handler: HandlerLLM, Payload: raw, OrgID: orgID}, p
}

func roadmapStatus(t *testing.T, pool *pgxpool.Pool, id string) (status, genErr string) {
	t.Helper()
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT status, COALESCE(generation_error, '') FROM paths WHERE id = $1`, id).Scan(&status, &genErr))
	return status, genErr
}

// Every failure path marks the roadmap failed and returns a permanent error, so the paid AI call is
// never retried and the row never stays in "generating".
func TestRoadmapGenerateFailurePaths(t *testing.T) {
	cases := []struct {
		name    string
		llm     *fakeLLM
		orgMiss bool
		trigger bool // make the tree write fail
		wantAI  int
	}{
		{name: "org mismatch", llm: &fakeLLM{content: roadmapJSON}, orgMiss: true, wantAI: 0},
		{name: "AI error", llm: &fakeLLM{err: errors.New("boom")}, wantAI: 1},
		{name: "unparseable output", llm: &fakeLLM{content: "not json"}, wantAI: 1},
		{name: "save failure", llm: &fakeLLM{content: roadmapJSON}, trigger: true, wantAI: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testdb.New(t)
			ctx := context.Background()
			id, orgID := seedGeneratingRoadmap(t, pool)
			if tc.orgMiss {
				orgID = "00000000-0000-0000-0000-000000000001"
			}
			if tc.trigger {
				_, err := pool.Exec(ctx, `CREATE FUNCTION fail_item() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'forced'; END $$;
					CREATE TRIGGER fail_item BEFORE INSERT ON path_items FOR EACH ROW EXECUTE FUNCTION fail_item()`)
				require.NoError(t, err)
			}
			job, _ := roadmapJob(t, id, &orgID)
			h := NewLLMHandler(pool, tc.llm, &config.Config{LLMTimeout: 5e9})

			err := h.Handle(ctx, job)

			require.Error(t, err)
			var perm *jobs.PermanentError
			require.True(t, errors.As(err, &perm), "failure must not be retried: %v", err)
			require.Equal(t, tc.wantAI, tc.llm.calls)
			status, genErr := roadmapStatus(t, pool, id)
			require.Equal(t, "failed", status)
			require.NotEmpty(t, genErr)
		})
	}
}

// The dead-letter hook rescues a roadmap whose job died, and ignores other llm.task jobs.
func TestRoadmapDeadHook(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	id, _ := seedGeneratingRoadmap(t, pool)
	hook := NewRoadmapDeadHook(pool)

	other, err := json.Marshal(LLMPayload{Task: "course_outline", EntityID: id})
	require.NoError(t, err)
	hook(ctx, jobs.Job{Handler: HandlerLLM, Payload: other})
	status, _ := roadmapStatus(t, pool, id)
	require.Equal(t, "generating", status)

	job, _ := roadmapJob(t, id, nil)
	hook(ctx, job)
	status, genErr := roadmapStatus(t, pool, id)
	require.Equal(t, "failed", status)
	require.NotEmpty(t, genErr)
}

// A late dead hook for an old run must not fail the roadmap while a newer generation job is still live.
func TestRoadmapDeadHookSkipsWhenNewerJobLive(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	id, _ := seedGeneratingRoadmap(t, pool)
	_, err := pool.Exec(ctx,
		`INSERT INTO jobs (handler, status, payload) VALUES ($1, 'queued', jsonb_build_object('task', 'roadmap_generate', 'entity_id', $2::text))`,
		HandlerLLM, id)
	require.NoError(t, err)

	job, _ := roadmapJob(t, id, nil)
	NewRoadmapDeadHook(pool)(ctx, job)
	status, _ := roadmapStatus(t, pool, id)
	require.Equal(t, "generating", status)
}
