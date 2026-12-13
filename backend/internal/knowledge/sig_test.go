package knowledge

import "testing"

func TestCleanSigDropsWhatIsNotAnErrorSignature(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"  off-by-one   in loop bound. ", "off-by-one in loop bound"},
		{"Update all of this in MindForge.", ""},
		{"Please save this to my notes", ""},
		{"can you explain this again", ""},
		{"I went to the market yesterday and bought some apples and oranges for my family", ""},
		{"used past tense. Then forgot the article", ""},
		{"line one\nline two", ""},
		{"explain", "explain"},
		{"missing -s on third person", "missing -s on third person"},
	} {
		if got := CleanSig(c.in); got != c.want {
			t.Errorf("CleanSig(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := MistakeSig("Grammar", "wrong concept: articles"); got != "articles" {
		t.Errorf("MistakeSig = %q", got)
	}
	if got := MistakeSig("other", ""); got != "" {
		t.Errorf("generic category must give no sig, got %q", got)
	}
}

func TestNotebookDupesAndSimilarSubjects(t *testing.T) {
	nb := Notebook{Subjects: map[string]map[string][][3]any{
		"English": {
			"Grammar":  {{1, "negation needs do/does/did", "gap"}, {2, "Negation needs do/does/did (2)", "gap"}, {3, "articles", "new"}},
			"Speaking": {{4, "articles", "new"}},
		},
		"Interview prep":        {"Behavioural": {{5, "STAR method", "new"}}},
		"Interview preparation": {"Behavioural": {{6, "star method", "new"}}},
		"C":                     {"Pointers": {{7, "null", "new"}}},
		"CSS":                   {"Layout": {{8, "flexbox", "new"}}},
	}}
	dupes := notebookDupes(nb)
	if len(dupes) != 2 || len(dupes[0]) != 2 || dupes[0][0] != 1 || dupes[0][1] != 2 || dupes[1][0] != 3 || dupes[1][1] != 4 {
		t.Fatalf("dupes: %v", dupes)
	}
	similar := similarSubjects(sortedKeys(nb.Subjects))
	if len(similar) != 1 || similar[0][0] != "Interview prep" || similar[0][1] != "Interview preparation" {
		t.Fatalf("similar subjects: %v", similar)
	}
}
