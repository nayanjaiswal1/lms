package verify

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func runQueue(t *testing.T, o QueueOptions, h func(context.Context, Job) error) (*Queue, func()) {
	t.Helper()
	o.Poll = 2 * time.Millisecond
	q := NewQueue(NewMemClaimer(), h, o)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { q.Run(ctx); close(done) }()
	return q, func() { cancel(); <-done }
}

func TestQueueTenantCapAndFairness(t *testing.T) {
	var mu sync.Mutex
	active := map[string]int{}
	maxActive := map[string]int{}
	var finished sync.WaitGroup
	h := func(_ context.Context, j Job) error {
		defer finished.Done()
		mu.Lock()
		active[j.TenantID]++
		maxActive[j.TenantID] = max(maxActive[j.TenantID], active[j.TenantID])
		mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		mu.Lock()
		active[j.TenantID]--
		mu.Unlock()
		return nil
	}
	// Enqueue before workers start so the claim order is deterministic.
	c := NewMemClaimer()
	q := NewQueue(c, h, QueueOptions{Workers: 4, Poll: 2 * time.Millisecond})
	for i := 0; i < 4; i++ {
		finished.Add(1)
		if err := q.Submit(context.Background(), Job{ID: "a" + string(rune('0'+i)), TenantID: "A"}); err != nil {
			t.Fatal(err)
		}
	}
	finished.Add(1)
	if err := q.Submit(context.Background(), Job{ID: "b0", TenantID: "B"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { q.Run(ctx); close(done) }()
	finished.Wait()
	cancel()
	<-done

	if maxActive["A"] != 1 {
		t.Errorf("tenant A ran %d jobs at once, cap is 1", maxActive["A"])
	}
}

// With free capacity, a tenant with a deep backlog must not be served again
// before another tenant that has been waiting.
func TestMemClaimerFairAcrossTenants(t *testing.T) {
	ctx := context.Background()
	c := NewMemClaimer()
	for _, j := range []Job{{"a1", "A", nil}, {"a2", "A", nil}, {"a3", "A", nil}, {"b1", "B", nil}} {
		_ = c.Enqueue(ctx, j)
	}
	var got []string
	for range 3 {
		j, _ := c.Claim(ctx, 1)
		got = append(got, j.ID)
		_ = c.Complete(ctx, j.ID, nil)
	}
	if got[0] != "a1" || got[1] != "b1" || got[2] != "a2" {
		t.Errorf("claim order %v, want a1 b1 a2", got)
	}
}

func TestQueueJobTimeoutKillsJobAndFreesSlot(t *testing.T) {
	var mu sync.Mutex
	errs := map[string]error{}
	var ran atomic.Int32
	var wg sync.WaitGroup
	wg.Add(2)
	h := func(ctx context.Context, j Job) error {
		ran.Add(1)
		if j.ID == "slow" {
			<-ctx.Done() // a hung verification
			return ctx.Err()
		}
		return nil
	}
	q, stop := runQueue(t, QueueOptions{JobTimeout: 30 * time.Millisecond, OnDone: func(j Job, err error) {
		mu.Lock()
		errs[j.ID] = err
		mu.Unlock()
		wg.Done()
	}}, h)
	defer stop()
	for _, id := range []string{"slow", "next"} { // same tenant, cap 1
		if err := q.Submit(context.Background(), Job{ID: id, TenantID: "T"}); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	if !errors.Is(errs["slow"], context.DeadlineExceeded) {
		t.Errorf("slow job err = %v, want deadline exceeded", errs["slow"])
	}
	if errs["next"] != nil {
		t.Errorf("job behind the timed-out one: %v", errs["next"])
	}
}
