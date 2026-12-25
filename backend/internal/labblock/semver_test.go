package labblock

import "testing"

func TestRangeContains(t *testing.T) {
	cases := []struct {
		rng, version string
		want         bool
	}{
		{"*", "9.9.9", true},
		{"^1.2.0", "1.9.0", true}, {"^1.2.0", "2.0.0", false}, {"^1.2.0", "1.1.9", false},
		{"^0.2.1", "0.2.9", true}, {"^0.2.1", "0.3.0", false},
		{"^0.0.3", "0.0.4", false},
		{"~1.2.3", "1.2.9", true}, {"~1.2.3", "1.3.0", false},
		{"1", "1.7.0", true}, {"1.2", "1.3.0", false}, {"1.2.3", "1.2.4", false},
	}
	for _, c := range cases {
		r, err := ParseRange(c.rng)
		if err != nil {
			t.Fatalf("ParseRange(%q): %v", c.rng, err)
		}
		v, err := ParseVersion(c.version)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Contains(v); got != c.want {
			t.Errorf("%q contains %s = %v, want %v", c.rng, c.version, got, c.want)
		}
	}
	for _, bad := range []string{"1.2.3.4", "x", "^-1"} {
		if _, err := ParseRange(bad); err == nil {
			t.Errorf("ParseRange(%q) accepted", bad)
		}
	}
	for _, bad := range []string{"1.2", "01.2.3", "1.2.3-rc1"} {
		if _, err := ParseVersion(bad); err == nil {
			t.Errorf("ParseVersion(%q) accepted", bad)
		}
	}
}
