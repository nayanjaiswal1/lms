package labs

import (
	"context"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/pagination"
	"github.com/nayanjaiswal1/kit/redistest"
	"github.com/nayanjaiswal1/kit/storage"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/labshare"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type fakePerms map[string]bool

func (f fakePerms) HasPermission(_ context.Context, userID, _, code string) (bool, error) {
	return code == PermAttach && f[userID], nil
}

type memStore map[string]string

func (m memStore) Upload(_ context.Context, key, _ string, r io.Reader, _ int64) error {
	b, err := io.ReadAll(r)
	m[key] = string(b)
	return err
}
func (m memStore) Download(_ context.Context, key string) ([]byte, error) { return []byte(m[key]), nil }
func (m memStore) Delete(_ context.Context, key string) error             { delete(m, key); return nil }
func (m memStore) List(context.Context, string) ([]storage.PrivateObject, error) {
	return nil, nil
}

type shareFixture struct {
	pool                              *pgxpool.Pool
	svc                               *ShareService
	store                             memStore
	perms                             fakePerms
	orgID, instructor, learner, other string
	sessionID                         string
}

func (f *shareFixture) user(t *testing.T, name, orgID string) string {
	t.Helper()
	var id string
	require.NoError(t, f.pool.QueryRow(t.Context(),
		`INSERT INTO users (email, name) VALUES ($1 || '@`+testdomain.Domain+`', $1) RETURNING id`, name).Scan(&id))
	f.member(t, id, orgID)
	f.perms[id] = true
	return id
}

func (f *shareFixture) member(t *testing.T, userID, orgID string) {
	t.Helper()
	f.exec(t, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', 'active')`, orgID, userID)
}

func (f *shareFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	_, err := f.pool.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

func newShareFixture(t *testing.T) *shareFixture {
	pool := testdb.New(t)
	ctx := t.Context()
	orgID, instructor, moduleID, labID := seedLabFixture(t, ctx, pool)
	f := &shareFixture{pool: pool, store: memStore{}, perms: fakePerms{instructor: true}, orgID: orgID, instructor: instructor}
	f.svc = NewShareService(pool, redistest.New(t), f.perms, f.store, nil, "test-secret-at-least-32-characters", "iss")
	f.member(t, instructor, orgID)
	f.learner = f.user(t, "learner", orgID)
	f.other = f.user(t, "stranger", orgID)
	f.exec(t, `INSERT INTO enrollments (user_id, course_id) SELECT $1, course_id FROM course_modules WHERE id = $2`, f.learner, moduleID)
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, container_id, container_host, status, expires_at, module_id)
		 SELECT id, published_version_id, $2, $3, 'c1', 'c1:7681', 'running', now() + interval '1 hour', $4 FROM lab_definitions WHERE id = $1
		 RETURNING id`, labID, f.learner, orgID, moduleID).Scan(&f.sessionID))
	return f
}

func TestShare_OnlyRelatedMentorsOfTheSameOrgMayWatch(t *testing.T) {
	f := newShareFixture(t)
	ctx := t.Context()

	var otherOrg string
	require.NoError(t, f.pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('else', 'Else') RETURNING id`).Scan(&otherOrg))
	outsider := f.user(t, "outsider", otherOrg)
	groupMentor, ticketMentor := f.user(t, "groupmentor", f.orgID), f.user(t, "ticketmentor", f.orgID)
	var parent, child string
	require.NoError(t, f.pool.QueryRow(ctx, `INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1, 'P', 'p', $2) RETURNING id`, f.orgID, f.instructor).Scan(&parent))
	require.NoError(t, f.pool.QueryRow(ctx, `INSERT INTO groups (org_id, name, slug, created_by, parent_id) VALUES ($1, 'C', 'c', $2, $3) RETURNING id`, f.orgID, f.instructor, parent).Scan(&child))
	f.exec(t, `INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'mentor'), ($3, $4, 'student')`, parent, groupMentor, child, f.learner)
	f.exec(t, `INSERT INTO conversations (org_id, kind, requester_id, assigned_to, status, subject) VALUES ($1, 'mentorship', $2, $3, 'assigned', 'help')`, f.orgID, f.learner, ticketMentor)

	expect := func(name, orgID, userID string, want bool) {
		t.Helper()
		ok, err := f.svc.mayWatch(ctx, orgID, userID, f.sessionID)
		require.NoError(t, err)
		require.Equal(t, want, ok, name)
	}
	expect("instructor of the course", f.orgID, f.instructor, true)
	expect("mentor of a parent group", f.orgID, groupMentor, true)
	expect("mentor on an open ticket", f.orgID, ticketMentor, true)
	expect("member without a relationship", f.orgID, f.other, false)
	expect("other org, own org claim", otherOrg, outsider, false)
	expect("other org, learner's org claim", f.orgID, outsider, false)
	expect("the learner", f.orgID, f.learner, false)

	f.exec(t, `UPDATE conversations SET status = 'closed' WHERE assigned_to = $1`, ticketMentor)
	expect("closed ticket", f.orgID, ticketMentor, false)
	f.exec(t, `UPDATE org_members SET status = 'suspended' WHERE user_id = $1`, groupMentor)
	expect("suspended mentor", f.orgID, groupMentor, false)
	f.perms[f.instructor] = false
	expect("without the permission", f.orgID, f.instructor, false)

	_, err := f.svc.Request(ctx, f.orgID, f.other, f.sessionID)
	require.ErrorIs(t, err, ErrNotFound)
	page, err := f.svc.WatchableSessions(ctx, f.orgID, f.other, pagination.Params{Limit: 10})
	require.NoError(t, err)
	require.Empty(t, page.Items)
}

func TestShare_ConsentGatesEveryStep(t *testing.T) {
	f := newShareFixture(t)
	ctx := t.Context()
	mint := func(id string) error {
		_, err := f.svc.MintToken(ctx, f.orgID, f.instructor, id)
		return err
	}
	ask := func() Attachment {
		t.Helper()
		a, err := f.svc.Request(ctx, f.orgID, f.instructor, f.sessionID)
		require.NoError(t, err)
		return a
	}

	a := ask()
	require.Equal(t, a.ID, ask().ID, "asking twice keeps one request")
	require.ErrorIs(t, mint(a.ID), ErrAttachNotOpen, "pending request")
	_, err := f.svc.Decide(ctx, f.instructor, a.ID, "accept")
	require.ErrorIs(t, err, ErrAttachNotOpen, "a mentor cannot accept for the learner")
	_, err = f.svc.Decide(ctx, f.other, a.ID, "accept")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = f.svc.Decide(ctx, f.learner, a.ID, "grant")
	require.ErrorIs(t, err, ErrAttachNotOpen, "typing needs an accepted request first")

	_, err = f.svc.Decide(ctx, f.learner, a.ID, "decline")
	require.NoError(t, err)
	require.ErrorIs(t, mint(a.ID), ErrAttachNotOpen, "declined request")
	_, err = f.svc.Request(ctx, f.orgID, f.instructor, f.sessionID)
	require.ErrorIs(t, err, ErrAttachDeclined)
	f.exec(t, `UPDATE lab_attachments SET decided_at = now() - interval '1 hour'`)

	a = ask()
	f.exec(t, `UPDATE lab_attachments SET expires_at = now() - interval '1 second' WHERE id = $1`, a.ID)
	_, err = f.svc.Decide(ctx, f.learner, a.ID, "accept")
	require.ErrorIs(t, err, ErrAttachNotOpen, "expired request")
	require.ErrorIs(t, mint(a.ID), ErrAttachNotOpen, "expired request")
	require.NoError(t, f.svc.Sweep(ctx))

	a = ask()
	got, err := f.svc.Decide(ctx, f.learner, a.ID, "accept")
	require.NoError(t, err)
	require.False(t, got.CanWrite, "accepting only allows watching")
	require.NoError(t, mint(a.ID))
	got, err = f.svc.Decide(ctx, f.learner, a.ID, "grant")
	require.NoError(t, err)
	require.True(t, got.CanWrite)
	_, err = f.svc.Decide(ctx, f.learner, a.ID, "revoke")
	require.NoError(t, err)
	sharing, err := f.svc.Sharing(ctx, f.learner, f.sessionID)
	require.NoError(t, err)
	require.Len(t, sharing.Attachments, 1)
	_, err = f.svc.Sharing(ctx, f.instructor, f.sessionID)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = f.svc.Decide(ctx, f.learner, a.ID, "end")
	require.NoError(t, err)
	require.ErrorIs(t, mint(a.ID), ErrAttachNotOpen, "ended")

	a = ask()
	_, err = f.svc.Decide(ctx, f.learner, a.ID, "accept")
	require.NoError(t, err)
	f.perms[f.instructor] = false
	require.ErrorIs(t, mint(a.ID), ErrForbidden)
	require.NoError(t, f.svc.Sweep(ctx))
	require.ErrorIs(t, mint(a.ID), ErrAttachNotOpen, "losing access ends an accepted attachment")

	var actions []string
	require.NoError(t, f.pool.QueryRow(ctx,
		`SELECT array_agg(action ORDER BY id) FROM audit_logs WHERE target_type = 'lab_session' AND target_id = $1`, f.sessionID).Scan(&actions))
	require.Equal(t, []string{
		"lab.attach_requested", "lab.attach_declined",
		"lab.attach_requested", "lab.attach_request_expired",
		"lab.attach_requested", "lab.attach_accepted", "lab.attach_connected", "lab.attach_typing_granted", "lab.attach_typing_revoked", "lab.attach_ended",
		"lab.attach_requested", "lab.attach_accepted", "lab.attach_ended",
	}, actions)
}

func (f *shareFixture) record(t *testing.T, events int) string {
	t.Helper()
	ctx := t.Context()
	c, err := f.svc.SetRecording(ctx, f.learner, f.sessionID, true)
	require.NoError(t, err)
	require.True(t, c.On)
	live, err := labshare.LiveRecording(ctx, f.svc.rdb, f.sessionID)
	require.NoError(t, err)
	for i := range events {
		on, err := labshare.Append(ctx, f.svc.rdb, f.sessionID, *live, labshare.MaxRecordBytes,
			[][]byte{fmt.Appendf(nil, `[%d,"o","line","t1"]`, i*10)})
		require.NoError(t, err)
		require.True(t, on)
	}
	return *c.ID
}

func (f *shareFixture) finish(t *testing.T) {
	t.Helper()
	f.exec(t, `UPDATE lab_sessions SET status = 'expired', container_id = NULL WHERE id = $1`, f.sessionID)
	require.NoError(t, f.svc.Sweep(t.Context()))
	f.exec(t, `UPDATE lab_recordings SET ended_at = ended_at - interval '1 minute'`)
	require.NoError(t, f.svc.Sweep(t.Context()))
}

func TestRecording_OptInStoredOnExpiryAndPrivate(t *testing.T) {
	f := newShareFixture(t)
	ctx := t.Context()
	sharing, err := f.svc.Sharing(ctx, f.learner, f.sessionID)
	require.NoError(t, err)
	require.False(t, sharing.Recording.On, "recording is off until the learner turns it on")
	_, err = f.svc.SetRecording(ctx, f.instructor, f.sessionID, true)
	require.ErrorIs(t, err, ErrNotFound, "only the learner can record")

	id := f.record(t, 3)
	_, err = f.svc.Replay(ctx, f.orgID, f.learner, id)
	require.ErrorIs(t, err, ErrRecordingNotReady)
	f.finish(t)

	own, err := f.svc.Replay(ctx, f.orgID, f.learner, id)
	require.NoError(t, err)
	require.Len(t, own.Events, 3)
	require.EqualValues(t, 20, own.Recording.DurationMS)
	_, err = f.svc.Replay(ctx, f.orgID, f.instructor, id)
	require.NoError(t, err, "a mentor who may attach")
	_, err = f.svc.Replay(ctx, f.orgID, f.other, id)
	require.ErrorIs(t, err, ErrNotFound, "no relationship")
	require.ErrorIs(t, f.svc.DeleteRecording(ctx, f.instructor, id), ErrNotFound, "only the learner deletes")
	f.perms[f.instructor] = false
	_, err = f.svc.Replay(ctx, f.orgID, f.instructor, id)
	require.ErrorIs(t, err, ErrNotFound, "no permission")

	require.NoError(t, f.svc.DeleteRecording(ctx, f.learner, id))
	require.NoError(t, f.svc.Sweep(ctx))
	require.Empty(t, f.store)
}

func TestRecording_GoesWithItsSessionAndAfterRetention(t *testing.T) {
	for name, remove := range map[string]string{
		"session deleted": `DELETE FROM lab_sessions`,
		"30 days old":     `UPDATE lab_recordings SET created_at = now() - interval '31 days'`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newShareFixture(t)
			f.record(t, 1)
			f.finish(t)
			require.Len(t, f.store, 1)
			f.exec(t, remove)
			require.NoError(t, f.svc.Sweep(t.Context()))
			require.Empty(t, f.store)
			var left int
			require.NoError(t, f.pool.QueryRow(t.Context(),
				`SELECT (SELECT count(*) FROM lab_recordings) + (SELECT count(*) FROM lab_recording_tombstones)`).Scan(&left))
			require.Zero(t, left)
		})
	}
}

func TestRecording_StopsAtTheSizeCapAndWhenSwitchedOff(t *testing.T) {
	rdb := redistest.New(t)
	ctx := t.Context()
	const session, recording = "cap-session", "cap-recording"
	t.Cleanup(func() { _ = labshare.Forget(context.Background(), rdb, session, recording) })
	require.NoError(t, labshare.Forget(ctx, rdb, session, recording))
	start := func() labshare.Recording {
		require.NoError(t, labshare.StartRecording(ctx, rdb, session, recording, time.Now()))
		live, err := labshare.LiveRecording(ctx, rdb, session)
		require.NoError(t, err)
		return *live
	}
	stored := func() int {
		lines, err := labshare.Buffered(ctx, rdb, recording)
		require.NoError(t, err)
		return len(lines)
	}

	first := start()
	second := start()
	on, err := labshare.Append(ctx, rdb, session, first, 100, [][]byte{[]byte("0123456789")})
	require.NoError(t, err)
	require.False(t, on, "output buffered before a stop must not land in the next run")
	require.Zero(t, stored())

	event := make([]byte, 39)
	on, err = labshare.Append(ctx, rdb, session, second, 100, [][]byte{event, event, event})
	require.NoError(t, err)
	require.False(t, on, "the third event does not fit in 100 bytes")
	require.Equal(t, 2, stored())
	full, err := labshare.RecordingFull(ctx, rdb, recording)
	require.NoError(t, err)
	require.True(t, full)
	live, err := labshare.LiveRecording(ctx, rdb, session)
	require.NoError(t, err)
	require.Nil(t, live)
}
