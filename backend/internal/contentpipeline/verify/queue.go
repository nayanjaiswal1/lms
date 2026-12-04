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

type Job struct {
	ID       string
	TenantID string
	Payload  []byte
}

type Claimer interface {
	Enqueue(ctx context.Context, j Job) error
	Claim(ctx context.Context, tenantCap int) (*Job, error)

	Complete(ctx context.Context, id string, jobErr error) error
}

type QueueOptions struct {
	Workers    int
	TenantCap  int
	JobTimeout time.Duration
	Poll       time.Duration

	OnDone func(Job, error)
}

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

func (q *Queue) Submit(ctx context.Context, j Job) error {
	if j.ID == "" || j.TenantID == "" {
		return errors.New("verify.Queue.Submit: job id and tenant id are required")
	}
	if err := q.c.Enqueue(ctx, j); err != nil {
		return fmt.Errorf("verify.Queue.Submit: %w", err)
	}
	return nil
}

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

	_ = q.c.Complete(context.WithoutCancel(parent), j.ID, err)
	if q.o.OnDone != nil {
		q.o.OnDone(j, err)
	}
}

type MemClaimer struct {
	mu      sync.Mutex
	pending map[string][]Job
	running map[string]string
	served  map[string]uint64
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
