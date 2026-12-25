package assessment

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func TestBreachedHardCap(t *testing.T) {
	def := DefaultProctoring()
	tests := []struct {
		name  string
		p     ProctoringConfig
		tally EventTally
		want  bool
	}{
		{"tab switch at cap", def, EventTally{"tab_switch": 3}, false},
		{"tab switch over cap", def, EventTally{"tab_switch": 4}, true},
		{"tab+visibility combined over cap", def, EventTally{"tab_switch": 2, "visibility_hidden": 2}, true},
		{"tab+visibility combined at cap", def, EventTally{"tab_switch": 1, "visibility_hidden": 2}, false},
		{"focus loss at cap", def, EventTally{"focus_loss": 5}, false},
		{"focus loss over cap", def, EventTally{"focus_loss": 6}, true},
		{"zero caps unlimited", ProctoringConfig{}, EventTally{"tab_switch": 100, "focus_loss": 100}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := breachedHardCap(tc.p, tc.tally); got != tc.want {
				t.Fatalf("breachedHardCap = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAssertOpen(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)

	cases := []struct {
		name string
		a    Assessment
		ok   bool
	}{
		{"draft closed", Assessment{Status: StatusDraft}, false},
		{"published open", Assessment{Status: StatusPublished}, true},
		{"archived closed", Assessment{Status: StatusArchived}, false},
		{"scheduled future closed", Assessment{Status: StatusScheduled, StartsAt: &future}, false},
		{"window ended closed", Assessment{Status: StatusActive, EndsAt: &past}, false},
		{"window active open", Assessment{Status: StatusActive, StartsAt: &past, EndsAt: &future}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := assertOpen(c.a)
			if c.ok && err != nil {
				t.Fatalf("want open, got %v", err)
			}
			if !c.ok && err == nil {
				t.Fatal("want closed, got open")
			}
		})
	}
}

func TestToStudentView_StripsAnswers(t *testing.T) {
	aq := AssessmentQuestion{
		ID: "aq1", QuestionID: "q1", Type: QuestionTypeMCQ, Title: "T", Points: 5,
		Content: rawJSON(MCQContent{
			Prompt:      "p",
			Options:     []MCQOption{{ID: "a", Text: "A", IsCorrect: true}, {ID: "b", Text: "B"}},
			Explanation: "secret reasoning",
		}),
	}
	sq, err := toStudentView(aq, "", "")
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(sq.Content, &got); err != nil {
		t.Fatal(err)
	}
	if _, leaked := got["explanation"]; leaked {
		t.Fatal("explanation must not reach the student view")
	}
	opts, _ := got["options"].([]any)
	for _, o := range opts {
		if m, ok := o.(map[string]any); ok {
			if _, leaked := m["is_correct"]; leaked {
				t.Fatal("is_correct must not reach the student view")
			}
		}
	}
}

func TestToStudentView_HidesHiddenTestCases(t *testing.T) {
	aq := AssessmentQuestion{
		ID: "aq2", QuestionID: "q2", Type: QuestionTypeCoding, Title: "C", Points: 10,
		Content: rawJSON(CodingContent{
			Prompt:    "p",
			Languages: []string{"python"},
			TestCases: []TestCase{
				{ID: "t1", Stdin: "1", Expected: "1", Hidden: false},
				{ID: "t2", Stdin: "2", Expected: "2", Hidden: true},
			},
		}),
	}
	sq, err := toStudentView(aq, "", "")
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(sq.Content, &got); err != nil {
		t.Fatal(err)
	}
	samples, _ := got["sample_cases"].([]any)
	if len(samples) != 1 {
		t.Fatalf("only the visible case should be exposed, got %d", len(samples))
	}
	if hc, _ := got["hidden_count"].(float64); hc != 1 {
		t.Fatalf("hidden_count should be 1, got %v", got["hidden_count"])
	}
}

func TestDecodeProctoring(t *testing.T) {
	tests := []struct {
		name       string
		parentType string
		typ        string
		raw        string
		want       ProctoringConfig
	}{
		{"course quiz with no config is practice", "course", "mcq", "{}", PracticeProctoring()},
		{"module quiz with null config is practice", "module", "mcq", "null", PracticeProctoring()},
		{"standalone with no config is locked down", "standalone", "mcq", "", DefaultProctoring()},
		{"partial config on a course quiz starts from practice", "course", "mcq", `{"max_tab_switches":1}`, func() ProctoringConfig {
			p := PracticeProctoring()
			p.MaxTabSwitches = 1
			return p
		}()},
		{"partial config on a standalone test starts locked down", "standalone", "mcq", `{"require_camera":false}`, func() ProctoringConfig {
			p := DefaultProctoring()
			p.RequireCamera = false
			return p
		}()},
		{"section quiz never asks for a camera", "module", "mcq", `{"require_camera":true,"allow_secondary_camera":true,"require_fullscreen":true}`, func() ProctoringConfig {
			p := PracticeProctoring()
			p.RequireFullscreen = true
			return p
		}()},
		{"final test keeps its camera", "module", "final_test", `{"require_camera":true}`, func() ProctoringConfig {
			p := PracticeProctoring()
			p.RequireCamera = true
			return p
		}()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeProctoring(tc.parentType, tc.typ, []byte(tc.raw))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("decodeProctoring = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestOrderReviewFollowsAttemptOrderAndOptionShuffle(t *testing.T) {
	opts := []ReviewOption{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	items := []ReviewItem{
		{AssessmentQuestionID: "q1", Position: 0, Options: opts},
		{AssessmentQuestionID: "q2", Position: 1},
		{AssessmentQuestionID: "q3", Position: 2},
	}
	got := orderReview(items, []byte(`{"order":["q3","q1","q2"]}`), "attempt-1", "attempt-1")
	ids := []string{got[0].AssessmentQuestionID, got[1].AssessmentQuestionID, got[2].AssessmentQuestionID}
	if !slices.Equal(ids, []string{"q3", "q1", "q2"}) {
		t.Fatalf("order = %v, want q3 q1 q2", ids)
	}

	view, err := toStudentView(AssessmentQuestion{ID: "q1", Type: QuestionTypeMCQ, Content: []byte(`{"options":[{"id":"a"},{"id":"b"},{"id":"c"},{"id":"d"}]}`)}, "attempt-1", "attempt-1")
	if err != nil {
		t.Fatal(err)
	}
	var shown struct {
		Options []struct {
			ID string `json:"id"`
		} `json:"options"`
	}
	if err := json.Unmarshal(view.Content, &shown); err != nil {
		t.Fatal(err)
	}
	for i, o := range shown.Options {
		if got[1].Options[i].ID != o.ID {
			t.Fatalf("review options %v differ from attempt options %v", got[1].Options, shown.Options)
		}
	}
}
