package aidraft

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mindforge/backend/internal/assessment"
)

const (
	KindQuestions = "questions"
	KindCoding    = "coding"
	KindOutline   = "outline"
	KindLab       = "lab"

	maxTitle     = 200
	maxText      = 20000
	maxQuestions = 20
	maxSections  = 20
	maxLessons   = 100
	maxTasks     = 15
	maxCases     = 30
)

var (
	difficulties = []string{"beginner", "intermediate", "advanced", "expert"}
	languages    = []string{"python", "javascript", "typescript", "go", "java", "cpp", "c", "rust", "ruby", "csharp"}
	taskKey      = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,59}$`)
)

type InvalidError struct{ Reason string }

func (e InvalidError) Error() string { return "aidraft: invalid content: " + e.Reason }

type mcq struct {
	Title       string                 `json:"title"`
	Prompt      string                 `json:"prompt"`
	Difficulty  string                 `json:"difficulty"`
	Multiple    bool                   `json:"multiple"`
	Options     []assessment.MCQOption `json:"options"`
	Explanation string                 `json:"explanation"`
	Tags        []string               `json:"tags"`
}

type questionSet struct {
	Questions []mcq `json:"questions"`
}

type codingCase struct {
	Stdin    string `json:"stdin"`
	Expected string `json:"expected"`
	Hidden   bool   `json:"hidden"`
}

type challenge struct {
	Title       string       `json:"title"`
	Prompt      string       `json:"prompt"`
	Difficulty  string       `json:"difficulty"`
	Language    string       `json:"language"`
	StarterCode string       `json:"starter_code"`
	Solution    string       `json:"solution"`
	TestCases   []codingCase `json:"test_cases"`
	Hints       []string     `json:"hints"`
	Tags        []string     `json:"tags"`
}

type outlineLesson struct {
	Title            string `json:"title"`
	Summary          string `json:"summary"`
	EstimatedMinutes int    `json:"estimated_minutes"`
}

type outlineSection struct {
	Title   string          `json:"title"`
	Lessons []outlineLesson `json:"lessons"`
}

type outline struct {
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Difficulty  string           `json:"difficulty"`
	Sections    []outlineSection `json:"sections"`
}

type labTask struct {
	Key                string `json:"key"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	Points             int    `json:"points"`
	Hint               string `json:"hint"`
	VerificationScript string `json:"verification_script"`
	SolutionScript     string `json:"solution_script"`
}

type lab struct {
	Title       string    `json:"title"`
	Difficulty  string    `json:"difficulty"`
	SetupScript string    `json:"setup_script"`
	Tasks       []labTask `json:"tasks"`
}

func bad(format string, args ...any) error { return InvalidError{fmt.Sprintf(format, args...)} }

func text(what, v string, limit int) error {
	if strings.TrimSpace(v) == "" {
		return bad("%s is empty", what)
	}
	if len(v) > limit {
		return bad("%s is too long", what)
	}
	return nil
}

func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func level(v string) error {
	if !slices.Contains(difficulties, v) {
		return bad("difficulty %q is unknown", v)
	}
	return nil
}

func (m mcq) check(n int) error {
	where := fmt.Sprintf("question %d", n)
	if err := firstErr(text(where+" title", m.Title, maxTitle), text(where, m.Prompt, maxText), level(m.Difficulty), text(where+" explanation", m.Explanation, maxText)); err != nil {
		return err
	}
	if len(m.Options) < 2 || len(m.Options) > 8 {
		return bad("%s needs 2 to 8 options", where)
	}
	correct, seen := 0, map[string]bool{}
	for _, o := range m.Options {
		key := strings.ToLower(strings.TrimSpace(o.Text))
		if key == "" || seen[key] {
			return bad("%s has an empty or repeated option", where)
		}
		seen[key] = true
		if o.IsCorrect {
			correct++
		}
	}
	if correct == 0 || (!m.Multiple && correct != 1) || correct == len(m.Options) {
		return bad("%s has the wrong number of correct options", where)
	}
	return nil
}

func (q questionSet) check() error {
	if len(q.Questions) == 0 || len(q.Questions) > maxQuestions {
		return bad("use 1 to %d questions", maxQuestions)
	}
	for i, m := range q.Questions {
		if err := m.check(i + 1); err != nil {
			return err
		}
	}
	return nil
}

func (c challenge) check() error {
	if err := firstErr(text("title", c.Title, maxTitle), text("problem", c.Prompt, maxText), level(c.Difficulty), text("solution", c.Solution, maxText)); err != nil {
		return err
	}
	if !slices.Contains(languages, c.Language) {
		return bad("language %q is not supported", c.Language)
	}
	if len(c.StarterCode) > maxText {
		return bad("starter code is too long")
	}
	if len(c.TestCases) < 2 || len(c.TestCases) > maxCases {
		return bad("use 2 to %d test cases", maxCases)
	}
	if !slices.ContainsFunc(c.TestCases, func(t codingCase) bool { return !t.Hidden }) {
		return bad("show at least one test case to learners")
	}
	return nil
}

func (o outline) check() error {
	if err := firstErr(text("title", o.Title, maxTitle), text("description", o.Description, maxText), level(o.Difficulty)); err != nil {
		return err
	}
	if len([]rune(strings.TrimSpace(o.Title))) < 3 {
		return bad("title is too short")
	}
	if len(o.Sections) == 0 || len(o.Sections) > maxSections {
		return bad("use 1 to %d sections", maxSections)
	}
	total, seen := 0, map[string]bool{}
	for i, s := range o.Sections {
		key := strings.ToLower(strings.TrimSpace(s.Title))
		if err := text(fmt.Sprintf("section %d title", i+1), s.Title, maxTitle); err != nil {
			return err
		}
		if seen[key] || len(s.Lessons) == 0 {
			return bad("section %d is empty or repeats a title", i+1)
		}
		seen[key] = true
		for _, l := range s.Lessons {
			if err := firstErr(text("lesson title", l.Title, maxTitle), text("lesson summary", l.Summary, maxText)); err != nil {
				return err
			}
			if l.EstimatedMinutes < 1 || l.EstimatedMinutes > 600 {
				return bad("lesson %q needs 1 to 600 minutes", l.Title)
			}
			total++
		}
	}
	if total > maxLessons {
		return bad("use at most %d lessons", maxLessons)
	}
	return nil
}

func (l lab) check() error {
	if err := firstErr(text("title", l.Title, maxTitle), level(l.Difficulty)); err != nil {
		return err
	}
	if len(l.SetupScript) > maxText {
		return bad("setup script is too long")
	}
	if len(l.Tasks) == 0 || len(l.Tasks) > maxTasks {
		return bad("use 1 to %d tasks", maxTasks)
	}
	seen := map[string]bool{}
	for i, t := range l.Tasks {
		where := fmt.Sprintf("task %d", i+1)
		if !taskKey.MatchString(t.Key) || seen[t.Key] {
			return bad("%s needs its own short key", where)
		}
		seen[t.Key] = true
		if err := firstErr(text(where+" title", t.Title, maxTitle), text(where+" text", t.Description, maxText),
			text(where+" check script", t.VerificationScript, maxText), text(where+" solution", t.SolutionScript, maxText)); err != nil {
			return err
		}
		if t.Points < 1 || t.Points > 100 {
			return bad("%s needs 1 to 100 points", where)
		}
	}
	return nil
}

func decode[T interface{ check() error }](raw []byte) (T, json.RawMessage, error) {
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, nil, bad("not the expected JSON shape")
	}
	if err := v.check(); err != nil {
		return v, nil, err
	}
	clean, err := json.Marshal(v)
	if err != nil {
		return v, nil, fmt.Errorf("aidraft: encode content: %w", err)
	}
	return v, clean, nil
}

func normalize(kind string, raw []byte) (json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	raw = bytes.TrimSuffix(bytes.TrimPrefix(bytes.TrimPrefix(raw, []byte("```json")), []byte("```")), []byte("```"))
	var clean json.RawMessage
	var err error
	switch kind {
	case KindQuestions:
		_, clean, err = decode[questionSet](raw)
	case KindCoding:
		_, clean, err = decode[challenge](raw)
	case KindOutline:
		_, clean, err = decode[outline](raw)
	case KindLab:
		_, clean, err = decode[lab](raw)
	default:
		err = bad("unknown kind")
	}
	return clean, err
}

func labBundle(l lab) ([]byte, error) {
	type task struct {
		StableKey   string `yaml:"stable_key"`
		Title       string `yaml:"title"`
		Points      int    `yaml:"points"`
		HintContext string `yaml:"hint_context,omitempty"`
	}
	manifest := struct {
		Title   string `yaml:"title"`
		LabType string `yaml:"lab_type"`
		Tasks   []task `yaml:"tasks"`
	}{l.Title, "terminal", nil}
	files := map[string]string{"setup.sh": l.SetupScript}
	for _, t := range l.Tasks {
		manifest.Tasks = append(manifest.Tasks, task{t.Key, t.Title, t.Points, t.Hint})
		files["tasks/"+t.Key+".md"] = t.Description
		files["grader/"+t.Key+".sh"] = t.VerificationScript
		files["solution/"+t.Key+".sh"] = t.SolutionScript
	}
	head, err := yaml.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("aidraft: lab manifest: %w", err)
	}
	files["lab.yaml"] = string(head)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		f, err := zw.Create(name)
		if err != nil {
			return nil, fmt.Errorf("aidraft: lab archive: %w", err)
		}
		if _, err := f.Write([]byte(strings.TrimRight(files[name], "\n") + "\n")); err != nil {
			return nil, fmt.Errorf("aidraft: lab archive file: %w", err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("aidraft: close lab archive: %w", err)
	}
	return buf.Bytes(), nil
}
