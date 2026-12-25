package canonical

type Kind string

const (
	KindLesson Kind = "lesson"
	KindQuiz   Kind = "quiz"
	KindLab    Kind = "lab"
)

type Common struct {
	Kind             Kind     `yaml:"kind"`
	IDKey            string   `yaml:"id_key"`
	Course           string   `yaml:"course"`
	Section          string   `yaml:"section"`
	SectionTitle     string   `yaml:"section_title"`
	SectionPosition  int      `yaml:"section_position"`
	SectionGroup     string   `yaml:"section_group"`
	Title            string   `yaml:"title"`
	Position         int      `yaml:"position"`
	EstimatedMinutes int      `yaml:"estimated_minutes"`
	Source           []string `yaml:"source"`
}

type Lesson struct {
	Common     `yaml:",inline"`
	ModuleType string   `yaml:"type,omitempty"`
	Lab        *LabSpec `yaml:"lab,omitempty"`
	Body       string   `yaml:"-"`
}

type QuizOption struct {
	Text    string `yaml:"text"`
	Correct bool   `yaml:"correct"`
}

type QuizTestCase struct {
	Stdin    string  `yaml:"stdin"`
	Expected string  `yaml:"expected"`
	Hidden   bool    `yaml:"hidden"`
	Weight   float64 `yaml:"weight"`
}

type QuizBlank struct {
	Answers       []string `yaml:"answers"`
	CaseSensitive bool     `yaml:"case_sensitive"`
	Tolerance     *float64 `yaml:"tolerance"`
}

type Question struct {
	IDKey       string            `yaml:"id_key"`
	Type        string            `yaml:"type"`
	Difficulty  string            `yaml:"difficulty"`
	Points      int               `yaml:"points"`
	Prompt      string            `yaml:"prompt"`
	Multiple    bool              `yaml:"multiple"`
	Options     []QuizOption      `yaml:"options"`
	Explanation string            `yaml:"explanation"`
	Languages   []string          `yaml:"languages"`
	StarterCode map[string]string `yaml:"starter_code"`
	TestCases   []QuizTestCase    `yaml:"test_cases"`

	Blanks   []QuizBlank `yaml:"blanks,omitempty"`
	Language string      `yaml:"language,omitempty"`
	Blocks   []string    `yaml:"blocks,omitempty"`

	Editorial      string   `yaml:"editorial,omitempty"`
	Hints          []string `yaml:"hints,omitempty"`
	HintPenaltyPct int      `yaml:"hint_penalty_pct,omitempty"`
}

type Quiz struct {
	Common          `yaml:",inline"`
	PassPercentage  int `yaml:"pass_percentage"`
	DurationMinutes int `yaml:"duration_minutes"`

	Practice  bool       `yaml:"practice,omitempty"`
	Questions []Question `yaml:"questions"`
}

type LabFile struct {
	Path    string `yaml:"path"`
	Content string `yaml:"content"`
}

type Task struct {
	IDKey              string `yaml:"id_key"`
	Title              string `yaml:"title"`
	Points             int    `yaml:"points"`
	IsOptional         bool   `yaml:"is_optional"`
	IsStateful         bool   `yaml:"is_stateful"`
	Description        string `yaml:"description"`
	VerificationScript string `yaml:"verification_script"`
	HintContext        string `yaml:"hint_context"`
	ExplanationContext string `yaml:"explanation_context"`

	VerifyTimeoutSeconds int `yaml:"verify_timeout_seconds"`

	SolutionScript string `yaml:"solution_script"`
}

type LabSpec struct {
	LabType     string `yaml:"lab_type"`
	Environment string `yaml:"environment"`
	PreviewPort int    `yaml:"preview_port"`

	WorkspaceLayout string `yaml:"workspace_layout"`

	RunScript      string    `yaml:"run_script"`
	MaxDuration    int       `yaml:"max_duration"`
	MaxResets      int       `yaml:"max_resets"`
	HintPenaltyPct int       `yaml:"hint_penalty_pct"`
	IsRequired     bool      `yaml:"is_required"`
	SetupScript    string    `yaml:"setup_script"`
	Files          []LabFile `yaml:"files"`
	Tasks          []Task    `yaml:"tasks"`

	Recipe     string      `yaml:"recipe"`
	RecipeSpec *RecipeSpec `yaml:"-"`
}

type Lab struct {
	Common  `yaml:",inline"`
	LabSpec `yaml:",inline"`
}
