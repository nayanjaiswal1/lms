package contentrelease

import (
	"context"
	"errors"
	"fmt"
	"sort"
)

// DriftReport is the outcome of CheckDrift.
type DriftReport struct {
	Checked  int      // bundle courses compared
	Mismatch []string // one line per course whose live rows differ from its active release
}

// CheckDrift compares, read-only, every source='bundle' course's live rows with
// its active release: the same column-complete proof Backfill uses
// (proveEquals) plus module_translations. A hand edit, a missed seed overwrite
// or a half-applied release shows up as a Mismatch entry; an infrastructure
// failure (database, blob storage) is returned as an error.
func (s *Service) CheckDrift(ctx context.Context) (DriftReport, error) {
	rows, err := s.pool.Query(ctx, `SELECT c.id::text, c.slug, c.org_id::text, r.id::text, r.course_id::text, r.seq, r.digest, r.status, r.created_at
		FROM courses c JOIN content_releases r ON r.id = c.active_release_id
		WHERE c.source = 'bundle' ORDER BY c.slug, c.id`)
	if err != nil {
		return DriftReport{}, fmt.Errorf("contentrelease.CheckDrift: list: %w", err)
	}
	type target struct {
		courseID, slug, orgID string
		rel                   Release
	}
	var targets []target
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.courseID, &t.slug, &t.orgID, &t.rel.ID, &t.rel.CourseID, &t.rel.Seq, &t.rel.Digest, &t.rel.Status, &t.rel.CreatedAt); err != nil {
			rows.Close()
			return DriftReport{}, fmt.Errorf("contentrelease.CheckDrift: list: %w", err)
		}
		targets = append(targets, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return DriftReport{}, fmt.Errorf("contentrelease.CheckDrift: list: %w", err)
	}

	var rep DriftReport
	for _, t := range targets {
		rep.Checked++
		if err := s.checkCourseDrift(ctx, t.orgID, t.courseID, t.slug, t.rel); err != nil {
			if !errors.Is(err, ErrInvalid) {
				return rep, fmt.Errorf("%s: %w", t.slug, err)
			}
			rep.Mismatch = append(rep.Mismatch, fmt.Sprintf("%s (release #%d): %v", t.slug, t.rel.Seq, err))
		}
	}
	sort.Strings(rep.Mismatch)
	return rep, nil
}

func (s *Service) checkCourseDrift(ctx context.Context, orgID, courseID, slug string, rel Release) error {
	tree, m, err := s.loadBundle(ctx, orgID, rel)
	if err != nil {
		return err
	}
	// Backfill adopts a first-party course's legacy rows (in-place version 1,
	// LabVersion 0) as release #1; every later release cuts versions by seq.
	labVersion := rel.Seq
	if m.IDNamespace == "" && rel.Seq == 1 {
		labVersion = 0
	}
	a, err := s.render(ctx, orgID, rel, tree, m, labVersion)
	if err != nil {
		return err
	}
	// proveEquals stages the rendered rows in temp tables (CREATE TABLE AS is
	// refused in a READ ONLY transaction), so this is an ordinary transaction
	// that is never committed: no persistent row is ever written.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("contentrelease.CheckDrift: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := proveEquals(ctx, tx, courseID, slug, a.script); err != nil {
		return err
	}
	// Activation is additive, so translations beyond the bundle's are allowed;
	// a missing or different one is drift.
	missing, err := proveTranslations(ctx, tx, a.i18n)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("contentrelease.CheckDrift: %d module_translations of the bundle are missing: %s/%s: %w", len(missing), missing[0].locale, missing[0].moduleID, ErrInvalid)
	}
	return nil
}
