package srs

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// Daily AI cards: once a day, for each student who studied recently, an AI
// call turns what they studied into DailyCardCount new flashcards (see
// jobs/handlers/srs_daily.go). Cards are stored like any other card, so SM-2
// scheduling and the review UI need nothing special.
const (
	// SourceAIDaily is the srs_items.source_type of generated daily cards.
	SourceAIDaily = "ai_daily"
	// DailyCardCount is how many new cards a student gets per day.
	DailyCardCount = 6
	// DailyCardCandidates is how many cards the AI is asked for, so dropping
	// duplicates of existing cards still leaves DailyCardCount.
	DailyCardCandidates = 8
	// DailyDedupeWindow is how many of the student's latest cards are checked
	// (and shown to the AI) to keep new cards unique.
	DailyDedupeWindow = 300
	// dailyAvoidShown is how many of those fronts are listed in the prompt.
	dailyAvoidShown = 40
)

// DailyPromptContext is the user prompt for the daily-cards call: what the
// student studied, plus questions they already have so the AI picks new ones.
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

// ParseDailyCards turns the AI's JSON reply into at most DailyCardCount cards,
// dropping blanks and any card whose front matches an existing front (or an
// earlier card in the same reply) once case, spacing and punctuation are
// ignored.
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

// normalizeFront lowercases and strips everything but letters and digits, so
// "What is  TCP?" and "what is tcp" compare equal.
func normalizeFront(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}
