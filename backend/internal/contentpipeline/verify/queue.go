package verify

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	DefaultTenantCap  = 1
	DefaultJobTimeout = 10 * time.Minute
	defaultPoll       = time.Second
)

// Job is one queued verification, owned by a tenant.
type Job struct {
	ID       string
	TenantID string
	Payload  []byte // opaque to the queue (e.g. a release id)
}

// Claimer is the queue's storage. Claim must atomically pick the next job
// whose tenant has fewer than tenantCap claimed jobs, and be fair: among
// eligible tenants it serves the one served least recently, FIFO within a
// tenant, so a tenant with a deep backlog cannot starve the others. It returns
// (nil, nil) when nothing is eligible. MemClaimer is the single-process
// implementation; the DB one does the same with SELECT ... FOR UPDATE SKIP LOCKED.
type Claimer interface {
	Enqueue(ctx context.Context, j Job) error
	Claim(ctx context.Context, tenantCap int) (*Job, error)
	// Complete releases the job's tenant slot; jobErr is recorded as its outcome.
	Complete(ctx context.Context, id string, jobErr error) error
}

// QueueOptions configures a Queue. Zero values take the defaults.
type QueueOptions struct {
	Workers    int           // concurrent jobs overall (default 1)
	TenantCap  int           // concurrent jobs per tenant (default 1)
	JobTimeout time.Duration // per-job context deadline (default 10 min)
	Poll       time.Duration // idle wait between claims (default 1 s)
	// OnDone, when set, sees every finished job and its error (nil = ok;
	// context.DeadlineExceeded = timed out).
	OnDone func(Job, error)
}

// Queue runs claimed jobs through a handler with a per-tenant cap and a
// per-job timeout.
type Queue struct {
	c       Claimer
	handler func(context.Context, Job) error
	o       QueueOptions
}

func NewQueue(c Claimer, handler func(context.Context, Job) error, o QueueOptions) *Queue {
	o.Workers = max(o.Workers, 1)
	if o.TenantCap <= 0 {
		o.TenantCap = DefaultTenantCap
	}
	if o.JobTimeout <= 0 {
		o.JobTimeout = DefaultJobTimeout
	}
	if o.Poll <= 0 {
		o.Poll = defaultPoll
	}
	return &Queue{c: c, handler: handler, o: o}
}

// Submit validates and enqueues a job.
func (q *Queue) Submit(ctx context.Context, j Job) error {
	if j.ID == "" || j.TenantID == "" {
		return errors.New("verify.Queue.Submit: job id and tenant id are required")
	}
	if err := q.c.Enqueue(ctx, j); err != nil {
		return fmt.Errorf("verify.Queue.Submit: %w", err)
	}
	return nil
}

// Run works the queue until ctx is canceled, then waits for running jobs.
func (q *Queue) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for range q.o.Workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				j, err := q.c.Claim(ctx, q.o.TenantCap)
				if err != nil || j == nil {
					select {
					case <-ctx.Done():
					case <-time.After(q.o.Poll):
					}
					continue
				}
				q.exec(ctx, *j)
			}
		}()
	}
	wg.Wait()
}

func (q *Queue) exec(parent context.Context, j Job) {
	jctx, cancel := context.WithTimeout(parent, q.o.JobTimeout)
	defer cancel()
	err := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("verify.Queue: job %s panicked: %v", j.ID, r)
			}
		}()
		return q.handler(jctx, j)
	}()
	if err == nil && jctx.Err() != nil {
		err = jctx.Err()
	}
	// The parent may be canceled (shutdown); completion must still release the slot.
	_ = q.c.Complete(context.WithoutCancel(parent), j.ID, err)
	if q.o.OnDone != nil {
		q.o.OnDone(j, err)
	}
}

// MemClaimer is a single-process Claimer. Its state lives in this process, so
// it is only correct with one replica; the multi-replica Claimer is DB-backed.
type MemClaimer struct {
	mu      sync.Mutex
	pending map[string][]Job  // tenant -> FIFO
	running map[string]string // job id -> tenant
	served  map[string]uint64 // tenant -> claim sequence of its last claim
	seq     uint64
}

func NewMemClaimer() *MemClaimer {
	return &MemClaimer{pending: map[string][]Job{}, running: map[string]string{}, served: map[string]uint64{}}
}

func (m *MemClaimer) Enqueue(_ context.Context, j Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pending[j.TenantID] = append(m.pending[j.TenantID], j)
	return nil
}

func (m *MemClaimer) Claim(_ context.Context, tenantCap int) (*Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	active := map[string]int{}
	for _, t := range m.running {
		active[t]++
	}
	best, found := "", false
	for t, q := range m.pending {
		if len(q) == 0 || active[t] >= tenantCap {
			continue
		}
		if !found || m.served[t] < m.served[best] || (m.served[t] == m.served[best] && t < best) {
			best, found = t, true
		}
	}
	if !found {
		return nil, nil
	}
	j := m.pending[best][0]
	if m.pending[best] = m.pending[best][1:]; len(m.pending[best]) == 0 {
		delete(m.pending, best)
	}
	m.seq++
	m.served[best] = m.seq
	m.running[j.ID] = best
	return &j, nil
}

func (m *MemClaimer) Complete(_ context.Context, id string, _ error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.running, id)
	return nil
}
