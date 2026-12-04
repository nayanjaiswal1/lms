package jobs

import "time"

type PermanentError struct{ err error }

func Permanent(err error) error {
	return &PermanentError{err: err}
}

func (e *PermanentError) Error() string { return e.err.Error() }
func (e *PermanentError) Unwrap() error { return e.err }

type RetryAfterError struct {
	err   error
	After time.Duration
	Limit int
}

func RetryAfter(err error, d time.Duration) error {
	return &RetryAfterError{err: err, After: d}
}

func RetryAfterLimited(err error, d time.Duration, limit int) error {
	return &RetryAfterError{err: err, After: d, Limit: limit}
}

func (e *RetryAfterError) Error() string { return e.err.Error() }
func (e *RetryAfterError) Unwrap() error { return e.err }
