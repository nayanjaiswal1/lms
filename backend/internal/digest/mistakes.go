package digest

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mindforge/backend/internal/mistakes"
)

const (
	mistakeWindow      = 30 * 24 * time.Hour
	mistakeListLimit   = 50
	maxMistakePatterns = 3
	maxFixedPoints     = 3
	maxMistakeExamples = 2

	maxHeadlineRunes = 120
	maxLearnedItems  = 3
	maxLearnedRunes  = 160
	maxFixRunes      = 200
)

// groupMistakes turns the 30-day mistake timeline (newest first, as
// mistakes.Repo.List returns it) into at most maxMistakePatterns patterns:
// resolved entries are ignored, a category is kept when it has an entry today
// or is recurring, and the most frequent come first.
func groupMistakes(entries []mistakes.Entry, trends map[string]string, todayStart time.Time) []MistakePattern {
	byCat := map[string]*MistakePattern{}
	recurring := map[string]bool{}
	var order []string
	for _, e := range entries {
		if e.Status == mistakes.StatusResolved {
			continue
		}
		p := byCat[e.Category]
		if p == nil {
			trend := trends[e.Category]
			if trend == "" {
				trend = mistakes.TrendStable
			}
			p = &MistakePattern{Category: e.Category, Trend: trend, ModuleID: e.SourceModuleID}
			byCat[e.Category] = p
			order = append(order, e.Category)
		}
		p.Count30d++
		if !e.CreatedAt.Before(todayStart) {
			p.CountToday++
		}
		if e.Status == mistakes.StatusRecurring {
			recurring[e.Category] = true
		}
		if len(p.Examples) < maxMistakeExamples {
			p.Examples = append(p.Examples, MistakeExample{Original: e.OriginalText, Corrected: e.CorrectedText})
			p.entryIDs = append(p.entryIDs, e.ID)
		}
	}

	var out []MistakePattern
	for _, c := range order {
		if p := byCat[c]; p.CountToday > 0 || recurring[c] {
			out = append(out, *p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Count30d > out[j].Count30d })
	if len(out) > maxMistakePatterns {
		out = out[:maxMistakePatterns]
	}
	return out
}

// gatherMistakes fetches the student's recurring mistake patterns and attaches
// the lesson slug and flashcard of each pattern's newest example.
func (r *Repo) gatherMistakes(ctx context.Context, userID string, now time.Time, loc *time.Location) ([]MistakePattern, error) {
	from := now.Add(-mistakeWindow)
	entries, err := r.mistakes.List(ctx, userID, mistakes.ListFilter{From: &from, Limit: mistakeListLimit})
	if err != nil {
		return nil, fmt.Errorf("digest: gather mistakes: %w", err)
	}
	if len(entries) == 0 {
		return nil, nil
	}
	summary, err := r.mistakes.Summary(ctx, userID, mistakes.ListFilter{})
	if err != nil {
		return nil, fmt.Errorf("digest: gather mistake summary: %w", err)
	}
	trends := make(map[string]string, len(summary))
	for _, s := range summary {
		trends[s.Category] = s.Trend
	}
	patterns := groupMistakes(entries, trends, LocalMidnight(now, loc))
	if err := r.attachMistakeLinks(ctx, userID, patterns); err != nil {
		return nil, err
	}
	return patterns, nil
}

// attachMistakeLinks sets CardID (a flashcard made from one of the pattern's
// examples) and CourseSlug (the course of its module) in one query.
func (r *Repo) attachMistakeLinks(ctx context.Context, userID string, patterns []MistakePattern) error {
	var ids []string
	for _, p := range patterns {
		ids = append(ids, p.entryIDs...)
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT a.id, sc.id, c.slug
		   FROM learning_annotations a
		   LEFT JOIN srs_items sc ON sc.annotation_id = a.id AND sc.user_id = a.user_id
		   LEFT JOIN course_modules cm ON cm.id = a.source_id
		   LEFT JOIN courses c ON c.id = cm.course_id
		  WHERE a.user_id = $1 AND a.id = ANY($2)`, userID, ids)
	if err != nil {
		return fmt.Errorf("digest: gather mistake links: %w", err)
	}
	defer rows.Close()
	type link struct{ card, slug *string }
	links := map[string]link{}
	for rows.Next() {
		var id string
		var l link
		if err := rows.Scan(&id, &l.card, &l.slug); err != nil {
			return fmt.Errorf("digest: scan mistake link: %w", err)
		}
		links[id] = l
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("digest: gather mistake links: %w", err)
	}
	for i := range patterns {
		p := &patterns[i]
		for _, id := range p.entryIDs {
			if l, ok := links[id]; ok {
				if p.CardID == nil {
					p.CardID = l.card
				}
				if p.CourseSlug == nil {
					p.CourseSlug = l.slug
				}
			}
		}
	}
	return nil
}

// ParseAISections parses the AI's JSON reply and grounds it in the gathered
// patterns: mistake_fix survives only for a supplied category, and text is
// trimmed to the length the email layout expects. An error means the reply
// was unusable and the caller should use the deterministic fallback.
func ParseAISections(content string, patterns []MistakePattern) (AISections, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(content, "```json"), "```"), "```")
	var s AISections
	if err := json.Unmarshal([]byte(strings.TrimSpace(content)), &s); err != nil {
		return AISections{}, fmt.Errorf("digest: parse ai sections: %w", err)
	}
	return groundSections(s, patterns), nil
}

func groundSections(s AISections, patterns []MistakePattern) AISections {
	out := AISections{Headline: truncateRunes(s.Headline, maxHeadlineRunes)}
	for _, l := range s.Learned {
		if l = truncateRunes(l, maxLearnedRunes); l != "" && len(out.Learned) < maxLearnedItems {
			out.Learned = append(out.Learned, l)
		}
	}
	if f := s.MistakeFix; f != nil {
		for _, p := range patterns {
			if p.Category == f.Category {
				fix := MistakeFix{Category: p.Category, Pattern: truncateRunes(f.Pattern, maxFixRunes), Drill: truncateRunes(f.Drill, maxFixRunes)}
				if fix.Drill != "" {
					out.MistakeFix = &fix
				}
				break
			}
		}
	}
	return out
}

// truncateRunes trims s and cuts it to max runes, ending in an ellipsis.
func truncateRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max-1]) + "…"
}
