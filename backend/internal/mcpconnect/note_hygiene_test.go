package mcpconnect

import (
	"testing"
	"time"

	"github.com/mindforge/backend/internal/knowledge"
)

func TestImportHygieneGuards(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	bad := []map[string]any{
		{"title": "JS polyfill implementations from Smriti (1/6)", "category": "JavaScript", "subcategory": "Polyfills"},
		{"title": "JS polyfills (5–6/6)", "category": "JavaScript", "subcategory": "Polyfills"},
		{"title": "Interview prep notes from Smriti", "category": "Interview", "subcategory": "Answering"},
		{"title": "Generators", "category": "Python", "subcategory": "Python archive"},
		{"title": "Generators", "category": "Python", "subcategory": "Generators", "entry_date": "2026-12-25"},
		{"title": "Generators", "category": "Python", "subcategory": "Generators", "entry_date": "16-12-2026"},
	}
	for _, a := range bad {
		if checkJournalArgs(a, now) == nil {
			t.Errorf("accepted %v", a)
		}
	}
	good := []map[string]any{
		{"title": "Promise.all polyfill", "category": "JavaScript", "subcategory": "Polyfills", "entry_date": "2026-08-03"},
		{"title": "tar archive flags", "category": "DevOps", "subcategory": "Linux operations"},
		{"title": "Sliding window: 3/4 of cases", "category": "DSA", "subcategory": "Sliding window"},
		{"entry_date": "2026-12-17"}, // a day ahead is a time zone, not the future
	}
	for _, a := range good {
		if err := checkJournalArgs(a, now); err != nil {
			t.Errorf("rejected %v: %v", a, err)
		}
	}
	secs := []knowledge.Section{{Title: "Closures", Date: "2027-01-01"}}
	if checkSectionArgs(map[string]any{"concept": "Closures"}, secs, now) == nil {
		t.Error("accepted a future section date")
	}
}
