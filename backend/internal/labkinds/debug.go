package labkinds

import (
	"encoding/json"
	"fmt"
)

const (
	graderScript        = "script"
	graderWriteupReview = "writeup_review"

	modeSymptom     = "symptom"
	modeRegression  = "regression"
	modeStudentTest = "student-test"
)

func init() { Register(&DebugKind{}) }

type DebugKind struct{}

func (DebugKind) Name() string { return "debug" }

func (DebugKind) BlockKinds() []string {
	return []string{"app", "fault", "data", "stub", "env", "check", "ticket", "hints", "rubric", "custom"}
}

func (DebugKind) Tasks() []TaskTemplate {
	return []TaskTemplate{
		{
			Key: "symptom", Title: "Symptom resolved",
			Description: "The reported symptom no longer reproduces against the live app.",
			Grader:      graderScript, Mode: modeSymptom, Points: 40,
		},
		{
			Key: "regression", Title: "No regressions",
			Description: "The app's existing behavior still passes the regression suite.",
			Grader:      graderScript, Mode: modeRegression, Points: 30,
		},
		{
			Key: "student-test", Title: "Regression test proves the fix",
			Description: "A test you added fails on the broken baseline and passes on your fix.",
			Grader:      graderScript, Mode: modeStudentTest, Points: 15, IsOptional: true,
		},
		{
			Key: "writeup", Title: "Root-cause write-up",
			Description: "Fill in INCIDENT.md: symptom, reproduction, root cause, fix, prevention.",
			Grader:      graderWriteupReview, Points: 15, IsOptional: true,
		},
	}
}

func (DebugKind) CompletionPolicy() CompletionPolicy { return CompleteOnFinish }

func (DebugKind) GradeModes() []string { return []string{modeSymptom, modeRegression, modeStudentTest} }

const (
	debugImage = "mindforge/lab-debug:1"

	debugFullFixSeeds = 3

	debugMaxSetupSeconds = 30
)

func (DebugKind) VerifyInput(payload json.RawMessage) VerifyInput {
	var p struct {
		IssueInfo []struct {
			Label  string   `json:"label"`
			Masked bool     `json:"masked"`
			Cheats []string `json:"cheats"`
		} `json:"issue_info"`
	}
	_ = json.Unmarshal(payload, &p)
	in := VerifyInput{Seeds: debugFullFixSeeds}
	for _, i := range p.IssueInfo {
		in.Issues = append(in.Issues, VerifyIssue{Label: i.Label, Masked: i.Masked, Cheats: i.Cheats})
	}
	return in
}

const debugSetupScript = `cd /home/labuser/work && exec bash .mf/setup.sh`

func (DebugKind) SetupScript() string { return debugSetupScript }

func (DebugKind) Image() string { return debugImage }

func (DebugKind) VerifyMatrix(in VerifyInput) []VerifyRun {
	n := len(in.Issues)
	both := []string{modeSymptom, modeRegression}
	seeds := in.Seeds
	if seeds <= 0 {
		seeds = debugFullFixSeeds
	}

	var brokenFail []int
	for i, is := range in.Issues {
		if !is.Masked {
			brokenFail = append(brokenFail, i)
		}
	}
	runs := []VerifyRun{{
		Name:            "broken",
		Description:     "every unmasked symptom fails; regression passes; setup <= 30s; real trace captured",
		Modes:           both,
		ExpectTasksFail: []string{modeSymptom}, ExpectTasksPass: []string{modeRegression},
		ExpectIssuesFail: brokenFail,
		MaxSetupSeconds:  debugMaxSetupSeconds,
		Capture:          true,
	}}
	for k := 1; k < n; k++ {
		pass := make([]int, k)
		for i := range pass {
			pass[i] = i
		}
		runs = append(runs, VerifyRun{
			Name:             fmt.Sprintf("chain-step-%d", k),
			Description:      fmt.Sprintf("with issue(s) 1-%d fixed, issue %d still fails and the earlier ones pass", k, k+1),
			Overlay:          OverlayFix(k),
			Modes:            both,
			ExpectTasksPass:  []string{modeRegression},
			ExpectIssuesPass: pass, ExpectIssuesFail: []int{k},
		})
	}
	runs = append(runs,
		VerifyRun{
			Name:            "full-fix",
			Description:     fmt.Sprintf("all tasks pass across %d grader seeds (catches flaky probes)", seeds),
			Overlay:         OverlayFix(n),
			Modes:           both,
			Seeds:           seeds,
			ExpectTasksPass: both,
		},
		VerifyRun{
			Name:            "student-test-on-fix",
			Description:     "the fault's reference test fails on the baseline and passes on the fix",
			Overlay:         OverlayFix(n),
			Modes:           []string{modeStudentTest},
			ExpectTasksPass: []string{modeStudentTest},
		},
	)
	for i, is := range in.Issues {
		for j, name := range is.Cheats {
			runs = append(runs, VerifyRun{
				Name:                  fmt.Sprintf("cheat-%d-%d", i+1, j+1),
				Description:           fmt.Sprintf("cheat %q of issue %d must fail at least one required task", name, i+1),
				Overlay:               OverlayCheat(i, j),
				Modes:                 both,
				ExpectAnyRequiredFail: true,
			})
		}
	}
	return runs
}

type debugPayload struct {
	RootCauseMD    string          `json:"root_cause_md"`
	FixDiff        string          `json:"fix_diff"`
	Rubric         json.RawMessage `json:"rubric"`
	HintLadder     json.RawMessage `json:"hint_ladder"`
	BaselineCommit string          `json:"baseline_commit"`
}

func decodeDebugPayload(raw json.RawMessage) debugPayload {
	var p debugPayload
	_ = json.Unmarshal(raw, &p)
	return p
}

func (DebugKind) SessionPayload(v *VariantView) any {
	return map[string]any{
		"brief":     v.BriefMD,
		"ide_port":  v.IDEPort,
		"app_ports": v.AppPorts,
	}
}

func (DebugKind) Debrief(v *VariantView) any {
	p := decodeDebugPayload(v.Payload)
	return map[string]any{
		"root_cause": p.RootCauseMD,
		"fix_diff":   p.FixDiff,
	}
}

func (DebugKind) HintContext(v *VariantView) HintContext {
	p := decodeDebugPayload(v.Payload)
	var ladder []string
	_ = json.Unmarshal(p.HintLadder, &ladder)
	return HintContext{GroundTruth: p.RootCauseMD, Ladder: ladder, ReferenceFix: p.FixDiff, BaselineRef: p.BaselineCommit}
}

func (DebugKind) WriteupFilePath() string { return "INCIDENT.md" }

func (DebugKind) WriteupRubric(v *VariantView) (keyPoints, misconceptions []string) {
	p := decodeDebugPayload(v.Payload)
	var r struct {
		KeyPoints      []string `json:"key_points"`
		Misconceptions []string `json:"misconceptions"`
	}
	_ = json.Unmarshal(p.Rubric, &r)
	return r.KeyPoints, r.Misconceptions
}
