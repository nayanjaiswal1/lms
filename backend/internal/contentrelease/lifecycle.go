package contentrelease

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/pagination"
)

// softDeleteRemoved hides modules of the course that the manifest no longer
// lists (deleted_at, rows and learner progress kept), unpublishes their labs,
// and restores modules that came back (re-publishing their labs).
func softDeleteRemoved(ctx context.Context, tx pgx.Tx, courseID string, m release.Manifest) error {
	live := []string{}
	for _, id := range moduleIDs(m) {
		live = append(live, id)
	}
	if _, err := tx.Exec(ctx, `
		WITH gone AS (
			UPDATE course_modules SET deleted_at = now()
			WHERE course_id = $1 AND deleted_at IS NULL AND NOT (id = ANY($2::uuid[]))
			RETURNING id)
		UPDATE lab_definitions SET is_published = false
		WHERE course_id = $1 AND is_published AND module_id IN (SELECT id FROM gone)`, courseID, live); err != nil {
		return fmt.Errorf("contentrelease.Activate: soft-delete removed modules: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		WITH back AS (
			UPDATE course_modules SET deleted_at = NULL
			WHERE course_id = $1 AND deleted_at IS NOT NULL AND id = ANY($2::uuid[])
			RETURNING id)
		UPDATE lab_definitions SET is_published = true
		WHERE course_id = $1 AND NOT is_published AND published_version_id IS NOT NULL AND module_id IN (SELECT id FROM back)`, courseID, live); err != nil {
		return fmt.Errorf("contentrelease.Activate: restore modules: %w", err)
	}
	return nil
}

// MarkVerified moves an org's draft release to verified once res is a passing
// result for exactly this release digest. It is idempotent for a release that
// is already verified.
func (s *Service) MarkVerified(ctx context.Context, orgID, releaseID string, res *verify.Result) error {
	// A tenant release is only released by a result produced under the tenant
	// rules (no skipped non-exempt lab, no recipe lab, every lab gradable).
	if res == nil || !res.Tenant || !res.Passed() {
		return ErrNotVerified
	}
	cur, err := s.get(ctx, orgID, releaseID)
	if err != nil {
		return err
	}
	if res.Digest != cur.Digest {
		return fmt.Errorf("contentrelease.MarkVerified: result is for %s, release is %s: %w", res.Digest, cur.Digest, ErrNotVerified)
	}
	if err := s.transition(ctx, orgID, releaseID, `status = 'verified'`, nil, []string{"draft"}, "verified"); err != nil {
		return err
	}
	return s.trackLatest(ctx, orgID, cur.CourseID)
}

// Yank withdraws a draft or verified release of the org; it is never served
// again. Yanking the course's active release re-materialises the latest other
// verified release in the same transaction; with none left the course is
// unpublished (active_release_id cleared, status draft), so it takes no new
// enrollments or lab sessions. Running sessions and existing enrollments keep
// their rows. Yanking a yanked release is a no-op.
func (s *Service) Yank(ctx context.Context, orgID, releaseID, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return fmt.Errorf("contentrelease.Yank: a reason is required: %w", ErrInvalid)
	}
	if len(reason) > MaxYankReasonBytes {
		return fmt.Errorf("contentrelease.Yank: reason is longer than %d bytes: %w", MaxYankReasonBytes, ErrInvalid)
	}
	if _, err := uuid.Parse(releaseID); err != nil {
		return ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("contentrelease.Yank: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var courseID string
	err = tx.QueryRow(ctx, `SELECT r.course_id::text FROM content_releases r JOIN courses c ON c.id = r.course_id
		WHERE r.id = $1 AND c.org_id = $2`, releaseID, orgID).Scan(&courseID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("contentrelease.Yank: %w", err)
	}
	if err := lockCourse(ctx, tx, courseID); err != nil {
		return err
	}
	var status string
	var active *string
	if err := tx.QueryRow(ctx, `SELECT r.status, c.active_release_id::text FROM content_releases r JOIN courses c ON c.id = r.course_id
		WHERE r.id = $1 AND c.org_id = $2 FOR UPDATE OF r`, releaseID, orgID).Scan(&status, &active); err != nil {
		return fmt.Errorf("contentrelease.Yank: %w", err)
	}
	if status == "yanked" {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE content_releases SET status = 'yanked', yank_reason = $2 WHERE id = $1`, releaseID, reason); err != nil {
		return fmt.Errorf("contentrelease.Yank: %w", err)
	}
	if active != nil && *active == releaseID {
		// ponytail: the replacement's blobs are downloaded while this tx and the course lock are held; yanking an active release is rare and rendering outside would race a concurrent yank of the replacement. Ceiling: very large bundles hold the lock for the download time.
		next, err := latestVerified(ctx, tx, orgID, courseID)
		switch {
		case errors.Is(err, ErrNoRelease):
			if _, err := tx.Exec(ctx, `UPDATE courses SET active_release_id = NULL, status = 'draft' WHERE id = $1 AND org_id = $2`, courseID, orgID); err != nil {
				return fmt.Errorf("contentrelease.Yank: unpublish course: %w", err)
			}
		case err != nil:
			return err
		default:
			a, err := s.prepare(ctx, orgID, next)
			if err != nil {
				return err
			}
			if err := a.apply(ctx, tx, orgID, nil); err != nil {
				return err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("contentrelease.Yank: commit: %w", err)
	}
	return nil
}

// MaxYankReasonBytes bounds a yank reason.
const MaxYankReasonBytes = 500

// ListReleases pages the org's releases newest first, optionally of one course.
func (s *Service) ListReleases(ctx context.Context, orgID, courseID string, p pagination.Params) (pagination.Page[Release], error) {
	where, args := ` WHERE c.org_id = $1`, []any{orgID}
	if courseID != "" {
		where += ` AND r.course_id = $2`
		args = append(args, courseID)
	}
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[Release]{
		Select:  selectRelease + where,
		Args:    args,
		TimeCol: "r.created_at",
		IDCol:   "r.id",
		Scan:    func(row pgx.Rows) (Release, error) { return scanRelease(row) },
		Key:     func(r Release) (time.Time, string) { return r.CreatedAt, r.ID },
	})
	if err != nil {
		return pagination.Page[Release]{}, fmt.Errorf("contentrelease.ListReleases: %w", err)
	}
	return page, nil
}

func (s *Service) get(ctx context.Context, orgID, releaseID string) (Release, error) {
	r, err := scanRelease(s.pool.QueryRow(ctx, selectRelease+` WHERE c.org_id = $1 AND r.id = $2`, orgID, releaseID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Release{}, ErrNotFound
	}
	if err != nil {
		return Release{}, fmt.Errorf("contentrelease.get: %w", err)
	}
	return r, nil
}

func (s *Service) transition(ctx context.Context, orgID, releaseID, set string, extra []any, from []string, to string) error {
	args := append([]any{orgID, releaseID}, extra...)
	args = append(args, from)
	tag, err := s.pool.Exec(ctx, fmt.Sprintf(`UPDATE content_releases r SET %s
		FROM courses c WHERE c.id = r.course_id AND c.org_id = $1 AND r.id = $2 AND r.status = ANY($%d::text[])`, set, len(args)), args...)
	if err != nil {
		return fmt.Errorf("contentrelease: transition to %s: %w", to, err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	cur, err := s.get(ctx, orgID, releaseID)
	if err != nil {
		return err
	}
	if cur.Status == to {
		return nil
	}
	return fmt.Errorf("contentrelease: %s -> %s: %w", cur.Status, to, ErrInvalidTransition)
}

// accessible: the org owns the course or it is a public, published one.
const accessible = `(c.org_id = $1 OR (c.is_public AND c.status = 'published'))`

// Pin makes orgID serve releaseID of courseID (a verified release of that
// course), or, with releaseID nil, track the latest verified release. When the
// org owns the course the chosen release is also materialised (Activate), in
// the same transaction as the pin.
func (s *Service) Pin(ctx context.Context, orgID, courseID string, releaseID *string) error {
	var owner string
	err := s.pool.QueryRow(ctx, `SELECT c.org_id::text FROM courses c WHERE c.id = $2 AND `+accessible, orgID, courseID).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("contentrelease.Pin: %w", err)
	}
	if owner == orgID {
		var target Release
		if releaseID != nil {
			if target, err = s.get(ctx, orgID, *releaseID); err != nil {
				return err
			}
			if target.CourseID != courseID {
				return ErrNotFound
			}
		} else if target, err = latestVerified(ctx, s.pool, orgID, courseID); err != nil && !errors.Is(err, ErrNoRelease) {
			return err
		}
		if target.ID != "" {
			return s.activate(ctx, orgID, target, &pinWrite{release: releaseID})
		}
	}
	if releaseID != nil {
		var status string
		err := s.pool.QueryRow(ctx, `SELECT r.status FROM content_releases r JOIN courses c ON c.id = r.course_id
			WHERE r.id = $3 AND c.id = $2 AND `+accessible, orgID, courseID, *releaseID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("contentrelease.Pin: %w", err)
		}
		if status != "verified" {
			return fmt.Errorf("contentrelease.Pin: release is %s: %w", status, ErrNotVerified)
		}
	}
	// Verified-only and same-course are re-enforced by 037's trigger and composite FK.
	if _, err := s.pool.Exec(ctx, `INSERT INTO org_course_pins (org_id, course_id, release_id) VALUES ($1, $2, $3)
		ON CONFLICT (org_id, course_id) DO UPDATE SET release_id = EXCLUDED.release_id`, orgID, courseID, releaseID); err != nil {
		return fmt.Errorf("contentrelease.Pin: %w", err)
	}
	return nil
}

// ResolveRelease returns the release orgID is served for courseID: its pinned
// release while that is still verified, otherwise the latest verified one.
// Draft and yanked releases are never returned.
func (s *Service) ResolveRelease(ctx context.Context, orgID, courseID string) (Release, error) {
	r, err := scanRelease(s.pool.QueryRow(ctx, selectRelease+`
		LEFT JOIN org_course_pins p ON p.org_id = $1 AND p.course_id = c.id
		WHERE c.id = $2 AND `+accessible+` AND r.status = 'verified'
		ORDER BY COALESCE(r.id = p.release_id, false) DESC, r.seq DESC LIMIT 1`, orgID, courseID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Release{}, ErrNoRelease
	}
	if err != nil {
		return Release{}, fmt.Errorf("contentrelease.ResolveRelease: %w", err)
	}
	return r, nil
}

// latestVerified is the highest-seq verified release of a course, ignoring pins.
func latestVerified(ctx context.Context, q querier, orgID, courseID string) (Release, error) {
	r, err := scanRelease(q.QueryRow(ctx, selectRelease+` WHERE c.id = $2 AND `+accessible+` AND r.status = 'verified' ORDER BY r.seq DESC LIMIT 1`, orgID, courseID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Release{}, ErrNoRelease
	}
	if err != nil {
		return Release{}, fmt.Errorf("contentrelease.latestVerified: %w", err)
	}
	return r, nil
}
