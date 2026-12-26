package habit

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/usertz"
)

var (
	ErrNameEmpty            = errors.New("habit: name is required")
	ErrNameTooLong          = errors.New("habit: name exceeds 60 characters")
	ErrInvalidCadence       = errors.New("habit: invalid cadence")
	ErrInvalidMonth         = errors.New("habit: month must be formatted YYYY-MM")
	ErrInvalidPeriod        = errors.New("habit: period must be formatted YYYY-MM-DD")
	ErrInvalidRange         = errors.New("habit: from/to must be YYYY-MM-DD, from <= to, at most a year apart")
	ErrFuturePeriod         = errors.New("habit: cannot log a completion for a period that hasn't happened yet")
	ErrInvalidColor         = errors.New("habit: invalid color")
	ErrInvalidTarget        = errors.New("habit: target_count must be between 1 and 7")
	ErrInvalidWeekday       = errors.New("habit: weekdays must be unique values between 0 and 6")
	ErrConflictingModes     = errors.New("habit: target_count and weekdays are mutually exclusive weekly modes")
	ErrInvalidHabitType     = errors.New("habit: invalid type")
	ErrCustomFieldsEmpty    = errors.New("habit: custom habits need at least one field")
	ErrTooManyCustomFields  = errors.New("habit: custom habits allow at most 8 fields")
	ErrCustomFieldInvalid   = errors.New("habit: each custom field needs a unique key, a label, and a valid kind")
	ErrHabitHasNoFields     = errors.New("habit: this habit type has no entry fields")
	ErrInvalidMetadataField = errors.New("habit: metadata contains a field not defined for this habit")
	ErrInvalidIcon          = errors.New("habit: invalid icon")
	ErrTooManyTags          = errors.New("habit: at most 6 tags per habit")
	ErrTagTooLong           = errors.New("habit: each tag must not exceed 24 characters")
)

const maxNameLength = 60
const maxCustomFieldLabelLength = 60
const maxCustomFields = 8
const maxTags = 6
const maxTagLength = 24

var builtinMetadataFields = map[HabitType][]CustomField{
	HabitTypeGym: {
		{Key: "workout_type", Label: "Workout Type", Kind: CustomFieldText},
		{Key: "exercise", Label: "Exercise Name", Kind: CustomFieldText},
		{Key: "sets", Label: "Sets", Kind: CustomFieldNumber},
		{Key: "duration_minutes", Label: "Duration (mins)", Kind: CustomFieldNumber},
		{Key: "intensity", Label: "Intensity (1-5)", Kind: CustomFieldNumber},
		{Key: "notes", Label: "Performance Notes", Kind: CustomFieldTextarea},
	},
	HabitTypeSleep: {
		{Key: "slept_at", Label: "Slept At", Kind: CustomFieldTime},
		{Key: "woke_up", Label: "Woke Up", Kind: CustomFieldTime},
		{Key: "quality", Label: "Quality (0-10)", Kind: CustomFieldSlider},
		{Key: "night_wakes", Label: "Times Woken at Night", Kind: CustomFieldNumber},
		{Key: "awake_minutes", Label: "Minutes Awake Before Sleeping Again", Kind: CustomFieldNumber},
		{Key: "night_notes", Label: "Night Notes", Kind: CustomFieldTextarea},
	},
	HabitTypeReading: {
		{Key: "book", Label: "Book / Topic", Kind: CustomFieldText},
		{Key: "pages", Label: "Pages Read", Kind: CustomFieldNumber},
		{Key: "takeaway", Label: "Key Takeaway", Kind: CustomFieldTextarea},
	},
}

func FieldsForHabit(h Habit) []CustomField {
	if h.Type == HabitTypeCustom {
		return h.CustomFields
	}
	return builtinMetadataFields[h.Type]
}

type Service struct {
	repo *Repo
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID string, req CreateRequest) (Habit, error) {
	req, err := validateCreate(req)
	if err != nil {
		return Habit{}, err
	}
	return s.repo.Create(ctx, userID, req)
}

func (s *Service) CreateTx(ctx context.Context, db DBTX, userID string, req CreateRequest) (Habit, error) {
	req, err := validateCreate(req)
	if err != nil {
		return Habit{}, err
	}
	return s.repo.CreateTx(ctx, db, userID, req)
}

func validateCreate(req CreateRequest) (CreateRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return CreateRequest{}, ErrNameEmpty
	}
	if len(req.Name) > maxNameLength {
		return CreateRequest{}, ErrNameTooLong
	}
	if !validCadence(req.Cadence) {
		return CreateRequest{}, ErrInvalidCadence
	}
	if req.TargetCount == 0 {
		req.TargetCount = 1
	}
	if err := validateWeeklyOptions(req.Cadence, req.TargetCount, req.Weekdays); err != nil {
		return CreateRequest{}, err
	}
	if req.Type == "" {
		req.Type = HabitTypeGeneric
	}
	if !validHabitType(req.Type) {
		return CreateRequest{}, ErrInvalidHabitType
	}
	if req.Type == HabitTypeCustom {
		if err := validateCustomFields(req.CustomFields); err != nil {
			return CreateRequest{}, err
		}
	} else {
		req.CustomFields = nil
	}
	if !validIcon(req.Icon) {
		return CreateRequest{}, ErrInvalidIcon
	}
	cleanedTags, err := normalizeTags(req.Tags)
	if err != nil {
		return CreateRequest{}, err
	}
	req.Tags = cleanedTags
	return req, nil
}

func normalizeTags(tags []string) ([]string, error) {
	if len(tags) > maxTags {
		return nil, ErrTooManyTags
	}
	seen := make(map[string]bool, len(tags))
	cleaned := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if len(t) > maxTagLength {
			return nil, ErrTagTooLong
		}
		key := strings.ToLower(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		cleaned = append(cleaned, t)
	}
	return cleaned, nil
}

func validateCustomFields(fields []CustomField) error {
	if len(fields) == 0 {
		return ErrCustomFieldsEmpty
	}
	if len(fields) > maxCustomFields {
		return ErrTooManyCustomFields
	}
	seen := make(map[string]bool, len(fields))
	for _, f := range fields {
		key := strings.TrimSpace(f.Key)
		label := strings.TrimSpace(f.Label)
		if key == "" || label == "" || len(label) > maxCustomFieldLabelLength || !validCustomFieldKind(f.Kind) {
			return ErrCustomFieldInvalid
		}
		if seen[key] {
			return ErrCustomFieldInvalid
		}
		seen[key] = true
	}
	return nil
}

func allowedMetadataKeys(h Habit) (map[string]bool, error) {
	fields := FieldsForHabit(h)
	if len(fields) == 0 {
		return nil, ErrHabitHasNoFields
	}
	keys := make(map[string]bool, len(fields))
	for _, f := range fields {
		keys[f.Key] = true
	}
	return keys, nil
}

func validateWeeklyOptions(cadence Cadence, targetCount int, weekdays []int32) error {
	if cadence != CadenceWeekly {
		if targetCount != 1 || len(weekdays) > 0 {
			return ErrConflictingModes
		}
		return nil
	}
	if targetCount < 1 || targetCount > 7 {
		return ErrInvalidTarget
	}
	if len(weekdays) == 0 {
		return nil
	}
	if targetCount != 1 {
		return ErrConflictingModes
	}
	seen := make(map[int32]bool, len(weekdays))
	for _, d := range weekdays {
		if d < 0 || d > 6 || seen[d] {
			return ErrInvalidWeekday
		}
		seen[d] = true
	}
	return nil
}

func (s *Service) Get(ctx context.Context, userID, habitID string) (Habit, error) {
	return s.repo.Get(ctx, habitID, userID)
}

func (s *Service) Delete(ctx context.Context, userID, habitID string) error {
	return s.repo.Delete(ctx, habitID, userID)
}

func (s *Service) Update(ctx context.Context, userID, habitID string, req UpdateRequest) error {
	if req.Color != nil && !validColor(*req.Color) {
		return ErrInvalidColor
	}
	if req.Icon != nil && !validIcon(*req.Icon) {
		return ErrInvalidIcon
	}
	if req.Tags != nil {
		cleaned, err := normalizeTags(*req.Tags)
		if err != nil {
			return err
		}
		req.Tags = &cleaned
	}
	return s.repo.Update(ctx, habitID, userID, req)
}

func (s *Service) MonthView(ctx context.Context, userID, month string) (MonthView, error) {
	monthStart, err := time.Parse("2006-01", month)
	if err != nil {
		return MonthView{}, ErrInvalidMonth
	}
	return s.listRange(ctx, userID, monthStart, monthStart.AddDate(0, 1, -1))
}

const maxRangeDays = 366

func (s *Service) ListRange(ctx context.Context, userID, from, to string) (MonthView, error) {
	start, err1 := time.Parse("2006-01-02", from)
	end, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil || end.Before(start) || end.Sub(start) > maxRangeDays*24*time.Hour {
		return MonthView{}, ErrInvalidRange
	}
	return s.listRange(ctx, userID, start, end)
}

func (s *Service) listRange(ctx context.Context, userID string, start, end time.Time) (MonthView, error) {
	habits, completions, err := s.repo.ListForRange(ctx, userID, mondayOfWeek(start), end)
	if err != nil {
		return MonthView{}, err
	}
	return MonthView{Habits: habits, Completions: completions}, nil
}

func (s *Service) SetCompletion(ctx context.Context, userID, habitID, period string) error {
	periodStart, err := time.Parse("2006-01-02", period)
	if err != nil {
		return ErrInvalidPeriod
	}
	today, err := usertz.Today(ctx, s.repo.pool, userID)
	if err != nil {
		return fmt.Errorf("habit: today: %w", err)
	}
	if period > today {
		return ErrFuturePeriod
	}
	return s.repo.SetCompletion(ctx, habitID, userID, periodStart)
}

func (s *Service) SetCompletionTx(ctx context.Context, db DBTX, userID, habitID, period string) error {
	periodStart, err := time.Parse("2006-01-02", period)
	if err != nil {
		return ErrInvalidPeriod
	}
	return s.repo.SetCompletionTx(ctx, db, habitID, userID, periodStart)
}

func (s *Service) GetCompletion(ctx context.Context, userID, habitID, period string) (Completion, error) {
	periodStart, err := time.Parse("2006-01-02", period)
	if err != nil {
		return Completion{}, ErrInvalidPeriod
	}
	return s.repo.GetCompletion(ctx, habitID, userID, periodStart)
}

func (s *Service) RestoreCompletion(ctx context.Context, userID, habitID, period string, before *Completion) error {
	periodStart, err := time.Parse("2006-01-02", period)
	if err != nil {
		return ErrInvalidPeriod
	}
	return s.repo.RestoreCompletion(ctx, habitID, userID, periodStart, before)
}

func (s *Service) ClearCompletion(ctx context.Context, userID, habitID, period string) error {
	periodStart, err := time.Parse("2006-01-02", period)
	if err != nil {
		return ErrInvalidPeriod
	}
	return s.repo.ClearCompletion(ctx, habitID, userID, periodStart)
}

func (s *Service) SetCompletionMetadata(ctx context.Context, userID, habitID, period string, metadata map[string]any) error {
	return s.setCompletionMetadata(ctx, s.repo.pool, userID, habitID, period, metadata)
}

func (s *Service) SetCompletionMetadataTx(ctx context.Context, db DBTX, userID, habitID, period string, metadata map[string]any) error {
	return s.setCompletionMetadata(ctx, db, userID, habitID, period, metadata)
}

func (s *Service) setCompletionMetadata(ctx context.Context, db DBTX, userID, habitID, period string, metadata map[string]any) error {
	periodStart, err := time.Parse("2006-01-02", period)
	if err != nil {
		return ErrInvalidPeriod
	}
	h, err := s.repo.GetTx(ctx, db, habitID, userID)
	if err != nil {
		return err
	}
	allowed, err := allowedMetadataKeys(h)
	if err != nil {
		return err
	}
	for k := range metadata {
		if !allowed[k] {
			return ErrInvalidMetadataField
		}
	}
	return s.repo.UpsertCompletionMetadataTx(ctx, db, habitID, userID, periodStart, metadata)
}

func mondayOfWeek(d time.Time) time.Time {
	offset := (int(d.Weekday()) + 6) % 7
	return d.AddDate(0, 0, -offset)
}
