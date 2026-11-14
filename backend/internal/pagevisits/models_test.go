package pagevisits

import (
	"errors"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	ok := Visit{Path: "/courses", Count: 1}
	cases := []struct {
		name string
		req  RecordRequest
		want error
	}{
		{"valid", RecordRequest{Visits: []Visit{ok}}, nil},
		{"empty", RecordRequest{}, ErrNoVisits},
		{"too many", RecordRequest{Visits: make([]Visit, maxBatch+1)}, ErrTooManyItems},
		{"query string", RecordRequest{Visits: []Visit{{Path: "/courses?q=a", Count: 1}}}, ErrBadPath},
		{"protocol-relative", RecordRequest{Visits: []Visit{{Path: "//evil", Count: 1}}}, ErrBadPath},
		{"relative", RecordRequest{Visits: []Visit{{Path: "courses", Count: 1}}}, ErrBadPath},
		{"too long", RecordRequest{Visits: []Visit{{Path: "/" + strings.Repeat("a", maxPathChars), Count: 1}}}, ErrBadPath},
		{"zero count", RecordRequest{Visits: []Visit{{Path: "/courses", Count: 0}}}, ErrBadCount},
		{"huge count", RecordRequest{Visits: []Visit{{Path: "/courses", Count: maxCount + 1}}}, ErrBadCount},
	}
	for _, c := range cases {
		if got := c.req.Validate(); !errors.Is(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
