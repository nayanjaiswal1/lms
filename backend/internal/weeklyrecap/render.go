package weeklyrecap

import (
	"fmt"
	"strings"

	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/habit"
)

const Subject = "Your week on MindForge"

var kindOrder = []struct{ Kind, Label string }{
	{activity.KindModuleCompleted, "Lessons completed"},
	{activity.KindCourseCompleted, "Courses completed"},
	{activity.KindQuizAttempt, "Quizzes taken"},
	{activity.KindLabCompleted, "Labs completed"},
	{activity.KindPathSolved, "Path problems solved"},
	{activity.KindCardReviewed, "Flashcards reviewed"},
	{activity.KindReflection, "Reflections written"},
}

const keepPacePrompt = "Keep the pace, or lighten it? Reply or change the plan in the app."

const weekWindow = 7

var cadenceUnit = map[habit.Cadence]string{
	habit.CadenceDaily:   "day",
	habit.CadenceWeekly:  "week",
	habit.CadenceMonthly: "month",
}

func Change(count, previous int) string {
	switch d := count - previous; {
	case previous == 0:
		return "none last week"
	case d == 0:
		return "same as last week"
	default:
		return fmt.Sprintf("%+d vs last week", d)
	}
}

func Render(r Recap, pageURL string) string {
	var b strings.Builder
	b.WriteString("Here is your week.\n\n")

	if len(r.Stats) > 0 {
		b.WriteString("Activity:\n")
		for _, s := range r.Stats {
			fmt.Fprintf(&b, "- %s: %d (%s)\n", s.Label, s.Count, Change(s.Count, s.Previous))
		}
		b.WriteString("\n")
	}

	for _, w := range r.Paths {
		fmt.Fprintf(&b, "%s: studied on %d of the last %d days.\n", w.PathTitle, w.DaysActive, weekWindow)
		for _, n := range w.Notes {
			fmt.Fprintf(&b, "- %s: %s\n", n.Title, n.Notes)
		}
		if w.MostSlipped != "" {
			fmt.Fprintf(&b, "Most slipped: %s\n", w.MostSlipped)
		}
		b.WriteString(keepPacePrompt + "\n\n")
	}

	if len(r.Streaks) > 0 {
		b.WriteString("Habit streaks:\n")
		for _, s := range r.Streaks {
			unit := cadenceUnit[s.Cadence]
			plural := "s"
			if s.Streak == 1 {
				plural = ""
			}
			fmt.Fprintf(&b, "- %s: %d %s%s\n", s.Name, s.Streak, unit, plural)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "See everything for this week: %s", pageURL)
	return b.String()
}
