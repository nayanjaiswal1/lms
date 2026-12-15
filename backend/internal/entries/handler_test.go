package entries

import (
	"testing"

)

func TestClampField(t *testing.T) {
	cases := []struct {
		in     string
		maxLen int
		want   string
	}{
		{"  hello  ", 20, "hello"},
		{"exactly ten", 5, "exact"},
		{"", 10, ""},
	}
	for _, c := range cases {
		got := ClampField(c.in, c.maxLen)
		if got != c.want {
			t.Errorf("ClampField(%q, %d) = %q, want %q", c.in, c.maxLen, got, c.want)
		}
	}
}
