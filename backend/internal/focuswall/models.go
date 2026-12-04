package focuswall

import "time"

type Color string

const (
	ColorYellow Color = "yellow"
	ColorBlue   Color = "blue"
	ColorPink   Color = "pink"
	ColorGreen  Color = "green"
)

func validColor(c Color) bool {
	switch c {
	case ColorYellow, ColorBlue, ColorPink, ColorGreen:
		return true
	}
	return false
}

type Category string

const (
	CategoryPersonal Category = "personal"
	CategoryStudy    Category = "study"
	CategoryUrgent   Category = "urgent"
)

var builtInCategories = map[Category]bool{
	CategoryPersonal: true,
	CategoryStudy:    true,
	CategoryUrgent:   true,
}

func isBuiltInCategory(c Category) bool {
	return builtInCategories[c]
}

type FocusCategory struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateCategoryRequest struct {
	Name string `json:"name"`
}

type Note struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Text      string    `json:"text"`
	Color     Color     `json:"color"`
	Category  Category  `json:"category"`
	PositionX float64   `json:"position_x"`
	PositionY float64   `json:"position_y"`
	Rotation  float64   `json:"rotation"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateRequest struct {
	Text      string   `json:"text"`
	Color     Color    `json:"color"`
	Category  Category `json:"category"`
	PositionX float64  `json:"position_x"`
	PositionY float64  `json:"position_y"`
	Rotation  float64  `json:"rotation"`
}

type UpdateRequest struct {
	Text      *string   `json:"text,omitempty"`
	Color     *Color    `json:"color,omitempty"`
	Category  *Category `json:"category,omitempty"`
	PositionX *float64  `json:"position_x,omitempty"`
	PositionY *float64  `json:"position_y,omitempty"`
	Rotation  *float64  `json:"rotation,omitempty"`
}
