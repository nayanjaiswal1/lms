package generator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

func TestRenderPractice(t *testing.T) {
	quiz := &canonical.Quiz{
		Common:   canonical.Common{IDKey: "c/s/practice", Title: "Practice"},
		Practice: true,
		Questions: []canonical.Question{{
			IDKey: "c/s/one", Type: "coding", Prompt: "**Easy: Add Two.**\nPrint the sum.",
			Languages: []string{"python"}, TestCases: []canonical.QuizTestCase{{Stdin: "1 2", Expected: "3"}},
		}},
	}
	for _, additive := range []bool{false, true} {
		var out strings.Builder
		require.NoError(t, renderQuiz(&out, Options{Additive: additive}, "course", "section", quiz, nil))
		sql := out.String()
		require.Contains(t, sql, "'Add Two'")
		require.Contains(t, sql, `"prompt":"Print the sum."`)
		require.Contains(t, sql, "UPDATE coding_problems SET retired_at=now()")
		require.NotContains(t, sql, "DELETE FROM", "history must survive a republish")
		require.NotContains(t, sql, "INSERT INTO assessments")
	}
}
