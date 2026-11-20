package labs

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// forbiddenResponseKeys are fields no learner-facing lab response may carry:
// graders, solutions, hint/explanation prompts, scripts and the image name.
var forbiddenResponseKeys = map[string]bool{
	"verification_script": true, "solution_script": true, "setup_script": true, "run_script": true,
	"hint_context": true, "explanation_context": true, "prompt": true, "environment": true,
	"answer": true, "answers": true, "correct_answer": true, "cheat": true,
}

func walkKeys(t *testing.T, v any, path string) {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			require.Falsef(t, forbiddenResponseKeys[k], "forbidden key %q at %s", k, path)
			walkKeys(t, child, path+"."+k)
		}
	case []any:
		for _, child := range x {
			walkKeys(t, child, path+"[]")
		}
	}
}

// Every learner-facing lab payload is built from an explicit allowlist: no
// secret key, and none of the secret values, survives serialisation.
func TestStudentLabResponsesNeverLeakGraderFields(t *testing.T) {
	secret := "SECRET-SENTINEL"
	script, env := secret+"-run", secret+"-env"
	lab := &LabDefinition{ID: "l1", Title: "Lab", LabType: "terminal", Environment: env, SetupScript: &script, RunScript: &script}
	tasks := []TaskSnapshot{{ID: "t1", Title: "T", Description: "do it", VerificationScript: secret + "-verify",
		HintContext: secret + "-hint", ExplanationContext: secret + "-explain", Points: 5, Grader: GraderScript}}

	payloads := map[string]any{
		"lab+tasks": BuildStudentPreview(lab, tasks),
		"verify":    VerifyResult{Passed: true},
		"hint":      HintResult{Level: 1, Content: "try ls"},
		"session":   LabSession{ID: "s1", LabID: "l1"},
	}
	for name, p := range payloads {
		raw, err := json.Marshal(p)
		require.NoError(t, err, name)
		require.NotContains(t, string(raw), secret, name)
		require.False(t, strings.Contains(string(raw), "null,\"verification"), name)
		var generic any
		require.NoError(t, json.Unmarshal(raw, &generic))
		walkKeys(t, generic, name)
	}
}
