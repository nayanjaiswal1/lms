package entries

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/tasks"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/textsim"
)

type Service struct {
	repo     *Repo
	tasks    *tasks.Repo
	provider llm.LLMProvider
	habits   *habit.Service
}

func NewService(repo *Repo, tasksRepo *tasks.Repo, provider llm.LLMProvider, habits *habit.Service) *Service {
	return &Service{repo: repo, tasks: tasksRepo, provider: provider, habits: habits}
}

func (s *Service) FixEnglish(ctx context.Context, userID, content string) ([]FixEnglishSegment, error) {
	if !s.provider.Available() {
		return nil, ErrAIUnavailable
	}
	if err := privacy.RequireAIConsent(ctx, s.repo.pool, userID); err != nil {
		return nil, fmt.Errorf("entries.FixEnglish: %w", err)
	}
	resp, err := s.provider.Complete(ctx, llm.CompletionRequest{
		Feature:      "entries.FixEnglish",
		SystemPrompt: ai.DiaryFixEnglishSystemPrompt,
		UserPrompt:   content,
		MaxTokens:    4096,
		Temperature:  0.2,
		JSONMode:     true,
	})
	if err != nil {
		return nil, fmt.Errorf("entries: fix english: AI call: %w", err)
	}
	var parsed FixEnglishResponse
	if err := json.Unmarshal([]byte(resp.Content), &parsed); err != nil {
		return nil, fmt.Errorf("entries: fix english: parse AI response: %w", err)
	}
	return parsed.Segments, nil
}

func (s *Service) Preview(ctx context.Context, userID, entryDate, content string, withLearned bool) ([]Highlight, error) {
	if !s.provider.Available() {
		return nil, ErrAIUnavailable
	}
	if err := privacy.RequireAIConsent(ctx, s.repo.pool, userID); err != nil {
		return nil, fmt.Errorf("entries.Preview: %w", err)
	}
	habits, openTasks, err := s.vocabulary(ctx, userID, entryDate)
	if err != nil {
		return nil, fmt.Errorf("entries.Preview: %w", err)
	}
	var categories []CategoryNode
	if withLearned {
		if categories, err = s.repo.ListCategories(ctx, userID); err != nil {
			return nil, fmt.Errorf("entries.Preview: %w", err)
		}
	}

	resp, err := s.provider.Complete(ctx, llm.CompletionRequest{
		Feature:      "entries.Preview",
		SystemPrompt: ai.DiaryAnalyzeSystemPrompt,
		UserPrompt:   buildAnalyzePrompt(content, habits, openTasks, withLearned, categories),
		MaxTokens:    2048,
		Temperature:  0.2,
		JSONMode:     true,
	})
	if err != nil {
		return nil, fmt.Errorf("entries: preview: AI call: %w", err)
	}

	var parsed struct {
		Highlights []Highlight `json:"highlights"`
	}
	if err := json.Unmarshal([]byte(resp.Content), &parsed); err != nil {
		return nil, fmt.Errorf("entries: preview: parse AI response: %w", err)
	}
	return cleanHighlights(parsed.Highlights, habits, openTasks, withLearned), nil
}

func (s *Service) Apply(ctx context.Context, entry Entry, edited []Highlight, withLearned bool) ([]Highlight, error) {
	habits, openTasks, err := s.vocabulary(ctx, entry.UserID, entry.EntryDate)
	if err != nil {
		return nil, fmt.Errorf("entries.Apply: %w", err)
	}

	var resolved []Highlight
	err = s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		var applyErr error
		resolved, applyErr = s.applyHighlights(ctx, tx, entry, edited, habits, openTasks, withLearned)
		if applyErr != nil {
			return applyErr
		}
		return s.repo.SaveAnalysisTx(ctx, tx, entry.ID, resolved, ContentHash(entry.Content))
	})
	if err != nil {
		return nil, fmt.Errorf("entries: apply: %w", err)
	}
	return resolved, nil
}

func (s *Service) vocabulary(ctx context.Context, userID, entryDate string) ([]habit.Habit, []tasks.Task, error) {
	entryDay, err := time.Parse("2006-01-02", entryDate)
	if err != nil {
		return nil, nil, fmt.Errorf("entries: parse entry date: %w", err)
	}
	monthView, err := s.habits.MonthView(ctx, userID, entryDay.Format("2006-01"))
	if err != nil {
		return nil, nil, fmt.Errorf("entries: load habits: %w", err)
	}
	openTasks, err := s.tasks.ListByStatuses(ctx, userID, tasks.OpenStatuses)
	if err != nil {
		return nil, nil, fmt.Errorf("entries: load open tasks: %w", err)
	}
	return monthView.Habits, openTasks, nil
}

var validGoalCadences = map[string]bool{"daily": true, "weekly": true, "monthly": true}

func cleanHighlights(detected []Highlight, habits []habit.Habit, openTasks []tasks.Task, withLearned bool) []Highlight {
	habitByID := make(map[string]bool, len(habits))
	for _, h := range habits {
		habitByID[h.ID] = true
	}
	openTaskByID := make(map[string]bool, len(openTasks))
	for _, t := range openTasks {
		openTaskByID[t.ID] = true
	}

	cleaned := make([]Highlight, 0, len(detected))
	for _, h := range detected {
		h.Text = strings.TrimSpace(h.Text)
		if h.Text == "" || h.End <= h.Start {
			continue
		}
		switch h.Kind {
		case HighlightHabit:
			if !habitByID[h.RefID] {
				continue
			}
		case HighlightTaskDone:
			if !openTaskByID[h.RefID] {
				continue
			}
		case HighlightTaskNew, HighlightBuyNew:

		case HighlightGoal:
			if strings.TrimSpace(h.Title) == "" || !validGoalCadences[h.Cadence] {
				continue
			}
		case HighlightLearned:
			if !withLearned || !clampLearned(&h) {
				continue
			}
		default:
			continue
		}
		cleaned = append(cleaned, h)
	}
	return cleaned
}

func (s *Service) applyHighlights(ctx context.Context, tx pgx.Tx, entry Entry, detected []Highlight, habits []habit.Habit, openTasks []tasks.Task, withLearned bool) ([]Highlight, error) {
	habitByID := make(map[string]habit.Habit, len(habits))
	for _, h := range habits {
		habitByID[h.ID] = h
	}
	openTaskByID := make(map[string]bool, len(openTasks))
	openTaskByTitle := make(map[string]tasks.Task, len(openTasks))
	for _, t := range openTasks {
		openTaskByID[t.ID] = true
		openTaskByTitle[normalizeTaskText(t.Title)] = t
	}

	resolved := make([]Highlight, 0, len(detected))
	for _, h := range detected {
		h.Text = strings.TrimSpace(h.Text)
		if h.Text == "" || h.End <= h.Start {
			continue
		}
		prior, alreadyApplied := priorHighlight(entry.Highlights, h)

		switch h.Kind {
		case HighlightHabit:
			hab, ok := habitByID[h.RefID]
			if !ok {
				continue
			}
			period := alignPeriod(entryDate(entry), hab.Cadence)
			if !alreadyApplied {
				if err := s.habits.SetCompletionTx(ctx, tx, entry.UserID, hab.ID, period.Format("2006-01-02")); err != nil {
					return nil, fmt.Errorf("entries: analyze: set habit completion: %w", err)
				}
			}

			if meta := allowedHabitMetadata(hab, h.Metadata); len(meta) > 0 {
				if err := s.habits.SetCompletionMetadataTx(ctx, tx, entry.UserID, hab.ID, period.Format("2006-01-02"), meta); err != nil {
					return nil, fmt.Errorf("entries: analyze: set habit metadata: %w", err)
				}
			}

		case HighlightTaskDone:
			if !openTaskByID[h.RefID] {
				continue
			}
			if !alreadyApplied {
				if err := s.tasks.CompleteTx(ctx, tx, entry.UserID, h.RefID); err != nil {
					return nil, fmt.Errorf("entries: analyze: complete task: %w", err)
				}
			}

		case HighlightTaskNew:
			if alreadyApplied {
				h.RefID = prior.RefID
			} else if existing, ok := openTaskByTitle[normalizeTaskText(h.Text)]; ok {
				h.RefID = existing.ID
			} else {
				t, err := s.tasks.InsertTaskTx(ctx, tx, entry.UserID, tasks.Task{Title: h.Text, Status: tasks.StatusInbox, Kind: tasks.KindTodo, SourceEntryID: &entry.ID})
				if err != nil {
					return nil, fmt.Errorf("entries: analyze: capture task: %w", err)
				}
				h.RefID = t.ID
			}

		case HighlightBuyNew:
			if alreadyApplied {
				h.RefID = prior.RefID
			} else if existing, ok := openTaskByTitle[normalizeTaskText(h.Text)]; ok {
				h.RefID = existing.ID
			} else {
				t, err := s.tasks.InsertTaskTx(ctx, tx, entry.UserID, tasks.Task{Title: h.Text, Status: tasks.StatusInbox, Kind: tasks.KindBuy, SourceEntryID: &entry.ID})
				if err != nil {
					return nil, fmt.Errorf("entries: analyze: capture buy task: %w", err)
				}
				h.RefID = t.ID
			}

		case HighlightGoal:
			if alreadyApplied {
				h.RefID = prior.RefID
			} else if match, ok := matchExistingHabit(h.Title, habits); ok {
				h.RefID = match.ID
			} else {
				created, err := s.habits.CreateTx(ctx, tx, entry.UserID, habit.CreateRequest{
					Name:    h.Title,
					Cadence: habit.Cadence(h.Cadence),
				})
				if err != nil {
					return nil, fmt.Errorf("entries: analyze: create goal habit: %w", err)
				}
				h.RefID = created.ID
			}

		case HighlightLearned:
			if !withLearned || !clampLearned(&h) {
				continue
			}
			if alreadyApplied {
				h.RefID = prior.RefID
			} else {
				created, err := s.repo.CreateEntryTx(ctx, tx, entry.UserID, CreateEntryRequest{
					EntryDate:   &entry.EntryDate,
					Category:    h.Category,
					Subcategory: h.Subcategory,
					Title:       h.Title,
					Content:     h.Text,
				})
				if err != nil {
					return nil, fmt.Errorf("entries: analyze: file learning: %w", err)
				}
				h.RefID = created.ID
			}

		default:
			continue
		}

		resolved = append(resolved, h)
	}
	return resolved, nil
}

func clampLearned(h *Highlight) bool {
	h.Category = ClampField(h.Category, MaxCategoryLength)
	h.Subcategory = ClampField(h.Subcategory, MaxCategoryLength)
	h.Title = ClampField(h.Title, MaxTitleLength)
	return h.Category != "" && h.Subcategory != "" && h.Title != ""
}

const sameTextThreshold = 0.6

func priorHighlight(prior []Highlight, h Highlight) (Highlight, bool) {
	var best Highlight
	bestScore := sameTextThreshold
	found := false
	for _, p := range prior {
		if p.Kind != h.Kind {
			continue
		}
		if (h.Kind == HighlightHabit || h.Kind == HighlightTaskDone) && p.RefID != h.RefID {
			continue
		}
		if score := textsim.Similarity(p.Text, h.Text); score >= bestScore {
			best, bestScore, found = p, score, true
		}
	}
	return best, found
}

func matchExistingHabit(title string, habits []habit.Habit) (habit.Habit, bool) {
	needle := strings.ToLower(strings.TrimSpace(title))
	if needle == "" {
		return habit.Habit{}, false
	}
	var best habit.Habit
	bestScore := sameTextThreshold
	found := false
	for _, h := range habits {
		name := strings.ToLower(h.Name)
		if strings.Contains(name, needle) || strings.Contains(needle, name) {
			return h, true
		}
		if score := textsim.Similarity(name, needle); score >= bestScore {
			best, bestScore, found = h, score, true
		}
	}
	return best, found
}

func allowedHabitMetadata(hab habit.Habit, extracted map[string]any) map[string]any {
	if len(extracted) == 0 {
		return nil
	}
	fields := habit.FieldsForHabit(hab)
	if len(fields) == 0 {
		return nil
	}
	allowed := make(map[string]bool, len(fields))
	for _, f := range fields {
		allowed[f.Key] = true
	}
	out := make(map[string]any, len(extracted))
	for k, v := range extracted {
		if allowed[k] {
			out[k] = v
		}
	}
	return out
}

func normalizeTaskText(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}

func entryDate(e Entry) time.Time {
	t, _ := time.Parse("2006-01-02", e.EntryDate)
	return t
}

func alignPeriod(entryDate time.Time, cadence habit.Cadence) time.Time {
	switch cadence {
	case habit.CadenceWeekly:
		offset := (int(entryDate.Weekday()) + 6) % 7
		return entryDate.AddDate(0, 0, -offset)
	case habit.CadenceMonthly:
		return time.Date(entryDate.Year(), entryDate.Month(), 1, 0, 0, 0, 0, entryDate.Location())
	default:
		return entryDate
	}
}

func buildAnalyzePrompt(content string, habits []habit.Habit, openTasks []tasks.Task, withLearned bool, categories []CategoryNode) string {
	var sb strings.Builder
	sb.WriteString("Existing habits (id: name, cadence, optional entry fields):\n")
	if len(habits) == 0 {
		sb.WriteString("(none)\n")
	}
	for _, h := range habits {
		fmt.Fprintf(&sb, "- %s: %s (%s)", h.ID, h.Name, h.Cadence)
		if fields := habit.FieldsForHabit(h); len(fields) > 0 {
			sb.WriteString(" [fields: ")
			for i, f := range fields {
				if i > 0 {
					sb.WriteString(", ")
				}
				fmt.Fprintf(&sb, "%s (%s)", f.Key, f.Kind)
			}
			sb.WriteString("]")
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\nExisting open tasks (id: title):\n")
	if len(openTasks) == 0 {
		sb.WriteString("(none)\n")
	}
	for _, t := range openTasks {
		fmt.Fprintf(&sb, "- %s: %s\n", t.ID, t.Title)
	}
	if withLearned {
		sb.WriteString("\nLearning journal: on. Existing category / subcategory pairs (reuse one when it fits):\n")
		if len(categories) == 0 {
			sb.WriteString("(none)\n")
		}
		WriteCategoryPairs(&sb, categories)
	} else {
		sb.WriteString("\nLearning journal: off. Never emit \"learned\" highlights.\n")
	}
	sb.WriteString("\nDiary entry (analyze exactly as given; offsets must index into this exact text):\n")
	sb.WriteString(content)
	return sb.String()
}
