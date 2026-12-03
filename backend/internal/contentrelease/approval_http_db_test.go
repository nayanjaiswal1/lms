package contentrelease_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/pagination"
)

// The publish flow end to end over HTTP, with approval required.

func (h httpEnv) orgPath(org, suffix string) string { return "/api/orgs/" + org + "/content" + suffix }

// importRelease uploads the bundle as admin and returns the created release.
func (h httpEnv) importRelease(t *testing.T, lessons map[string]string) contentrelease.Release {
	t.Helper()
	body, ct := upload(t, archive(t, lessons).Archive)
	rec := h.do(h.admin, http.MethodPost, h.orgPath(h.orgA, "/imports"), body, ct)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	return decode[struct {
		Release contentrelease.Release `json:"release"`
	}](t, rec).Release
}

func (h httpEnv) pin(user, org, courseID string, releaseID *string) int {
	body := `{"release_id":null}`
	if releaseID != nil {
		body = `{"release_id":"` + *releaseID + `"}`
	}
	return h.do(user, http.MethodPut, h.orgPath(org, "/courses/"+courseID+"/pin"), strings.NewReader(body), "application/json").Code
}

func (h httpEnv) act(user, org, releaseID, action, body string) int {
	return h.do(user, http.MethodPost, h.orgPath(org, "/releases/"+releaseID+"/"+action), strings.NewReader(body), "application/json").Code
}

func (h httpEnv) pending(t *testing.T, user, org string) []contentrelease.PendingApproval {
	t.Helper()
	rec := h.do(user, http.MethodGet, h.orgPath(org, "/approvals/pending"), nil, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return decode[pagination.Page[contentrelease.PendingApproval]](t, rec).Items
}

func (h httpEnv) events(t *testing.T, releaseID string) []string {
	t.Helper()
	rows, err := h.pool.Query(context.Background(), `SELECT action || ':' || comment FROM content_release_approval_events WHERE release_id = $1 ORDER BY created_at`, releaseID)
	require.NoError(t, err)
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		require.NoError(t, rows.Scan(&s))
		out = append(out, s)
	}
	require.NoError(t, rows.Err())
	return out
}

// import -> verify -> submit -> approve by another admin -> pin; only then is
// the course served to a learner.
func TestPublishFlowOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	approver := h.addOrgUser(t, "cr-admin2", h.orgA, "admin", "tenant_admin")
	coursesSvc := courses.NewService(courses.NewRepo(h.pool), nil, nil, nil, nil, nil)

	r := h.importRelease(t, map[string]string{"a": "alpha"})
	h.verifyRel(t, h.orgA, r)
	_, err := coursesSvc.GetCourseTree(ctx, h.orgA, h.member, r.CourseID)
	require.ErrorIs(t, err, courses.ErrNotFound, "nothing is served before approval")

	require.Equal(t, http.StatusConflict, h.pin(h.admin, h.orgA, r.CourseID, &r.ID))
	require.Equal(t, http.StatusNoContent, h.act(h.admin, h.orgA, r.ID, "submit", ""))
	require.Equal(t, http.StatusNoContent, h.act(approver, h.orgA, r.ID, "approve", `{"comment":"lgtm"}`))
	require.Equal(t, http.StatusNoContent, h.pin(h.admin, h.orgA, r.CourseID, &r.ID))
	require.Equal(t, r.ID, h.activeRelease(t, r.CourseID))

	tree, err := coursesSvc.GetCourseTree(ctx, h.orgA, h.member, r.CourseID)
	require.NoError(t, err, "the approved release is served to a learner")
	require.NotEmpty(t, tree.Sections)
	require.ElementsMatch(t, []string{"submit:", "approve:lgtm"}, h.events(t, r.ID))
}

// Pin is refused with 409 for a release that was never submitted (the UI is
// not the gate), one still pending, and one rejected with a comment; the
// track-latest pin does not serve it either. Every decision is audited.
func TestUnapprovedReleaseCannotBePinnedOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r := h.importRelease(t, map[string]string{"a": "alpha"})
	h.verifyRel(t, h.orgA, r)

	require.Equal(t, http.StatusConflict, h.pin(h.admin, h.orgA, r.CourseID, &r.ID), "never submitted")
	require.Equal(t, http.StatusNoContent, h.act(h.admin, h.orgA, r.ID, "submit", ""))
	require.Equal(t, http.StatusConflict, h.pin(h.admin, h.orgA, r.CourseID, &r.ID), "pending")
	require.Equal(t, http.StatusNoContent, h.act(h.admin, h.orgA, r.ID, "reject", `{"comment":"typo in a"}`))
	require.Equal(t, http.StatusConflict, h.pin(h.admin, h.orgA, r.CourseID, &r.ID), "rejected")
	require.Equal(t, http.StatusNoContent, h.pin(h.admin, h.orgA, r.CourseID, nil))
	require.Empty(t, h.activeRelease(t, r.CourseID), "track-latest does not serve it either")
	require.ElementsMatch(t, []string{"submit:", "reject:typo in a"}, h.events(t, r.ID))
}

// A re-upload with new content is a new, unapproved release: the earlier
// approval does not carry, and the approved one keeps being served.
func TestReuploadAfterApprovalNeedsNewApprovalOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r1 := h.importRelease(t, map[string]string{"a": "alpha"})
	h.verifyRel(t, h.orgA, r1)
	h.approve(t, r1, h.member, h.admin)
	require.Equal(t, http.StatusNoContent, h.pin(h.admin, h.orgA, r1.CourseID, &r1.ID))

	r2 := h.importRelease(t, map[string]string{"a": "alpha", "b": "beta"})
	require.NotEqual(t, r1.Digest, r2.Digest)
	require.Equal(t, r1.CourseID, r2.CourseID)
	h.verifyRel(t, h.orgA, r2)
	require.Equal(t, http.StatusConflict, h.pin(h.admin, h.orgA, r2.CourseID, &r2.ID))
	require.Equal(t, r1.ID, h.activeRelease(t, r1.CourseID))
	require.Empty(t, h.pending(t, h.admin, h.orgA), "r2 was never submitted")
}

// Another org's admin cannot submit, pin, or list this org's work by id, and
// naming this org's path as an outsider is refused outright.
func TestApprovalFlowIsTenantScopedOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r := h.importRelease(t, map[string]string{"a": "alpha"})
	h.verifyRel(t, h.orgA, r)
	require.Equal(t, http.StatusNoContent, h.act(h.admin, h.orgA, r.ID, "submit", ""))

	require.Equal(t, http.StatusNotFound, h.act(h.otherAdmin, h.orgB, r.ID, "submit", ""))
	require.Equal(t, http.StatusNotFound, h.pin(h.otherAdmin, h.orgB, r.CourseID, &r.ID))
	require.Empty(t, h.pending(t, h.otherAdmin, h.orgB), "org A's pending request is not listed for org B")

	require.Equal(t, http.StatusForbidden, h.act(h.otherAdmin, h.orgA, r.ID, "submit", ""))
	require.Equal(t, http.StatusForbidden, h.act(h.otherAdmin, h.orgA, r.ID, "reject", `{"comment":"x"}`))
	require.Equal(t, http.StatusForbidden, h.pin(h.otherAdmin, h.orgA, r.CourseID, &r.ID))
	require.Equal(t, http.StatusForbidden, h.do(h.otherAdmin, http.MethodGet, h.orgPath(h.orgA, "/approvals/pending"), nil, "").Code)

	require.Len(t, h.pending(t, h.admin, h.orgA), 1, "the request is untouched")
	require.ElementsMatch(t, []string{"submit:"}, h.events(t, r.ID))
}

// content.import lets a user submit but not decide: approving needs its own
// content.approve code.
func TestImportPermissionDoesNotApproveOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	importer := h.addOrgUser(t, "cr-importer", h.orgA, "learner")
	var roleID string
	require.NoError(t, h.pool.QueryRow(ctx, `INSERT INTO roles (org_id, name) VALUES ($1, 'importer') RETURNING id`, h.orgA).Scan(&roleID))
	_, err := h.pool.Exec(ctx, `INSERT INTO role_permissions (role_id, permission_id) SELECT $1, id FROM permissions WHERE code IN ('content.import', 'content.read')`, roleID)
	require.NoError(t, err)
	_, err = h.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3)`, importer, roleID, h.orgA)
	require.NoError(t, err)

	r := h.importRelease(t, map[string]string{"a": "alpha"})
	h.verifyRel(t, h.orgA, r)
	require.Equal(t, http.StatusNoContent, h.act(importer, h.orgA, r.ID, "submit", ""))
	require.Equal(t, http.StatusForbidden, h.act(importer, h.orgA, r.ID, "approve", ""))
	require.Equal(t, http.StatusForbidden, h.act(importer, h.orgA, r.ID, "reject", `{"comment":"no"}`))
	require.Equal(t, http.StatusForbidden, h.do(importer, http.MethodGet, h.orgPath(h.orgA, "/approvals/pending"), nil, "").Code)
	require.Equal(t, http.StatusConflict, h.pin(importer, h.orgA, r.CourseID, &r.ID))
	require.ElementsMatch(t, []string{"submit:"}, h.events(t, r.ID))
}

// With approval off a verified release pins freely; turning approval on later
// blocks only releases pinned from then on, not the one already served.
func TestApprovalSettingFlipOnlyBlocksNewPinsOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	r1 := h.importRelease(t, map[string]string{"a": "alpha"})
	h.verifyRel(t, h.orgA, r1)
	require.Equal(t, http.StatusNoContent, h.pin(h.admin, h.orgA, r1.CourseID, &r1.ID), "approval off: no submit needed")
	require.Equal(t, r1.ID, h.activeRelease(t, r1.CourseID))

	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	require.Equal(t, r1.ID, h.activeRelease(t, r1.CourseID), "the flip does not unserve what is live")
	r2 := h.importRelease(t, map[string]string{"a": "alpha", "b": "beta"})
	h.verifyRel(t, h.orgA, r2)
	require.Equal(t, http.StatusConflict, h.pin(h.admin, h.orgA, r2.CourseID, &r2.ID))
	require.Equal(t, r1.ID, h.activeRelease(t, r1.CourseID))
}

// Yank is never gated: it works at once on a release that was never submitted
// and on one with a pending request, which then leaves the pending list.
func TestYankWorksOnUnapprovedAndPendingOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	h.setApproval(t, h.orgA, contentrelease.ApprovalRequired)
	r1 := h.importRelease(t, map[string]string{"a": "alpha"})
	h.verifyRel(t, h.orgA, r1)
	r2 := h.importRelease(t, map[string]string{"a": "alpha", "b": "beta"})
	h.verifyRel(t, h.orgA, r2)
	require.Equal(t, http.StatusNoContent, h.act(h.admin, h.orgA, r2.ID, "submit", ""))
	require.Len(t, h.pending(t, h.admin, h.orgA), 1)

	require.Equal(t, http.StatusNoContent, h.act(h.admin, h.orgA, r1.ID, "yank", `{"reason":"bad"}`))
	require.Equal(t, http.StatusNoContent, h.act(h.admin, h.orgA, r2.ID, "yank", `{"reason":"bad"}`))
	require.Equal(t, "yanked", h.statusOf(t, r1.ID))
	require.Equal(t, "yanked", h.statusOf(t, r2.ID))
	require.Empty(t, h.pending(t, h.admin, h.orgA), "a yanked release is no longer pending")
}
