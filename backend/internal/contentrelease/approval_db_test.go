package contentrelease_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/pagination"
)

func (e env) setApproval(t *testing.T, org, mode string) {
	t.Helper()
	_, err := e.pool.Exec(context.Background(), `INSERT INTO org_settings (org_id, content_approval) VALUES ($1, $2)
		ON CONFLICT (org_id) DO UPDATE SET content_approval = EXCLUDED.content_approval`, org, mode)
	require.NoError(t, err)
}

// verified returns a verified release of org A that was not auto-activated
// (approval is required, so MarkVerified's track-latest skips it).
func (e env) verified(t *testing.T, lessons map[string]string) contentrelease.Release {
	t.Helper()
	r := e.ingest(t, e.orgA, archive(t, lessons)).Release
	e.verifyRel(t, e.orgA, r)
	return r
}

func (e env) approve(t *testing.T, r contentrelease.Release, submitter, approver string) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, e.svc.Submit(ctx, e.orgA, r.ID, submitter))
	require.NoError(t, e.svc.Approve(ctx, e.orgA, r.ID, approver, "ok"))
}

// With approval required, an unapproved release is never served by activate,
// pin or track-latest; approving it (bound to its digest) serves it.
func TestUnapprovedReleaseIsNotServed(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r := h.verified(t, map[string]string{"a": "alpha"})

	require.Empty(t, h.activeRelease(t, r.CourseID), "track-latest skips an unapproved release")
	require.ErrorIs(t, h.svc.Activate(ctx, h.orgA, r.ID), contentrelease.ErrNotApproved)
	require.ErrorIs(t, h.svc.Pin(ctx, h.orgA, r.CourseID, &r.ID), contentrelease.ErrNotApproved)
	require.Empty(t, h.activeRelease(t, r.CourseID))

	h.approve(t, r, h.member, h.admin)
	require.Equal(t, r.ID, h.activeRelease(t, r.CourseID), "approval serves the latest release")
	require.NoError(t, h.svc.Pin(ctx, h.orgA, r.CourseID, &r.ID))
}

// A re-upload with new content is a new release with a new digest: the earlier
// approval does not carry over, the approved release keeps being served, and
// an approval row naming another digest cannot be stored.
func TestNewDigestNeedsItsOwnApproval(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r1 := h.verified(t, map[string]string{"a": "alpha"})
	h.approve(t, r1, h.member, h.admin)

	r2 := h.verified(t, map[string]string{"a": "alpha", "b": "beta"})
	require.NotEqual(t, r1.Digest, r2.Digest)
	require.Equal(t, r1.ID, h.activeRelease(t, r1.CourseID), "the unapproved re-upload is not served")
	require.ErrorIs(t, h.svc.Pin(ctx, h.orgA, r2.CourseID, &r2.ID), contentrelease.ErrNotApproved)

	_, err := h.pool.Exec(ctx, `INSERT INTO content_release_approvals (release_id, org_id, digest, state, submitted_by, decided_by, decided_at)
		VALUES ($1, $2, $3, 'approved', $4, $4, now())`, r2.ID, h.orgA, r1.Digest, h.admin)
	require.Error(t, err, "an approval must carry its release's digest")
	require.ErrorIs(t, h.svc.Pin(ctx, h.orgA, r2.CourseID, &r2.ID), contentrelease.ErrNotApproved)

	h.approve(t, r2, h.member, h.admin)
	require.Equal(t, r2.ID, h.activeRelease(t, r2.CourseID))
}

func TestApprovalOffServesUnapproved(t *testing.T) {
	h := setupHTTP(t)
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r := h.verified(t, map[string]string{"a": "alpha"})
	h.setApproval(t, h.orgA, contentrelease.ApprovalOff)
	require.NoError(t, h.svc.Pin(context.Background(), h.orgA, r.CourseID, &r.ID))
	require.Equal(t, r.ID, h.activeRelease(t, r.CourseID))
}

// Yank is never gated: an unapproved release can be yanked, and yanking the
// active release does not fall back to an unapproved one.
func TestYankIgnoresApproval(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r1 := h.verified(t, map[string]string{"a": "alpha"})
	h.approve(t, r1, h.member, h.admin)
	r2 := h.verified(t, map[string]string{"a": "alpha", "b": "beta"})

	require.NoError(t, h.svc.Yank(ctx, h.orgA, r1.ID, "bad"))
	require.Empty(t, h.activeRelease(t, r1.CourseID), "no approved replacement: the course is unpublished")
	require.NoError(t, h.svc.Yank(ctx, h.orgA, r2.ID, "bad"))
	require.Equal(t, "yanked", h.statusOf(t, r2.ID))
}

// The submitter cannot approve their own request unless they are the only approver.
func TestSelfApprovalOnlyForSoleApprover(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	var second string
	require.NoError(t, h.pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('second@mindforge.test', 's') RETURNING id`).Scan(&second))
	_, err := h.pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'admin', 'active')`, h.orgA, second)
	require.NoError(t, err)
	_, err = h.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id, org_id) SELECT $1, id, $2 FROM roles WHERE is_system AND name = 'tenant_admin'`, second, h.orgA)
	require.NoError(t, err)

	r := h.verified(t, map[string]string{"a": "alpha"})
	h.svc.WithNotifier(notifications.NewService(h.pool, nil))
	require.NoError(t, h.svc.Submit(ctx, h.orgA, r.ID, h.admin))
	var notified int
	require.NoError(t, h.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE entity_id = $1 AND user_id = $2`, r.ID, second).Scan(&notified))
	require.Equal(t, 1, notified, "the other approver is notified")
	require.ErrorIs(t, h.svc.Approve(ctx, h.orgA, r.ID, h.admin, ""), contentrelease.ErrSelfApproval)

	_, err = h.pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, second)
	require.NoError(t, err)
	require.NoError(t, h.svc.Approve(ctx, h.orgA, r.ID, h.admin, ""), "the sole approver may approve their own submission")
}

// Approvals are tenant-scoped and permission-gated at the HTTP boundary; every
// decision lands in the append-only audit trail.
func TestApprovalOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r := h.verified(t, map[string]string{"a": "alpha"})
	post := func(user, org, action, body string) int {
		return h.do(user, http.MethodPost, "/api/orgs/"+org+"/content/releases/"+r.ID+"/"+action, strings.NewReader(body), "application/json").Code
	}

	require.Equal(t, http.StatusForbidden, post(h.member, h.orgA, "submit", ""), "a member lacks content.import")
	require.Equal(t, http.StatusForbidden, post(h.member, h.orgA, "approve", ""), "a member lacks content.approve")
	require.Equal(t, http.StatusForbidden, post(h.otherAdmin, h.orgA, "approve", ""), "an outsider naming org A")
	require.Equal(t, http.StatusNoContent, post(h.admin, h.orgA, "submit", ""))
	require.Equal(t, http.StatusNotFound, post(h.otherAdmin, h.orgB, "approve", ""), "org B cannot reach org A's release by id")
	require.Equal(t, http.StatusNotFound, post(h.otherAdmin, h.orgB, "reject", `{"comment":"x"}`))

	rec := h.do(h.admin, http.MethodGet, "/api/orgs/"+h.orgA+"/content/approvals/pending", nil, "")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), r.ID)
	require.Equal(t, http.StatusForbidden, h.do(h.member, http.MethodGet, "/api/orgs/"+h.orgA+"/content/approvals/pending", nil, "").Code)

	require.Equal(t, http.StatusBadRequest, post(h.admin, h.orgA, "reject", `{"comment":" "}`), "a rejection needs a reason")
	require.Equal(t, http.StatusNoContent, post(h.admin, h.orgA, "reject", `{"comment":"typo in lesson a"}`))
	require.Equal(t, http.StatusConflict, post(h.admin, h.orgA, "approve", ""), "a rejected request is not pending")
	require.ErrorIs(t, h.svc.Pin(ctx, h.orgA, r.CourseID, &r.ID), contentrelease.ErrNotApproved)

	rec = h.do(h.admin, http.MethodGet, "/api/orgs/"+h.orgA+"/content/approvals/pending", nil, "")
	page := decode[pagination.Page[contentrelease.PendingApproval]](t, rec)
	require.NotNil(t, page.Items)
	require.Empty(t, page.Items)

	var events int
	require.NoError(t, h.pool.QueryRow(ctx, `SELECT count(*) FROM content_release_approval_events WHERE release_id = $1`, r.ID).Scan(&events))
	require.Equal(t, 2, events, "submit and reject are recorded")
	_, err := h.pool.Exec(ctx, `DELETE FROM content_release_approval_events WHERE release_id = $1`, r.ID)
	require.Error(t, err, "the audit trail is append-only")
}
