package courses

import (
	"slices"
	"testing"
	"time"
)

func enrollment(id, difficulty string, pct float64, touched time.Time) Enrollment {
	return Enrollment{
		CourseID: id, EnrolledAt: touched,
		Course:   Course{ID: id, Status: "published", Difficulty: difficulty},
		Progress: EnrollmentProgress{Pct: pct, LastActivityAt: &touched},
	}
}

func TestPickContinue(t *testing.T) {
	now := time.Now()
	done := enrollment("done", DifficultyBeginner, 100, now)
	done.CompletedAt = &now
	archived := enrollment("archived", DifficultyBeginner, 40, now)
	archived.ArchivedAt = &now
	unpublished := enrollment("unpublished", DifficultyBeginner, 40, now)
	unpublished.Course.Status = "archived"
	older := enrollment("older", DifficultyBeginner, 30, now.Add(-48*time.Hour))
	recent := enrollment("recent", DifficultyBeginner, 10, now.Add(-time.Hour))
	all := []Enrollment{done, archived, unpublished, older, recent}

	if e, ok := pickContinue(all, nil); !ok || e.CourseID != "recent" {
		t.Fatalf("want most recently touched unfinished course, got %q ok=%v", e.CourseID, ok)
	}
	if e, ok := pickContinue(all, map[string]bool{"recent": true}); !ok || e.CourseID != "older" {
		t.Fatalf("skip should fall through to the next course, got %q ok=%v", e.CourseID, ok)
	}
	if _, ok := pickContinue([]Enrollment{done, archived, unpublished}, nil); ok {
		t.Fatal("finished, archived and unpublished courses must never be suggested")
	}
	fresh := Enrollment{CourseID: "fresh", EnrolledAt: now, Course: Course{ID: "fresh", Status: "published"}}
	if _, ok := pickContinue([]Enrollment{fresh}, nil); ok {
		t.Fatal("a never-opened course is not one to continue")
	}
	if e, ok := pickStart([]Enrollment{fresh, recent}, nil); !ok || e.CourseID != "fresh" {
		t.Fatalf("want the never-opened course to start, got %q ok=%v", e.CourseID, ok)
	}
}

func TestTargetDifficultyRank(t *testing.T) {
	now := time.Now()
	finished := func(difficulty string) Enrollment {
		e := enrollment("c", difficulty, 100, now)
		e.CompletedAt = &now
		return e
	}
	for name, tc := range map[string]struct {
		in   []Enrollment
		want int
	}{
		"nothing completed starts at beginner": {[]Enrollment{enrollment("c", DifficultyAdvanced, 50, now)}, 0},
		"beginner done steps up":               {[]Enrollment{finished(DifficultyBeginner)}, 1},
		"advanced done stays capped":           {[]Enrollment{finished(DifficultyAdvanced)}, 2},
	} {
		if got := targetDifficultyRank(tc.in); got != tc.want {
			t.Errorf("%s: got %d, want %d", name, got, tc.want)
		}
	}
}

func TestRankNewCourses(t *testing.T) {
	rated := func(r float64) *float64 { return &r }
	c := func(id, difficulty string, tags []string, rating *float64) Course {
		return Course{ID: id, Difficulty: difficulty, Tags: tags, AvgRating: rating}
	}
	candidates := []Course{
		c("off-level", DifficultyAdvanced, nil, rated(5)),
		c("low-rated", DifficultyBeginner, nil, rated(3)),
		c("high-rated", DifficultyBeginner, nil, rated(4.5)),
		c("interest", DifficultyAdvanced, []string{"Go"}, nil),
	}
	var got []string
	for _, course := range rankNewCourses(candidates, []string{"go"}, 0) {
		got = append(got, course.ID)
	}
	want := []string{"interest", "high-rated", "low-rated", "off-level"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v (interest, then level fit, then rating)", got, want)
	}
}

func TestCheckUploadMime(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	html := []byte("<html><script>alert(1)</script>")
	if _, err := CheckUploadMime("image/png", png); err != nil {
		t.Fatalf("valid png rejected: %v", err)
	}
	for name, c := range map[string]struct {
		mime string
		head []byte
	}{
		"text/html claimed":      {"text/html", html},
		"html disguised as png":  {"image/png", html},
		"svg claimed":            {"image/svg+xml", html},
		"octet-stream":           {"application/octet-stream", png},
		"presign html (no head)": {"text/html", nil},
	} {
		if _, err := CheckUploadMime(c.mime, c.head); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
