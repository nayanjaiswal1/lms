package mistakes

import "testing"

func TestSnapCategory(t *testing.T) {
	existing := []CategoryCount{{"grammar", 33}, {"tense", 4}, {"off-by-one", 2}}
	for in, want := range map[string]string{
		"Grammar":         "grammar",
		"English grammar": "English grammar", // distinct topics are not swallowed by a one-word label
		"off by one":      "off-by-one",
		"unit conversion": "unit conversion",
	} {
		if got := SnapCategory(in, existing); got != want {
			t.Errorf("SnapCategory(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCanonicalMap(t *testing.T) {
	got := CanonicalMap([]CategoryCount{{"Grammar", 11}, {"grammar", 33}, {"English grammar", 7}, {"tense", 3}})
	want := map[string]string{"Grammar": "grammar"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
