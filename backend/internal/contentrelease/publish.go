package contentrelease

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
)

// Attestation is the proof that a first-party bundle may be released.
//
//   - Result is the `mf verify --out` result for exactly the bundle's digest;
//     it must have passed. It proves every container lab of the bundle.
//   - BlocksVerified says CI's `coursegen blocks verify` stage succeeded. The
//     verifier skips recipe and code labs (Result.Skipped); those are covered
//     by that stage, so a result with skipped labs only attests the bundle
//     together with BlocksVerified. CI passes it only after the stage passed.
type Attestation struct {
	Result         *verify.Result
	BlocksVerified bool
}

// check reports why a does not attest the bundle with this digest, or nil.
func (a Attestation) check(digest string) error {
	switch {
	case a.Result == nil:
		return fmt.Errorf("contentrelease.PublishFirstParty: no verify result supplied: %w", ErrNotVerified)
	case a.Result.Digest != digest:
		return fmt.Errorf("contentrelease.PublishFirstParty: verify result is for %s, bundle is %s: %w", a.Result.Digest, digest, ErrNotVerified)
	case !a.Result.Passed():
		return fmt.Errorf("contentrelease.PublishFirstParty: verify result for %s did not pass: %w", digest, ErrNotVerified)
	case len(a.Result.Skipped()) > 0 && !a.BlocksVerified:
		return fmt.Errorf("contentrelease.PublishFirstParty: labs %v are not covered by the verify result; pass the blocks-verified attestation once `coursegen blocks verify` passed: %w", a.Result.Skipped(), ErrNotVerified)
	}
	return nil
}

// PublishResult reports what PublishFirstParty did.
type PublishResult struct {
	Release Release
	Changed bool // a release was activated (false: the course already serves this digest)
	Created bool // the release row was inserted by this call
}

// PublishFirstParty releases a bundle of a backfilled first-party course: when
// the course's active release already has the bundle's digest it is a no-op;
// otherwise the bundle becomes the next release (verified only with a passing
// Attestation for this exact digest) and is activated in the same transaction
// under the course lock: additive upsert, per-release lab versions, removed
// modules soft-deleted, aliases followed. Enrollments and lab sessions keep
// their pinned release. A course not yet on a bundle (Backfill first) or not
// owned by the platform org is refused. dry runs everything, uploads no blob
// and rolls back.
func (s *Service) PublishFirstParty(ctx context.Context, slug string, tree bundle.Tree, att Attestation, dry bool) (PublishResult, error) {
	var res PublishResult
	b, err := release.Build(tree)
	if err != nil {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: %w: %w", ErrInvalid, err)
	}
	if b.Manifest.Course != slug || b.Manifest.IDNamespace != "" {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: bundle is course %q (namespace %q), want %q without namespace: %w", b.Manifest.Course, b.Manifest.IDNamespace, slug, ErrInvalid)
	}
	courseID := canonical.ID(slug, "course")
	blobs := planBlobs(tree)

	// Cheap pre-checks so a foreign, unbackfilled or unattested bundle uploads nothing.
	var orgID, source string
	var active, activeDigest *string
	var activeSeq *int
	if err := s.pool.QueryRow(ctx, `SELECT c.org_id::text, c.source, c.active_release_id::text, r.digest, r.seq
		FROM courses c LEFT JOIN content_releases r ON r.id = c.active_release_id WHERE c.id = $1 AND c.slug = $2`, courseID, slug).Scan(&orgID, &source, &active, &activeDigest, &activeSeq); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return res, ErrNotFound
		}
		return res, fmt.Errorf("contentrelease.PublishFirstParty: course: %w", err)
	}
	if err := checkPlatformOrg(slug, orgID); err != nil {
		return res, err
	}
	if source != "bundle" || active == nil {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: course %s is not served from a bundle yet (mf backfill first): %w", slug, ErrInvalid)
	}
	if activeDigest != nil && *activeDigest == b.Digest {
		res.Release = Release{ID: *active, CourseID: courseID, Seq: *activeSeq, Digest: b.Digest, Status: "verified"}
		return res, nil // already served: nothing to attest or change
	}
	if err := att.check(b.Digest); err != nil {
		return res, err
	}
	if !dry {
		if err := s.reserveBlobs(ctx, blobs); err != nil {
			return res, err
		}
		if err := s.putBlobs(ctx, blobs); err != nil {
			return res, err
		}
		if err := s.verifyBlobs(ctx, blobs); err != nil {
			return res, err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '`+backfillLockTimeout+`'`); err != nil {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: lock timeout: %w", err)
	}
	if err := lockCourse(ctx, tx, courseID); err != nil {
		return res, err
	}
	var creator string
	if err := tx.QueryRow(ctx, `SELECT creator_id::text, active_release_id::text FROM courses WHERE id = $1 AND org_id = $2 FOR NO KEY UPDATE`, courseID, orgID).Scan(&creator, &active); err != nil {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: course: %w", err)
	}
	if active == nil {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: course %s lost its active release: %w", slug, ErrInvalid)
	}

	rel, err := scanRelease(tx.QueryRow(ctx, `SELECT id, course_id, seq, digest, status, created_at FROM content_releases WHERE course_id = $1 AND digest = $2`, courseID, b.Digest))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		rel, err = insertVerifiedRelease(ctx, tx, courseID, creator, b, blobs)
		if err != nil {
			return res, err
		}
		res.Created = true
	case err != nil:
		return res, fmt.Errorf("contentrelease.PublishFirstParty: release: %w", err)
	case rel.ID == *active:
		res.Release = rel
		return res, nil
	case rel.Status == "yanked":
		return res, fmt.Errorf("contentrelease.PublishFirstParty: release #%d of this digest was yanked: %w", rel.Seq, ErrInvalid)
	case rel.Status != "verified":
		if err := tx.QueryRow(ctx, `UPDATE content_releases SET status = 'verified' WHERE id = $1 RETURNING status`, rel.ID).Scan(&rel.Status); err != nil {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: verify release: %w", err)
		}
	}

	act, err := s.render(ctx, orgID, rel, tree, b.Manifest, rel.Seq)
	if err != nil {
		return res, err
	}
	if err := act.apply(ctx, tx, orgID, nil, false); err != nil {
		return res, err
	}
	res.Release, res.Changed = rel, true
	if dry {
		return res, nil // deferred Rollback discards everything
	}
	if err := tx.Commit(ctx); err != nil {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: commit: %w", err)
	}
	return res, nil
}
