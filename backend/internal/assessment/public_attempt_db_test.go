package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/pagination"
)

func TestPublicAttemptLifecycle(t *testing.T) {
	f := newMentorFixture(t)
	ctx := context.Background()
	repo := NewRepo(f.pool)

	var assessmentID string
	require.NoError(t, f.pool.QueryRow(ctx,
		`INSERT INTO assessments (org_id, title, slug, type, status, pass_percentage, max_attempts, created_by)
		 VALUES ($1, 'Hiring', 'hiring', 'mcq', 'published', 50, 1, $2) RETURNING id`,
		f.orgID, f.instructor).Scan(&assessmentID))

	email := "candidate@" + testdomain.Domain
	started, err := repo.CreatePublicAttempt(ctx, assessmentID, "Cand", email, nil, 1)
	require.NoError(t, err)
	require.NotEmpty(t, started.SessionToken)
	var stored string
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT active_session_token FROM assessment_attempts WHERE id = $1`, started.ID).Scan(&stored))
	require.NotEqual(t, started.SessionToken, stored)
	_, err = repo.GetPublicAttemptByToken(ctx, stored)
	require.ErrorIs(t, err, ErrNotFound, "the stored hash is not a credential")
	_, err = repo.CreatePublicAttempt(ctx, assessmentID, "Cand", email, nil, 1)
	require.True(t, errors.Is(err, ErrNoAttemptsLeft), "cap: %v", err)

	got, err := repo.GetPublicAttemptByToken(ctx, started.SessionToken)
	require.NoError(t, err)
	require.Equal(t, "in_progress", got.Status)
	require.Equal(t, email, got.Email)
	require.Nil(t, got.DurationSec)

	_, err = repo.OverridePublicAttemptScore(ctx, f.orgID, started.ID, f.instructor, 1, "too early")
	require.ErrorIs(t, err, ErrNotFound, "an unsubmitted attempt has no score to override")

	_, err = repo.FinalizePublicAttempt(ctx, started.SessionToken, json.RawMessage(`{"q":"a"}`), 2, 10, 20, false, 42)
	require.NoError(t, err)
	got, err = repo.GetPublicAttemptByToken(ctx, started.SessionToken)
	require.NoError(t, err)
	require.Equal(t, "submitted", got.Status)
	require.JSONEq(t, `{"q":"a"}`, string(got.Answers))
	require.Equal(t, 42, *got.DurationSec)

	over, err := repo.OverridePublicAttemptScore(ctx, f.orgID, started.ID, f.instructor, 8, "code review")
	require.NoError(t, err)
	require.InDelta(t, 80, *over.Percentage, 0.01)
	require.True(t, *over.Passed)

	for _, n := range []string{"b", "c"} {
		_, err = repo.CreatePublicAttempt(ctx, assessmentID, n, n+"@"+testdomain.Domain, nil, 1)
		require.NoError(t, err)
	}
	first, err := repo.ListPublicAttempts(ctx, assessmentID, pagination.Params{Limit: 2})
	require.NoError(t, err)
	require.Len(t, first.Items, 2)
	require.NotEmpty(t, first.NextCursor)
	at, id, err := pagination.DecodeCursor(first.NextCursor, "pagination")
	require.NoError(t, err)
	rest, err := repo.ListPublicAttempts(ctx, assessmentID, pagination.Params{Limit: 2, After: &at, AfterID: id})
	require.NoError(t, err)
	require.Len(t, rest.Items, 1)
	require.Equal(t, "Cand", rest.Items[0].Name)
}
