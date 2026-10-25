package onboarding

import "testing"

func TestValidateUIPrefs(t *testing.T) {
	cases := []struct {
		name    string
		prefs   map[string]any
		invalid []string
	}{
		{"nothing given", nil, nil},
		{"all valid", map[string]any{"font": "serif", "radius": "round", "motion": "reduced", "font_size": float64(20), "accent": "#2563eb"}, nil},
		{"named accents", map[string]any{"accent": "amber"}, nil},
		{"bad values", map[string]any{"font": "comic", "motion": "always"}, []string{"ui_prefs.font", "ui_prefs.motion"}},
		{"unregistered key", map[string]any{"is_admin": true}, []string{"ui_prefs.is_admin"}},
		{"size out of range", map[string]any{"font_size": float64(21)}, []string{"ui_prefs.font_size"}},
		{"size not whole", map[string]any{"font_size": 14.5}, []string{"ui_prefs.font_size"}},
		{"size as string", map[string]any{"font_size": "14"}, []string{"ui_prefs.font_size"}},
		{"accent must be lowercase 6-digit hex", map[string]any{"accent": "#2563EB"}, []string{"ui_prefs.accent"}},
		{"short hex rejected", map[string]any{"accent": "#fff"}, []string{"ui_prefs.accent"}},
		{"other named accent rejected", map[string]any{"accent": "cyan"}, []string{"ui_prefs.accent"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := validateUIPrefs(c.prefs)
			if len(errs) != len(c.invalid) {
				t.Fatalf("got %v, want invalid %v", errs, c.invalid)
			}
			for _, f := range c.invalid {
				if _, ok := errs[f]; !ok {
					t.Errorf("missing error for %s: %v", f, errs)
				}
			}
		})
	}
}
