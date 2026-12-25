package generator

type taskSnapshotJSON struct {
	ID                   string `json:"id"`
	LabID                string `json:"lab_id"`
	Position             int    `json:"position"`
	Title                string `json:"title"`
	Description          string `json:"description"`
	VerificationScript   string `json:"verification_script"`
	HintContext          string `json:"hint_context,omitempty"`
	ExplanationContext   string `json:"explanation_context,omitempty"`
	Points               int    `json:"points"`
	IsOptional           bool   `json:"is_optional"`
	IsStateful           bool   `json:"is_stateful"`
	VerifyTimeoutSeconds int    `json:"verify_timeout_seconds,omitempty"`
}

type mcqOptionJSON struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

type mcqContentJSON struct {
	Prompt      string          `json:"prompt"`
	Multiple    bool            `json:"multiple"`
	Options     []mcqOptionJSON `json:"options"`
	Explanation string          `json:"explanation"`
}

type codingTestCaseJSON struct {
	ID       string  `json:"id"`
	Stdin    string  `json:"stdin"`
	Expected string  `json:"expected"`
	Hidden   bool    `json:"hidden"`
	Weight   float64 `json:"weight"`
}

type codingContentJSON struct {
	Prompt        string               `json:"prompt"`
	Languages     []string             `json:"languages"`
	StarterCode   map[string]string    `json:"starter_code"`
	TimeLimitMs   int                  `json:"time_limit_ms"`
	MemoryLimitKB int                  `json:"memory_limit_kb"`
	TestCases     []codingTestCaseJSON `json:"test_cases"`

	Editorial      string   `json:"editorial,omitempty"`
	Hints          []string `json:"hints,omitempty"`
	HintPenaltyPct int      `json:"hint_penalty_pct,omitempty"`
}

type subjectiveRubricCriterionJSON struct {
	Criterion   string  `json:"criterion"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
}

type subjectiveContentJSON struct {
	Prompt    string                          `json:"prompt"`
	WordLimit int                             `json:"word_limit"`
	Rubric    []subjectiveRubricCriterionJSON `json:"rubric"`
}

const (
	defaultCodingTimeLimitMs   = 2000
	defaultCodingMemoryLimitKB = 262144
	defaultSubjectiveWordLimit = 400
)

type knowledgeCheckSourceJSON struct {
	Questions []struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Correct string `json:"correct"`
	} `json:"questions"`
}

type knowledgeCheckEntryJSON struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Correct string `json:"correct,omitempty"`
}
