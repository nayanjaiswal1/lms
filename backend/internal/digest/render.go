package digest

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/paths"
)

const (
	headingRecall   = "## Recall before you read"
	headingDone     = "## Done today"
	headingLearned  = "## What you learned"
	headingFix      = "## Fix your recurring mistake"
	headingFixed    = "## Fixed this week"
	headingPathDay  = "## Your plan: "
	headingTomorrow = "## Tomorrow"
	headingStreak   = "## Streak"
)

const (
	subjectFormat     = "Today: %d done · tomorrow: %d planned"
	recallCheckLine   = "Open MindForge to check your answer."
	recallLinkFormat  = "Check your answer: %s"
	reflectionPrompt  = "In one line, what clicked today?"
	headlineFormat    = "%s done today."
	headlineQuiet     = "A quiet day: nothing logged yet."
	thingSingular     = "1 thing"
	thingPluralFormat = "%d things"
	fixPatternFormat  = "Pattern: %s (%d in the last 30 days, %s)"
	fixPatternAIFmt   = "Pattern: %s"
	fixExampleFormat  = "You wrote: %q"
	fixDrillFormat    = "Drill: %s"
	fixCardDrill      = "Practice this card"
	fixLessonDrill    = "Review this lesson"
	fixCardLinkFormat = "Practice it: %s"
	fixLessonLinkFmt  = "Review the lesson: %s"
	tomorrowFixFormat = "Fix: %s"
	doneMoreFormat    = " +%d more"
	doneTitleFormat   = "%s: %s"
	doneCardsFormat   = "Revision: %s"
	cardsDueFormat    = "%s due"
	pointsDueFormat   = "%d topics to revisit"
	reviseFormat      = "Revise: %s"
	nextFormat        = "Next: %s"
	habitFormat       = "Habit: %s"
	timedFormat       = "%s %s"
	streakKeptFormat  = "%d-day streak, kept going today."
	streakQuietFormat = "Your %d-day streak is still going. %s is enough to keep it."
	actionCardReview  = "1 card review"
	actionPathTask    = "1 path task"
	actionRead        = "A few minutes of reading"
	cardSingular      = "card"
	cardPlural        = "cards"
	timeLayout        = "15:04"
	dateLayout        = "2006-01-02"
	maxDoneLines      = 6
	maxDoneTitles     = 3
	maxLearnedLines   = 3
	maxTomorrowItems  = 5
	pathPausedFormat  = "Paused on day %d, pick up where you left off:"
	routeReview       = "/learning/revision"
	routeLessonFormat = "/courses/%s/learn/%s"
)

const (
	kindAnnotationNote  = "annotation:highlight"
	kindAnnotationError = "annotation:mistake"
)

const (
	areaCourses  = "Courses"
	areaPaths    = "Paths"
	areaLabs     = "Labs"
	areaRevision = "Revision"
	areaHabits   = "Habits"
	areaNotes    = "Notes"
)

var areaOrder = []string{areaCourses, areaPaths, areaLabs, areaRevision, areaHabits, areaNotes}

var kindArea = map[string]string{
	activity.KindModuleCompleted: areaCourses,
	activity.KindCourseCompleted: areaCourses,
	activity.KindQuizAttempt:     areaCourses,
	activity.KindPathSolved:      areaPaths,
	activity.KindLabCompleted:    areaLabs,
	activity.KindCardReviewed:    areaRevision,
	activity.KindReflection:      areaNotes,
	kindAnnotationNote:           areaNotes,
	kindAnnotationError:          areaNotes,
}

func (s Sources) location() *time.Location {
	if s.Loc == nil {
		return time.UTC
	}
	return s.Loc
}

func (s Sources) todayStart() time.Time {
	return LocalMidnight(s.WindowEnd, s.location())
}

func (s Sources) todayActivity() []activity.Entry {
	start := s.todayStart()
	var out []activity.Entry
	for _, e := range s.Activity {
		if !e.OccurredAt.Before(start) {
			out = append(out, e)
		}
	}
	return out
}

func PromptContext(sources Sources) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Window: %s to %s\n\n", sources.WindowStart.Format(dateLayout), sources.WindowEnd.Format(dateLayout))

	if len(sources.NextTasks) > 0 {
		b.WriteString("Path tasks due or next up:\n")
		for _, t := range sources.NextTasks {
			fmt.Fprintf(&b, "- %s [%s]\n", t.Title, t.Status)
		}
		b.WriteString("\n")
	}

	if plan := buildTomorrow(sources); len(plan) > 0 {
		b.WriteString("Tomorrow's plan:\n")
		for _, item := range plan {
			fmt.Fprintf(&b, "- %s\n", item)
		}
		b.WriteString("\n")
	}

	for _, d := range sources.PathDays {
		fmt.Fprintf(&b, "Learning path %q, day %d:\n", d.Plan.PathTitle, d.Plan.Day)
		for _, l := range pathDayLines(d) {
			fmt.Fprintf(&b, "%s\n", l)
		}
		b.WriteString("\n")
	}

	if len(sources.DueCards) > 0 {
		fmt.Fprintf(&b, "Flashcards due for review (%d):\n", len(sources.DueCards))
		for _, c := range sources.DueCards {
			fmt.Fprintf(&b, "- %s\n", c.Front)
		}
		b.WriteString("\n")
	}

	if len(sources.Mistakes) > 0 {
		b.WriteString("Mistake patterns (the only categories mistake_fix may use):\n")
		for _, p := range sources.Mistakes {
			fmt.Fprintf(&b, "- category=%s today=%d last30d=%d trend=%s\n", p.Category, p.CountToday, p.Count30d, p.Trend)
			for _, ex := range p.Examples {
				fmt.Fprintf(&b, "  - wrote %q, corrected %q\n", ex.Original, ex.Corrected)
			}
		}
		b.WriteString("\n")
	}

	if notes := todayNotes(sources); len(notes) > 0 {
		b.WriteString("Student's own notes and reflections today:\n")
		for _, e := range notes {
			fmt.Fprintf(&b, "- %s: %s\n", e.Title, e.Summary)
		}
		b.WriteString("\n")
	}

	if len(sources.Activity) == 0 {
		b.WriteString("No other recorded activity in this window.\n")
		return b.String()
	}

	b.WriteString("Activity:\n")
	for _, e := range sources.Activity {
		fmt.Fprintf(&b, "- [%s] %s: %s\n", e.OccurredAt.Format(dateLayout), e.Title, e.Summary)
	}
	return b.String()
}

func Render(sources Sources, ai AISections, appURL string) (subject, body string) {
	var sections []string
	add := func(heading string, lines ...string) {
		if len(lines) > 0 {
			sections = append(sections, heading+"\n"+strings.Join(lines, "\n"))
		}
	}
	link := func(format, route string) []string {
		if appURL == "" {
			return nil
		}
		return []string{fmt.Sprintf(format, strings.TrimRight(appURL, "/")+route)}
	}

	doneLines, doneCount := doneToday(sources)
	headline := ai.Headline
	if headline == "" {
		headline = fallbackHeadline(doneCount)
	}
	sections = append(sections, headline)

	if c := sources.RecallCard; c != nil {
		lines := []string{c.Front, ""}
		if l := link(recallLinkFormat, routeReview); l != nil {
			lines = append(lines, l...)
		} else {
			lines = append(lines, recallCheckLine)
		}
		add(headingRecall, lines...)
	}

	add(headingDone, bullets(doneLines)...)
	learnedLines := bullets(ai.Learned)
	if len(ai.Learned) == 0 {
		learnedLines = learnedFallback(sources)
	}
	add(headingLearned, append(learnedLines, "", reflectionPrompt)...)

	for _, d := range sources.PathDays {
		add(headingPathDay+d.Plan.PathTitle, pathDayLines(d)...)
	}

	fixLines, drill := mistakeSection(sources, ai, link)
	add(headingFix, fixLines...)
	add(headingFixed, bullets(sources.FixedPoints)...)

	tomorrow := buildTomorrow(sources)
	if drill != "" {
		tomorrow = append([]string{fmt.Sprintf(tomorrowFixFormat, drill)}, tomorrow...)
		if len(tomorrow) > maxTomorrowItems {
			tomorrow = tomorrow[:maxTomorrowItems]
		}
	}
	add(headingTomorrow, bullets(tomorrow)...)
	if line := streakLine(sources, doneCount); line != "" {
		add(headingStreak, line)
	}

	return fmt.Sprintf(subjectFormat, doneCount, len(tomorrow)), strings.Join(sections, "\n\n")
}

func (s Sources) Empty() bool {
	_, done := doneToday(s)
	return done == 0 && len(s.Mistakes) == 0 && len(s.FixedPoints) == 0 && len(s.PathDays) == 0 && len(buildTomorrow(s)) == 0
}

func fallbackHeadline(done int) string {
	switch done {
	case 0:
		return headlineQuiet
	case 1:
		return fmt.Sprintf(headlineFormat, thingSingular)
	default:
		return fmt.Sprintf(headlineFormat, fmt.Sprintf(thingPluralFormat, done))
	}
}

func mistakeSection(s Sources, ai AISections, link func(format, route string) []string) (lines []string, drill string) {
	if len(s.Mistakes) == 0 {
		return nil, ""
	}
	p := s.Mistakes[0]
	patternLine := fmt.Sprintf(fixPatternFormat, strings.ReplaceAll(p.Category, "_", " "), p.Count30d, p.Trend)
	if f := ai.MistakeFix; f != nil {
		for _, c := range s.Mistakes {
			if c.Category == f.Category {
				p = c
			}
		}
		drill = f.Drill
		if f.Pattern != "" {
			patternLine = fmt.Sprintf(fixPatternAIFmt, f.Pattern)
		}
	}

	lines = []string{patternLine}
	if len(p.Examples) > 0 {
		lines = append(lines, fmt.Sprintf(fixExampleFormat, truncateRunes(p.Examples[0].Original, maxFixRunes)))
	}

	var linkLines []string
	switch {
	case p.CardID != nil:
		linkLines = link(fixCardLinkFormat, routeReview)
		if drill == "" {
			drill = fixCardDrill
		}
	case p.ModuleID != nil && p.CourseSlug != nil:
		linkLines = link(fixLessonLinkFmt, fmt.Sprintf(routeLessonFormat, *p.CourseSlug, *p.ModuleID))
		if drill == "" {
			drill = fixLessonDrill
		}
	}
	if drill != "" {
		lines = append(lines, fmt.Sprintf(fixDrillFormat, drill))
	}
	return append(lines, linkLines...), drill
}

func bullets(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = "- " + l
	}
	return out
}

func doneToday(s Sources) (lines []string, total int) {
	titles := map[string][]string{}
	counts := map[string]int{}
	for _, e := range s.todayActivity() {
		area, ok := kindArea[e.Kind]
		if !ok {
			continue
		}
		counts[area]++
		titles[area] = append(titles[area], e.Title)
	}
	for _, h := range s.Habits {
		if h.DoneToday {
			counts[areaHabits]++
			titles[areaHabits] = append(titles[areaHabits], h.Name)
		}
	}

	for _, area := range areaOrder {
		n := counts[area]
		if n == 0 {
			continue
		}
		total += n
		if area == areaRevision {
			lines = append(lines, fmt.Sprintf(doneCardsFormat, countCards(n)))
			continue
		}
		shown := titles[area]
		if len(shown) > maxDoneTitles {
			shown = shown[:maxDoneTitles]
		}
		line := fmt.Sprintf(doneTitleFormat, area, strings.Join(shown, ", "))
		if n > len(shown) {
			line += fmt.Sprintf(doneMoreFormat, n-len(shown))
		}
		lines = append(lines, line)
	}
	if len(lines) > maxDoneLines {
		lines = lines[:maxDoneLines]
	}
	return lines, total
}

func countCards(n int) string {
	if n == 1 {
		return "1 " + cardSingular
	}
	return fmt.Sprintf("%d %s", n, cardPlural)
}

func todayNotes(s Sources) []activity.Entry {
	var out []activity.Entry
	for _, e := range s.todayActivity() {
		if kindArea[e.Kind] == areaNotes && e.Kind != kindAnnotationError {
			out = append(out, e)
		}
	}
	return out
}

func learnedFallback(s Sources) []string {
	notes := todayNotes(s)
	if len(notes) > maxLearnedLines {
		notes = notes[:maxLearnedLines]
	}
	titles := make([]string, len(notes))
	for i, e := range notes {
		titles[i] = e.Title
	}
	return bullets(titles)
}

func dueHabits(habits []HabitDay, wd time.Weekday) []HabitDay {
	var out []HabitDay
	for _, h := range habits {
		switch h.Cadence {
		case habit.CadenceDaily:
			out = append(out, h)
		case habit.CadenceWeekly:
			for _, d := range h.Weekdays {
				if time.Weekday(d) == wd {
					out = append(out, h)
					break
				}
			}
		}
	}
	return out
}

func buildTomorrow(s Sources) []string {
	loc := s.location()
	var items []string

	events := make([]calendar.Event, 0, len(s.CalendarTomorrow))
	for _, e := range s.CalendarTomorrow {
		if !e.AllDay {
			events = append(events, e)
		}
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].StartsAt.Before(events[j].StartsAt) })
	for _, e := range events {
		items = append(items, fmt.Sprintf(timedFormat, e.StartsAt.In(loc).Format(timeLayout), e.Title))
	}

	var todo []paths.PathItem
	var revise []string
	for _, t := range s.NextTasks {
		if t.RevisionAt != nil {
			revise = append(revise, t.Title)
		} else {
			todo = append(todo, t)
		}
	}
	if len(revise) > 0 {
		items = append(items, fmt.Sprintf(reviseFormat, strings.Join(revise, ", ")))
	}
	if n := len(s.DueCards); n > 0 {
		items = append(items, fmt.Sprintf(cardsDueFormat, countCards(n)))
	}
	if n := len(s.DuePoints); n > 0 {
		items = append(items, fmt.Sprintf(pointsDueFormat, n))
	}

	for _, t := range s.TasksTomorrow {
		if start, err := time.Parse(time.RFC3339, t.ScheduledStart); err == nil {
			items = append(items, fmt.Sprintf(timedFormat, start.In(loc).Format(timeLayout), t.Title))
		} else {
			items = append(items, t.Title)
		}
	}

	tomorrowWeekday := s.todayStart().AddDate(0, 0, 1).Weekday()
	for _, h := range dueHabits(s.Habits, tomorrowWeekday) {
		items = append(items, fmt.Sprintf(habitFormat, h.Name))
	}

	for _, t := range interleaveByPath(todo) {
		items = append(items, fmt.Sprintf(nextFormat, t.Title))
	}

	if len(items) > maxTomorrowItems {
		items = items[:maxTomorrowItems]
	}
	return items
}

func interleaveByPath(items []paths.PathItem) []paths.PathItem {
	var order []string
	byPath := map[string][]paths.PathItem{}
	for _, it := range items {
		if _, ok := byPath[it.PathID]; !ok {
			order = append(order, it.PathID)
		}
		byPath[it.PathID] = append(byPath[it.PathID], it)
	}
	out := make([]paths.PathItem, 0, len(items))
	for len(out) < len(items) {
		for _, id := range order {
			if q := byPath[id]; len(q) > 0 {
				out = append(out, q[0])
				byPath[id] = q[1:]
			}
		}
	}
	return out
}

func streakLine(s Sources, doneCount int) string {
	if s.StreakDays <= 0 {
		return ""
	}
	if doneCount > 0 {
		return fmt.Sprintf(streakKeptFormat, s.StreakDays)
	}
	action := actionRead
	switch {
	case len(s.DueCards) > 0:
		action = actionCardReview
	case len(s.NextTasks) > 0:
		action = actionPathTask
	}
	return fmt.Sprintf(streakQuietFormat, s.StreakDays, action)
}

func pathDayLines(d PathDay) []string {
	var lines []string
	done := 0
	for _, it := range d.Plan.Today {
		if it.Done {
			done++
		}
	}
	if d.Plan.Paused {
		lines = append(lines, fmt.Sprintf(pathPausedFormat, d.Plan.Day))
	} else {
		lines = append(lines, fmt.Sprintf("Day %d: %d of %d planned items done today.", d.Plan.Day, done, len(d.Plan.Today)))
	}
	for _, it := range d.Plan.Today {
		mark := "[ ] "
		if it.Done {
			mark = "[x] "
		}
		lines = append(lines, "- "+mark+it.Title)
		if it.Notes != "" {
			lines = append(lines, "    Your note: "+it.Notes)
		}
	}
	if d.Log != "" {
		lines = append(lines, "Your study log: "+d.Log)
	}
	if n := len(d.Plan.CarriedOver); n > 0 {
		lines = append(lines, fmt.Sprintf("%d carried over, ready when you are:", n))
		for _, it := range d.Plan.CarriedOver {
			lines = append(lines, "- "+it.Title)
		}
	}
	if len(d.Due) > 0 {
		lines = append(lines, "Due for revision:")
		for _, v := range d.Due {
			lines = append(lines, "- "+v.Title)
		}
	}
	if len(d.Tomorrow) > 0 {
		lines = append(lines, "Tomorrow:")
		for _, it := range d.Tomorrow {
			lines = append(lines, "- "+it.Title)
		}
	}
	return lines
}
