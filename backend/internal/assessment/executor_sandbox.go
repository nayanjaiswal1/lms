package assessment

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"path"
	"strings"
	"time"
)

type SandboxRuntime interface {
	Start(ctx context.Context, sessionID string, resetCount int, image string) (containerID, containerHost string, err error)
	Kill(ctx context.Context, containerID string) error
	Exec(ctx context.Context, containerID, script string, timeoutSec int) (stdout, stderr string, exitCode int, err error)
}

type sandboxExecutor struct {
	rt SandboxRuntime
}

func NewSandboxExecutor(rt SandboxRuntime) CodeExecutor {
	return &sandboxExecutor{rt: rt}
}

func (e *sandboxExecutor) Available() bool { return e.rt != nil }

const sandboxResultPath = "/tmp/mindforge-grade-result.xml"

func (e *sandboxExecutor) Run(ctx context.Context, lang, source string, content CodingContent) (RunResult, error) {
	if content.SandboxImage == "" || content.SubmitPath == "" || content.VerifyCommand == "" {
		return RunResult{Status: "error"}, fmt.Errorf("assessment: sandbox question missing image/submit_path/verify_command")
	}

	id, err := randSessionSuffix()
	if err != nil {
		return RunResult{Status: "error"}, fmt.Errorf("assessment: generate sandbox session id: %w", err)
	}

	timeout := time.Duration(content.TimeLimitMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	runCtx, cancel := RunDeadline(ctx, timeout+15*time.Second)
	defer cancel()

	containerID, _, err := e.rt.Start(runCtx, "grade-"+id, 0, content.SandboxImage)
	if err != nil {
		return RunResult{Status: "error"}, fmt.Errorf("assessment: start sandbox container: %w", err)
	}
	defer func() {
		killCtx, killCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer killCancel()
		_ = e.rt.Kill(killCtx, containerID)
	}()

	if err := e.writeFile(runCtx, containerID, content.SubmitPath, source); err != nil {
		return RunResult{Status: "error"}, fmt.Errorf("assessment.Run: %w", err)
	}
	for filePath, body := range content.VerifyFiles {
		if err := e.writeFile(runCtx, containerID, filePath, body); err != nil {
			return RunResult{Status: "error"}, fmt.Errorf("assessment.Run: %w", err)
		}
	}

	verifySeconds := int(timeout / time.Second)
	if verifySeconds <= 0 {
		verifySeconds = 30
	}
	_, verifyStderr, _, err := e.rt.Exec(runCtx, containerID, content.VerifyCommand, verifySeconds)
	if err != nil {
		return RunResult{Status: "error"}, fmt.Errorf("assessment: run sandbox verify command: %w", err)
	}

	xmlOut, catStderr, _, err := e.rt.Exec(runCtx, containerID, "cat "+shellQuote(sandboxResultPath), 5)
	if err != nil || strings.TrimSpace(xmlOut) == "" {
		return RunResult{
			Status:        "error",
			CompileOutput: truncate(strings.TrimSpace(verifyStderr+"\n"+catStderr), maxStderrBytes),
		}, fmt.Errorf("assessment: sandbox produced no JUnit report")
	}

	return parseJUnit(xmlOut, content.TestCases)
}

func (e *sandboxExecutor) writeFile(ctx context.Context, containerID, filePath, body string) error {
	dir := path.Dir(filePath)
	encoded := base64.StdEncoding.EncodeToString([]byte(body))
	script := fmt.Sprintf("mkdir -p %s && printf %%s %s | base64 -d > %s",
		shellQuote(dir), shellQuote(encoded), shellQuote(filePath))
	_, stderr, exitCode, err := e.rt.Exec(ctx, containerID, script, 10)
	if err != nil {
		return fmt.Errorf("assessment: write sandbox file %s: %w", filePath, err)
	}
	if exitCode != 0 {
		return fmt.Errorf("assessment: write sandbox file %s: exit %d: %s", filePath, exitCode, truncate(stderr, maxStderrBytes))
	}
	return nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func randSessionSuffix() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("assessment.randSessionSuffix: %w", err)
	}
	return hex.EncodeToString(b), nil
}

type junitTestsuites struct {
	Suites []junitTestsuite `xml:"testsuite"`

	junitTestcases
}

type junitTestsuite struct {
	junitTestcases
}

type junitTestcases struct {
	Cases []junitTestcase `xml:"testcase"`
}

type junitTestcase struct {
	Name      string      `xml:"name,attr"`
	ClassName string      `xml:"classname,attr"`
	Time      string      `xml:"time,attr"`
	Failure   *junitEvent `xml:"failure"`
	Error     *junitEvent `xml:"error"`
	Skipped   *junitEvent `xml:"skipped"`
}

type junitEvent struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

func parseJUnit(xmlBody string, expected []TestCase) (RunResult, error) {
	var doc junitTestsuites
	if err := xml.Unmarshal([]byte(xmlBody), &doc); err != nil {
		return RunResult{Status: "error"}, fmt.Errorf("assessment: parse JUnit report: %w", err)
	}

	var all []junitTestcase
	if len(doc.Suites) > 0 {
		for _, s := range doc.Suites {
			all = append(all, s.Cases...)
		}
	} else {
		all = doc.Cases
	}

	byName := make(map[string]junitTestcase, len(all))
	for _, tc := range all {
		byName[tc.Name] = tc
	}

	res := RunResult{Status: "passed", TestsTotal: len(expected)}
	for _, want := range expected {
		got, found := byName[want.ID]
		passed := found && got.Failure == nil && got.Error == nil && got.Skipped == nil

		status := "runtime_error"
		var stderrMsg string
		switch {
		case !found:
			status, stderrMsg = "wrong_answer", "test not reported by verification run"
		case passed:
			status = "accepted"
		case got.Failure != nil:
			status, stderrMsg = "wrong_answer", got.Failure.Message+"\n"+got.Failure.Text
		case got.Error != nil:
			status, stderrMsg = "runtime_error", got.Error.Message+"\n"+got.Error.Text
		case got.Skipped != nil:
			status, stderrMsg = "wrong_answer", "test skipped"
		}

		if passed {
			res.TestsPassed++
		} else {
			res.Status = "failed"
		}

		res.Cases = append(res.Cases, CaseResult{
			CaseID: want.ID,
			Passed: passed,
			Hidden: want.Hidden,
			Weight: want.Weight,
			Status: status,
			Stderr: truncate(strings.TrimSpace(stderrMsg), maxStderrBytes),
		})
	}

	return res, nil
}
