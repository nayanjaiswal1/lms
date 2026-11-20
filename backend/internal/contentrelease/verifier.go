package contentrelease

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/labs"
)

// ErrNoVerifyRuntime means the server has no sandbox runtime that can start
// network-less containers, so a bundle cannot be verified here.
var ErrNoVerifyRuntime = errors.New("contentrelease: no isolated sandbox runtime is available")

// VerifyReport is the outcome of one verification run.
type VerifyReport struct {
	Release Release            `json:"release"`
	Passed  bool               `json:"passed"`
	Labs    []verify.LabResult `json:"labs"`
	Skipped []string           `json:"skipped"`
}

type verifyOutcome struct {
	res *verify.Result
	err error
}

// Verifier verifies draft releases of tenants through a verify.Queue, so one
// tenant can never occupy more than its share of the sandbox host. Callers wait
// for their own job; a passing result moves the release to verified.
type Verifier struct {
	svc   *Service
	rt    labs.ContainerRuntime
	queue *verify.Queue

	start sync.Once

	mu      sync.Mutex
	waiters map[string]chan verifyOutcome // job id -> waiting caller
	results map[string]*verify.Result     // job id -> result, until OnDone
}

// NewVerifier builds a Verifier over rt (nil or without labs.IsolatedStarter:
// every Verify fails with ErrNoVerifyRuntime). Zero opts take the queue defaults
// (one job per tenant at a time).
func NewVerifier(svc *Service, rt labs.ContainerRuntime, opts verify.QueueOptions) *Verifier {
	v := &Verifier{svc: svc, rt: rt, waiters: map[string]chan verifyOutcome{}, results: map[string]*verify.Result{}}
	if opts.Workers == 0 {
		opts.Workers = 2
	}
	opts.OnDone = v.done
	v.queue = verify.NewQueue(verify.NewMemClaimer(), v.run, opts)
	return v
}

// Available reports whether the runtime can verify at all.
func (v *Verifier) Available() bool {
	if v == nil || v.rt == nil {
		return false
	}
	_, ok := v.rt.(labs.IsolatedStarter)
	return ok
}

// Verify queues the verification of an org's draft release and waits for it.
// A failing bundle is a report with Passed=false, not an error. A release that
// is already verified returns immediately.
func (v *Verifier) Verify(ctx context.Context, orgID, releaseID string) (VerifyReport, error) {
	if !v.Available() {
		return VerifyReport{}, ErrNoVerifyRuntime
	}
	if _, err := uuid.Parse(releaseID); err != nil {
		return VerifyReport{}, ErrNotFound
	}
	rel, err := v.svc.get(ctx, orgID, releaseID)
	if err != nil {
		return VerifyReport{}, err
	}
	switch rel.Status {
	case "verified":
		return VerifyReport{Release: rel, Passed: true, Labs: []verify.LabResult{}, Skipped: []string{}}, nil
	case "yanked":
		return VerifyReport{}, fmt.Errorf("contentrelease.Verify: yanked -> verified: %w", ErrInvalidTransition)
	}

	// ponytail: workers are process-lifetime and the MemClaimer is per replica, so the per-tenant cap holds per replica; a DB-backed Claimer lifts that.
	v.start.Do(func() { go v.queue.Run(context.Background()) })

	id := uuid.NewString()
	ch := make(chan verifyOutcome, 1)
	v.mu.Lock()
	v.waiters[id] = ch
	v.mu.Unlock()
	if err := v.queue.Submit(ctx, verify.Job{ID: id, TenantID: orgID, Payload: []byte(releaseID)}); err != nil {
		v.mu.Lock()
		delete(v.waiters, id)
		v.mu.Unlock()
		return VerifyReport{}, fmt.Errorf("contentrelease.Verify: %w", err)
	}
	select {
	case <-ctx.Done():
		// The job keeps running and still marks the release; only this caller stops waiting.
		return VerifyReport{}, fmt.Errorf("contentrelease.Verify: %w", ctx.Err())
	case out := <-ch:
		if out.err != nil {
			return VerifyReport{}, fmt.Errorf("contentrelease.Verify: %w", out.err)
		}
		rel, err := v.svc.get(ctx, orgID, releaseID)
		if err != nil {
			return VerifyReport{}, err
		}
		return VerifyReport{Release: rel, Passed: out.res.Passed(), Labs: out.res.Labs, Skipped: out.res.Skipped()}, nil
	}
}

// run is the queue handler: verify the release's stored bundle on the runtime
// and, on a pass, mark it verified. Infrastructure failures return an error.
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
	v.mu.Lock()
	v.results[j.ID] = res
	v.mu.Unlock()
	if !res.Passed() {
		return nil
	}
	return v.svc.MarkVerified(ctx, orgID, releaseID, res)
}

func (v *Verifier) done(j verify.Job, err error) {
	v.mu.Lock()
	ch, res := v.waiters[j.ID], v.results[j.ID]
	delete(v.waiters, j.ID)
	delete(v.results, j.ID)
	v.mu.Unlock()
	if ch == nil {
		return
	}
	if err == nil && res == nil {
		err = errors.New("verification finished without a result")
	}
	ch <- verifyOutcome{res: res, err: err}
}
