package generator

import (
	"errors"
	"fmt"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

const (
	PlatformOrgID    = "00000000-0000-0000-0000-000000000001"
	PlatformAuthorID = "00000000-0000-0000-0000-000000000012"
	seededStudentID  = "00000000-0000-0000-0000-000000000014"
)

type Options struct {
	OrgID     string
	CreatorID string

	IDNamespace string

	Additive bool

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

const Version = "1"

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
		if label == "" {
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
