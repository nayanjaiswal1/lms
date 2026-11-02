package srs

import "testing"

func TestParseDailyCards(t *testing.T) {
	reply := `{"cards":[
		{"front":"What is TCP?","back":"a"},
		{"front":"what is  tcp","back":"dup of the first"},
		{"front":"Existing question","back":"dup of an existing card"},
		{"front":"","back":"blank front"},
		{"front":"No back","back":" "},
		{"front":"Q3","back":"a"},{"front":"Q4","back":"a"},{"front":"Q5","back":"a"},
		{"front":"Q6","back":"a"},{"front":"Q7","back":"a"},{"front":"Q8","back":"a"}
	]}`

	got, err := ParseDailyCards(reply, []string{"existing QUESTION?"})
	if err != nil {
		t.Fatalf("ParseDailyCards: %v", err)
	}
	if len(got) != DailyCardCount {
		t.Fatalf("got %d cards, want %d", len(got), DailyCardCount)
	}
	if got[0].Front != "What is TCP?" || got[1].Front != "Q3" {
		t.Fatalf("duplicates/blanks not dropped: %+v", got[:2])
	}
	for _, c := range got {
		if c.SourceType != SourceAIDaily {
			t.Fatalf("source_type = %q, want %q", c.SourceType, SourceAIDaily)
		}
	}
}
