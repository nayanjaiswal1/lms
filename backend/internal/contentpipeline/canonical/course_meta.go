package canonical

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

var validDifficulties = map[string]bool{
	"beginner": true, "intermediate": true, "advanced": true, "expert": true,
}

type CourseMeta struct {
	SchemaVersion int      `yaml:"schema_version"`
	Slug          string   `yaml:"slug"`
	Title         string   `yaml:"title"`
	Description   string   `yaml:"description"`
	Difficulty    string   `yaml:"difficulty"`
	Tags          []string `yaml:"tags"`
	IsFree        *bool    `yaml:"is_free"`
	IsPublic      *bool    `yaml:"is_public"`
	CoverURL      string   `yaml:"cover_url"`

	EnforceSequential bool `yaml:"enforce_sequential"`

	Aliases []Alias `yaml:"aliases"`
}

type Alias struct {
	FromKey string `yaml:"from_key" json:"from_key"`
	ToKey   string `yaml:"to_key" json:"to_key"`
}

func ParseCourseMeta(raw []byte) (CourseMeta, error) {
	var meta CourseMeta
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&meta); err != nil && !errors.Is(err, io.EOF) {
		return CourseMeta{}, fmt.Errorf("parse course.yaml: %w", err)
	}
	if meta.Difficulty != "" && !validDifficulties[meta.Difficulty] {
		return CourseMeta{}, fmt.Errorf("invalid difficulty %q", meta.Difficulty)
	}
	if err := meta.checkText(); err != nil {
		return CourseMeta{}, err
	}
	return meta, nil
}

func (m CourseMeta) checkText() error {
	tc := textCheck{ctx: "course.yaml"}
	tc.line("slug", m.Slug)
	tc.line("title", m.Title)
	tc.body("description", m.Description)
	tc.line("difficulty", m.Difficulty)
	tc.lines("tags", m.Tags)
	tc.line("cover_url", m.CoverURL)
	for i, a := range m.Aliases {
		tc.line(fmt.Sprintf("aliases[%d] from_key", i), a.FromKey)
		tc.line(fmt.Sprintf("aliases[%d] to_key", i), a.ToKey)
	}
	return errors.Join(tc.errs...)
}
