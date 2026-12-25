package realtime

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	channel        = "user_events"
	maxPerUser     = 6
	subscriberBuf  = 16
	reconnectDelay = 3 * time.Second

	KindSync   = "sync"
	KindTyping = "typing"
)

type Event struct {
	Kind   string `json:"kind"`
	Thread string `json:"thread,omitempty"`
}

type Hub struct {
	pool *pgxpool.Pool
	mu   sync.Mutex
	subs map[string]map[chan Event]struct{}
}

func NewHub(pool *pgxpool.Pool) *Hub {
	return &Hub{pool: pool, subs: map[string]map[chan Event]struct{}{}}
}

func (h *Hub) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if err := h.listen(ctx); err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "realtime: listener lost, reconnecting", "error", err)
			select {
			case <-ctx.Done():
			case <-time.After(reconnectDelay):
			}
		}
	}
}

func (h *Hub) listen(ctx context.Context) error {
	conn, err := pgx.ConnectConfig(ctx, h.pool.Config().ConnConfig)
	if err != nil {
		return fmt.Errorf("realtime: connect: %w", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	if _, err := conn.Exec(ctx, "LISTEN "+channel); err != nil {
		return fmt.Errorf("realtime: listen: %w", err)
	}
	h.syncAll()
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("realtime: wait: %w", err)
		}
		if parts := strings.SplitN(n.Payload, "|", 3); len(parts) == 3 {
			h.deliver(parts[0], Event{Kind: parts[1], Thread: parts[2]})
		}
	}
}

func push(ch chan Event, e Event) {
	select {
	case ch <- e:
	default:
	}
}

func (h *Hub) deliver(userID string, e Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[userID] {
		push(ch, e)
	}
}

func (h *Hub) syncAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, chans := range h.subs {
		for ch := range chans {
			push(ch, Event{Kind: KindSync})
		}
	}
}

func (h *Hub) subscribe(userID string) (chan Event, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subs[userID]) >= maxPerUser {
		return nil, false
	}
	if h.subs[userID] == nil {
		h.subs[userID] = map[chan Event]struct{}{}
	}
	ch := make(chan Event, subscriberBuf)
	h.subs[userID][ch] = struct{}{}
	return ch, true
}

func (h *Hub) unsubscribe(userID string, ch chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subs[userID], ch)
	if len(h.subs[userID]) == 0 {
		delete(h.subs, userID)
	}
}
