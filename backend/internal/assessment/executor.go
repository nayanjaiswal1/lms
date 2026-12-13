package assessment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/codefile"
	"github.com/mindforge/backend/internal/config"
)

const (
	maxStdoutBytes = 4000
	maxStderrBytes = 2000
)

type CaseResult struct {
	CaseID    string  `json:"case_id"`
	Passed    bool    `json:"passed"`
	Hidden    bool    `json:"hidden"`
	Weight    float64 `json:"weight"`
	Stdout    string  `json:"stdout,omitempty"`
	Stderr    string  `json:"stderr,omitempty"`
	Status    string  `json:"status"`
	RuntimeMs int     `json:"runtime_ms"`
}

type RunResult struct {
	Status        string       `json:"status"`
	CompileOutput string       `json:"compile_output,omitempty"`
	TestsTotal    int          `json:"tests_total"`
	TestsPassed   int          `json:"tests_passed"`
	RuntimeMs     int          `json:"runtime_ms"`
	MemoryKb      int          `json:"memory_kb"`
	Cases         []CaseResult `json:"cases"`
}

type CodeExecutor interface {
	Available() bool
	Run(ctx context.Context, lang, source string, content CodingContent) (RunResult, error)
}

func NewExecutor(cfg *config.Config) CodeExecutor {
	if cfg.PistonURL != "" {
		return &pistonExecutor{
			baseURL: cfg.PistonURL,
			client:  &http.Client{Timeout: cfg.PistonTimeout},
		}
	}
	if cfg.Judge0URL != "" {
		return &judge0Executor{
			baseURL: cfg.Judge0URL,
			token:   cfg.Judge0Token,
			client:  &http.Client{Timeout: cfg.Judge0Timeout},
		}
	}
	return unavailableExecutor{}
}

type unavailableExecutor struct{}

func (unavailableExecutor) Available() bool { return false }
func (unavailableExecutor) Run(context.Context, string, string, CodingContent) (RunResult, error) {
	return RunResult{}, errExecutorUnavailable
}

var errExecutorUnavailable = fmt.Errorf("assessment: code executor not configured")

var judge0LanguageIDs = map[string]int{
	"python":     71,
	"python3":    71,
	"javascript": 63,
	"node":       63,
	"typescript": 74,
	"go":         60,
	"java":       62,
	"c":          50,
	"cpp":        54,
	"c++":        54,
	"csharp":     51,
	"ruby":       72,
	"rust":       73,
	"kotlin":     78,
	"php":        68,
}

type judge0Executor struct {
	baseURL string
	token   string
	client  *http.Client
}

func (e *judge0Executor) Available() bool { return true }

type judge0Request struct {
	SourceCode     string `json:"source_code"`
	LanguageID     int    `json:"language_id"`
	Stdin          string `json:"stdin"`
	ExpectedOutput string `json:"expected_output,omitempty"`
	CPUTimeLimit   string `json:"cpu_time_limit,omitempty"`
	MemoryLimit    int    `json:"memory_limit,omitempty"`
}

type judge0Response struct {
	Stdout        string `json:"stdout"`
	Stderr        string `json:"stderr"`
	CompileOutput string `json:"compile_output"`
	Message       string `json:"message"`
	Time          string `json:"time"`
	Memory        int    `json:"memory"`
	Status        struct {
		ID          int    `json:"id"`
		Description string `json:"description"`
	} `json:"status"`
}

func (e *judge0Executor) Run(ctx context.Context, lang, source string, content CodingContent) (RunResult, error) {
	langID, ok := judge0LanguageIDs[strings.ToLower(strings.TrimSpace(lang))]
	if !ok {
		return RunResult{Status: "error"}, fmt.Errorf("assessment: unsupported language %q", lang)
	}

	res := RunResult{Status: "passed", TestsTotal: len(content.TestCases)}
	if len(content.TestCases) == 0 {
		res.Status = "error"
		return res, fmt.Errorf("assessment: coding question has no test cases")
	}

	for _, tc := range content.TestCases {
		out, err := e.submit(ctx, judge0Request{
			SourceCode:     source,
			LanguageID:     langID,
			Stdin:          tc.Stdin,
			ExpectedOutput: tc.Expected,
			CPUTimeLimit:   cpuLimitSeconds(content.TimeLimitMs),
			MemoryLimit:    content.MemoryLimitKb,
		})
		if err != nil {
			return RunResult{Status: "error"}, fmt.Errorf("assessment.Run: %w", err)
		}

		if out.Status.ID == 6 {
			res.Status = "error"
			res.CompileOutput = strings.TrimSpace(out.CompileOutput + out.Message)
			res.TestsPassed = 0
			res.Cases = nil
			return res, nil
		}

		runtimeMs := parseSecondsToMs(out.Time)
		res.RuntimeMs += runtimeMs
		if out.Memory > res.MemoryKb {
			res.MemoryKb = out.Memory
		}

		passed := out.Status.ID == 3
		if passed {
			res.TestsPassed++
		} else {
			res.Status = "failed"
		}

		res.Cases = append(res.Cases, CaseResult{
			CaseID:    tc.ID,
			Passed:    passed,
			Hidden:    tc.Hidden,
			Weight:    tc.Weight,
			Stdout:    truncate(out.Stdout, maxStdoutBytes),
			Stderr:    truncate(out.Stderr, maxStderrBytes),
			Status:    judge0StatusName(out.Status.ID),
			RuntimeMs: runtimeMs,
		})
	}

	return res, nil
}

func (e *judge0Executor) submit(ctx context.Context, body judge0Request) (judge0Response, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return judge0Response{}, fmt.Errorf("assessment: marshal judge0 request: %w", err)
	}

	url := e.baseURL + "/submissions?base64_encoded=false&wait=true"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return judge0Response{}, fmt.Errorf("assessment: build judge0 request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if e.token != "" {
		req.Header.Set("X-Auth-Token", e.token)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return judge0Response{}, fmt.Errorf("assessment: call judge0: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return judge0Response{}, fmt.Errorf("assessment: judge0 returned status %d", resp.StatusCode)
	}

	var out judge0Response
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return judge0Response{}, fmt.Errorf("assessment: decode judge0 response: %w", err)
	}
	return out, nil
}

func cpuLimitSeconds(ms int) string {
	if ms <= 0 {
		return ""
	}
	return fmt.Sprintf("%.3f", float64(ms)/1000.0)
}

func parseSecondsToMs(s string) int {
	if s == "" {
		return 0
	}
	var secs float64
	if _, err := fmt.Sscanf(s, "%f", &secs); err != nil {
		return 0
	}
	return int(secs * 1000)
}

func judge0StatusName(id int) string {
	switch id {
	case 3:
		return "accepted"
	case 4:
		return "wrong_answer"
	case 5:
		return "tle"
	case 6:
		return "compile_error"
	default:
		return "runtime_error"
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…(truncated)"
}

func RunDeadline(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		d = 30 * time.Second
	}
	return context.WithTimeout(parent, d)
}

var pistonLanguages = map[string]string{
	"python":     "python",
	"python3":    "python",
	"javascript": "javascript",
	"node":       "javascript",
	"typescript": "typescript",
	"go":         "go",
	"java":       "java",
	"c":          "c",
	"cpp":        "c++",
	"c++":        "c++",
	"csharp":     "csharp",
	"ruby":       "ruby",
	"rust":       "rust",
	"kotlin":     "kotlin",
	"php":        "php",
}

const pistonStatusTimeout = "TO"

type pistonExecutor struct {
	baseURL string
	client  *http.Client
}

func (e *pistonExecutor) Available() bool { return true }

type pistonFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type pistonRequest struct {
	Language string       `json:"language"`
	Version  string       `json:"version"`
	Files    []pistonFile `json:"files"`
	Stdin    string       `json:"stdin,omitempty"`
}

type pistonRunOutput struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Output string `json:"output"`
	Code   int    `json:"code"`
	Signal string `json:"signal"`

	Status string `json:"status"`
}

type pistonResponse struct {
	Language string           `json:"language"`
	Version  string           `json:"version"`
	Run      pistonRunOutput  `json:"run"`
	Compile  *pistonRunOutput `json:"compile,omitempty"`
}

func (e *pistonExecutor) Run(ctx context.Context, lang, source string, content CodingContent) (RunResult, error) {
	pistonLang, ok := pistonLanguages[strings.ToLower(strings.TrimSpace(lang))]
	if !ok {
		return RunResult{Status: "error"}, fmt.Errorf("assessment: unsupported language %q", lang)
	}

	res := RunResult{Status: "passed", TestsTotal: len(content.TestCases)}
	if len(content.TestCases) == 0 {
		res.Status = "error"
		return res, fmt.Errorf("assessment: coding question has no test cases")
	}

	for _, tc := range content.TestCases {
		out, err := e.execute(ctx, pistonRequest{
			Language: pistonLang,
			Version:  "*",
			Files:    []pistonFile{{Name: codefile.Name(pistonLang, source), Content: source}},
			Stdin:    tc.Stdin,
		})
		if err != nil {
			return RunResult{Status: "error"}, fmt.Errorf("assessment.Run: %w", err)
		}

		if out.Compile != nil && out.Compile.Code != 0 {
			res.Status = "error"
			res.CompileOutput = strings.TrimSpace(out.Compile.Stderr + out.Compile.Output)
			res.Cases = nil
			return res, nil
		}

		stdout := truncate(strings.TrimRight(out.Run.Stdout, "\n"), maxStdoutBytes)
		expected := strings.TrimRight(tc.Expected, "\n")
		passed := out.Run.Code == 0 && stdout == expected

		if passed {
			res.TestsPassed++
		} else {
			res.Status = "failed"
		}

		status := "accepted"
		switch {
		case out.Run.Status == pistonStatusTimeout:
			status = "tle"
		case out.Run.Signal != "" && out.Run.Signal != "null":
			status = "runtime_error"
		case out.Run.Code != 0:
			status = "runtime_error"
		case !passed:
			status = "wrong_answer"
		}

		res.Cases = append(res.Cases, CaseResult{
			CaseID:    tc.ID,
			Passed:    passed,
			Hidden:    tc.Hidden,
			Weight:    tc.Weight,
			Stdout:    stdout,
			Stderr:    truncate(out.Run.Stderr, maxStderrBytes),
			Status:    status,
			RuntimeMs: 0,
		})
	}

	return res, nil
}

func (e *pistonExecutor) execute(ctx context.Context, body pistonRequest) (pistonResponse, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return pistonResponse{}, fmt.Errorf("assessment: marshal piston request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/api/v2/execute", bytes.NewReader(payload))
	if err != nil {
		return pistonResponse{}, fmt.Errorf("assessment: build piston request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return pistonResponse{}, fmt.Errorf("assessment: call piston: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return pistonResponse{}, fmt.Errorf("assessment: piston returned status %d", resp.StatusCode)
	}

	var out pistonResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return pistonResponse{}, fmt.Errorf("assessment: decode piston response: %w", err)
	}
	return out, nil
}
