package courses

import (
	"strings"
	"testing"
)

func TestValidateReview(t *testing.T) {
	cases := []struct {
		name    string
		rating  int
		comment string
		field   string // "" when valid
	}{
		{"rating only", 4, "", ""},
		{"with comment", 5, "Clear and practical.", ""},
		{"rating too low", 0, "", "rating"},
		{"rating too high", 6, "", "rating"},
		{"comment at the limit", 3, strings.Repeat("é", maxReviewCommentRunes), ""},
		{"comment over the limit", 3, strings.Repeat("é", maxReviewCommentRunes+1), "comment"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := validateReview(c.rating, c.comment)
			if c.field == "" {
				if errs != nil {
					t.Fatalf("want valid, got %v", errs)
				}
				return
			}
			if _, ok := errs[c.field]; !ok {
				t.Fatalf("want error on %q, got %v", c.field, errs)
			}
		})
	}
}
