package dedupe

import (
	"fmt"
	"strings"
	"testing"
)

func TestNorm(t *testing.T) {
	for _, c := range [][2]string{
		{"Projects", "project"},
		{"Cloud & DevOps", "cloud and devop"},
		{"  JWT: Refresh-Tokens ", "jwt refresh token"},
		{"Class", "class"},
		{"Status", "status"},
	} {
		if got := Norm(c[0]); got != c[1] {
			t.Errorf("Norm(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

func TestSameName_ReportedCategoryVariants(t *testing.T) {
	cases := []struct {
		a, b           string
		exact, similar bool
	}{
		{"Project", "Projects", true, false},
		{"Interview Prep", "Interview Preparation", false, true},
		{"Cloud", "Cloud & DevOps", false, true},
		{"DevOps", "Cloud & DevOps", false, true},
		{"Finance", "Personal Finance", false, true},
		{"Cloud", "DevOps", false, false},
		{"Go", "Google Cloud", false, false},
		{"Backend", "Frontend", false, false},
	}
	for _, c := range cases {
		exact, similar := sameName(c.a, c.b)
		if exact != c.exact || similar != c.similar {
			t.Errorf("sameName(%q, %q) = %v, %v; want %v, %v", c.a, c.b, exact, similar, c.exact, c.similar)
		}
	}
}

func TestNumbersDiffer(t *testing.T) {
	if !numbersDiffer("Day 1: Arrays", "Day 2: Arrays") {
		t.Error("Day 1 and Day 2 are a series, not a duplicate")
	}
	if numbersDiffer("Top 10 SQL questions", "Top 10 SQL Questions (notes)") {
		t.Error("the same number is not a series")
	}
	if numbersDiffer("JWT basics", "JWT refresh tokens") {
		t.Error("titles without numbers are never a series")
	}
}

func TestTermPairs_JWTSplitAcrossSections(t *testing.T) {
	docs := []scanDoc{
		{id: "1", title: "JWT access and refresh tokens", tag: "t1", path: "p"},
		{id: "2", title: "Auth with JWT", tag: "t2", path: "p"},
		{id: "3", title: "Two Sum"},
		{id: "4", title: "Binary search"},
		{id: "5", title: "Merge intervals"},
		{id: "6", title: "Rate limiting"},
	}
	for i := range 40 {
		docs = append(docs, scanDoc{id: fmt.Sprintf("f%02d", i), title: fmt.Sprintf("Problem %d", i)})
	}
	pairs := pairSet{}
	textPairs(CandPathItem, docs, 0.4, pairs)
	f, ok := pairs[[2]string{"1", "2"}]
	if !ok || f.reason != ReasonSharedTerms || !strings.Contains(f.detail, "jwt") {
		t.Fatalf("pairs = %+v, want the two JWT items paired by shared term jwt", pairs)
	}
	if len(pairs) != 1 {
		t.Errorf("pairs = %+v, want only the JWT pair", pairs)
	}
}

func TestTextPairs_SkipsLinkedAndSeries(t *testing.T) {
	docs := []scanDoc{
		{id: "1", title: "Graphs", tag: "same", path: "p1"},
		{id: "2", title: "Graphs", tag: "same", path: "p2"},
		{id: "3", title: "Week 1 recap"},
		{id: "4", title: "Week 2 recap"},
		{id: "5", title: "Heaps", tag: "a", path: "p1"},
		{id: "6", title: "heaps", tag: "b", path: "p1"},
	}
	pairs := pairSet{}
	textPairs(CandPathItem, docs, 0.4, pairs)
	if _, ok := pairs[[2]string{"1", "2"}]; ok {
		t.Error("items already sharing a topic must not be suggested")
	}
	if _, ok := pairs[[2]string{"3", "4"}]; ok {
		t.Error("a numbered series must not be suggested")
	}
	if f := pairs[[2]string{"5", "6"}]; f.reason != ReasonSameTitle {
		t.Errorf("Heaps/heaps = %+v, want same_title", f)
	}
}

func TestMergeText(t *testing.T) {
	if got := MergeText("a", "a", "x", ""); got != "a" {
		t.Errorf("contained text is not appended twice, got %q", got)
	}
	if got := MergeText("", "b", "x", ""); got != "b" {
		t.Errorf("empty keep takes the other, got %q", got)
	}
	got := MergeText("Old notes", "New notes", "Interview review", "2026-11-23")
	if !strings.HasPrefix(got, "Old notes") || !strings.Contains(got, "Merged from “Interview review” (2026-11-23)") || !strings.HasSuffix(got, "New notes") {
		t.Errorf("MergeText = %q", got)
	}
}

func TestTrigramSimilarityMatchesPgTrgm(t *testing.T) {
	if s := trigramSimilarity(trigrams("word"), trigrams("Word")); s != 1 {
		t.Errorf("same word = %v, want 1", s)
	}
	if s := trigramSimilarity(trigrams("abc"), trigrams("xyz")); s != 0 {
		t.Errorf("disjoint = %v, want 0", s)
	}
}
