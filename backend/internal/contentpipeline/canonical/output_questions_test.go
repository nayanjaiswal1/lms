package canonical

import (
	"strings"
	"testing"
)

const validOutputQuestions = `questions:
  - stable_key: js/closure-loop
    topic: Closures & Scope
    language: javascript
    difficulty: intermediate
    prompt: What does this var loop print?
    code: |
      for (var i = 0; i < 3; i++) setTimeout(() => console.log(i));
    output: |
      3
      3
      3
    options:
      - "0\n1\n2"
      - "3  \n3\n3\n"
    explanation: var is function scoped, so every callback reads the same i.
`

func TestParseOutputQuestions(t *testing.T) {
	qs, err := ParseOutputQuestions([]byte(validOutputQuestions))
	if err != nil || len(qs) != 1 {
		t.Fatalf("valid file: got %d questions, err %v", len(qs), err)
	}

	cases := map[string]string{
		"no option matches output": strings.Replace(validOutputQuestions, `"3  \n3\n3\n"`, `"3\n3"`, 1),
		"unknown field":            strings.Replace(validOutputQuestions, "    topic:", "    hint: x\n    topic:", 1),
		"bad language":             strings.Replace(validOutputQuestions, "language: javascript", "language: cobol", 1),
		"repeated option":          strings.Replace(validOutputQuestions, `"0\n1\n2"`, `"3\n3\n3"`, 1),
	}
	for name, raw := range cases {
		if _, err := ParseOutputQuestions([]byte(raw)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
