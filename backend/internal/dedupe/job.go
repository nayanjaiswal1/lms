package dedupe

import (
	"context"
	"errors"
	"log/slog"

	"github.com/mindforge/backend/internal/jobs"
)

const HandlerScan = "dedupe.scan"

const scanUsersPerRun = 200

type ScanJob struct{ m *Matcher }

func NewScanJob(m *Matcher) *ScanJob { return &ScanJob{m: m} }

func (j *ScanJob) Handle(ctx context.Context, _ jobs.Job) error {
	users, err := StaleUsers(ctx, j.m.pool, scanUsersPerRun)
	if err != nil {
		return err
	}
	var errs []error
	for _, u := range users {
		if _, err := j.m.Scan(ctx, u); err != nil {
			slog.WarnContext(ctx, "dedupe: nightly scan failed", "user_id", u, "error", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
