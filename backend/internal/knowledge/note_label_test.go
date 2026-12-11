package knowledge

import "testing"

func TestMistakeLabelDropsGenericCategory(t *testing.T) {
	for _, c := range []struct{ cat, sub, text, want string }{
		{"missed key point", "Cache invalidation", "x", "Cache invalidation"},
		{"Wrong concept", "wrong concept: Middleware order", "x", "Middleware order"},
		{"grammar", "articles", "x", "grammar: articles"},
		{"", "", "interview gap: ACID properties", "ACID properties"},
		{"other", "", "raw text", "other"},
	} {
		if got := mistakeLabel(c.cat, c.sub, c.text); got != c.want {
			t.Errorf("mistakeLabel(%q,%q,%q) = %q, want %q", c.cat, c.sub, c.text, got, c.want)
		}
	}
}
