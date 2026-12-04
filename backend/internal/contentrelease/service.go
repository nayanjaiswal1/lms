package contentrelease

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/lint"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/labimages"
	"github.com/mindforge/backend/internal/storage"
)

const MaxArchiveBytes = 16 << 20

var (
	ErrTooLarge          = errors.New("contentrelease: archive exceeds the size limit")
	ErrNotFound          = errors.New("contentrelease: not found")
	ErrInvalidTransition = errors.New("contentrelease: invalid status transition")
	ErrNotVerified       = errors.New("contentrelease: verification did not pass")
	ErrNoRelease         = errors.New("contentrelease: no servable release")
	ErrSlugTaken         = errors.New("contentrelease: course slug is already taken")

	ErrInvalid = errors.New("contentrelease: invalid input")
)

type Release struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"course_id"`
	Seq       int       `json:"seq"`
	Digest    string    `json:"digest"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type IngestResult struct {
	Release Release
	Created bool
}

type Service struct {
	pool     *pgxpool.Pool
	store    storage.PrivateStore
	notifier Notifier

	adoptBundle bool
}

func New(pool *pgxpool.Pool, store storage.PrivateStore) *Service {
	return &Service{pool: pool, store: store}
}

func (s *Service) AdoptBundle() *Service {
	s.adoptBundle = true
	return s
}

func ReadCapped(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxArchiveBytes+1))
	if err != nil {
		return nil, fmt.Errorf("contentrelease.ReadCapped: %w", err)
	}
	if len(b) > MaxArchiveBytes {
		return nil, ErrTooLarge
	}
	return b, nil
}

func Namespace(orgID string) string { return orgID + "/" }

func blobDigest(sha string) string { return "sha256:" + sha }

func blobKey(sha string) string { return "content-blobs/" + sha }

const selectRelease = `SELECT r.id, r.course_id, r.seq, r.digest, r.status, r.created_at
	FROM content_releases r JOIN courses c ON c.id = r.course_id`

func scanRelease(row pgx.Row) (Release, error) {
	var r Release
	if err := row.Scan(&r.ID, &r.CourseID, &r.Seq, &r.Digest, &r.Status, &r.CreatedAt); err != nil {
		return Release{}, err
	}
	return r, nil
}

func (s *Service) FindByDigest(ctx context.Context, orgID, digest string) (Release, error) {
	return findByDigest(ctx, s.pool, orgID, digest)
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func findByDigest(ctx context.Context, q querier, orgID, digest string) (Release, error) {
	r, err := scanRelease(q.QueryRow(ctx, selectRelease+` WHERE c.org_id = $1 AND r.digest = $2 ORDER BY r.created_at LIMIT 1`, orgID, digest))
	if errors.Is(err, pgx.ErrNoRows) {
		return Release{}, ErrNotFound
	}
	if err != nil {
		return Release{}, fmt.Errorf("contentrelease.FindByDigest: %w", err)
	}
	return r, nil
}

func checkImages(m release.Manifest) error {
	if m.IDNamespace == "" {
		return nil
	}
	for _, l := range m.Labs {
		if l.Image != "" && !labimages.AllowedForTenant(l.Image) {
			return fmt.Errorf("lab %s: image %q is not a lab image available to tenant bundles", l.StableKey, l.Image)
		}
	}
	return nil
}

func checkTenantBundle(c bundle.Course, m release.Manifest) error {
	prefix := m.Course + "/"
	inCourse := func(key string) bool {
		parent, _, _ := strings.Cut(key, "#")
		return strings.HasPrefix(parent, prefix)
	}
	var errs []error

	badKey := func(key string) bool { return strings.Contains(key, ":") }
	for _, e := range m.Entities {
		if badKey(e.StableKey) {
			errs = append(errs, fmt.Errorf("%s %q must not contain %q", e.Kind, e.StableKey, ":"))
		}
		if e.Kind != "course" && !inCourse(e.StableKey) {
			errs = append(errs, fmt.Errorf("%s %q must start with %q", e.Kind, e.StableKey, prefix))
		}
	}
	for _, a := range m.Aliases {
		if badKey(a.FromKey) || badKey(a.ToKey) || !inCourse(a.FromKey) || !inCourse(a.ToKey) {
			errs = append(errs, fmt.Errorf("alias %q -> %q must stay under %q", a.FromKey, a.ToKey, prefix))
		}
	}
	for _, d := range c.Docs {
		var spec *canonical.LabSpec
		switch d.Kind {
		case canonical.KindLesson:
			spec = d.Lesson.Lab
		case canonical.KindLab:
			spec = &d.Lab.LabSpec
		}
		if spec != nil && (spec.Recipe != "" || spec.RecipeSpec != nil) {
			errs = append(errs, fmt.Errorf("%s: recipe labs are platform content and not allowed in tenant bundles", d.Common().IDKey))
		}
	}
	return errors.Join(errs...)
}

func (s *Service) Ingest(ctx context.Context, orgID, actorID string, archive []byte) (IngestResult, error) {
	if _, err := uuid.Parse(orgID); err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: invalid org id: %w", err)
	}
	if _, err := uuid.Parse(actorID); err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: invalid actor id: %w", err)
	}
	if len(archive) > MaxArchiveBytes {
		return IngestResult{}, ErrTooLarge
	}
	tree, err := release.ReadArchive(archive)
	if err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: %w: %w", ErrInvalid, err)
	}
	if fnd := lint.Check(tree, lint.Profile{Tenant: true}); len(fnd) > 0 {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: %w: bundle failed security lint:\n%s", ErrInvalid, lint.Summary(fnd, 5))
	}
	b, err := release.Build(tree)
	if err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: %w: %w", ErrInvalid, err)
	}
	c, err := bundle.ToCanonical(tree)
	if err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: %w: %w", ErrInvalid, err)
	}
	ns := Namespace(orgID)
	m := b.Manifest.WithNamespace(ns)
	if err := checkImages(m); err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: %w: %w", ErrInvalid, err)
	}
	if err := checkTenantBundle(c, m); err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: %w: %w", ErrInvalid, err)
	}
	manifestJSON, err := json.Marshal(m)
	if err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: manifest: %w", err)
	}
	slug := c.Meta.Slug
	courseID := canonical.ID(ns+m.Course, "course")

	if r, err := s.FindByDigest(ctx, orgID, b.Digest); err == nil {
		return IngestResult{Release: r}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return IngestResult{}, err
	}
	if err := checkSlug(ctx, s.pool, orgID, slug, courseID); err != nil {
		return IngestResult{}, err
	}

	blobs := planBlobs(tree)
	if err := s.reserveBlobs(ctx, blobs); err != nil {
		return IngestResult{}, err
	}
	if err := s.putBlobs(ctx, blobs); err != nil {
		return IngestResult{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockCourse(ctx, tx, courseID); err != nil {
		return IngestResult{}, err
	}
	if r, err := findByDigest(ctx, tx, orgID, b.Digest); err == nil {
		return IngestResult{Release: r}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return IngestResult{}, err
	}
	if err := checkSlug(ctx, tx, orgID, slug, courseID); err != nil {
		return IngestResult{}, err
	}

	title := c.Meta.Title
	if title == "" {
		title = slug
	}
	if _, err := tx.Exec(ctx, `INSERT INTO courses (id, org_id, creator_id, title, slug, description, difficulty, tags, status, is_free, is_public, estimated_hours, source)
		VALUES ($1, $2, $3, $4, $5, $6, 'intermediate', '{}', 'draft', true, false, 1.0, 'bundle')
		ON CONFLICT (id) DO NOTHING`, courseID, orgID, actorID, title, slug, "Imported course "+title); err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: course stub: %w", err)
	}

	rel, err := scanRelease(tx.QueryRow(ctx, `INSERT INTO content_releases (course_id, digest, manifest, created_by)
		VALUES ($1, $2, $3, $4) ON CONFLICT (course_id, digest) DO NOTHING
		RETURNING id, course_id, seq, digest, status, created_at`, courseID, b.Digest, manifestJSON, actorID))
	if errors.Is(err, pgx.ErrNoRows) {
		r, ferr := findByDigest(ctx, tx, orgID, b.Digest)
		return IngestResult{Release: r}, ferr
	}
	if err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: insert release: %w", err)
	}
	if err := insertBlobs(ctx, tx, rel.ID, blobs); err != nil {
		return IngestResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return IngestResult{}, fmt.Errorf("contentrelease.Ingest: commit: %w", err)
	}
	return IngestResult{Release: rel, Created: true}, nil
}

func lockCourse(ctx context.Context, q execer, courseID string) error {
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, courseID); err != nil {
		return fmt.Errorf("contentrelease: lock course: %w", err)
	}
	return nil
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func checkSlug(ctx context.Context, q querier, orgID, slug, courseID string) error {
	var taken bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM courses c WHERE c.slug = $2 AND NOT (c.id = $3 AND c.org_id = $1 AND c.source = 'bundle')
		AND (c.org_id = $1 OR (c.is_public AND c.status = 'published')))`, orgID, slug, courseID).Scan(&taken); err != nil {
		return fmt.Errorf("contentrelease.Ingest: slug check: %w", err)
	}
	if taken {
		return ErrSlugTaken
	}
	return nil
}

type blob struct {
	digest  string
	size    int64
	key     string
	content []byte
}

func planBlobs(t bundle.Tree) []blob {
	seen := map[string]bool{}
	var out []blob
	for _, content := range t {
		sum := sha256.Sum256(content)
		sha := hex.EncodeToString(sum[:])
		if seen[sha] {
			continue
		}
		seen[sha] = true
		out = append(out, blob{digest: blobDigest(sha), size: int64(len(content)), key: blobKey(sha), content: content})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].digest < out[j].digest })
	return out
}

func (s *Service) reserveBlobs(ctx context.Context, blobs []blob) error {
	digests, sizes, keys := blobColumns(blobs)
	if _, err := s.pool.Exec(ctx, upsertBlobsSQL, digests, sizes, keys); err != nil {
		return fmt.Errorf("contentrelease.Ingest: reserve blobs: %w", err)
	}
	return nil
}

func (s *Service) putBlobs(ctx context.Context, blobs []blob) error {
	for _, b := range blobs {
		if err := s.store.Upload(ctx, b.key, "application/octet-stream", bytes.NewReader(b.content), b.size); err != nil {
			return fmt.Errorf("contentrelease.Ingest: store blob: %w", err)
		}
	}
	return nil
}

const upsertBlobsSQL = `INSERT INTO content_blobs (digest, size, storage_key, last_pinned_at)
	SELECT d, s, k, now() FROM unnest($1::text[], $2::bigint[], $3::text[]) AS x(d, s, k)
	ORDER BY d
	ON CONFLICT (digest) DO UPDATE SET last_pinned_at = now(), gc_marked_at = NULL`

func blobColumns(blobs []blob) (digests []string, sizes []int64, keys []string) {
	digests, sizes, keys = make([]string, len(blobs)), make([]int64, len(blobs)), make([]string, len(blobs))
	for i, b := range blobs {
		digests[i], sizes[i], keys[i] = b.digest, b.size, b.key
	}
	return
}

func insertBlobs(ctx context.Context, tx pgx.Tx, releaseID string, blobs []blob) error {
	digests, sizes, keys := blobColumns(blobs)
	if _, err := tx.Exec(ctx, upsertBlobsSQL, digests, sizes, keys); err != nil {
		return fmt.Errorf("contentrelease.Ingest: blobs: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO content_blob_refs (release_id, digest) SELECT $1, d FROM unnest($2::text[]) AS x(d) ORDER BY d ON CONFLICT DO NOTHING`, releaseID, digests); err != nil {
		return fmt.Errorf("contentrelease.Ingest: blob refs: %w", err)
	}
	return nil
}

func moduleIDs(m release.Manifest) map[string]string {
	ids := map[string]string{}
	for _, e := range m.Entities {
		if e.Kind == "module" {
			ids[e.StableKey] = e.ID
		}
	}
	return ids
}

func followAliases(ctx context.Context, tx pgx.Tx, courseID string, m release.Manifest) error {
	mods := moduleIDs(m)
	for _, a := range m.Aliases {
		to, ok := mods[a.ToKey]
		if !ok {
			continue
		}
		from := canonical.ID(m.IDNamespace+a.FromKey, "module")
		if from == to {
			continue
		}
		stmts := []string{
			`UPDATE module_progress t SET module_id = $2, updated_at = now() WHERE t.module_id = $1 AND t.course_id = $3
				AND NOT EXISTS (SELECT 1 FROM module_progress x WHERE x.user_id = t.user_id AND x.module_id = $2)`,
			`UPDATE system_design_attempts t SET module_id = $2 WHERE t.module_id = $1
				AND NOT EXISTS (SELECT 1 FROM system_design_attempts x WHERE x.user_id = t.user_id AND x.module_id = $2)`,
			`UPDATE system_design_chat_messages t SET module_id = $2 WHERE t.module_id = $1
				AND NOT EXISTS (SELECT 1 FROM system_design_chat_messages x WHERE x.user_id = t.user_id AND x.module_id = $2)`,
			`UPDATE revision_plan_topics SET module_id = $2 WHERE module_id = $1`,
			`UPDATE lab_sessions SET module_id = $2 WHERE module_id = $1`,
		}
		for _, q := range stmts {
			guarded := q + ` AND EXISTS (SELECT 1 FROM course_modules cm WHERE cm.id = $1 AND cm.course_id = $3)`
			if _, err := tx.Exec(ctx, guarded, from, to, courseID); err != nil {
				return fmt.Errorf("contentrelease.Activate: follow alias %s -> %s: %w", a.FromKey, a.ToKey, err)
			}
		}
	}
	return nil
}
