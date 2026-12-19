package contentrelease

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

func (s *Service) Activate(ctx context.Context, orgID, releaseID string) error {
	rel, err := s.get(ctx, orgID, releaseID)
	if err != nil {
		return err
	}
	return s.activate(ctx, orgID, rel, nil, false)
}

type pinWrite struct{ release *string }

func (s *Service) activate(ctx context.Context, orgID string, rel Release, pin *pinWrite, track bool) error {
	if rel.Status != "verified" {
		return fmt.Errorf("contentrelease.Activate: release is %s: %w", rel.Status, ErrNotVerified)
	}
	a, err := s.prepare(ctx, orgID, rel)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("contentrelease.Activate: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := a.apply(ctx, tx, orgID, pin, track); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("contentrelease.Activate: commit: %w", err)
	}
	return nil
}

type activation struct {
	rel    Release
	m      release.Manifest
	script string

	i18n []translation

	outputQuestions []canonical.OutputQuestion
	ns              string
}

type translation struct{ moduleID, locale, body string }

func (s *Service) prepare(ctx context.Context, orgID string, rel Release) (activation, error) {
	tree, m, err := s.loadBundle(ctx, orgID, rel)
	if err != nil {
		return activation{}, err
	}
	creator, err := s.courseCreator(ctx, orgID, rel.CourseID)
	if err != nil {
		return activation{}, err
	}
	return s.render(orgID, creator, rel, tree, m)
}

func (s *Service) courseCreator(ctx context.Context, orgID, courseID string) (string, error) {
	var creator string
	if err := s.pool.QueryRow(ctx, `SELECT creator_id FROM courses WHERE id = $1 AND org_id = $2`, courseID, orgID).Scan(&creator); err != nil {
		return "", fmt.Errorf("contentrelease.Activate: course: %w", err)
	}
	return creator, nil
}

func labVersion(m release.Manifest, seq int) int {
	if m.IDNamespace == "" && seq == 1 {
		return 0
	}
	return seq
}

func (s *Service) render(orgID, creator string, rel Release, tree bundle.Tree, m release.Manifest) (activation, error) {
	if err := checkImages(m); err != nil {
		return activation{}, fmt.Errorf("contentrelease.Activate: %w: %w", ErrInvalid, err)
	}
	c, err := bundle.ToCanonical(tree)
	if err != nil {
		return activation{}, fmt.Errorf("contentrelease.Activate: %w", err)
	}

	ns := m.IDNamespace
	if ns != Namespace(orgID) && !(ns == "" && orgID == generator.PlatformOrgID) {
		return activation{}, fmt.Errorf("contentrelease.Activate: manifest namespace %q does not belong to the org: %w", ns, ErrInvalid)
	}
	meta := c.Meta
	if ns != "" {
		meta.IsPublic = nil
	}
	script, err := generator.Render(c.Docs, meta, generator.Options{OrgID: orgID, CreatorID: creator, IDNamespace: ns, Additive: true, LabVersion: labVersion(m, rel.Seq)})
	if err != nil {
		return activation{}, fmt.Errorf("contentrelease.Activate: %w", err)
	}
	oqs, err := outputQuestionsOf(c.OutputQuestions)
	if err != nil {
		return activation{}, fmt.Errorf("contentrelease.Activate: %w: %w", ErrInvalid, err)
	}
	return activation{rel: rel, m: m, script: script, i18n: translationsOf(c.I18n, ns), outputQuestions: oqs, ns: ns}, nil
}

func translationsOf(i18n bundle.Tree, ns string) []translation {
	var tr []translation
	for p, b := range i18n {
		lang, rest, _ := strings.Cut(p, "/")
		tr = append(tr, translation{canonical.ID(ns+strings.TrimSuffix(rest, ".md"), "module"), lang, string(b)})
	}
	return tr
}

func (a activation) apply(ctx context.Context, tx pgx.Tx, orgID string, pin *pinWrite, track bool) error {
	rel := a.rel
	if err := lockCourse(ctx, tx, rel.CourseID); err != nil {
		return err
	}

	var status string
	var active *string
	if err := tx.QueryRow(ctx, `SELECT r.status, c.active_release_id::text FROM content_releases r JOIN courses c ON c.id = r.course_id
		WHERE r.id = $1 AND c.org_id = $2 FOR SHARE OF r`, rel.ID, orgID).Scan(&status, &active); err != nil {
		return fmt.Errorf("contentrelease.Activate: recheck: %w", err)
	}
	if status != "verified" {
		return fmt.Errorf("contentrelease.Activate: release is %s: %w", status, ErrNotVerified)
	}
	if track {
		if superseded, err := trackSuperseded(ctx, tx, orgID, rel); err != nil || superseded {
			return err
		}
	}
	if err := approvedOrNotRequired(ctx, tx, orgID, rel.ID); err != nil {
		return err
	}
	if active == nil || *active != rel.ID {
		if _, err := tx.Exec(ctx, a.script); err != nil {
			return fmt.Errorf("contentrelease.Activate: upsert course rows: %w", err)
		}

		for _, t := range a.i18n {
			if _, err := tx.Exec(ctx, `INSERT INTO module_translations (module_id, locale, content_body) VALUES ($1,$2,$3)
				ON CONFLICT (module_id, locale) DO UPDATE SET content_body = EXCLUDED.content_body, updated_at = now()`,
				t.moduleID, t.locale, t.body); err != nil {
				return fmt.Errorf("contentrelease.Activate: translation %s/%s: %w", t.locale, t.moduleID, err)
			}
		}
		if err := replaceOutputQuestions(ctx, tx, orgID, rel.CourseID, a.ns, a.outputQuestions); err != nil {
			return err
		}
		if err := followAliases(ctx, tx, rel.CourseID, a.m); err != nil {
			return err
		}
		if err := softDeleteRemoved(ctx, tx, rel.CourseID, a.m); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `UPDATE courses SET source = 'bundle', active_release_id = $3,
			status = CASE WHEN status = 'draft' AND active_release_id IS NULL THEN 'published' ELSE status END
			WHERE id = $1 AND org_id = $2`, rel.CourseID, orgID, rel.ID); err != nil {
			return fmt.Errorf("contentrelease.Activate: mark course: %w", err)
		}
	}
	if pin != nil {
		return writePin(ctx, tx, orgID, rel.CourseID, pin.release)
	}
	return nil
}

func writePin(ctx context.Context, q execer, orgID, courseID string, releaseID *string) error {
	if _, err := q.Exec(ctx, `INSERT INTO org_course_pins (org_id, course_id, release_id) VALUES ($1, $2, $3)
		ON CONFLICT (org_id, course_id) DO UPDATE SET release_id = EXCLUDED.release_id`, orgID, courseID, releaseID); err != nil {
		return fmt.Errorf("contentrelease: pin: %w", err)
	}
	return nil
}

func explicitPin(ctx context.Context, q querier, orgID, courseID string) (*string, error) {
	var pinned *string
	err := q.QueryRow(ctx, `SELECT p.release_id::text FROM org_course_pins p
		JOIN content_releases r ON r.id = p.release_id AND r.status = 'verified'
		WHERE p.org_id = $1 AND p.course_id = $2`, orgID, courseID).Scan(&pinned)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("contentrelease: read pin: %w", err)
	}
	return pinned, nil
}

func trackSuperseded(ctx context.Context, q querier, orgID string, rel Release) (bool, error) {
	pinned, err := explicitPin(ctx, q, orgID, rel.CourseID)
	if err != nil || pinned != nil {
		return true, err
	}
	latest, err := latestVerified(ctx, q, orgID, rel.CourseID)
	if errors.Is(err, ErrNoRelease) {
		return true, nil
	}
	return err != nil || latest.ID != rel.ID, err
}

func (s *Service) loadBundle(ctx context.Context, orgID string, rel Release) (bundle.Tree, release.Manifest, error) {
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT r.manifest FROM content_releases r JOIN courses c ON c.id = r.course_id WHERE r.id = $1 AND c.org_id = $2`, rel.ID, orgID).Scan(&raw); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, release.Manifest{}, ErrNotFound
		}
		return nil, release.Manifest{}, fmt.Errorf("contentrelease.Activate: manifest: %w", err)
	}
	var m release.Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, release.Manifest{}, fmt.Errorf("contentrelease.Activate: manifest: %w", err)
	}
	tree := bundle.Tree{}
	for _, f := range m.Files {
		b, err := s.store.Download(ctx, blobKey(f.SHA256))
		if err != nil {
			return nil, release.Manifest{}, fmt.Errorf("contentrelease.Activate: blob %s: %w", f.Path, err)
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != f.SHA256 || len(b) != f.Size {
			return nil, release.Manifest{}, fmt.Errorf("contentrelease.Activate: blob %s does not match the manifest", f.Path)
		}
		tree[f.Path] = b
	}
	built, err := release.Build(tree)
	if err != nil {
		return nil, release.Manifest{}, fmt.Errorf("contentrelease.Activate: %w", err)
	}
	if built.Digest != rel.Digest {
		return nil, release.Manifest{}, fmt.Errorf("contentrelease.Activate: bundle digest %s does not match release %s", built.Digest, rel.Digest)
	}
	return tree, m, nil
}

func (s *Service) trackLatest(ctx context.Context, orgID, courseID string) error {
	pinned, err := explicitPin(ctx, s.pool, orgID, courseID)
	if err != nil || pinned != nil {
		return err
	}
	latest, err := latestVerified(ctx, s.pool, orgID, courseID)
	if errors.Is(err, ErrNoRelease) {
		return nil
	}
	if err != nil {
		return err
	}
	var active *string
	if err := s.pool.QueryRow(ctx, `SELECT active_release_id::text FROM courses WHERE id = $1 AND org_id = $2`, courseID, orgID).Scan(&active); err != nil {
		return fmt.Errorf("contentrelease.trackLatest: %w", err)
	}
	if active != nil && *active == latest.ID {
		return nil
	}
	return s.activate(ctx, orgID, latest, nil, true)
}
