package pagevisits

import (
	"errors"
	"regexp"
)

const (
	maxBatch     = 20
	maxCount     = 100
	keepPerUser  = 50
	listSize     = 10
	maxPathChars = 120
)

var (
	ErrNoVisits     = errors.New("pagevisits: no visits")
	ErrTooManyItems = errors.New("pagevisits: too many visits")
	ErrBadPath      = errors.New("pagevisits: invalid path")
	ErrBadCount     = errors.New("pagevisits: invalid count")
)

var pathPattern = regexp.MustCompile(`^/([A-Za-z0-9_-][A-Za-z0-9/_-]*)?$`)

type Visit struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

type RecordRequest struct {
	Visits []Visit `json:"visits"`
}

type Lists struct {
	Recent   []string `json:"recent"`
	Frequent []string `json:"frequent"`
}

func (r RecordRequest) Validate() error {
	if len(r.Visits) == 0 {
		return ErrNoVisits
	}
	if len(r.Visits) > maxBatch {
		return ErrTooManyItems
	}
	for _, v := range r.Visits {
		if len(v.Path) == 0 || len(v.Path) > maxPathChars || !pathPattern.MatchString(v.Path) {
			return ErrBadPath
		}
		if v.Count < 1 || v.Count > maxCount {
			return ErrBadCount
		}
	}
	return nil
}
