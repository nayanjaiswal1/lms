package labs

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

const (
	runRateLimitSeconds    = 3
	submitRateLimitSeconds = 10
	runScriptTimeoutSec    = 30

	maxSubmitAllDuration = 5 * time.Minute
)

type RunScriptResult struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

type SubmitTaskResult struct {
	TaskID string `json:"task_id"`
	Passed bool   `json:"passed"`
	Stdout string `json:"stdout,omitempty"`
	Stderr string `json:"stderr,omitempty"`
}

type SubmitResult struct {
	Results          []SubmitTaskResult `json:"results"`
	Score            int                `json:"score"`
	SessionCompleted bool               `json:"session_completed"`
}

func (s *Service) RunScript(ctx context.Context, sessionID, userID string) (*RunScriptResult, error) {
	rateLimitKey := fmt.Sprintf("lab:run:rate:%s", sessionID)
	if err := s.acquireCooldown(ctx, rateLimitKey, runRateLimitSeconds*time.Second, "labs.Service.RunScript"); err != nil {
		return nil, fmt.Errorf("labs.RunScript: %w", err)
	}

	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.RunScript: %w", err)
	}
	lab, err := s.repo.GetLabForSession(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.RunScript: get lab: %w", err)
	}

	if lab.LabType != LabTypeSandbox {
		return nil, ErrLabTypeUnsupported
	}
	if lab.RunScript == nil || *lab.RunScript == "" {
		return nil, ErrNoRunScript
	}

	stdout, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, *lab.RunScript, runScriptTimeoutSec)
	if err != nil {
		slog.Error("labs.Service.RunScript: exec", "session", session.ID, "error", err)
		return &RunScriptResult{ExitCode: 1, Stderr: "Run failed. Please try again."}, nil
	}
	return &RunScriptResult{ExitCode: exitCode, Stdout: stdout, Stderr: stderr}, nil
}

func (s *Service) SubmitAll(ctx context.Context, sessionID, userID string) (*SubmitResult, error) {
	rateLimitKey := fmt.Sprintf("lab:submit:rate:%s", sessionID)
	if err := s.acquireCooldown(ctx, rateLimitKey, submitRateLimitSeconds*time.Second, "labs.Service.SubmitAll"); err != nil {
		return nil, fmt.Errorf("labs.SubmitAll: %w", err)
	}

	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.SubmitAll: %w", err)
	}
	lab, err := s.repo.GetLabForSession(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.SubmitAll: get lab: %w", err)
	}

	kind, isKind := kindFor(lab)
	if lab.LabType != LabTypeSandbox && !isKind {
		return nil, ErrLabTypeUnsupported
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), maxSubmitAllDuration)
	defer cancel()

	tasks, err := s.repo.GetPublishedVersion(ctx, session.TaskVersionID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.SubmitAll: get version: %w", err)
	}

	completions, err := s.repo.GetTaskCompletions(ctx, session.ID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.SubmitAll: get completions: %w", err)
	}
	alreadyPassed := map[string]bool{}
	for _, c := range completions {
		if c.Status == TaskStatusPassed {
			alreadyPassed[c.TaskID] = true
		}
	}

	var kindResults map[string]*GradeResult
	if isKind {
		var modes []string
		for i := range tasks {
			t := &tasks[i]
			if alreadyPassed[t.ID] || t.Grader == GraderWriteupReview {
				continue
			}
			mode, err := kindTaskMode(kind, t)
			if err != nil {
				return nil, fmt.Errorf("labs.Service.SubmitAll: %w", err)
			}
			if !slices.Contains(modes, mode) {
				modes = append(modes, mode)
			}
		}
		if len(modes) > 0 {
			if err := s.acquireGradeCooldown(ctx, session.ID); err != nil {
				return nil, fmt.Errorf("labs.SubmitAll: %w", err)
			}
			var err error
			if kindResults, err = s.gradeKindModes(ctx, session, lab, modes); err != nil {
				s.releaseGradeCooldown(ctx, session.ID)
				return nil, fmt.Errorf("labs.SubmitAll: %w", err)
			}
		}
	}

	results := make([]SubmitTaskResult, 0, len(tasks))
	completed := session.Status == SessionStatusCompleted
	for i := range tasks {
		task := &tasks[i]
		if alreadyPassed[task.ID] {
			results = append(results, SubmitTaskResult{TaskID: task.ID, Passed: true})
			continue
		}

		if isKind && task.Grader == GraderWriteupReview {
			continue
		}

		attempts, err := s.bumpTaskAttempt(ctx, session.ID, task.ID)
		if err != nil {
			return nil, fmt.Errorf("labs.Service.SubmitAll: %w", err)
		}
		var result *VerifyResult
		if isKind {
			mode, _ := kindTaskMode(kind, task)
			result, err = s.applyKindResult(ctx, session, lab, tasks, task, attempts, kindResults[mode])
		} else {
			result, err = s.verifyContainerTask(ctx, session, lab, tasks, task, attempts)
		}
		if err != nil {
			return nil, fmt.Errorf("labs.Service.SubmitAll: task %s: %w", task.ID, err)
		}
		taskResult := SubmitTaskResult{TaskID: task.ID, Passed: result.Passed}
		if !result.Passed {
			taskResult.Stdout = result.Stdout
			taskResult.Stderr = result.Stderr
		}
		results = append(results, taskResult)

		if result.Passed {
			session.Score += result.ScoreAdded
		}
		if result.SessionCompleted {
			completed = true
		}
	}

	return &SubmitResult{Results: results, Score: session.Score, SessionCompleted: completed}, nil
}
