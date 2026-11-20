package contentrelease

import (
	"context"
	"fmt"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

// AddFirstPartyRelease stores tree and records it as the next verified release
// of its first-party course, as the future first-party publish step will; the
// course is not activated.
func (s *Service) AddFirstPartyRelease(ctx context.Context, tree bundle.Tree) (Release, error) {
	b, err := release.Build(tree)
	if err != nil {
		return Release{}, err
	}
	blobs := planBlobs(tree)
	if err := s.reserveBlobs(ctx, blobs); err != nil {
		return Release{}, err
	}
	if err := s.putBlobs(ctx, blobs); err != nil {
		return Release{}, err
	}
	courseID := canonical.ID(b.Manifest.Course, "course")
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Release{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var creator string
	if err := tx.QueryRow(ctx, `SELECT creator_id::text FROM courses WHERE id = $1`, courseID).Scan(&creator); err != nil {
		return Release{}, fmt.Errorf("course: %w", err)
	}
	rel, err := insertVerifiedRelease(ctx, tx, courseID, creator, b, blobs)
	if err != nil {
		return Release{}, err
	}
	return rel, tx.Commit(ctx)
}
