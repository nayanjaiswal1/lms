package diary

import (
	"context"
	"errors"
	"github.com/mindforge/backend/internal/testdomain"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/journal"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/testdb"
)

// seedUser inserts the minimum users row diary_entries.user_id's FK requires.
func seedUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, email string) string {
	t.Helper()
	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ($1, 'Diary User') RETURNING id`, email,
	).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return userID
}

// TestGetOrCreateByDate_Idempotent exercises the ON CONFLICT upsert: calling
// it twice for the same user+date must return the same row, never a
// duplicate — the exact behavior UpdateContent's handler relies on to
// upsert-then-patch without a separate "does today's entry exist" check.
func TestGetOrCreateByDate_Idempotent(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	userID := seedUser(t, ctx, pool, "diary-user@"+testdomain.Domain)

	first, err := repo.GetOrCreateByDate(ctx, userID, "2026-08-11")
	if err != nil {
		t.Fatalf("GetOrCreateByDate first: %v", err)
	}
	second, err := repo.GetOrCreateByDate(ctx, userID, "2026-08-11")
	if err != nil {
		t.Fatalf("GetOrCreateByDate second: %v", err)
	}
	if first.ID != second.ID {
		t.Errorf("expected the same entry id both calls, got %q then %q", first.ID, second.ID)
	}

	var count int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM diary_entries WHERE user_id = $1 AND entry_date = '2026-08-11'`, userID,
	).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if count != 1 {
		t.Errorf("expected exactly 1 row for user+date, got %d", count)
	}
}

// TestServiceApplyHighlights_HabitAndDedup exercises Service.applyHighlights
// (the core of Service.Apply) against a real database: a "habit"
// span resolves against the caller's own habit and marks it complete for the
// entry's day, and re-running the same detected span a second time (as a
// later analysis pass on an edited entry would) must NOT create a second
// diary-owned task for a "task_new" sentence the writer only lightly reworded.
func TestServiceApplyHighlights_HabitAndDedup(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	userID := seedUser(t, context.Background(), pool, "diary-analyze@"+testdomain.Domain)

	habitSvc := habit.NewService(habit.NewRepo(pool))
	h, err := habitSvc.Create(ctx, userID, habit.CreateRequest{Name: "Drink water", Cadence: habit.CadenceDaily})
	if err != nil {
		t.Fatalf("create habit: %v", err)
	}

	repo := NewRepo(pool)
	svc := NewService(repo, &ai.NoopProvider{}, habitSvc, journal.NewRepo(pool))

	entry, err := repo.GetOrCreateByDate(ctx, userID, "2026-08-11")
	if err != nil {
		t.Fatalf("get or create entry: %v", err)
	}
	detected := []Highlight{
		{Start: 0, End: 20, Text: "drank a glass of water", Kind: HighlightHabit, RefID: h.ID},
		{Start: 25, End: 45, Text: "pick up fresh coffee beans", Kind: HighlightTaskNew},
	}

	first, err := applyInTx(t, svc, ctx, entry, detected, []habit.Habit{h}, nil, false)
	if err != nil {
		t.Fatalf("applyHighlights first pass: %v", err)
	}
	if len(first) != 2 {
		t.Fatalf("expected 2 resolved highlights, got %d: %+v", len(first), first)
	}

	view, err := habitSvc.MonthView(ctx, userID, "2026-08")
	if err != nil {
		t.Fatalf("MonthView: %v", err)
	}
	completed := false
	for _, c := range view.Completions {
		if c.HabitID == h.ID && c.PeriodStart == "2026-08-11" {
			completed = true
		}
	}
	if !completed {
		t.Errorf("expected habit %s completed for 2026-08-11, completions: %+v", h.ID, view.Completions)
	}

	tasksAfterFirst, err := repo.ListOpenTasks(ctx, userID)
	if err != nil {
		t.Fatalf("ListOpenTasks after first pass: %v", err)
	}
	if len(tasksAfterFirst) != 1 {
		t.Fatalf("expected exactly 1 captured task after first pass, got %d: %+v", len(tasksAfterFirst), tasksAfterFirst)
	}

	// Second pass: the task sentence was reworded, and entry.Highlights now
	// carries the first pass's resolved output — the dedup path a real
	// re-analysis after a content edit would take.
	entry.Highlights = first
	reworded := []Highlight{detected[0], {Start: 25, End: 50, Text: "pick up some fresh coffee beans", Kind: HighlightTaskNew}}
	second, err := applyInTx(t, svc, ctx, entry, reworded, []habit.Habit{h}, nil, false)
	if err != nil {
		t.Fatalf("applyHighlights second pass: %v", err)
	}
	if len(second) != 2 {
		t.Fatalf("expected 2 resolved highlights on second pass too, got %d", len(second))
	}

	tasksAfterSecond, err := repo.ListOpenTasks(ctx, userID)
	if err != nil {
		t.Fatalf("ListOpenTasks after second pass: %v", err)
	}
	if len(tasksAfterSecond) != 1 {
		t.Errorf("expected dedup to skip re-capturing the reworded task_new sentence, got %d tasks: %+v", len(tasksAfterSecond), tasksAfterSecond)
	}
}

// TestServicePreview_AIUnavailable covers Preview's guard clause: with no AI
// provider configured (NoopProvider, the same "LLM_PROVIDER=disabled"
// fallback production uses), Preview must fail fast with ErrAIUnavailable
// rather than touching the DB or the frontend showing a stuck loading state.
func TestServicePreview_AIUnavailable(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	userID := seedUser(t, ctx, pool, "diary-preview@"+testdomain.Domain)

	svc := NewService(NewRepo(pool), &ai.NoopProvider{}, habit.NewService(habit.NewRepo(pool)), journal.NewRepo(pool))
	_, err := svc.Preview(ctx, userID, "2026-08-11", "went to the gym", true)
	if !errors.Is(err, ErrAIUnavailable) {
		t.Fatalf("expected ErrAIUnavailable, got %v", err)
	}
}

// TestServiceApply_HabitWithMetadata exercises the public Apply entry point
// end to end (vocabulary load + applyHighlights + SaveAnalysis): a "habit"
// span for a Sleep-type habit carrying extracted metadata must both mark the
// day's completion AND write the metadata onto that same completion, with an
// unknown/hallucinated field key silently dropped rather than failing the
// whole apply.
func TestServiceApply_HabitWithMetadata(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	userID := seedUser(t, ctx, pool, "diary-apply@"+testdomain.Domain)

	habitSvc := habit.NewService(habit.NewRepo(pool))
	sleep, err := habitSvc.Create(ctx, userID, habit.CreateRequest{Name: "Sleep", Cadence: habit.CadenceDaily, Type: habit.HabitTypeSleep})
	if err != nil {
		t.Fatalf("create sleep habit: %v", err)
	}

	svc := NewService(NewRepo(pool), &ai.NoopProvider{}, habitSvc, journal.NewRepo(pool))
	entry, err := svc.repo.GetOrCreateByDate(ctx, userID, "2026-08-11")
	if err != nil {
		t.Fatalf("get or create entry: %v", err)
	}
	entry.Content = "slept at 23:30, woke up at 07:00"

	resolved, err := svc.Apply(ctx, entry, []Highlight{
		{
			Start: 0, End: len(entry.Content), Text: entry.Content, Kind: HighlightHabit, RefID: sleep.ID,
			Metadata: map[string]any{"slept_at": "23:30", "woke_up": "07:00", "made_up_field": "should be dropped"},
		},
	}, false)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(resolved) != 1 {
		t.Fatalf("expected 1 resolved highlight, got %d: %+v", len(resolved), resolved)
	}

	view, err := habitSvc.MonthView(ctx, userID, "2026-08")
	if err != nil {
		t.Fatalf("MonthView: %v", err)
	}
	var got habit.Completion
	found := false
	for _, c := range view.Completions {
		if c.HabitID == sleep.ID && c.PeriodStart == "2026-08-11" {
			got, found = c, true
		}
	}
	if !found {
		t.Fatalf("expected sleep habit completed for 2026-08-11, completions: %+v", view.Completions)
	}
	if got.Metadata["slept_at"] != "23:30" || got.Metadata["woke_up"] != "07:00" {
		t.Errorf("expected known metadata fields saved, got %+v", got.Metadata)
	}
	if _, ok := got.Metadata["made_up_field"]; ok {
		t.Errorf("expected unknown metadata field dropped, got %+v", got.Metadata)
	}

	stored, err := svc.repo.GetByDate(ctx, userID, "2026-08-11")
	if err != nil {
		t.Fatalf("GetByDate after apply: %v", err)
	}
	if stored.AnalyzedHash != ContentHash(entry.Content) {
		t.Errorf("expected analyzed_hash to match applied content, got %q", stored.AnalyzedHash)
	}
}

// TestServiceApplyHighlights_GoalCreatesHabit exercises the "goal" highlight
// path: a stated new recurring intention with no matching existing habit
// creates one with the detected cadence, and a second detection whose title
// closely matches an existing habit name is a no-op (the cheap
// substring-match safety net in matchExistingHabit) rather than a duplicate.
func TestServiceApplyHighlights_GoalCreatesHabit(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	userID := seedUser(t, ctx, pool, "diary-goal@"+testdomain.Domain)

	habitSvc := habit.NewService(habit.NewRepo(pool))
	svc := NewService(NewRepo(pool), &ai.NoopProvider{}, habitSvc, journal.NewRepo(pool))

	resolved, err := applyInTx(t, svc, ctx, Entry{UserID: userID, EntryDate: "2026-08-11"}, []Highlight{
		{Start: 0, End: 30, Text: "I want to start stretching every morning.", Kind: HighlightGoal, Title: "Stretching", Cadence: "daily"},
	}, nil, nil, false)
	if err != nil {
		t.Fatalf("applyHighlights (goal): %v", err)
	}
	if len(resolved) != 1 || resolved[0].RefID == "" {
		t.Fatalf("expected 1 resolved highlight with a habit ref_id, got %+v", resolved)
	}
	created, err := habitSvc.Get(ctx, userID, resolved[0].RefID)
	if err != nil {
		t.Fatalf("Get created habit: %v", err)
	}
	if created.Name != "Stretching" || created.Cadence != habit.CadenceDaily {
		t.Errorf("expected a daily 'Stretching' habit, got %+v", created)
	}

	// A second detection whose title closely matches the habit just created
	// must not create a duplicate.
	again, err := applyInTx(t, svc, ctx, Entry{UserID: userID, EntryDate: "2026-08-12"}, []Highlight{
		{Start: 0, End: 20, Text: "Stretched again today.", Kind: HighlightGoal, Title: "stretching", Cadence: "daily"},
	}, []habit.Habit{created}, nil, false)
	if err != nil {
		t.Fatalf("applyHighlights (goal, near-duplicate title): %v", err)
	}
	if len(again) != 1 || again[0].RefID != created.ID {
		t.Fatalf("expected the near-duplicate goal to resolve to the EXISTING habit id %s, got %+v", created.ID, again)
	}
}

// A "learned" span files one journal entry dated the diary day; re-analysing
// the same sentence links the existing entry instead of adding another, and a
// writer without the journal permission gets no entry at all.
func TestServiceApplyHighlights_LearnedFilesJournalEntry(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	userID := seedUser(t, ctx, pool, "diary-learned@"+testdomain.Domain)
	journalRepo := journal.NewRepo(pool)
	svc := NewService(NewRepo(pool), &ai.NoopProvider{}, habit.NewService(habit.NewRepo(pool)), journalRepo)

	text := "Learned that Redis SETNX gives a simple distributed lock."
	learned := Highlight{Start: 0, End: len(text), Text: text, Kind: HighlightLearned, Category: "Backend", Subcategory: "Redis", Title: "SETNX locks"}
	entry := Entry{UserID: userID, EntryDate: "2026-08-11"}

	first, err := applyInTx(t, svc, ctx, entry, []Highlight{learned}, nil, nil, true)
	if err != nil {
		t.Fatalf("applyHighlights (learned): %v", err)
	}
	if len(first) != 1 || first[0].RefID == "" {
		t.Fatalf("expected 1 resolved highlight with a journal ref_id, got %+v", first)
	}
	filed, err := journalRepo.GetEntry(ctx, userID, first[0].RefID)
	if err != nil {
		t.Fatalf("GetEntry: %v", err)
	}
	if filed.EntryDate != "2026-08-11" || filed.Category != "Backend" || filed.Subcategory != "Redis" || filed.Title != "SETNX locks" || filed.Content != text {
		t.Errorf("unexpected journal entry %+v", filed)
	}

	entry.Highlights = first
	again, err := applyInTx(t, svc, ctx, entry, []Highlight{learned}, nil, nil, true)
	if err != nil {
		t.Fatalf("applyHighlights (learned, re-analysis): %v", err)
	}
	if len(again) != 1 || again[0].RefID != filed.ID {
		t.Fatalf("expected re-analysis to keep journal entry %s, got %+v", filed.ID, again)
	}

	denied, err := applyInTx(t, svc, ctx, Entry{UserID: userID, EntryDate: "2026-08-12"}, []Highlight{learned}, nil, nil, false)
	if err != nil {
		t.Fatalf("applyHighlights (learned, no permission): %v", err)
	}
	if len(denied) != 0 {
		t.Errorf("expected learned span dropped without journal permission, got %+v", denied)
	}
	entries, err := journalRepo.ListEntries(ctx, userID, journal.ListEntriesFilter{})
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("expected exactly 1 journal entry, got %d", len(entries))
	}
}

// availableProvider is an LLMProvider that reports available but must never be
// called: the consent gate has to refuse before any text reaches a model.
type availableProvider struct{ t *testing.T }

func (availableProvider) Available() bool { return true }
func (p availableProvider) Complete(context.Context, ai.CompletionRequest) (ai.CompletionResponse, error) {
	p.t.Error("provider called without AI consent")
	return ai.CompletionResponse{}, nil
}
func (p availableProvider) CountTokens(context.Context, ai.CompletionRequest) (int, error) {
	p.t.Error("provider called without AI consent")
	return 0, nil
}

// Without per-user AI consent, Preview and FixEnglish refuse and send nothing
// to the provider.
func TestServiceAI_RefusesWithoutConsent(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	userID := seedUser(t, ctx, pool, "diary-noconsent@"+testdomain.Domain)

	svc := NewService(NewRepo(pool), availableProvider{t}, habit.NewService(habit.NewRepo(pool)), journal.NewRepo(pool))
	if _, err := svc.Preview(ctx, userID, "2026-08-11", "went to the gym", true); !errors.Is(err, privacy.ErrAIConsentRequired) {
		t.Fatalf("Preview: expected ErrAIConsentRequired, got %v", err)
	}
	if _, err := svc.FixEnglish(ctx, userID, "i goed to gym"); !errors.Is(err, privacy.ErrAIConsentRequired) {
		t.Fatalf("FixEnglish: expected ErrAIConsentRequired, got %v", err)
	}
}

// applyInTx runs Service.applyHighlights inside a committed transaction, the
// way Service.Apply does.
func applyInTx(t *testing.T, svc *Service, ctx context.Context, entry Entry, detected []Highlight, habits []habit.Habit, openTasks []Task, withLearned bool) ([]Highlight, error) {
	t.Helper()
	var resolved []Highlight
	err := svc.repo.WithTx(ctx, func(tx pgx.Tx) error {
		var err error
		resolved, err = svc.applyHighlights(ctx, tx, entry, detected, habits, openTasks, withLearned)
		return err
	})
	return resolved, err
}
