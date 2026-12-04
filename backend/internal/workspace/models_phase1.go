package workspace

import "time"

type RequirementView struct {
	Requirement        string               `json:"requirement"`
	RequirementVersion int                  `json:"requirement_version"`
	BriefStatus        string               `json:"brief_status"`
	Versions           []RequirementVersion `json:"versions"`
}

type FieldError struct{ Fields map[string]string }

func (e *FieldError) Error() string { return "validation failed" }
func (e *FieldError) Unwrap() error { return ErrInvalidInput }

type RateLimitError struct{ RetryAfter time.Duration }

func (e *RateLimitError) Error() string { return "rate limited" }
func (e *RateLimitError) Unwrap() error { return ErrRateLimited }
