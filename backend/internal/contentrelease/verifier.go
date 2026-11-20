package contentrelease

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/labs"
)

// ErrNoVerifyRuntime means the server has no sandbox runtime that can start
// network-less, disk-capped containers, so a bundle cannot be verified here.
var ErrNoVerifyRuntime = errors.New("contentrelease: no isolated sandbox runtime is available")

// ErrVerifyBacklog means the org already has the maximum number of queued or
// running verifications. HTTP 429.
var ErrVerifyBacklog = errors.New("contentrelease: too many verifications in progress")

const (
	verifyWorkers    = 2
	verifyJobTimeout = verify.DefaultJobTimeout
	// verifyStaleGrace is added to the job timeout before a 'running' job whose
	// worker vanished is reclaimed.
	verifyStaleGrace = 2 * time.Minute
)

// VerifyStatus is the persisted state of a release's latest verification job.
// Passed, Labs and Skipped are set once the job is done.
type VerifyStatus struct {
	JobID      string             `json:"job_id,omitempty"`
	State      string             `json:"state"` // queued, running, done, failed
	Passed     bool               `json:"passed"`
	Labs       []verify.LabResult `json:"labs"`
	Skipped    []string           `json:"skipped"`
	Error      string             `json:"error,omitempty"`
	CreatedAt  *time.Time         `json:"created_at,omitempty"`
	FinishedAt *time.Time         `json:"finished_at,omitempty"`
	Release    Release            `json:"release"`
}

// jobResult is the persisted outcome of a finished verification (the result column).
type jobResult struct {
	Passed  bool               `json:"passed"`
	Labs    []verify.LabResult `json:"labs"`
	Skipped []string           `json:"skipped"`
}

// Verifier verifies draft releases of tenants through a DB-backed verify.Queue,
// so one tenant can never occupy more than its share of the sandbox host and
// jobs survive restarts and span replicas. Start only enqueues; Run is the
// worker loop and must be running in some replica for jobs to progress.
//
// Results are not cached across jobs: a cached result keyed by digest would be
// shared between tenants, and an already-verified release is never re-run.
type Verifier struct {
	svc   *Service
	rt    labs.ContainerRuntime
	queue *verify.Queue
}

// NewVerifier builds a Verifier over rt (nil, without labs.IsolatedStarter, or
// without an enforced storage quota: every Start fails with ErrNoVerifyRuntime).
// Zero opts take the defaults.
func NewVerifier(svc *Service, rt labs.ContainerRuntime, opts verify.QueueOptions) *Verifier {
	v := &Verifier{svc: svc, rt: rt}
	if opts.Workers == 0 {
		opts.Workers = verifyWorkers
	}
	if opts.JobTimeout <= 0 {
		opts.JobTimeout = verifyJobTimeout
	}
	v.queue = verify.NewQueue(verify.NewDBClaimer(svc.pool, opts.JobTimeout+verifyStaleGrace), v.run, opts)
	return v
}

// Service is the release service this verifier marks releases through.
func (v *Verifier) Service() *Service { return v.svc }

// Run works the queue until ctx is canceled, then waits for running jobs
// (which are failed with the cancellation and can be re-queued).
func (v *Verifier) Run(ctx context.Context) { v.queue.Run(ctx) }

// Available reports whether the runtime can verify untrusted bundles: it must
// start network-less sandboxes and enforce a per-container disk quota.
func (v *Verifier) Available() bool {
	if v == nil || v.rt == nil {
		return false
	}
	if _, ok := v.rt.(labs.IsolatedStarter); !ok {
		return false
	}
	q, ok := v.rt.(labs.QuotaReporter)
	return ok && q.StorageQuotaEnforced()
}

// Start queues the verification of an org's draft release. It returns the
// release's status at once: queued for a new or already-queued job, done for a
// release that is already verified (its activation is retried, so a release
// verified but never activated heals on the next call).
func (v *Verifier) Start(ctx context.Context, orgID, releaseID string) (VerifyStatus, error) {
	if !v.Available() {
		return VerifyStatus{}, ErrNoVerifyRuntime
	}
	if _, err := uuid.Parse(releaseID); err != nil {
		return VerifyStatus{}, ErrNotFound
	}
	rel, err := v.svc.get(ctx, orgID, releaseID)
	if err != nil {
		return VerifyStatus{}, err
	}
	switch rel.Status {
	case "verified":
		if err := v.svc.trackLatest(ctx, orgID, rel.CourseID); err != nil {
			return VerifyStatus{}, fmt.Errorf("contentrelease.Verify: %w", err)
		}
		return VerifyStatus{State: "done", Passed: true, Labs: []verify.LabResult{}, Skipped: []string{}, Release: rel}, nil
	case "yanked":
		return VerifyStatus{}, fmt.Errorf("contentrelease.Verify: yanked -> verified: %w", ErrInvalidTransition)
	}
	err = v.queue.Submit(ctx, verify.Job{ID: uuid.NewString(), TenantID: orgID, Payload: []byte(releaseID)})
	switch {
	case errors.Is(err, verify.ErrBacklog):
		return VerifyStatus{}, ErrVerifyBacklog
	case err != nil && !errors.Is(err, verify.ErrDuplicate):
		return VerifyStatus{}, fmt.Errorf("contentrelease.Verify: %w", err)
	}
	return v.Status(ctx, orgID, releaseID)
}

// Status reports the latest verification job of an org's release.
func (v *Verifier) Status(ctx context.Context, orgID, releaseID string) (VerifyStatus, error) {
	if _, err := uuid.Parse(releaseID); err != nil {
		return VerifyStatus{}, ErrNotFound
	}
	rel, err := v.svc.get(ctx, orgID, releaseID)
	if err != nil {
		return VerifyStatus{}, err
	}
	st := VerifyStatus{Labs: []verify.LabResult{}, Skipped: []string{}, Release: rel}
	var raw []byte
	var errText *string
	err = v.svc.pool.QueryRow(ctx, `SELECT id::text, state, error, result, created_at, finished_at FROM content_verify_jobs
		WHERE org_id = $1 AND release_id = $2 ORDER BY created_at DESC LIMIT 1`, orgID, releaseID).
		Scan(&st.JobID, &st.State, &errText, &raw, &st.CreatedAt, &st.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if rel.Status == "verified" {
			st.State, st.Passed = "done", true
			return st, nil
		}
		return VerifyStatus{}, ErrNotFound
	}
	if err != nil {
		return VerifyStatus{}, fmt.Errorf("contentrelease.Verify status: %w", err)
	}
	if errText != nil {
		st.Error = *errText
	}
	if raw != nil {
		var r jobResult
		if err := json.Unmarshal(raw, &r); err != nil {
			return VerifyStatus{}, fmt.Errorf("contentrelease.Verify status: result: %w", err)
		}
		st.Passed = r.Passed
		if r.Labs != nil {
			st.Labs = r.Labs
		}
		if r.Skipped != nil {
			st.Skipped = r.Skipped
		}
	}
	return st, nil
}

// run is the queue handler: verify the release's stored bundle on the runtime,
// persist the result on the job and, on a pass, mark the release verified.
// Infrastructure failures return an error (job state failed).
func (v *Verifier) run(ctx context.Context, j verify.Job) error {
	orgID, releaseID := j.TenantID, string(j.Payload)
	rel, err := v.svc.get(ctx, orgID, releaseID)
	if err != nil {
		return err
	}
	tree, _, err := v.svc.loadBundle(ctx, orgID, rel)
	if err != nil {
		return err
	}
	b, err := release.Build(tree)
	if err != nil {
		return fmt.Errorf("contentrelease.Verify: %w", err)
	}
	res, err := verify.VerifyBundle(ctx, v.rt, b, tree, verify.Options{Tenant: true})
	if err != nil {
		return err
	}
	out, err := json.Marshal(jobResult{Passed: res.Passed(), Labs: res.Labs, Skipped: res.Skipped()})
	if err != nil {
		return fmt.Errorf("contentrelease.Verify: result: %w", err)
	}
	if _, err := v.svc.pool.Exec(ctx, `UPDATE content_verify_jobs SET result = $2 WHERE id = $1 AND org_id = $3`, j.ID, out, orgID); err != nil {
		return fmt.Errorf("contentrelease.Verify: save result: %w", err)
	}
	if !res.Passed() {
		return nil
	}
	return v.svc.MarkVerified(ctx, orgID, releaseID, res)
}
