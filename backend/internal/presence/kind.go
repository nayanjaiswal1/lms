package presence

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

var (
	ErrNotFound     = errors.New("presence: not found")
	ErrBadID        = errors.New("presence: invalid anonymous id")
	ErrBadBucket    = errors.New("presence: bucket must be 0 to 5")
	ErrIssueLimited = errors.New("presence: too many anonymous ids issued from this address")
	ErrBadCompleted = errors.New("presence: too many completed refs")
)

type Subject struct {
	ID   string `json:"id"`
	Ref  string `json:"ref"`
	Name string `json:"name"`
}

type Item struct {
	Position int    `json:"position"`
	Ref      string `json:"ref"`
	Title    string `json:"title"`
	Group    string `json:"group,omitempty"`
}

type Detail struct {
	Subject
	Description string `json:"description,omitempty"`
	Items       []Item `json:"items"`
}

type CatalogEntry struct {
	Ref       string `json:"ref"`
	Name      string `json:"name"`
	ItemCount int    `json:"item_count"`
}

type UserProgress struct {
	Total   int
	Learner []UserDone
}

type UserDone struct {
	Done int
	Last time.Time
}

type Kind interface {
	Resolve(ctx context.Context, ref string) (Subject, error)
	PublicSubjectIDs(ctx context.Context) ([]string, error)
	Catalog(ctx context.Context) ([]CatalogEntry, error)
	Detail(ctx context.Context, ref string) (Detail, error)
	UserProgress(ctx context.Context, subjectID string) (UserProgress, error)
}

const bucketCount = 5

func BucketOf(done, total int) int {
	switch {
	case total <= 0 || done <= 0:
		return 0
	case done >= total:
		return 5
	}
	return 1 + done*4/total
}

var bucketMid = [bucketCount]int{13, 38, 63, 88, 100}

var (
	markup  = regexp.MustCompile(`<[^>]*>`)
	control = regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`)
)

func Clean(s string, max int) string {
	s = control.ReplaceAllString(markup.ReplaceAllString(s, " "), " ")
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}
