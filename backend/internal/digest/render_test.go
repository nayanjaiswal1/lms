package digest

import (
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/srs"
)

func TestRenderRecap(t *testing.T) {
	loc := time.FixedZone("IST", 5*3600+1800)
	now := time.Date(2026, 3, 10, 21, 0, 0, 0, loc)
	today := time.Date(2026, 3, 10, 9, 0, 0, 0, loc)
	tomorrow := time.Date(2026, 3, 11, 0, 0, 0, 0, loc)
	revisionAt := now

	card := func(front, back, source string, created time.Time) srs.Card {
		return srs.Card{Front: front, Back: back, SourceType: source, CreatedAt: created}
	}
	item := func(pathID, title string, due bool) paths.PathItem {
		it := paths.PathItem{PathID: pathID, Title: title, Status: "new"}
		if due {
			it.RevisionAt = &revisionAt
		}
		return it
	}
	base := Sources{Loc: loc, WindowStart: now.Add(-24 * time.Hour), WindowEnd: now}

	tests := []struct {
		name  string
		src   func() Sources
		check func(t *testing.T, subject, body string, s Sources)
	}{
		{
			name: "tomorrow plan keeps priority order, caps at 5 and rotates paths",
			src: func() Sources {
				s := base
				s.CalendarTomorrow = []calendar.Event{
					{Title: "Late sync", StartsAt: tomorrow.Add(15 * time.Hour)},
					{Title: "All day", AllDay: true, StartsAt: tomorrow},
					{Title: "Standup", StartsAt: tomorrow.Add(9 * time.Hour)},
				}
				s.NextTasks = []paths.PathItem{
					item("a", "A1", false), item("a", "A2", false), item("a", "A3", false),
					item("b", "B1", false), item("c", "C1", false), item("a", "Due one", true),
				}
				s.DueCards = []srs.Card{card("q", "a", srs.SourceAIDaily, today)}
				return s
			},
			check: func(t *testing.T, _, _ string, s Sources) {
				want := []string{"09:00 Standup", "15:00 Late sync", "Revise: Due one", "1 card due", "Next: A1"}
				if got := buildTomorrow(s); strings.Join(got, "|") != strings.Join(want, "|") {
					t.Fatalf("got %v, want %v", got, want)
				}
				s.CalendarTomorrow, s.DueCards = nil, nil
				want = []string{"Revise: Due one", "Next: A1", "Next: B1", "Next: C1", "Next: A2"}
				if got := buildTomorrow(s); strings.Join(got, "|") != strings.Join(want, "|") {
					t.Fatalf("rotation: got %v, want %v", got, want)
				}
			},
		},
		{
			name: "recall prefers today's ai_daily card and never shows a Back",
			src: func() Sources {
				s := base
				s.DueCards = []srs.Card{
					card("old front", "OLD-BACK-SECRET", "manual", today),
					card("stale daily", "STALE-BACK-SECRET", srs.SourceAIDaily, today.AddDate(0, 0, -2)),
					card("daily front", "DAILY-BACK-SECRET", srs.SourceAIDaily, today),
				}
				s.RecallCard = pickRecallCard(s.DueCards, nil, LocalMidnight(now, loc))
				return s
			},
			check: func(t *testing.T, _, body string, s Sources) {
				if s.RecallCard == nil || s.RecallCard.Front != "daily front" {
					t.Fatalf("picked %+v, want today's ai_daily card", s.RecallCard)
				}
				if !strings.Contains(body, "daily front") || strings.Contains(body, "BACK-SECRET") {
					t.Fatalf("body must show the Front only:\n%s", body)
				}
			},
		},
		{
			name: "done today groups by area and ignores earlier days",
			src: func() Sources {
				s := base
				s.Activity = []activity.Entry{
					{Kind: activity.KindModuleCompleted, Title: "Intro", OccurredAt: today},
					{Kind: activity.KindCourseCompleted, Title: "Go", OccurredAt: today},
					{Kind: activity.KindPathSolved, Title: "Two sum", OccurredAt: today},
					{Kind: activity.KindCardReviewed, Title: "c1", OccurredAt: today},
					{Kind: activity.KindCardReviewed, Title: "c2", OccurredAt: today},
					{Kind: activity.KindLabCompleted, Title: "Yesterday lab", OccurredAt: today.AddDate(0, 0, -1)},
				}
				s.Habits = []HabitDay{{Habit: habit.Habit{Name: "Read", Cadence: habit.CadenceDaily}, DoneToday: true}}
				return s
			},
			check: func(t *testing.T, subject, body string, _ Sources) {
				for _, want := range []string{"- Courses: Intro, Go", "- Paths: Two sum", "- Revision: 2 cards", "- Habits: Read"} {
					if !strings.Contains(body, want) {
						t.Fatalf("missing %q in:\n%s", want, body)
					}
				}
				if strings.Contains(body, "Yesterday lab") || !strings.HasPrefix(subject, "Today: 6 done") {
					t.Fatalf("subject %q / body:\n%s", subject, body)
				}
			},
		},
		{
			name: "invented mistake_fix category is dropped, learned trimmed, answers never shown",
			src: func() Sources {
				s := base
				mod, slug := "m1", "go"
				s.Mistakes = []MistakePattern{{
					Category: "tense", Count30d: 4, Trend: "worsening", ModuleID: &mod, CourseSlug: &slug,
					Examples: []MistakeExample{{Original: "I goed home", Corrected: "CORRECTED-SECRET"}},
				}}
				s.RecallCard = &srs.Card{Front: "q?", Back: "CARD-BACK-SECRET"}
				return s
			},
			check: func(t *testing.T, _, _ string, s Sources) {
				long := strings.Repeat("x", 300)
				reply := `{"headline":"Good day","learned":["a","b","c","d","` + long + `"],
					"mistake_fix":{"category":"invented","pattern":"p","drill":"d"}}`
				ai, err := ParseAISections(reply, s.Mistakes)
				if err != nil || ai.MistakeFix != nil || len(ai.Learned) != 3 {
					t.Fatalf("invented category must be dropped and learned capped: %+v, %v", ai, err)
				}
				ai, _ = ParseAISections(`{"learned":["`+long+`"],"mistake_fix":{"category":"tense","pattern":"p","drill":"Write 3 past-tense sentences"}}`, s.Mistakes)
				if n := len([]rune(ai.Learned[0])); n > maxLearnedRunes || ai.MistakeFix == nil {
					t.Fatalf("learned must be trimmed to %d runes, valid fix kept: %+v", maxLearnedRunes, ai)
				}
				_, body := Render(s, ai, "https://app.test")
				for _, secret := range []string{"CORRECTED-SECRET", "CARD-BACK-SECRET"} {
					if strings.Contains(body, secret) {
						t.Fatalf("%s leaked:\n%s", secret, body)
					}
				}
				for _, want := range []string{"I goed home", "https://app.test/courses/go/learn/m1", "- Fix: Write 3 past-tense sentences"} {
					if !strings.Contains(body, want) {
						t.Fatalf("missing %q:\n%s", want, body)
					}
				}
			},
		},
		{
			name: "mistake drill leads tomorrow and the plan stays capped at 5",
			src: func() Sources {
				s := base
				s.Mistakes = []MistakePattern{{Category: "tense", Count30d: 2}}
				for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
					s.NextTasks = append(s.NextTasks, item(id, strings.ToUpper(id), false))
				}
				return s
			},
			check: func(t *testing.T, _, body string, s Sources) {
				ai := AISections{MistakeFix: &MistakeFix{Category: "tense", Drill: "Drill it"}}
				_, body = Render(s, ai, "")
				tomorrow := body[strings.Index(body, headingTomorrow):]
				lines := strings.Split(strings.TrimSpace(tomorrow), "\n")[1:]
				if len(lines) != maxTomorrowItems || lines[0] != "- Fix: Drill it" {
					t.Fatalf("tomorrow = %v", lines)
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.src()
			subject, body := Render(s, AISections{}, "")
			tc.check(t, subject, body, s)
		})
	}
}

func TestPathDayLinesPaused(t *testing.T) {
	d := PathDay{Plan: paths.DayPlan{Day: 3, Paused: true, Today: []paths.PlanItem{{Title: "two sum"}}}}
	got := strings.Join(pathDayLines(d), "\n")
	if !strings.Contains(got, "Paused on day 3, pick up where you left off") || strings.Contains(got, "planned items done") || strings.Contains(got, "Tomorrow:") {
		t.Fatalf("paused block:\n%s", got)
	}
}

func TestSourcesEmpty(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 3, 10, 21, 0, 0, 0, loc)
	base := Sources{Loc: loc, WindowStart: now.AddDate(0, 0, -7), WindowEnd: now}
	if !base.Empty() {
		t.Fatal("no activity and no plan should be empty")
	}
	old := base
	old.Activity = []activity.Entry{{Kind: activity.KindModuleCompleted, Title: "Old", OccurredAt: now.AddDate(0, 0, -3)}}
	if !old.Empty() {
		t.Fatal("activity before today is not done today")
	}
	done := base
	done.Activity = []activity.Entry{{Kind: activity.KindModuleCompleted, Title: "Intro", OccurredAt: now.Add(-time.Hour)}}
	if done.Empty() {
		t.Fatal("activity today is not empty")
	}
	planned := base
	planned.DueCards = []srs.Card{{Front: "q"}}
	if planned.Empty() {
		t.Fatal("cards due tomorrow is not empty")
	}
	onPath := base
	onPath.PathDays = []PathDay{{Plan: paths.DayPlan{Day: 2}}}
	if onPath.Empty() {
		t.Fatal("an active path day is not empty")
	}
}
