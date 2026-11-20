package canonical

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const courseMetaFilename = "course.yaml"

var validDifficulties = map[string]bool{
	"beginner": true, "intermediate": true, "advanced": true, "expert": true,
}

// CourseMeta holds the course-level fields no canonical document carries —
// there is no "course" document kind, so title/description/difficulty/tags/
// pricing live in one course.yaml per course directory instead.
type CourseMeta struct {
	// SchemaVersion and Slug are set only by bundle course.yaml files; legacy
	// canonical course.yaml files omit both.
	SchemaVersion int      `yaml:"schema_version"`
	Slug          string   `yaml:"slug"`
	Title         string   `yaml:"title"`
	Description   string   `yaml:"description"`
	Difficulty    string   `yaml:"difficulty"` // beginner|intermediate|advanced|expert
	Tags          []string `yaml:"tags"`
	IsFree        *bool    `yaml:"is_free"`   // pointer: nil (unset) defaults to true, distinct from an explicit false
	IsPublic      *bool    `yaml:"is_public"` // pointer: nil (unset) defaults to false, distinct from an explicit true
	CoverURL      string   `yaml:"cover_url"`
	// EnforceSequential locks each module until every earlier required one is complete.
	EnforceSequential bool `yaml:"enforce_sequential"`
	// Aliases record renamed stable keys (from_key is the retired key, to_key
	// the entity that replaces it); read by release.Build, never by the generator.
	Aliases []Alias `yaml:"aliases"`
}

// Alias maps a retired stable_key to the entity that replaced it.
type Alias struct {
	FromKey string `yaml:"from_key" json:"from_key"`
	ToKey   string `yaml:"to_key" json:"to_key"`
}

// LoadCourseMeta reads <canonicalDir>/course.yaml. A missing file is not an
// error — it returns a zero-value CourseMeta so courses authored before
// course.yaml existed keep rendering with the generator's historical
// defaults (title-cased slug, "intermediate", etc.) unchanged.
func LoadCourseMeta(canonicalDir string) (CourseMeta, error) {
	path := filepath.Join(canonicalDir, courseMetaFilename)
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return CourseMeta{}, nil
	}
	if err != nil {
		return CourseMeta{}, fmt.Errorf("canonical.LoadCourseMeta: %s: %w", path, err)
	}

	meta, err := ParseCourseMeta(raw)
	if err != nil {
		return CourseMeta{}, fmt.Errorf("canonical.LoadCourseMeta: %s: %w", path, err)
	}
	return meta, nil
}

// ParseCourseMeta strictly parses course.yaml bytes (unknown keys and invalid
// difficulty fail).
func ParseCourseMeta(raw []byte) (CourseMeta, error) {
	var meta CourseMeta
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true) // a mistyped key (enforce_sequental) must fail, not silently drop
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

// checkText rejects control characters in every course-level field.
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
