package verify

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdb"
)

type claimEnv struct {
	pool *pgxpool.Pool
	c    *DBClaimer
	user string
	n    int
}

func newClaimEnv(t *testing.T) *claimEnv {
	pool := testdb.New(t)
	e := &claimEnv{pool: pool, c: NewDBClaimer(pool, time.Minute)}
	require.NoError(t, pool.QueryRow(context.Background(), `INSERT INTO users (email, name) VALUES ('vq@mindforge.test', 'u') RETURNING id`).Scan(&e.user))
	return e
}

func (e *claimEnv) org(t *testing.T, slug string) string {
	var id string
	require.NoError(t, e.pool.QueryRow(context.Background(), `INSERT INTO organizations (name, slug) VALUES ($1, $1) RETURNING id`, slug).Scan(&id))
	return id
}

// release inserts a draft release of a fresh course of org and returns its id.
func (e *claimEnv) release(t *testing.T, org string) string {
	e.n++
	var course, rel string
	ctx := context.Background()
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Course title', $3) RETURNING id`, org, e.user, fmt.Sprintf("c%d-%s", e.n, org[:8])).Scan(&course))
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO content_releases (course_id, digest, manifest) VALUES ($1, $2, '{}') RETURNING id`, course, "sha256:"+strings.Repeat(fmt.Sprintf("%x", e.n), 64)[:64]).Scan(&rel))
	return rel
}

func (e *claimEnv) enqueue(t *testing.T, org, rel string) (string, error) {
	id := uuid.NewString()
	return id, e.c.Enqueue(context.Background(), Job{ID: id, TenantID: org, Payload: []byte(rel)})
}

func TestDBClaimerDedupeBacklogAndTenantCap(t *testing.T) {
	e := newClaimEnv(t)
	ctx := context.Background()
	a, b := e.org(t, "org-a"), e.org(t, "org-b")
	r1, r2, r3 := e.release(t, a), e.release(t, a), e.release(t, a)

	j1, err := e.enqueue(t, a, r1)
	require.NoError(t, err)
	_, err = e.enqueue(t, a, r1)
	require.ErrorIs(t, err, ErrDuplicate, "one live job per release")
	_, err = e.enqueue(t, a, r2)
	require.NoError(t, err)
	_, err = e.enqueue(t, a, r3)
	require.ErrorIs(t, err, ErrBacklog, "third pending job of a tenant is refused")
	var n int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM content_verify_jobs WHERE release_id=$1`, r3).Scan(&n))
	require.Zero(t, n, "a refused job leaves no row")
	_, err = e.enqueue(t, b, e.release(t, b))
	require.NoError(t, err, "another tenant is unaffected")

	// Tenant cap: A has two queued jobs but only one may run; B's job is served next.
	first, err := e.c.Claim(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, first)
	require.Equal(t, j1, first.ID, "FIFO within the first-served tenant")
	second, err := e.c.Claim(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, second)
	require.Equal(t, b, second.TenantID, "tenant A is at its running cap")
	none, err := e.c.Claim(ctx, 1)
	require.NoError(t, err)
	require.Nil(t, none)

	require.NoError(t, e.c.Complete(ctx, first.ID, errors.New("boom")))
	var state, msg string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT state, error FROM content_verify_jobs WHERE id=$1`, first.ID).Scan(&state, &msg))
	require.Equal(t, [2]string{"failed", "boom"}, [2]string{state, msg})
	next, err := e.c.Claim(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, next, "the slot freed by Complete lets A's second job run")
	_, err = e.enqueue(t, a, r1)
	require.NoError(t, err, "a finished job no longer blocks a re-queue")
}

func TestDBClaimerReclaimsStaleRunningJobs(t *testing.T) {
	e := newClaimEnv(t)
	ctx := context.Background()
	a := e.org(t, "org-a")
	r1, r2 := e.release(t, a), e.release(t, a)
	id, err := e.enqueue(t, a, r1)
	require.NoError(t, err)
	_, err = e.enqueue(t, a, r2)
	require.NoError(t, err)
	j, err := e.c.Claim(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, id, j.ID)

	got, err := e.c.Claim(ctx, 1)
	require.NoError(t, err)
	require.Nil(t, got, "the live running job holds the tenant slot")

	_, err = e.pool.Exec(ctx, `UPDATE content_verify_jobs SET claimed_at = now() - interval '1 hour' WHERE id=$1`, id)
	require.NoError(t, err)
	got, err = e.c.Claim(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, got, "a worker that vanished frees the slot after the stale window")
	var state string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT state FROM content_verify_jobs WHERE id=$1`, id).Scan(&state))
	require.Equal(t, "failed", state)
	require.NoError(t, e.c.Complete(ctx, id, nil))
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT state FROM content_verify_jobs WHERE id=$1`, id).Scan(&state))
	require.Equal(t, "failed", state, "a late Complete does not resurrect a reclaimed job")
}
