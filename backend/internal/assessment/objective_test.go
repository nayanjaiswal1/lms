package assessment

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGradeObjective(t *testing.T) {
	blanks := `{"prompt":"___ ___ ___","blanks":[{"answers":["git add","git stage"]},{"answers":["HEAD"],"case_sensitive":true},{"answers":["3.14"],"tolerance":0.01}]}`
	order := `{"prompt":"p","blocks":[{"id":"a","text":"if x {"},{"id":"b","text":"}"},{"id":"c","text":"if y {"},{"id":"d","text":"}"}]}`
	for name, tc := range map[string]struct {
		kind, content, answer string
		correct               bool
		points                float64
	}{
		"all blanks, spacing and case normalised": {QuestionTypeFillBlank, blanks, `{"blanks":["  GIT   Stage ","HEAD","3.149"]}`, true, 6},
		"partial credit per blank":                {QuestionTypeFillBlank, blanks, `{"blanks":["git add","head","9"]}`, false, 2},
		"unanswered scores zero":                  {QuestionTypeFillBlank, blanks, ``, false, 0},
		"identical lines are interchangeable":     {QuestionTypeCodeOrder, order, `{"order":["a","d","c","b"]}`, true, 6},
		"credit per correct position":             {QuestionTypeCodeOrder, order, `{"order":["c","b","a","d"]}`, false, 3},
		"a repeated block counts once":            {QuestionTypeCodeOrder, order, `{"order":["a","b","a","b"]}`, false, 3},
	} {
		t.Run(name, func(t *testing.T) {
			correct, points, err := gradeObjective(tc.kind, json.RawMessage(tc.content), json.RawMessage(tc.answer), 6)
			require.NoError(t, err)
			require.Equal(t, tc.correct, correct)
			require.InDelta(t, tc.points, points, 1e-9)
		})
	}
}

func TestObjectiveStudentViewHidesAnswersAndKeepsItsShuffle(t *testing.T) {
	fill := AssessmentQuestion{ID: "q1", Type: QuestionTypeFillBlank, Content: json.RawMessage(`{"prompt":"___","blanks":[{"answers":["SECRET"]}],"explanation":"SECRET"}`)}
	view, err := toStudentView(fill, "", "attempt-1")
	require.NoError(t, err)
	require.JSONEq(t, `{"prompt":"___","blank_count":1}`, string(view.Content))

	content := json.RawMessage(`{"prompt":"p","blocks":[{"id":"a","text":"1"},{"id":"b","text":"2"}],"explanation":"SECRET"}`)
	order := AssessmentQuestion{ID: "q2", Type: QuestionTypeCodeOrder, Content: content}
	for _, attempt := range []string{"1", "2", "3", "4", "5", "6"} {
		view, err = toStudentView(order, "", attempt)
		require.NoError(t, err)
		var got struct{ Blocks []ReviewOption }
		require.NoError(t, json.Unmarshal(view.Content, &got))
		require.Equal(t, "b", got.Blocks[0].ID, "never served already solved")
		require.NotContains(t, string(view.Content), "SECRET")

		item := ReviewItem{AssessmentQuestionID: "q2", Type: QuestionTypeCodeOrder}
		reviewObjective(&item, content)
		require.Equal(t, got.Blocks, orderReview([]ReviewItem{item}, nil, "", attempt)[0].Options, "review shows the attempt's order")
	}
}
