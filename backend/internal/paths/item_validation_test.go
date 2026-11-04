package paths

import (
	"strings"
	"testing"
)

func TestValidateItemFields(t *testing.T) {
	s := func(v string) *string { return &v }
	n := func(v int) *int { return &v }
	cases := []struct {
		name    string
		title   *string
		diff    *string
		url     *string
		cue     *string
		cat     *string
		desc    *string
		day     *int
		minutes *int
		want    []string
	}{
		{name: "all nil (partial update)"},
		{name: "valid", title: s("Two Sum"), diff: s("easy"), url: s("https://x.dev/a"), cue: s("after lunch"), day: n(0), minutes: n(1)},
		{name: "blank title", title: s("   "), want: []string{"title"}},
		{name: "long title", title: s(strings.Repeat("a", 201)), want: []string{"title"}},
		{name: "bad difficulty", diff: s("brutal"), want: []string{"difficulty"}},
		{name: "javascript url", url: s("javascript:alert(1)"), want: []string{"external_url"}},
		{name: "no host url", url: s("https://"), want: []string{"external_url"}},
		{name: "empty url ok", url: s("")},
		{name: "mcp file url and long title", title: s(strings.Repeat("a", 500)), url: s("file:///etc/passwd"), want: []string{"title", "external_url"}},
		{name: "long cue", cue: s(strings.Repeat("é", 201)), want: []string{"cue_text"}},
		{name: "long category", cat: s(strings.Repeat("a", 101)), want: []string{"category"}},
		{name: "long description", desc: s(strings.Repeat("é", 2001)), want: []string{"description"}},
		{name: "limits ok", cat: s(strings.Repeat("a", 100)), desc: s(strings.Repeat("é", 2000))},
		{name: "day offset too big", day: n(1096), want: []string{"day_offset"}},
		{name: "negative day", day: n(-1), want: []string{"day_offset"}},
		{name: "zero minutes", minutes: n(0), want: []string{"estimated_minutes"}},
		{name: "too many minutes", minutes: n(1441), want: []string{"estimated_minutes"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ValidateItemFields(c.title, c.diff, c.url, c.cue, c.cat, c.desc, c.day, c.minutes)
			if len(got) != len(c.want) {
				t.Fatalf("fields = %v, want %v", got, c.want)
			}
			for _, k := range c.want {
				if _, ok := got[k]; !ok {
					t.Fatalf("fields = %v, missing %q", got, k)
				}
			}
		})
	}
}
