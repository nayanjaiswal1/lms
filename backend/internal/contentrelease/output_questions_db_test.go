package contentrelease_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/release"
)

func outputQuestionsYAML(keys ...string) string {
	var b strings.Builder
	b.WriteString("questions:\n")
	for _, k := range keys {
		fmt.Fprintf(&b, `  - stable_key: demo/output/%s
    topic: Basics
    language: python
    difficulty: beginner
    prompt: What does %s print?
    code: |
      print(1 + 1)
    output: |
      2
    options:
      - "2"
      - "11"
    explanation: Integers add.
`, k, k)
	}
	return b.String()
}

func TestActivateReplacesOutputQuestions(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()

	publish := func(lesson string, keys ...string) {
		tree, err := release.ReadArchive(archive(t, map[string]string{"a": lesson}).Archive)
		require.NoError(t, err)
		tree["output-questions.yaml"] = []byte(outputQuestionsYAML(keys...))
		b, err := release.Build(tree)
		require.NoError(t, err)
		e.ingestLive(t, e.orgA, b)
	}
	prompts := func() []string {
		rows, err := e.pool.Query(ctx, `SELECT q.prompt FROM course_output_questions q
			JOIN courses c ON c.id = q.course_id
			WHERE c.org_id = $1 AND c.slug = 'demo' AND q.org_id = c.org_id ORDER BY q."position"`, e.orgA)
		require.NoError(t, err)
		var out []string
		for rows.Next() {
			var p string
			require.NoError(t, rows.Scan(&p))
			out = append(out, p)
		}
		require.NoError(t, rows.Err())
		return out
	}

	publish("alpha", "one", "two")
	require.Equal(t, []string{"What does one print?", "What does two print?"}, prompts())

	publish("alpha v2", "three", "one")
	require.Equal(t, []string{"What does three print?", "What does one print?"}, prompts(), "removed key dropped, order follows the new file")
}
