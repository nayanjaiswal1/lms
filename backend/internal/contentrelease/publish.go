package contentrelease

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
)

// Attestation is the proof that a first-party bundle may be released.
//
//   - Result is the `mf verify --out` result for exactly the bundle's digest;
//     it must have passed. It proves every container lab of the bundle.
//   - BlocksVerified says CI's `coursegen blocks verify` stage succeeded. The
//     verifier skips recipe and code labs; those are covered by that stage, so a
//     result with such skips only attests the bundle together with
//     BlocksVerified. CI passes it only after the stage passed. A lab skipped
//     for any other reason is verified by nothing and is never attested.
//   - ServedImages, when set (CI always sets it), maps each lab environment to
//     the image id the lab registry serves: the result must have run on exactly
//     those images.
type Attestation struct {
	Result         *verify.Result
	BlocksVerified bool
	ServedImages   map[string]string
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
	}
	ran := false
	var needBlocks []string
	for _, l := range a.Result.Labs {
		switch {
		case l.Skipped == "":
			ran = true
		case l.SkipKind == verify.SkipRecipe || l.SkipKind == verify.SkipCode:
			needBlocks = append(needBlocks, l.Key)
		default:
			return fmt.Errorf("contentrelease.PublishFirstParty: lab %s was not verified (%s) and no other check covers it: %w", l.Key, l.Skipped, ErrNotVerified)
		}
	}
	if len(needBlocks) > 0 && !a.BlocksVerified {
		return fmt.Errorf("contentrelease.PublishFirstParty: labs %v are not covered by the verify result; pass the blocks-verified attestation once `coursegen blocks verify` passed: %w", needBlocks, ErrNotVerified)
	}
	if a.ServedImages == nil {
		return nil
	}
	if ran && len(a.Result.Images) == 0 {
		return fmt.Errorf("contentrelease.PublishFirstParty: verify result does not record the images its labs ran on: %w", ErrNotVerified)
	}
	for name, id := range a.Result.Images {
		if served := a.ServedImages[name]; served != id {
			return fmt.Errorf("contentrelease.PublishFirstParty: labs were verified on %s %s, but the platform serves %q: %w", name, id, served, ErrNotVerified)
		}
	}
	return nil
}

// PublishOptions tunes PublishFirstParty.
type PublishOptions struct {
	// DryRun runs everything but rolls back and uploads no blob.
	DryRun bool
	// Bootstrap lets a course that does not exist at all (an empty database)
	// start on release #1 through the normal activation, owned by the platform
	// org and authored by the platform author. A course that exists but is not
	// on a bundle is still refused: Backfill adopts it.
	Bootstrap bool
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
// owned by the platform org is refused, unless opts.Bootstrap and the course
// does not exist at all: it is then created by the activation itself (release
// #1, in-place lab versions like a backfilled course) and needs the platform
// org and platform author rows (backend/db/fixtures/platform-author.sql).
func (s *Service) PublishFirstParty(ctx context.Context, slug string, tree bundle.Tree, att Attestation, opts PublishOptions) (PublishResult, error) {
	var res PublishResult
	dry := opts.DryRun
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
	orgID, source := generator.PlatformOrgID, "bundle"
	bootstrap := false
	var active, activeDigest *string
	var activeSeq *int
	if err := s.pool.QueryRow(ctx, `SELECT c.org_id::text, c.source, c.active_release_id::text, r.digest, r.seq
		FROM courses c LEFT JOIN content_releases r ON r.id = c.active_release_id WHERE c.id = $1 AND c.slug = $2`, courseID, slug).Scan(&orgID, &source, &active, &activeDigest, &activeSeq); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: course: %w", err)
		}
		if !opts.Bootstrap {
			return res, ErrNotFound
		}
		bootstrap = true
	}
	if err := checkPlatformOrg(slug, orgID); err != nil {
		return res, err
	}
	if !bootstrap && (source != "bundle" || active == nil) {
		return res, fmt.Errorf("contentrelease.PublishFirstParty: course %s is not served from a bundle yet (mf backfill first): %w", slug, ErrInvalid)
	}
	if !bootstrap && activeDigest != nil && *activeDigest == b.Digest {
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
	creator := generator.PlatformAuthorID
	var act activation
	if bootstrap {
		// Re-checked under the lock: another publisher may have created it meanwhile.
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM courses WHERE id = $1)`, courseID).Scan(&exists); err != nil {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: course: %w", err)
		}
		if exists {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: course %s appeared during bootstrap; run again: %w", slug, ErrInvalid)
		}
		if err := checkPlatformPrerequisites(ctx, tx); err != nil {
			return res, err
		}
		// The course row must exist before its release (foreign key), and its real
		// columns come from the bundle: run the additive upsert once to create the
		// course; apply below repeats the same idempotent upsert.
		if act, err = s.render(orgID, creator, Release{CourseID: courseID, Seq: 1}, tree, b.Manifest); err != nil {
			return res, err
		}
		if _, err := tx.Exec(ctx, act.script); err != nil {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: create course %s: %w", slug, err)
		}
	} else {
		if err := tx.QueryRow(ctx, `SELECT creator_id::text, active_release_id::text FROM courses WHERE id = $1 AND org_id = $2 FOR NO KEY UPDATE`, courseID, orgID).Scan(&creator, &active); err != nil {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: course: %w", err)
		}
		if active == nil {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: course %s lost its active release: %w", slug, ErrInvalid)
		}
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
	case active != nil && rel.ID == *active:
		res.Release = rel
		return res, nil
	case rel.Status == "yanked":
		return res, fmt.Errorf("contentrelease.PublishFirstParty: release #%d of this digest was yanked: %w", rel.Seq, ErrInvalid)
	case rel.Status != "verified":
		if err := tx.QueryRow(ctx, `UPDATE content_releases SET status = 'verified' WHERE id = $1 RETURNING status`, rel.ID).Scan(&rel.Status); err != nil {
			return res, fmt.Errorf("contentrelease.PublishFirstParty: verify release: %w", err)
		}
	}

	if act, err = s.render(orgID, creator, rel, tree, b.Manifest); err != nil {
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

// checkPlatformPrerequisites refuses a bootstrap on a database that lacks the
// platform org or the platform author every first-party course references.
func checkPlatformPrerequisites(ctx context.Context, q querier) error {
	var ok bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM organizations WHERE id = $1) AND EXISTS (SELECT 1 FROM users WHERE id = $2)`,
		generator.PlatformOrgID, generator.PlatformAuthorID).Scan(&ok); err != nil {
		return fmt.Errorf("contentrelease.PublishFirstParty: platform prerequisites: %w", err)
	}
	if !ok {
		return fmt.Errorf("contentrelease.PublishFirstParty: platform org or platform author is missing (load backend/db/fixtures/platform-author.sql first): %w", ErrInvalid)
	}
	return nil
}
