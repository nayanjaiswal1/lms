package whatsnew

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("whatsnew: not found")
	ErrInvalid  = errors.New("whatsnew: invalid input")
)

var AllowedIcons = map[string]struct{}{
	"sparkles": {}, "book-open-check": {}, "list-checks": {}, "shield-check": {},
	"rocket": {}, "megaphone": {}, "zap": {}, "star": {},
}

type Entry struct {
	ID          string
	Title       string
	Description string
	Icon        string
	CTALabel    string
	CTAHref     string
	Published   bool
	PublishedAt time.Time
	CreatedBy   *string
	UpdatedAt   time.Time
}
