package mcpconnect

import (
	"fmt"
	"regexp"
	"time"

	"github.com/mindforge/backend/internal/knowledge"
)

// AI clients bulk-importing notes from another tool (e.g. the Smriti vault) once split
// big files by size into "X from Smriti (2/6)" entries, filed them under "... archive"
// topics and dated them all today. These guards reject that shape at the MCP boundary;
// the UI is not checked, a person may name things as they like.
var (
	partSuffix   = regexp.MustCompile(`\(\s*\d+\s*(?:[-–]\s*\d+\s*)?/\s*\d+\s*\)`)
	importSource = regexp.MustCompile(`(?i)\b(?:from|imported from|via)\s+(?:smriti|notion|obsidian|evernote|onenote|google keep|apple notes|the vault)\b`)
	archiveWord  = regexp.MustCompile(`(?i)\barchive\b`)
)

const noteDateLayout = "2006-01-02"

// checkNoteTitle rejects a title that says where a note came from or which chunk it
// is, instead of what it is about.
func checkNoteTitle(title string) error {
	switch {
	case partSuffix.MatchString(title):
		return fmt.Errorf("title %q has a part number: split long notes by topic, one entry per topic, never into numbered chunks", title)
	case importSource.MatchString(title):
		return fmt.Errorf("title %q names the source app: title a note by its topic, not where it came from", title)
	}
	return nil
}

// checkTopicNames also rejects "archive" buckets as a subject or topic ("archive" in a
// title is fine: "tar archive flags").
func checkTopicNames(names ...string) error {
	for _, n := range names {
		if err := checkNoteTitle(n); err != nil {
			return err
		}
		if archiveWord.MatchString(n) {
			return fmt.Errorf("%q is an archive bucket: file each note under its real subject and topic", n)
		}
	}
	return nil
}

// checkNoteDate accepts an empty date (the server uses today) or a real past day.
// A day ahead is allowed for time zones.
func checkNoteDate(d string, now time.Time) error {
	if d == "" {
		return nil
	}
	t, err := time.Parse(noteDateLayout, d)
	if err != nil {
		return fmt.Errorf("date %q must be YYYY-MM-DD", d)
	}
	if t.Year() < 2000 || t.After(now.AddDate(0, 0, 1)) {
		return fmt.Errorf("date %q must be the day the note was written, not in the future", d)
	}
	return nil
}

func checkJournalArgs(args map[string]any, now time.Time) error {
	if err := checkNoteDate(optStringOr(args, "entry_date", ""), now); err != nil {
		return err
	}
	if err := checkNoteTitle(optStringOr(args, "title", "")); err != nil {
		return err
	}
	return checkTopicNames(optStringOr(args, "category", ""), optStringOr(args, "subcategory", ""))
}

func checkSectionArgs(args map[string]any, secs []knowledge.Section, now time.Time) error {
	if err := checkTopicNames(optStringOr(args, "subject", ""), optStringOr(args, "concept", "")); err != nil {
		return err
	}
	for i, s := range secs {
		if err := checkNoteTitle(s.Title); err != nil {
			return fmt.Errorf("sections[%d]: %w", i, err)
		}
		if err := checkNoteDate(s.Date, now); err != nil {
			return fmt.Errorf("sections[%d]: %w", i, err)
		}
	}
	return nil
}
