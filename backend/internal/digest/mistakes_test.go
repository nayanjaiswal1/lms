package digest

import (
	"testing"
	"time"

	"github.com/mindforge/backend/internal/mistakes"
)

func TestGroupMistakes(t *testing.T) {
	today := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	at := func(daysAgo int) time.Time { return today.Add(time.Hour).AddDate(0, 0, -daysAgo) }
	e := func(id, cat, status string, daysAgo int) mistakes.Entry {
		return mistakes.Entry{ID: id, Category: cat, Status: status, OriginalText: id, CreatedAt: at(daysAgo)}
	}
	// Newest first, like mistakes.Repo.List.
	entries := []mistakes.Entry{
		e("t1", "tense", mistakes.StatusNew, 0),
		e("t2", "tense", mistakes.StatusRecurring, 1),
		e("t3", "tense", mistakes.StatusRecurring, 2),
		e("a1", "article", mistakes.StatusRecurring, 3),
		e("a2", "article", mistakes.StatusRecurring, 4),
		e("r1", "spelling", mistakes.StatusResolved, 0),
		e("p1", "preposition", mistakes.StatusNew, 5), // old and not recurring: dropped
		e("v1", "vocabulary", mistakes.StatusNew, 0),
		e("s1", "subject_verb_agreement", mistakes.StatusRecurring, 6),
	}
	got := groupMistakes(entries, map[string]string{"tense": mistakes.TrendWorsening}, today)

	if len(got) != maxMistakePatterns {
		t.Fatalf("want top %d patterns, got %d: %+v", maxMistakePatterns, len(got), got)
	}
	if got[0].Category != "tense" || got[0].Count30d != 3 || got[0].CountToday != 1 || got[0].Trend != mistakes.TrendWorsening {
		t.Fatalf("first pattern wrong: %+v", got[0])
	}
	if len(got[0].Examples) != maxMistakeExamples || got[0].Examples[0].Original != "t1" {
		t.Fatalf("examples must be the 2 newest: %+v", got[0].Examples)
	}
	for _, p := range got {
		if p.Category == "spelling" || p.Category == "preposition" {
			t.Fatalf("%s must be excluded", p.Category)
		}
	}
}
