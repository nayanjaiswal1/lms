package contentrelease

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/baseline"
	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

// BackfillResult reports what Backfill did. Counts are the pre-backfill row
// counts of the tables the course owns (identical after, or Backfill aborts).
type BackfillResult struct {
	Release  Release
	Created  bool // this call inserted the release (false: reused, or already backfilled)
	Already  bool // course was already served from this release: nothing changed
	Counts   map[string]int64
	Enrolled int64 // enrollments pinned to the release
	Sessions int64 // lab sessions pinned to the release
}

// countQueries are the learner- and content-owned tables Backfill must leave
// untouched; each takes the course id as $1.
var countQueries = []struct{ name, sql string }{
	{"course_modules", `SELECT count(*) FROM course_modules WHERE course_id = $1`},
	{"module_progress", `SELECT count(*) FROM module_progress WHERE course_id = $1`},
	{"enrollments", `SELECT count(*) FROM enrollments WHERE course_id = $1`},
	{"certificates", `SELECT count(*) FROM certificates WHERE course_id = $1`},
	{"lab_definitions", `SELECT count(*) FROM lab_definitions WHERE course_id = $1`},
	{"lab_tasks", `SELECT count(*) FROM lab_tasks WHERE lab_id IN (SELECT id FROM lab_definitions WHERE course_id = $1)`},
	{"lab_task_versions", `SELECT count(*) FROM lab_task_versions WHERE lab_id IN (SELECT id FROM lab_definitions WHERE course_id = $1)`},
	{"lab_sessions", `SELECT count(*) FROM lab_sessions WHERE lab_id IN (SELECT id FROM lab_definitions WHERE course_id = $1)`},
	{"assessments", `SELECT count(*) FROM assessments WHERE id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1)`},
	{"assessment_questions", `SELECT count(*) FROM assessment_questions WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1)`},
	{"questions", `SELECT count(*) FROM questions WHERE id IN (SELECT question_id FROM assessment_questions WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1))`},
	{"attempt_answers", `SELECT count(*) FROM attempt_answers WHERE attempt_id IN (SELECT id FROM assessment_attempts WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1))`},
	// A hash, not a count: module_progress ids must be the very same rows.
	{"module_progress_ids", `SELECT coalesce(('x' || left(md5(string_agg(id::text, ',' ORDER BY id)), 15))::bit(60)::bigint, 0) FROM module_progress WHERE course_id = $1`},
}

func countRows(ctx context.Context, q querier, courseID string) (map[string]int64, error) {
	out := make(map[string]int64, len(countQueries))
	for _, c := range countQueries {
		var n int64
		if err := q.QueryRow(ctx, c.sql, courseID).Scan(&n); err != nil {
			return nil, fmt.Errorf("contentrelease.Backfill: count %s: %w", c.name, err)
		}
		out[c.name] = n
	}
	return out, nil
}

func diffCounts(before, after map[string]int64) error {
	var bad []string
	for _, c := range countQueries {
		if before[c.name] != after[c.name] {
			bad = append(bad, fmt.Sprintf("%s %d -> %d", c.name, before[c.name], after[c.name]))
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("row counts changed (%v)", bad)
	}
	return nil
}

// Backfill moves a legacy first-party course onto release #1 of its bundle
// without touching a single content or learner row. tree is the course's
// converted bundle built with NO id namespace, so every id equals the legacy id.
//
// In one transaction under the course lock it:
//  1. proves the DB already holds exactly what the bundle renders: the
//     additive upsert script is run in a savepoint and every row it targets
//     must exist, with identical content, and nothing may be added; the
//     savepoint is then rolled back (the content SQL is never applied);
//  2. stores the blobs, records the release as verified and its blob refs
//     (first-party content is verified by CI `coursegen blocks verify`; the
//     schema has no verified-by column, so status 'verified' is the record);
//  3. sets courses.source='bundle' and active_release_id, and pins existing
//     enrollments and lab sessions to the release. A session keeps its own
//     task_version_id, so running sessions are unchanged;
//  4. re-counts every owned table and aborts on any difference.
//
// Any mismatch rolls everything back. A course already served from this
// release is a no-op. Unbackfill reverses it (releases are kept).
func (s *Service) Backfill(ctx context.Context, slug string, tree bundle.Tree) (BackfillResult, error) {
	return s.backfill(ctx, slug, tree, false)
}

// BackfillDryRun runs every check and write of Backfill but rolls the
// transaction back and uploads no blob: nothing persists. The result describes
// what a real run would do.
func (s *Service) BackfillDryRun(ctx context.Context, slug string, tree bundle.Tree) (BackfillResult, error) {
	return s.backfill(ctx, slug, tree, true)
}

func (s *Service) backfill(ctx context.Context, slug string, tree bundle.Tree, dry bool) (BackfillResult, error) {
	b, err := release.Build(tree)
	if err != nil {
		return BackfillResult{}, fmt.Errorf("contentrelease.Backfill: %w: %w", ErrInvalid, err)
	}
	if b.Manifest.Course != slug || b.Manifest.IDNamespace != "" {
		return BackfillResult{}, fmt.Errorf("contentrelease.Backfill: bundle is course %q (namespace %q), want %q without namespace: %w", b.Manifest.Course, b.Manifest.IDNamespace, slug, ErrInvalid)
	}
	c, err := bundle.ToCanonical(tree)
	if err != nil {
		return BackfillResult{}, fmt.Errorf("contentrelease.Backfill: %w: %w", ErrInvalid, err)
	}
	courseID := canonical.ID(slug, "course")
	blobs := planBlobs(tree)
	var res BackfillResult

	// Cheap pre-check so a failed proof or a missing course never uploads blobs.
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM courses WHERE id = $1 AND slug = $2)`, courseID, slug).Scan(&exists); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: course: %w", err)
	}
	if !exists {
		return res, ErrNotFound
	}
	if !dry {
		if err := s.reserveBlobs(ctx, blobs); err != nil {
			return res, err
		}
		if err := s.putBlobs(ctx, blobs); err != nil {
			return res, err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockCourse(ctx, tx, courseID); err != nil {
		return res, err
	}

	var orgID, creator, source string
	var active *string
	if err := tx.QueryRow(ctx, `SELECT org_id::text, creator_id::text, source, active_release_id::text FROM courses WHERE id = $1 AND slug = $2 FOR UPDATE`,
		courseID, slug).Scan(&orgID, &creator, &source, &active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return res, ErrNotFound
		}
		return res, fmt.Errorf("contentrelease.Backfill: course: %w", err)
	}

	rel, err := scanRelease(tx.QueryRow(ctx, `SELECT id, course_id, seq, digest, status, created_at FROM content_releases WHERE course_id = $1 AND digest = $2`, courseID, b.Digest))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// inserted below, once the proof passed
	case err != nil:
		return res, fmt.Errorf("contentrelease.Backfill: release: %w", err)
	case rel.Status != "verified":
		return res, fmt.Errorf("contentrelease.Backfill: release is %s: %w", rel.Status, ErrNotVerified)
	case source == "bundle" && active != nil && *active == rel.ID:
		res.Release, res.Already = rel, true
		return res, nil
	}
	if source == "bundle" && active != nil {
		return res, fmt.Errorf("contentrelease.Backfill: course %s is already served from another release: %w", slug, ErrInvalid)
	}

	res.Counts, err = countRows(ctx, tx, courseID)
	if err != nil {
		return res, err
	}
	script, err := generator.Render(c.Docs, c.Meta, generator.Options{OrgID: orgID, CreatorID: creator, Additive: true})
	if err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: render: %w", err)
	}
	if err := proveUnchanged(ctx, tx, courseID, slug, script, res.Counts); err != nil {
		return res, err
	}

	if rel.ID == "" {
		rel, err = insertVerifiedRelease(ctx, tx, courseID, creator, b, blobs)
		if err != nil {
			return res, err
		}
		res.Created = true
	}
	if err := upsertTranslations(ctx, tx, translationsOf(c.I18n, "")); err != nil {
		return res, err
	}
	if _, err := tx.Exec(ctx, `UPDATE courses SET source = 'bundle', active_release_id = $2 WHERE id = $1`, courseID, rel.ID); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: mark course: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE enrollments SET release_id = $2 WHERE course_id = $1 AND release_id IS NULL`, courseID, rel.ID)
	if err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: pin enrollments: %w", err)
	}
	res.Enrolled = tag.RowsAffected()
	// Only release_id is written: task_version_id of a running session stays.
	tag, err = tx.Exec(ctx, `UPDATE lab_sessions s SET release_id = $2 FROM lab_definitions d
		WHERE d.id = s.lab_id AND d.course_id = $1 AND s.release_id IS NULL`, courseID, rel.ID)
	if err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: pin lab sessions: %w", err)
	}
	res.Sessions = tag.RowsAffected()

	after, err := countRows(ctx, tx, courseID)
	if err != nil {
		return res, err
	}
	if err := diffCounts(res.Counts, after); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: %s: %w", slug, err)
	}
	if dry {
		res.Release = rel
		return res, nil // deferred Rollback discards everything
	}
	if err := tx.Commit(ctx); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: commit: %w", err)
	}
	res.Release = rel
	return res, nil
}

// proveUnchanged runs the rendered additive script inside a savepoint and
// checks it is a no-op: every row it targets already exists, its content hash
// (updated_at aside, which the upserts bump) is unchanged, and no table of the
// course gained a row. The savepoint is always rolled back.
func proveUnchanged(ctx context.Context, tx pgx.Tx, courseID, slug, script string, before map[string]int64) error {
	rows, err := baseline.ExtractRows(slug, script)
	if err != nil {
		return fmt.Errorf("contentrelease.Backfill: baseline rows: %w", err)
	}
	ids := map[string][]string{}
	for _, r := range rows {
		ids[r.Entity] = append(ids[r.Entity], r.ID)
	}
	tables := make([]string, 0, len(ids))
	for t := range ids {
		tables = append(tables, t)
	}
	sort.Strings(tables)

	rowHash := func(q querier) (map[string]string, error) {
		out := map[string]string{}
		for _, t := range tables {
			var n int
			var h string
			sql := fmt.Sprintf(`SELECT count(*), coalesce(md5(string_agg(md5((to_jsonb(t) - 'updated_at')::text), '' ORDER BY t.id)), '') FROM %s t WHERE t.id = ANY($1::uuid[])`, pgx.Identifier{t}.Sanitize())
			if err := q.QueryRow(ctx, sql, ids[t]).Scan(&n, &h); err != nil {
				return nil, fmt.Errorf("contentrelease.Backfill: hash %s: %w", t, err)
			}
			if n != len(ids[t]) {
				return nil, fmt.Errorf("contentrelease.Backfill: %s has %d of the %d rows the bundle renders: %w", t, n, len(ids[t]), ErrInvalid)
			}
			out[t] = h
		}
		return out, nil
	}
	pre, err := rowHash(tx)
	if err != nil {
		return err
	}
	sp, err := tx.Begin(ctx) // savepoint
	if err != nil {
		return fmt.Errorf("contentrelease.Backfill: savepoint: %w", err)
	}
	defer func() { _ = sp.Rollback(ctx) }()
	if _, err := sp.Exec(ctx, script); err != nil {
		return fmt.Errorf("contentrelease.Backfill: dry-run render: %w", err)
	}
	post, err := rowHash(sp)
	if err != nil {
		return err
	}
	for _, t := range tables {
		if pre[t] != post[t] {
			return fmt.Errorf("contentrelease.Backfill: %s rows differ from the bundle (run the legacy seed first): %w", t, ErrInvalid)
		}
	}
	counts, err := countRows(ctx, sp, courseID)
	if err != nil {
		return err
	}
	if err := diffCounts(before, counts); err != nil {
		return fmt.Errorf("contentrelease.Backfill: bundle would change the course: %w: %w", err, ErrInvalid)
	}
	return nil
}

// Unbackfill reverses Backfill for a first-party course: it serves the legacy
// tables again (source='legacy', no active release) and clears the release pins
// of its enrollments and lab sessions. Releases and blobs are kept, so a later
// Backfill reuses them. A course that is not a bundle course is a no-op.
func (s *Service) Unbackfill(ctx context.Context, slug string) (enrollments, sessions int64, err error) {
	courseID := canonical.ID(slug, "course")
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockCourse(ctx, tx, courseID); err != nil {
		return 0, 0, err
	}
	tag, err := tx.Exec(ctx, `UPDATE courses SET source = 'legacy', active_release_id = NULL WHERE id = $1 AND slug = $2 AND source = 'bundle'`, courseID, slug)
	if err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: course: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return 0, 0, nil
	}
	tag, err = tx.Exec(ctx, `UPDATE enrollments SET release_id = NULL WHERE course_id = $1 AND release_id IS NOT NULL`, courseID)
	if err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: enrollments: %w", err)
	}
	enrollments = tag.RowsAffected()
	tag, err = tx.Exec(ctx, `UPDATE lab_sessions s SET release_id = NULL FROM lab_definitions d
		WHERE d.id = s.lab_id AND d.course_id = $1 AND s.release_id IS NOT NULL`, courseID)
	if err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: lab sessions: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: commit: %w", err)
	}
	return enrollments, tag.RowsAffected(), nil
}

// insertVerifiedRelease records b as a verified release of a first-party course
// with its blob refs. First-party content is verified by CI (`coursegen blocks
// verify`), not by the tenant verify queue; the schema has no verified-by
// column, so status 'verified' is the record. The row is inserted as draft and
// promoted so the guard trigger stamps verified_at.
func insertVerifiedRelease(ctx context.Context, tx pgx.Tx, courseID, creator string, b release.Bundle, blobs []blob) (Release, error) {
	manifestJSON, err := json.Marshal(b.Manifest)
	if err != nil {
		return Release{}, fmt.Errorf("contentrelease: manifest: %w", err)
	}
	rel, err := scanRelease(tx.QueryRow(ctx, `INSERT INTO content_releases (course_id, digest, manifest, created_by) VALUES ($1, $2, $3, $4)
		RETURNING id, course_id, seq, digest, status, created_at`, courseID, b.Digest, manifestJSON, creator))
	if err != nil {
		return Release{}, fmt.Errorf("contentrelease: insert release: %w", err)
	}
	if err := insertBlobs(ctx, tx, rel.ID, blobs); err != nil {
		return Release{}, err
	}
	if err := tx.QueryRow(ctx, `UPDATE content_releases SET status = 'verified' WHERE id = $1 RETURNING status`, rel.ID).Scan(&rel.Status); err != nil {
		return Release{}, fmt.Errorf("contentrelease: verify release: %w", err)
	}
	return rel, nil
}

// BackfillOrder is the M7 order in which first-party courses move onto
// bundles: smallest first, largest and labs-heaviest last. Defined once for the
// `mf backfill` CLI and its test.
var BackfillOrder = []string{
	"git", "docker", "linux", "sql-mastery", "advanced-python-interview",
	"java-mastery", "engineering-playbook", "production-debugging",
	"interview-prep-45", "fast-kubernetes", "100-days-of-devops",
}
