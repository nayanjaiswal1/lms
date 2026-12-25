package courses

import "testing"

func TestParseLessonImport(t *testing.T) {
	good := "\ufeffsection,title,content,estimated_minutes,is_free_preview\nIntro,Welcome,\"Hello,\nworld\",5,true\nIntro,Next,Text,,\n"
	lessons, errs, err := parseLessonImport("csv", good)
	if err != nil || len(errs) != 0 || len(lessons) != 2 {
		t.Fatalf("good csv: %d lessons, %v, %v", len(lessons), errs, err)
	}
	if l := lessons[0]; l.Content != "Hello,\nworld" || l.EstimatedMinutes == nil || *l.EstimatedMinutes != 5 || !l.IsFreePreview {
		t.Fatalf("first lesson = %+v", l)
	}
	bad := "section,title,content,estimated_minutes\nIntro,A,Text,abc\nIntro,,Text,\nIntro,B,,\nIntro,a,Text,\nshort\nIntro,C,Text,\n"
	_, errs, err = parseLessonImport("csv", bad)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{2: "estimated_minutes", 3: "title", 4: "content", 5: "title", 6: "row"}
	if len(errs) != len(want) {
		t.Fatalf("errors = %+v", errs)
	}
	for _, e := range errs {
		if want[e.Row] != e.Field {
			t.Errorf("row %d reported %q, want %q", e.Row, e.Field, want[e.Row])
		}
	}
	for _, c := range [][2]string{{"csv", ""}, {"csv", "section,title\n"}, {"csv", "section,title,content,price\n"}, {"json", `{"title":1}`}, {"json", `[{"titel":"x"}]`}} {
		if _, _, err := parseLessonImport(c[0], c[1]); err == nil {
			t.Errorf("accepted %s %q", c[0], c[1])
		}
	}
}
