package habit

import (
	"time"
	"unicode/utf8"
)

type Cadence string

const (
	CadenceDaily   Cadence = "daily"
	CadenceWeekly  Cadence = "weekly"
	CadenceMonthly Cadence = "monthly"
)

func validCadence(c Cadence) bool {
	switch c {
	case CadenceDaily, CadenceWeekly, CadenceMonthly:
		return true
	}
	return false
}

type HabitType string

const (
	HabitTypeGeneric HabitType = "generic"
	HabitTypeGym     HabitType = "gym"
	HabitTypeSleep   HabitType = "sleep"
	HabitTypeReading HabitType = "reading"
	HabitTypeCustom  HabitType = "custom"
)

func validHabitType(t HabitType) bool {
	switch t {
	case HabitTypeGeneric, HabitTypeGym, HabitTypeSleep, HabitTypeReading, HabitTypeCustom:
		return true
	}
	return false
}

type CustomFieldKind string

const (
	CustomFieldText     CustomFieldKind = "text"
	CustomFieldNumber   CustomFieldKind = "number"
	CustomFieldTextarea CustomFieldKind = "textarea"
	CustomFieldTime     CustomFieldKind = "time"
	CustomFieldSlider   CustomFieldKind = "slider"
)

func validCustomFieldKind(k CustomFieldKind) bool {
	switch k {
	case CustomFieldText, CustomFieldNumber, CustomFieldTextarea, CustomFieldTime, CustomFieldSlider:
		return true
	}
	return false
}

type CustomField struct {
	Key   string          `json:"key"`
	Label string          `json:"label"`
	Kind  CustomFieldKind `json:"kind"`
}

type Color string

const (
	ColorBlue    Color = "blue"
	ColorOrange  Color = "orange"
	ColorAqua    Color = "aqua"
	ColorYellow  Color = "yellow"
	ColorMagenta Color = "magenta"
	ColorGreen   Color = "green"
	ColorViolet  Color = "violet"
	ColorRed     Color = "red"
)

var ColorPalette = []Color{ColorBlue, ColorOrange, ColorAqua, ColorYellow, ColorMagenta, ColorGreen, ColorViolet, ColorRed}

func validColor(c Color) bool {
	for _, v := range ColorPalette {
		if v == c {
			return true
		}
	}
	return false
}

var IconOptions = []string{
	"dumbbell", "moon", "book-open", "brain", "droplet", "utensils", "flower",
	"footprints", "phone-off", "heart", "music", "palette", "code", "piggy-bank",
	"leaf", "sun", "coffee", "pen-tool", "target", "users", "briefcase",
	"graduation-cap", "bike", "smile",
}

const maxCustomIconRunes = 8

func validIcon(icon string) bool {
	if icon == "" {
		return true
	}
	for _, v := range IconOptions {
		if v == icon {
			return true
		}
	}
	return utf8.RuneCountInString(icon) <= maxCustomIconRunes
}

type Habit struct {
	ID           string        `json:"id"`
	UserID       string        `json:"user_id"`
	Name         string        `json:"name"`
	Cadence      Cadence       `json:"cadence"`
	SortOrder    int           `json:"sort_order"`
	Color        Color         `json:"color"`
	TargetCount  int           `json:"target_count"`
	Weekdays     []int32       `json:"weekdays"`
	Type         HabitType     `json:"type"`
	CustomFields []CustomField `json:"custom_fields"`

	Icon      string    `json:"icon"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateRequest struct {
	Name         string        `json:"name"`
	Cadence      Cadence       `json:"cadence"`
	TargetCount  int           `json:"target_count"`
	Weekdays     []int32       `json:"weekdays"`
	Type         HabitType     `json:"type"`
	CustomFields []CustomField `json:"custom_fields"`
	Icon         string        `json:"icon"`
	Tags         []string      `json:"tags"`
}

type UpdateRequest struct {
	Color *Color    `json:"color"`
	Icon  *string   `json:"icon"`
	Tags  *[]string `json:"tags"`
}

type Completion struct {
	HabitID     string         `json:"habit_id"`
	PeriodStart string         `json:"period_start"`
	Count       int            `json:"count"`
	Metadata    map[string]any `json:"metadata"`
}

type SetMetadataRequest struct {
	Metadata map[string]any `json:"metadata"`
}

type MonthView struct {
	Habits      []Habit      `json:"habits"`
	Completions []Completion `json:"completions"`
}
