// Package presence holds anonymous community stats for public subjects: how many people visit, how many are
// learning, how far along they are. It knows nothing about paths: a feature registers a Kind (what "public"
// means for it, what its items are) and gets the ping/stats endpoints, the hourly rollup and the public MCP
// tools for free. No personal data is stored; a guest is a random signed id.
package presence

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

var (
	// ErrNotFound covers an unknown kind and a subject that does not exist or is not public, so the two are
	// indistinguishable to a caller.
	ErrNotFound     = errors.New("presence: not found")
	ErrBadID        = errors.New("presence: invalid anonymous id")
	ErrBadBucket    = errors.New("presence: bucket must be 0 to 5")
	ErrIssueLimited = errors.New("presence: too many anonymous ids issued from this address")
	ErrBadCompleted = errors.New("presence: too many completed refs")
)

// Subject is one public thing a visitor can open, e.g. a public path.
type Subject struct {
	ID   string `json:"id"` // stable internal id, the key of every presence table
	Ref  string `json:"ref"`
	Name string `json:"name"`
}

// Item is one step of a subject, in order. Ref is what a progress set holds.
type Item struct {
	Position int    `json:"position"` // 1-based, in path order
	Ref      string `json:"ref"`
	Title    string `json:"title"`
	Group    string `json:"group,omitempty"`
}

// Detail is a subject with its items.
type Detail struct {
	Subject
	Description string `json:"description,omitempty"`
	Items       []Item `json:"items"`
}

// CatalogEntry is one row of a kind's public catalog.
type CatalogEntry struct {
	Ref       string `json:"ref"`
	Name      string `json:"name"`
	ItemCount int    `json:"item_count"`
}

// UserProgress is what signed-in learners have done in a subject: Total items and, per learner with at least
// one item done, how many and when they last finished one.
type UserProgress struct {
	Total   int
	Learner []UserDone
}

type UserDone struct {
	Done int
	Last time.Time
}

// Kind is implemented once per feature. Every method must treat only public subjects as existing.
type Kind interface {
	Resolve(ctx context.Context, ref string) (Subject, error)
	PublicSubjectIDs(ctx context.Context) ([]string, error)
	Catalog(ctx context.Context) ([]CatalogEntry, error)
	Detail(ctx context.Context, ref string) (Detail, error)
	UserProgress(ctx context.Context, subjectID string) (UserProgress, error)
}

// Buckets: 0 = no progress (not a learner), 1 = up to 24%, 2 = 25-49%, 3 = 50-74%, 4 = 75-99%, 5 = done.
const bucketCount = 5

// BucketOf is the one rule for turning progress into a bucket; the page mirrors it for guests.
func BucketOf(done, total int) int {
	switch {
	case total <= 0 || done <= 0:
		return 0
	case done >= total:
		return 5
	}
	return 1 + done*4/total
}

// bucketMid is the progress value reported for a bucket.
var bucketMid = [bucketCount]int{13, 38, 63, 88, 100}

var (
	markup  = regexp.MustCompile(`<[^>]*>`)
	control = regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`)
)

// Clean makes author-written text safe to hand to a model as tool output: markup and control characters
// removed, whitespace collapsed, length capped (in runes).
func Clean(s string, max int) string {
	s = control.ReplaceAllString(markup.ReplaceAllString(s, " "), " ")
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}
