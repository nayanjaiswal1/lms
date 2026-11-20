// Package generator renders canonical course documents (backend/internal/contentpipeline/canonical,
// decoded from a content bundle) into idempotent SQL matching MindForge's courses/labs/assessment
// schema exactly — the render stage of the content pipeline: bundle -> canonical -> SQL -> DB.
package generator

import (
	"errors"
	"fmt"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

// PlatformOrgID is the first-party org that owns every platform course; the
// seeded MindForge dev IDs below are the defaults for Options (first-party output is
// loaded into a database seeded by backend/db/fixtures/dev_seed.sql or platform-author.sql).
// Tenant ingest always passes its own org/creator and never reaches these.
const (
	PlatformOrgID      = "00000000-0000-0000-0000-000000000001"
	PlatformAuthorID   = "00000000-0000-0000-0000-000000000012" // course creator_id / created_by (platform-author.sql, dev_seed.sql)
	seededStudentID    = "00000000-0000-0000-0000-000000000014" // student@sadhaklab.in, auto-enrolled
)

// Options parameterises Render. The zero value is the first-party fixture
// output (seeded org/instructor, auto-enrolled dev student, pruning of
// removed rows) and must stay byte-identical to the baseline.
type Options struct {
	OrgID     string // owning org; empty = seeded dev org
	CreatorID string // creator_id / created_by; empty = seeded instructor
	// IDNamespace is prepended to every stable key before canonical.ID, so a
	// tenant import derives ids from (org, key) and can never collide with, or
	// overwrite, first-party rows. Empty for first-party content.
	IDNamespace string
	// Additive output only upserts: no dev-student enrollment and no pruning
	// DELETEs (the ingest service soft-deletes removed rows itself).
	Additive bool
	// LabVersion > 0 emits lab_task_versions with that version number as
	// insert-only rows (ids derived from it), so a release never rewrites a
	// version running sessions pin; quiz output likewise cuts question versions
	// numbered by it (attempts pin theirs). 0 keeps the first-party in-place
	// version 1.
	LabVersion int
}

func (o Options) withDefaults() Options {
	if o.OrgID == "" {
		o.OrgID = PlatformOrgID
	}
	if o.CreatorID == "" {
		o.CreatorID = PlatformAuthorID
	}
	return o
}

// namespaceDocs returns copies of docs whose id_keys carry ns. Task and
// question keys are only ever used as suffixes of their parent's key, so
// prefixing the parent is enough.
func namespaceDocs(docs []*canonical.Document, ns string) []*canonical.Document {
	if ns == "" {
		return docs
	}
	out := make([]*canonical.Document, len(docs))
	for i, d := range docs {
		c := *d
		switch d.Kind {
		case canonical.KindLesson:
			l := *d.Lesson
			l.IDKey = ns + l.IDKey
			c.Lesson = &l
		case canonical.KindQuiz:
			q := *d.Quiz
			q.IDKey = ns + q.IDKey
			c.Quiz = &q
		case canonical.KindLab:
			l := *d.Lab
			l.IDKey = ns + l.IDKey
			c.Lab = &l
		}
		out[i] = &c
	}
	return out
}

// Version identifies the SQL rendering. Bump it whenever Render's output for
// the same canonical input changes; it is recorded in release manifests.
const Version = "1"

// ValidateSectionGroups checks that every document sharing a (course, section)
// pair — the same grouping Render uses to build one course_sections row per
// section (see sectionsBySlug in render.go) — declares the same
// section_group. Render itself just takes the first value it sees per
// section and ignores the rest (same as it already does for section_title),
// so a typo'd or half-updated section_group on one document would silently
// detach it from its siblings' group heading instead of erroring — this
// catches that at Load time instead.
func ValidateSectionGroups(docs []*canonical.Document) error {
	type key struct{ course, section string }
	seen := map[key]struct {
		group string
		path  string
	}{}
	var errs []error
	for _, doc := range docs {
		c := doc.Common()
		label := doc.Path
		if label == "" { // bundle documents have no source file
			label = c.IDKey
		}
		k := key{c.Course, c.Section}
		if first, ok := seen[k]; !ok {
			seen[k] = struct {
				group string
				path  string
			}{c.SectionGroup, label}
		} else if first.group != c.SectionGroup {
			errs = append(errs, fmt.Errorf(
				"%s: section_group %q disagrees with %q already set for section %q of course %q by %s",
				label, c.SectionGroup, first.group, c.Section, c.Course, first.path,
			))
		}
	}
	return errors.Join(errs...)
}
