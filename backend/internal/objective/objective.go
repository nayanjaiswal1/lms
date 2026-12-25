package objective

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	FillBlank = "fill_blank"
	CodeOrder = "code_order"

	maxBlanks      = 20
	maxOrderBlocks = 40
)

var blankMarker = regexp.MustCompile(`_{3,}`)

type Blank struct {
	Answers       []string `json:"answers"`
	CaseSensitive bool     `json:"case_sensitive,omitempty"`
	Tolerance     *float64 `json:"tolerance,omitempty"`
}

type FillBlankContent struct {
	Prompt      string  `json:"prompt"`
	Blanks      []Blank `json:"blanks"`
	Explanation string  `json:"explanation,omitempty"`
}

type CodeBlock struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type CodeOrderContent struct {
	Prompt      string      `json:"prompt"`
	Language    string      `json:"language,omitempty"`
	Blocks      []CodeBlock `json:"blocks"`
	Explanation string      `json:"explanation,omitempty"`
}

type FillBlankAnswer struct {
	Blanks []string `json:"blanks"`
}

type CodeOrderAnswer struct {
	Order []string `json:"order"`
}

func countBlankMarkers(prompt string) int { return len(blankMarker.FindAllString(prompt, -1)) }

func (c FillBlankContent) Validate() error {
	if len(c.Blanks) == 0 || len(c.Blanks) > maxBlanks {
		return fmt.Errorf("add between 1 and %d blanks", maxBlanks)
	}
	if n := countBlankMarkers(c.Prompt); n != len(c.Blanks) {
		return fmt.Errorf("the prompt marks %d blanks with ___ but %d have answers", n, len(c.Blanks))
	}
	for i, b := range c.Blanks {
		if len(b.Answers) == 0 || slices.ContainsFunc(b.Answers, func(a string) bool { return strings.TrimSpace(a) == "" }) {
			return fmt.Errorf("blank %d needs at least one accepted answer and no empty ones", i+1)
		}
		if b.Tolerance == nil {
			continue
		}
		if *b.Tolerance < 0 {
			return fmt.Errorf("blank %d has a negative tolerance", i+1)
		}
		for _, a := range b.Answers {
			if _, ok := parseNumber(a); !ok {
				return fmt.Errorf("blank %d has a tolerance, so its answers must be numbers", i+1)
			}
		}
	}
	return nil
}

func (c CodeOrderContent) Validate() error {
	if len(c.Blocks) < 2 || len(c.Blocks) > maxOrderBlocks {
		return fmt.Errorf("add between 2 and %d code blocks", maxOrderBlocks)
	}
	ids := map[string]bool{}
	texts := map[string]bool{}
	for i, b := range c.Blocks {
		if strings.TrimSpace(b.Text) == "" {
			return fmt.Errorf("code block %d is empty", i+1)
		}
		if b.ID == "" || ids[b.ID] {
			return fmt.Errorf("code block %d has a missing or repeated id", i+1)
		}
		ids[b.ID], texts[b.Text] = true, true
	}
	if len(texts) < 2 {
		return errors.New("the code blocks are all the same")
	}
	return nil
}

func parseNumber(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
}

func (b Blank) accepts(given string) bool {
	given = strings.Join(strings.Fields(given), " ")
	if given == "" {
		return false
	}
	for _, want := range b.Answers {
		want = strings.Join(strings.Fields(want), " ")
		if given == want || (!b.CaseSensitive && strings.EqualFold(given, want)) {
			return true
		}
		if b.Tolerance == nil {
			continue
		}
		g, okG := parseNumber(given)
		w, okW := parseNumber(want)
		if okG && okW && math.Abs(g-w) <= *b.Tolerance+1e-9 {
			return true
		}
	}
	return false
}

func decodeAnswer(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, dst)
}

func GradeFillBlank(content, answer json.RawMessage, maxPoints float64) (bool, float64, error) {
	var c FillBlankContent
	if err := json.Unmarshal(content, &c); err != nil {
		return false, 0, fmt.Errorf("objective: decode fill_blank content: %w", err)
	}
	var a FillBlankAnswer
	if err := decodeAnswer(answer, &a); err != nil {
		return false, 0, fmt.Errorf("objective: decode fill_blank answer: %w", err)
	}
	right := 0
	for i, b := range c.Blanks {
		if i < len(a.Blanks) && b.accepts(a.Blanks[i]) {
			right++
		}
	}
	return share(right, len(c.Blanks), maxPoints)
}

func GradeCodeOrder(content, answer json.RawMessage, maxPoints float64) (bool, float64, error) {
	var c CodeOrderContent
	if err := json.Unmarshal(content, &c); err != nil {
		return false, 0, fmt.Errorf("objective: decode code_order content: %w", err)
	}
	var a CodeOrderAnswer
	if err := decodeAnswer(answer, &a); err != nil {
		return false, 0, fmt.Errorf("objective: decode code_order answer: %w", err)
	}
	text := make(map[string]string, len(c.Blocks))
	for _, b := range c.Blocks {
		text[b.ID] = b.Text
	}
	right := 0
	used := map[string]bool{}
	for i, id := range a.Order {
		t, known := text[id]
		if i < len(c.Blocks) && known && !used[id] && t == c.Blocks[i].Text {
			right++
		}
		used[id] = true
	}
	return share(right, len(c.Blocks), maxPoints)
}

func share(right, total int, maxPoints float64) (bool, float64, error) {
	if total == 0 {
		return false, 0, nil
	}
	return right == total, maxPoints * float64(right) / float64(total), nil
}
