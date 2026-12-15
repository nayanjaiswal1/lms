package feedback

import (
	"errors"
	"testing"
)

func TestValidateAnswerHelpful(t *testing.T) {
	yes, five := true, 5
	cases := []struct {
		name string
		req  SubmitRequest
		ok   bool
	}{
		{"thumb up", SubmitRequest{Kind: KindHelpful, Helpful: &yes}, true},
		{"skip", SubmitRequest{Kind: KindHelpful, Skip: true}, true},
		{"missing thumb", SubmitRequest{Kind: KindHelpful}, false},
		{"rating on helpful", SubmitRequest{Kind: KindHelpful, Helpful: &yes, Rating: &five}, false},
		{"helpful on rating", SubmitRequest{Kind: KindRating, Rating: &five, Helpful: &yes}, false},
	}
	for _, tc := range cases {
		err := validateAnswer(tc.req)
		if tc.ok != (err == nil) || (err != nil && !errors.Is(err, ErrInvalid)) {
			t.Errorf("%s: err=%v, want ok=%v", tc.name, err, tc.ok)
		}
	}
}
