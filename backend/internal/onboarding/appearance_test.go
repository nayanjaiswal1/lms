package onboarding

import "testing"

func TestValidateAppearance(t *testing.T) {
	str := func(v string) *string { return &v }
	size := func(v int16) *int16 { return &v }

	cases := []struct {
		name    string
		req     saveRequest
		invalid []string
	}{
		{"nothing given", saveRequest{}, nil},
		{"all valid", saveRequest{UIFont: str("serif"), UIRadius: str("round"), UIMotion: str("reduced"), UIFontSize: size(20)}, nil},
		{"bad font and motion", saveRequest{UIFont: str("comic"), UIMotion: str("always")}, []string{"ui_font", "ui_motion"}},
		{"size below range", saveRequest{UIFontSize: size(11)}, []string{"ui_font_size"}},
		{"size above range", saveRequest{UIFontSize: size(21)}, []string{"ui_font_size"}},
		{"existing fields still checked", saveRequest{UIAccent: str("cyan"), UINav: str("left")}, []string{"ui_accent", "ui_nav"}},
		{"named and custom accents", saveRequest{UIAccent: str("#2563eb")}, nil},
		{"custom accent must be lowercase 6-digit hex", saveRequest{UIAccent: str("#2563EB")}, []string{"ui_accent"}},
		{"short hex rejected", saveRequest{UIAccent: str("#fff")}, []string{"ui_accent"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := validateAppearance(c.req)
			if len(errs) != len(c.invalid) {
				t.Fatalf("got %v, want invalid fields %v", errs, c.invalid)
			}
			for _, f := range c.invalid {
				if _, ok := errs[f]; !ok {
					t.Errorf("missing error for %s: %v", f, errs)
				}
			}
		})
	}
}
