package srs

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

const (
	SourceAIDaily = "ai_daily"

	DailyCardCount = 6

	DailyCardCandidates = 8

	DailyDedupeWindow = 300

	dailyAvoidShown = 40
)

func DailyPromptContext(studied, existingFronts []string) string {
	var b strings.Builder
	b.WriteString("What the student studied recently:\n")
	for _, s := range studied {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	if len(existingFronts) > dailyAvoidShown {
		existingFronts = existingFronts[:dailyAvoidShown]
	}
	if len(existingFronts) > 0 {
		b.WriteString("\nQuestions they already have (do not repeat or rephrase these):\n")
		for _, f := range existingFronts {
			fmt.Fprintf(&b, "- %s\n", f)
		}
	}
	return b.String()
}

func ParseDailyCards(content string, existingFronts []string) ([]CreateCardRequest, error) {
	var reply struct {
		Cards []struct {
			Front string `json:"front"`
			Back  string `json:"back"`
		} `json:"cards"`
	}
	if err := json.Unmarshal([]byte(content), &reply); err != nil {
		return nil, fmt.Errorf("srs: parse daily cards: %w", err)
	}

	seen := make(map[string]struct{}, len(existingFronts)+len(reply.Cards))
	for _, f := range existingFronts {
		seen[normalizeFront(f)] = struct{}{}
	}

	out := make([]CreateCardRequest, 0, DailyCardCount)
	for _, c := range reply.Cards {
		front, back := strings.TrimSpace(c.Front), strings.TrimSpace(c.Back)
		key := normalizeFront(front)
		if key == "" || back == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, CreateCardRequest{Front: front, Back: back, SourceType: SourceAIDaily})
		if len(out) == DailyCardCount {
			break
		}
	}
	return out, nil
}

func normalizeFront(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}
