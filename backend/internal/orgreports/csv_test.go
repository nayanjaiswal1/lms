package orgreports

import "testing"

func TestCSVRecordNeutralisesFormulas(t *testing.T) {
	rec := csvRecord(Row{Name: `=HYPERLINK("http://x","y")`, Email: "+1@x.test", Groups: []string{"@ops", "B"}})
	for i, want := range []string{`'=HYPERLINK("http://x","y")`, "'+1@x.test", "'@ops; B"} {
		if rec[i] != want {
			t.Errorf("column %d = %q, want %q", i, rec[i], want)
		}
	}
}
