package contentrelease

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/baseline"
	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

const (
	backfillLockTimeout = "5s"
	backfillStmtTimeout = "120s"
)

// BackfillResult reports what Backfill did. Counts are the pre-backfill row
// counts of the tables the course owns; After may only be larger (learner
// traffic during the run), never smaller, or Backfill aborts.
type BackfillResult struct {
	Release  Release
	Created  bool             // this call inserted the release (false: reused, or already backfilled)
	Already  bool             // course was already served from this release: nothing changed
	Counts   map[string]int64 // before
	After    map[string]int64 // after (never smaller than Counts)
	Enrolled int64            // enrollments pinned to the release
	Sessions int64            // lab sessions pinned to the release
	Adopted  []string         // module_translations rows replaced by the bundle text (AdoptBundle only), as locale/moduleID
	Rewrote  string           // AdoptBundle only: the rows whose columns differed and were rewritten from the bundle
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
	{"coding_problems", `SELECT count(*) FROM coding_problems WHERE module_id IN (SELECT id FROM course_modules WHERE course_id = $1)`},
	{"coding_problem_submissions", `SELECT count(*) FROM coding_problem_submissions s JOIN coding_problems p ON p.id = s.problem_id JOIN course_modules cm ON cm.id = p.module_id WHERE cm.course_id = $1`},
	{"assessments", `SELECT count(*) FROM assessments WHERE id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1)`},
	{"assessment_questions", `SELECT count(*) FROM assessment_questions WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1)`},
	{"questions", `SELECT count(*) FROM questions WHERE id IN (SELECT question_id FROM assessment_questions WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1))`},
	{"attempt_answers", `SELECT count(*) FROM attempt_answers WHERE attempt_id IN (SELECT id FROM assessment_attempts WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1))`},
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

// checkNoShrink fails when any owned table lost rows. Growth is allowed:
// learners keep enrolling and progressing while Backfill runs.
func checkNoShrink(before, after map[string]int64) error {
	var bad []string
	for _, c := range countQueries {
		if after[c.name] < before[c.name] {
			bad = append(bad, fmt.Sprintf("%s %d -> %d", c.name, before[c.name], after[c.name]))
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("row counts shrank (%v)", bad)
	}
	return nil
}

// Backfill moves a legacy first-party course onto release #1 of its bundle
// without touching a single content or learner row. tree is the course's
// converted bundle built with NO id namespace, so every id equals the legacy id.
//
// In one transaction under the course lock (FOR NO KEY UPDATE, so enrollments
// keep flowing; lock and statement timeouts bound the wait) it:
//  1. proves the DB EQUALS the bundle (proveEquals): the course is owned by the
//     platform org, the live id sets of sections, modules, labs, lab tasks and
//     quiz questions are exactly the bundle's, no bundle row is soft-deleted,
//     and every column of every rendered INSERT matches the DB row. The
//     content SQL is never applied;
//  2. stores and verifies the blobs, records the release as verified and its
//     blob refs (first-party content is verified by CI `coursegen blocks
//     verify`; the schema has no verified-by column, so status 'verified' is
//     the record);
//  3. inserts bundle translations that are absent (existing ones must already
//     equal the bundle, else abort, unless AdoptBundle says the bundle wins) and sets courses.source='bundle' and
//     active_release_id;
//  4. re-counts every owned table (none may shrink; the pre-existing
//     module_progress ids must all remain) and, last, pins enrollments and lab
//     sessions that still have no release. A session keeps its own
//     task_version_id, so running sessions are unchanged.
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

	// Cheap pre-check so a missing or foreign course never uploads blobs.
	var orgID string
	if err := s.pool.QueryRow(ctx, `SELECT org_id::text FROM courses WHERE id = $1 AND slug = $2`, courseID, slug).Scan(&orgID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return res, ErrNotFound
		}
		return res, fmt.Errorf("contentrelease.Backfill: course: %w", err)
	}
	if err := checkPlatformOrg(slug, orgID); err != nil {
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
		return res, fmt.Errorf("contentrelease.Backfill: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '`+backfillLockTimeout+`'`); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: lock timeout: %w", err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = '`+backfillStmtTimeout+`'`); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: statement timeout: %w", err)
	}
	if err := lockCourse(ctx, tx, courseID); err != nil {
		return res, err
	}

	var creator, source string
	var active *string
	// NO KEY UPDATE: conflicts with other writers of the course row but not with
	// the FOR KEY SHARE every enrollment insert takes through its foreign key.
	if err := tx.QueryRow(ctx, `SELECT org_id::text, creator_id::text, source, active_release_id::text FROM courses WHERE id = $1 AND slug = $2 FOR NO KEY UPDATE`,
		courseID, slug).Scan(&orgID, &creator, &source, &active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return res, ErrNotFound
		}
		return res, fmt.Errorf("contentrelease.Backfill: course: %w", err)
	}
	if err := checkPlatformOrg(slug, orgID); err != nil {
		return res, err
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
	var progressIDs []string
	if err := tx.QueryRow(ctx, `SELECT coalesce(array_agg(id::text), '{}') FROM module_progress WHERE course_id = $1`, courseID).Scan(&progressIDs); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: progress ids: %w", err)
	}
	script, err := generator.Render(c.Docs, c.Meta, generator.Options{OrgID: orgID, CreatorID: creator, Additive: true})
	if err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: render: %w", err)
	}
	if err := proveEquals(ctx, tx, courseID, slug, script); err != nil {
		if !s.adoptBundle || !errors.Is(err, errColumnsDiffer) {
			return res, err
		}
		// The bundle wins over a stale legacy seed: rewrite the differing rows with the additive
		// render (an upsert Activate also uses), then prove again so extra or deleted rows still abort.
		res.Rewrote = err.Error()
		if _, err := tx.Exec(ctx, script); err != nil {
			return res, fmt.Errorf("contentrelease.Backfill: adopt bundle rows: %w", err)
		}
		if err := proveEquals(ctx, tx, courseID, slug, script); err != nil {
			return res, err
		}
	}
	missingTr, differTr, err := proveTranslations(ctx, tx, translationsOf(c.I18n, ""), s.adoptBundle)
	if err != nil {
		return res, err
	}

	if rel.ID == "" {
		rel, err = insertVerifiedRelease(ctx, tx, courseID, creator, b, blobs)
		if err != nil {
			return res, err
		}
		res.Created = true
	}
	for _, t := range differTr {
		if _, err := tx.Exec(ctx, `UPDATE module_translations SET content_body = $3, updated_at = now() WHERE module_id = $1 AND locale = $2`,
			t.moduleID, t.locale, t.body); err != nil {
			return res, fmt.Errorf("contentrelease.Backfill: adopt translation %s/%s: %w", t.locale, t.moduleID, err)
		}
		res.Adopted = append(res.Adopted, t.locale+"/"+t.moduleID)
	}
	for _, t := range missingTr {
		if _, err := tx.Exec(ctx, `INSERT INTO module_translations (module_id, locale, content_body) VALUES ($1,$2,$3) ON CONFLICT (module_id, locale) DO NOTHING`,
			t.moduleID, t.locale, t.body); err != nil {
			return res, fmt.Errorf("contentrelease.Backfill: translation %s/%s: %w", t.locale, t.moduleID, err)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE courses SET source = 'bundle', active_release_id = $2 WHERE id = $1`, courseID, rel.ID); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: mark course: %w", err)
	}

	res.After, err = countRows(ctx, tx, courseID)
	if err != nil {
		return res, err
	}
	if err := checkNoShrink(res.Counts, res.After); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: %s: %w", slug, err)
	}
	var kept int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM module_progress WHERE course_id = $1 AND id = ANY($2::uuid[])`, courseID, progressIDs).Scan(&kept); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: progress ids: %w", err)
	}
	if kept != len(progressIDs) {
		return res, fmt.Errorf("contentrelease.Backfill: %s: %d of %d module_progress rows disappeared", slug, len(progressIDs)-kept, len(progressIDs))
	}

	// Last, so rows inserted by traffic that slipped in during the run are pinned too.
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

	res.Release = rel
	if dry {
		return res, nil // deferred Rollback discards everything
	}
	if err := tx.Commit(ctx); err != nil {
		return res, fmt.Errorf("contentrelease.Backfill: commit: %w", err)
	}
	return res, nil
}

// checkPlatformOrg refuses a course that is not owned by the platform org:
// Backfill renders with first-party defaults and must never claim a tenant's course.
func checkPlatformOrg(slug, orgID string) error {
	if orgID != generator.PlatformOrgID {
		return fmt.Errorf("contentrelease.Backfill: course %s belongs to org %s, not the platform org: %w", slug, orgID, ErrInvalid)
	}
	return nil
}

// verifyBlobs reads every uploaded blob back and checks its size and sha256, so
// a release is never committed over a missing or truncated object.
func (s *Service) verifyBlobs(ctx context.Context, blobs []blob) error {
	for _, b := range blobs {
		got, err := s.store.Download(ctx, b.key)
		if err != nil {
			return fmt.Errorf("contentrelease.Backfill: verify blob %s: %w", b.digest, err)
		}
		sum := sha256.Sum256(got)
		if int64(len(got)) != b.size || blobDigest(hex.EncodeToString(sum[:])) != b.digest {
			return fmt.Errorf("contentrelease.Backfill: blob %s read back with the wrong size or digest", b.digest)
		}
	}
	return nil
}

// errColumnsDiffer marks proveEquals failures that are only differing column values (fixable by AdoptBundle).
var errColumnsDiffer = errors.New("column values differ")

// liveSets scope the rows the course owns right now, per table the bundle
// renders; $1 is the course id. Soft-deleted rows are not live.
var liveSets = []struct{ table, sql string }{
	{"course_sections", `SELECT id::text FROM course_sections t WHERE course_id = $1 AND to_jsonb(t)->>'deleted_at' IS NULL`},
	{"course_modules", `SELECT id::text FROM course_modules t WHERE course_id = $1 AND to_jsonb(t)->>'deleted_at' IS NULL`},
	{"lab_definitions", `SELECT id::text FROM lab_definitions t WHERE course_id = $1 AND to_jsonb(t)->>'deleted_at' IS NULL`},
	// A debug (recipe) lab's tasks are published by the platform lab import (`coursegen blocks import`), not by the
	// bundle, so a live course legitimately holds tasks the bundle does not render for them.
	{"lab_tasks", `SELECT id::text FROM lab_tasks WHERE lab_id IN (SELECT id FROM lab_definitions WHERE course_id = $1 AND lab_type <> 'debug')`},
	{"coding_problems", `SELECT id::text FROM coding_problems WHERE retired_at IS NULL AND module_id IN (SELECT id FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL)`},
	{"assessment_questions", `SELECT id::text FROM assessment_questions WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL)`},
	{"questions", `SELECT id::text FROM questions WHERE id IN (SELECT question_id FROM assessment_questions WHERE assessment_id IN (SELECT assessment_id FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL))`},
}

// lifecycleColumns are rendered as initial values only and then owned by the
// platform (publishing a lab sets them), so a live course legitimately differs.
// recipeLabColumns are the lab_definitions columns the platform lab import
// (labbuild publish) writes for a debug (recipe) lab, so they are not compared
// for one: the bundle never owns them.
var recipeLabColumns = map[string]bool{
	"lab_definitions.environment":  true,
	"lab_definitions.setup_script": true,
	"lab_definitions.preview_port": true,
	"lab_definitions.build_id":     true,
}

var lifecycleColumns = map[string]bool{
	"lab_definitions.is_published":         true,
	"lab_definitions.published_version_id": true,
}

// isRecipeLab reports whether a rendered row is a debug (recipe) lab_definitions row.
func isRecipeLab(t baseline.Tuple) bool {
	if t.Table != "lab_definitions" {
		return false
	}
	for i, c := range t.Columns {
		if c == "lab_type" {
			return strings.Trim(t.Values[i], "'") == "debug"
		}
	}
	return false
}

// tupleGroup is the rendered rows of one table that share one column list.
type tupleGroup struct {
	table string
	cols  []string // compared columns: every INSERT column except now()
	tuple []baseline.Tuple
}

// proveEquals proves the DB already holds exactly what the rendered additive
// script describes, without applying it:
//   - the course row and its modules are rendered at all;
//   - live id sets (liveSets) equal the bundle's: an extra DB row (say a module
//     an admin added) aborts with the ids listed;
//   - no rendered row is soft-deleted in the DB;
//   - every column of every rendered tuple equals the DB column. The tuples are
//     loaded into a constraint-free temp copy of the target's type (rolled back with the
//     savepoint), so values are compared as the database types them. A column
//     whose value is now(), or that is a lifecycle column, is skipped:
//     it is time or runtime state, not content.
func proveEquals(ctx context.Context, tx pgx.Tx, courseID, slug, script string) error {
	tuples, err := baseline.ExtractTuples(slug, script)
	if err != nil {
		return fmt.Errorf("contentrelease.Backfill: render rows: %w", err)
	}
	ids := map[string][]string{}
	groups := map[string]*tupleGroup{}
	var order []string
	for _, t := range tuples {
		ids[t.Table] = append(ids[t.Table], t.ID)
		var cols, vals []string
		recipe := isRecipeLab(t)
		for i, c := range t.Columns {
			if strings.EqualFold(t.Values[i], "now()") || lifecycleColumns[t.Table+"."+c] || (recipe && recipeLabColumns[t.Table+"."+c]) {
				continue
			}
			cols, vals = append(cols, c), append(vals, t.Values[i])
		}
		t.Columns, t.Values = cols, vals
		key := t.Table + "|" + strings.Join(cols, ",")
		g := groups[key]
		if g == nil {
			g = &tupleGroup{table: t.Table, cols: cols}
			groups[key] = g
			order = append(order, key)
		}
		g.tuple = append(g.tuple, t)
	}
	if !slices.Contains(ids["courses"], courseID) {
		return fmt.Errorf("contentrelease.Backfill: bundle renders no course row for %s: %w", slug, ErrInvalid)
	}
	if len(ids["course_modules"]) == 0 {
		return fmt.Errorf("contentrelease.Backfill: bundle renders no modules for %s: %w", slug, ErrInvalid)
	}

	for _, ls := range liveSets {
		rows, err := tx.Query(ctx, ls.sql, courseID)
		if err != nil {
			return fmt.Errorf("contentrelease.Backfill: live %s: %w", ls.table, err)
		}
		live, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("contentrelease.Backfill: live %s: %w", ls.table, err)
		}
		if extra := difference(live, ids[ls.table]); len(extra) > 0 {
			return fmt.Errorf("contentrelease.Backfill: %s has %d rows the bundle does not (add them to the bundle or remove them first): %s: %w", ls.table, len(extra), sample(extra), ErrInvalid)
		}
	}

	tables := make([]string, 0, len(ids))
	for t := range ids {
		tables = append(tables, t)
	}
	sort.Strings(tables)
	for _, t := range tables {
		rows, err := tx.Query(ctx, fmt.Sprintf(`SELECT id::text FROM %s t WHERE id = ANY($1::uuid[]) AND to_jsonb(t)->>'deleted_at' IS NOT NULL`, pgx.Identifier{t}.Sanitize()), ids[t])
		if err != nil {
			return fmt.Errorf("contentrelease.Backfill: deleted %s: %w", t, err)
		}
		gone, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("contentrelease.Backfill: deleted %s: %w", t, err)
		}
		if len(gone) > 0 {
			return fmt.Errorf("contentrelease.Backfill: %s has %d soft-deleted rows the bundle renders: %s: %w", t, len(gone), sample(gone), ErrInvalid)
		}
	}

	sp, err := tx.Begin(ctx) // savepoint: drops the temp tables
	if err != nil {
		return fmt.Errorf("contentrelease.Backfill: savepoint: %w", err)
	}
	defer func() { _ = sp.Rollback(ctx) }()
	made := map[string]bool{}
	for _, key := range order {
		g := groups[key]
		real, tmp := pgx.Identifier{g.table}.Sanitize(), pgx.Identifier{"_bf_" + g.table}.Sanitize()
		if !made[g.table] {
			if _, err := sp.Exec(ctx, fmt.Sprintf(`CREATE TEMP TABLE %s ON COMMIT DROP AS SELECT * FROM %s WITH NO DATA`, tmp, real)); err != nil {
				return fmt.Errorf("contentrelease.Backfill: temp %s: %w", g.table, err)
			}
			made[g.table] = true
		}
		quoted := make([]string, len(g.cols))
		diff := make([]string, len(g.cols))
		for i, c := range g.cols {
			qc := pgx.Identifier{c}.Sanitize()
			quoted[i] = qc
			diff[i] = fmt.Sprintf(`CASE WHEN t.%[1]s::text IS DISTINCT FROM r.%[1]s::text THEN '%[2]s' END`, qc, strings.ReplaceAll(c, "'", "''"))
		}
		gids := make([]string, 0, len(g.tuple))
		for _, t := range g.tuple {
			gids = append(gids, t.ID)
			if _, err := sp.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, tmp, strings.Join(quoted, ", "), strings.Join(t.Values, ", "))); err != nil {
				return fmt.Errorf("contentrelease.Backfill: load %s %s: %w", g.table, t.ID, err)
			}
		}
		rows, err := sp.Query(ctx, fmt.Sprintf(`SELECT t.id::text, r.id IS NULL, array_remove(ARRAY[%s]::text[], NULL)
			FROM %s t LEFT JOIN %s r ON r.id = t.id WHERE t.id = ANY($1::uuid[])
			AND (r.id IS NULL OR %s) ORDER BY t.id LIMIT 6`,
			strings.Join(diff, ", "), tmp, real, anyDiffers(g.cols)), gids)
		if err != nil {
			return fmt.Errorf("contentrelease.Backfill: compare %s: %w", g.table, err)
		}
		var bad []string
		for rows.Next() {
			var id string
			var missing bool
			var cols []string
			if err := rows.Scan(&id, &missing, &cols); err != nil {
				rows.Close()
				return fmt.Errorf("contentrelease.Backfill: compare %s: %w", g.table, err)
			}
			if missing {
				bad = append(bad, id+" missing")
			} else {
				bad = append(bad, id+" differs in "+strings.Join(cols, ","))
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("contentrelease.Backfill: compare %s: %w", g.table, err)
		}
		if len(bad) > 0 {
			return fmt.Errorf("contentrelease.Backfill: %s rows differ from the bundle (run the legacy seed first): %s: %w: %w", g.table, sample(bad), ErrInvalid, errColumnsDiffer)
		}
	}
	return nil
}

// anyDiffers is the SQL condition "some column of t differs from r".
func anyDiffers(cols []string) string {
	parts := make([]string, len(cols))
	for i, c := range cols {
		qc := pgx.Identifier{c}.Sanitize()
		parts[i] = fmt.Sprintf(`t.%[1]s::text IS DISTINCT FROM r.%[1]s::text`, qc)
	}
	return strings.Join(parts, " OR ")
}

// difference returns the members of a that are not in b, sorted.
func difference(a, b []string) []string {
	in := make(map[string]bool, len(b))
	for _, x := range b {
		in[x] = true
	}
	var out []string
	for _, x := range a {
		if !in[x] {
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

// sample renders at most five items for an error message.
func sample(items []string) string {
	if len(items) > 5 {
		return strings.Join(items[:5], ", ") + ", ..."
	}
	return strings.Join(items, ", ")
}

// proveTranslations checks the course's module_translations against the bundle
// and returns the ones to insert and, when adopt is set, the differing ones to
// replace. A row already present must equal the bundle; without adopt a
// different one is a hand edit Backfill must never overwrite, so it aborts.
func proveTranslations(ctx context.Context, tx pgx.Tx, want []translation, adopt bool) (missing, differing []translation, err error) {
	mods := make([]string, 0, len(want))
	for _, t := range want {
		mods = append(mods, t.moduleID)
	}
	rows, err := tx.Query(ctx, `SELECT module_id::text, locale, content_body FROM module_translations WHERE module_id = ANY($1::uuid[])`, mods)
	if err != nil {
		return nil, nil, fmt.Errorf("contentrelease.Backfill: translations: %w", err)
	}
	have := map[[2]string]string{}
	for rows.Next() {
		var m, l, body string
		if err := rows.Scan(&m, &l, &body); err != nil {
			rows.Close()
			return nil, nil, fmt.Errorf("contentrelease.Backfill: translations: %w", err)
		}
		have[[2]string{m, l}] = body
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("contentrelease.Backfill: translations: %w", err)
	}
	var differ []string
	for _, t := range want {
		body, ok := have[[2]string{t.moduleID, t.locale}]
		switch {
		case !ok:
			missing = append(missing, t)
		case body != t.body && adopt:
			differing = append(differing, t)
		case body != t.body:
			differ = append(differ, t.locale+"/"+t.moduleID)
		}
	}
	if len(differ) > 0 {
		sort.Strings(differ)
		return nil, nil, fmt.Errorf("contentrelease.Backfill: %d module_translations differ from the bundle (not overwritten): %s: %w", len(differ), sample(differ), ErrInvalid)
	}
	return missing, differing, nil
}

// IsLegacy reports whether the first-party course still serves from the legacy
// tables (it exists and has no bundle release yet), i.e. Backfill has work to do.
func (s *Service) IsLegacy(ctx context.Context, slug string) (bool, error) {
	var source string
	err := s.pool.QueryRow(ctx, `SELECT source FROM courses WHERE id = $1 AND slug = $2`, canonical.ID(slug, "course"), slug).Scan(&source)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("contentrelease.IsLegacy: %w", err)
	}
	return source == "legacy", nil
}

// Unbackfill reverses Backfill for a first-party course: it serves the legacy
// tables again (source='legacy', no active release) and clears the release pins
// of its enrollments and lab sessions. Releases and blobs are kept, so a later
// Backfill reuses them. A course that is not a bundle course is a no-op.
//
// It is exact only before release #2: once a later release exists, enrollments
// and sessions may be pinned to it and the legacy tables may no longer match,
// so Unbackfill refuses (ErrInvalid). Translations Backfill inserted equal the
// bundle's and are left in place: they are the content the legacy seed carries.
// dry runs every check and write, then rolls back.
func (s *Service) Unbackfill(ctx context.Context, slug string, dry bool) (enrollments, sessions int64, err error) {
	courseID := canonical.ID(slug, "course")
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '`+backfillLockTimeout+`'`); err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: lock timeout: %w", err)
	}
	if err := lockCourse(ctx, tx, courseID); err != nil {
		return 0, 0, err
	}
	var later int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM content_releases WHERE course_id = $1 AND seq > 1`, courseID).Scan(&later); err != nil {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: releases: %w", err)
	}
	if later > 0 {
		return 0, 0, fmt.Errorf("contentrelease.Unbackfill: %s has %d release(s) after #1, rollback is only exact before release #2: %w", slug, later, ErrInvalid)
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
	if dry {
		return enrollments, tag.RowsAffected(), nil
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
