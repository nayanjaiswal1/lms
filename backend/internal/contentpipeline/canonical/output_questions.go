package canonical

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	OutputQuestionsFile = "output-questions.yaml"

	maxOutputQuestions = 300
	minOutputOptions   = 2
	maxOutputOptions   = 6
)

var outputLanguages = map[string]bool{
	"javascript": true, "typescript": true, "python": true, "go": true, "java": true, "sql": true, "bash": true,
}

type OutputQuestion struct {
	IDKey       string   `yaml:"stable_key" json:"stable_key"`
	Topic       string   `yaml:"topic" json:"topic"`
	Language    string   `yaml:"language" json:"language"`
	Difficulty  string   `yaml:"difficulty" json:"difficulty"`
	Prompt      string   `yaml:"prompt" json:"prompt"`
	Code        string   `yaml:"code" json:"code"`
	Output      string   `yaml:"output" json:"output"`
	Options     []string `yaml:"options" json:"options"`
	Explanation string   `yaml:"explanation" json:"explanation"`
}

type outputQuestionsFile struct {
	Questions []OutputQuestion `yaml:"questions"`
}

func NormalizeOutput(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func ParseOutputQuestions(raw []byte) ([]OutputQuestion, error) {
	var f outputQuestionsFile
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse %s: %w", OutputQuestionsFile, err)
	}
	if err := validateOutputQuestions(f.Questions); err != nil {
		return nil, fmt.Errorf("%s: %w", OutputQuestionsFile, err)
	}
	return f.Questions, nil
}

func validateOutputQuestions(qs []OutputQuestion) error {
	if len(qs) == 0 {
		return errors.New("at least one question is required")
	}
	if len(qs) > maxOutputQuestions {
		return fmt.Errorf("at most %d questions, got %d", maxOutputQuestions, len(qs))
	}
	var errs []error
	seen := map[string]bool{}
	for i, q := range qs {
		ctx := fmt.Sprintf("question[%d] (stable_key=%q)", i, q.IDKey)
		tc := textCheck{ctx: ctx}
		tc.line("stable_key", q.IDKey)
		tc.line("topic", q.Topic)
		tc.line("language", q.Language)
		tc.line("difficulty", q.Difficulty)
		tc.line("prompt", q.Prompt)
		tc.body("code", q.Code)
		tc.body("output", q.Output)
		tc.body("explanation", q.Explanation)
		for _, o := range q.Options {
			tc.body("option", o)
		}
		errs = append(errs, tc.errs...)

		if q.IDKey == "" || seen[q.IDKey] {
			errs = append(errs, fmt.Errorf("%s: stable_key is empty or repeated", ctx))
		}
		seen[q.IDKey] = true
		if !outputLanguages[q.Language] {
			errs = append(errs, fmt.Errorf("%s: unsupported language %q", ctx, q.Language))
		}
		if !validDifficulties[q.Difficulty] {
			errs = append(errs, fmt.Errorf("%s: invalid difficulty %q", ctx, q.Difficulty))
		}
		if strings.TrimSpace(q.Topic) == "" || strings.TrimSpace(q.Prompt) == "" || strings.TrimSpace(q.Code) == "" || strings.TrimSpace(q.Explanation) == "" {
			errs = append(errs, fmt.Errorf("%s: topic, prompt, code and explanation are required", ctx))
		}
		if NormalizeOutput(q.Output) == "" {
			errs = append(errs, fmt.Errorf("%s: output is required", ctx))
		}
		if len(q.Options) < minOutputOptions || len(q.Options) > maxOutputOptions {
			errs = append(errs, fmt.Errorf("%s: want %d to %d options, got %d", ctx, minOutputOptions, maxOutputOptions, len(q.Options)))
		}
		matches := 0
		distinct := map[string]bool{}
		for _, o := range q.Options {
			n := NormalizeOutput(o)
			if n == NormalizeOutput(q.Output) {
				matches++
			}
			if distinct[n] {
				errs = append(errs, fmt.Errorf("%s: option %q is repeated", ctx, o))
			}
			distinct[n] = true
		}
		if matches != 1 {
			errs = append(errs, fmt.Errorf("%s: exactly one option must equal output, got %d", ctx, matches))
		}
	}
	return errors.Join(errs...)
}
