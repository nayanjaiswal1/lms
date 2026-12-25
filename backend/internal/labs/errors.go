package labs

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("labs: not found")

	ErrForbidden = errors.New("labs: forbidden")

	ErrSessionActive = errors.New("labs: user already has an active session for this lab")

	ErrCapacityReached = errors.New("labs: org concurrent session capacity reached")

	ErrFreePoolFull = errors.New("labs: free-tier lab pool is full")

	ErrStatsUnsupported = errors.New("labs: this runtime cannot report sandbox stats")

	ErrUnschedulable = errors.New("labs: sandbox is unschedulable (no cluster capacity)")

	ErrUserHasActiveSession = errors.New("labs: user already has a different lab session active")

	ErrSessionNotRunning = errors.New("labs: session is not running")

	ErrSessionTerminal = errors.New("labs: session is in a terminal state")

	ErrSessionExpired = errors.New("labs: session has passed its expiry deadline")

	ErrPauseUnsupported = errors.New("labs: this runtime cannot pause sandboxes")

	ErrResetFailed = errors.New("labs: could not provision a replacement container for this reset")

	ErrLabTypeUnsupported = errors.New("labs: this action does not apply to this lab type")

	ErrContentTooLarge = errors.New("labs: file content is too large")

	ErrNoRunScript = errors.New("labs: lab has no run script")

	ErrLabNotPublished = errors.New("labs: lab has no published version")

	ErrMaxResetsReached = errors.New("labs: maximum number of resets reached")

	ErrTaskAlreadyPassed = errors.New("labs: task has already been passed")

	ErrMaxHintsReached = errors.New("labs: maximum hints per task reached")

	ErrTaskNotOptional = errors.New("labs: task is not optional and cannot be skipped")

	ErrRateLimited = errors.New("labs: verification rate limit exceeded")

	ErrSnippetQuotaExceeded = errors.New("labs: daily snippet run quota exceeded")

	ErrExecutorUnavailable = errors.New("labs: code executor not configured")

	ErrInvalidPath = errors.New("labs: invalid file path")

	ErrImageNotAllowed = errors.New("labs: this lab's environment image is not allowed for your organization")

	ErrLabProvisioningUnstable = errors.New("labs: lab has failed to provision repeatedly and is temporarily unavailable")

	ErrAICircuitOpen = errors.New("labs: AI circuit breaker is open")

	ErrAIUnavailable = errors.New("labs: AI hint generation is unavailable")

	ErrPlanQuotaExceeded = errors.New("labs: individual plan lab quota exceeded")

	ErrBundleStoreUnavailable = errors.New("labs: bundle store is not configured")

	ErrBundleCorrupt = errors.New("labs: bundle failed sha256 verification")

	ErrKindLabNotBuilt = errors.New("labs: lab has no verified build variants")

	ErrGradeBusy = errors.New("labs: grader is busy, try again shortly")

	ErrGradeTimeout = errors.New("labs: grading timed out")

	ErrGradeInterrupted = errors.New("labs: grading interrupted")

	ErrMaxWriteupReviewsReached = errors.New("labs: maximum write-up reviews for this session reached")

	ErrNoDebrief = errors.New("labs: debrief is only available once the session is completed")

	ErrMissionUIDisabled = errors.New("labs: mission mode is not enabled for this session")

	ErrMissionNotStarted = errors.New("labs: mission has not started")

	ErrInvalidActivity = errors.New("labs: invalid activity batch")

	ErrAttachDeclined = errors.New("labs: learner declined a recent attach request")

	ErrAttachNotOpen = errors.New("labs: attachment is not in a state that allows this")

	ErrRecordingFull = errors.New("labs: recording reached its size limit")

	ErrRecordingNotReady = errors.New("labs: recording is not stored yet")

	ErrInvalidDebugUI = errors.New("labs: invalid debug ui mode")
)

type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string { return ErrRateLimited.Error() }
func (e *RateLimitedError) Unwrap() error { return ErrRateLimited }

var ErrHintNotSupported = errors.New("labs: hints are not available for this task")

var ErrSessionCompletedAtDeadline = errors.New("labs: session completed at its deadline")
