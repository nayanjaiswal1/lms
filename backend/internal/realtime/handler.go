package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	heartbeat       = 20 * time.Second
	maxStream       = 15 * time.Minute
	typingPerMinute = 40
)

var errNotFound = errors.New("realtime: thread not found")

type Router struct {
	hub     *Hub
	pool    *pgxpool.Pool
	limiter *ratelimit.Limiter
}

func New(hub *Hub, pool *pgxpool.Pool, limiter *ratelimit.Limiter) *Router {
	return &Router{hub: hub, pool: pool, limiter: limiter}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Get("/api/me/events", rt.stream)
	r.Get("/api/me/threads/unread", rt.unread)
	r.Post("/api/me/threads/{id}/read", rt.markRead)
	r.Post("/api/me/threads/{id}/typing", rt.typing)
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	errNotFound: {Status: http.StatusNotFound, Message: "Not found."},
}, "Something went wrong.")

func (rt *Router) stream(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ch, ok := rt.hub.subscribe(claims.UserID)
	if !ok {
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many open tabs are listening for updates.")
		return
	}
	defer rt.hub.unsubscribe(claims.UserID, ch)

	life := maxStream
	if claims.ExpiresAt != nil {
		life = min(life, time.Until(claims.ExpiresAt.Time))
	}
	ctx, cancel := context.WithTimeout(r.Context(), life)
	defer cancel()

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")

	send := func(text string) bool {
		if _, err := fmt.Fprint(w, text); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	event := func(e Event) bool {
		data, err := json.Marshal(e)
		if err != nil {
			slog.ErrorContext(ctx, "realtime: encode event", "error", err)
			return false
		}
		return send(fmt.Sprintf("data: %s\n\n", data))
	}
	if !send("retry: 5000\n\n") || !event(Event{Kind: KindSync}) {
		return
	}
	tick := time.NewTicker(heartbeat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case e := <-ch:
			if !event(e) {
				return
			}
		case <-tick.C:
			if !send(": ping\n\n") {
				return
			}
		}
	}
}

const mine = `c.org_id = $1 AND $2::uuid IN (c.requester_id, c.counterpart_id, c.assigned_to)`

func (rt *Router) unread(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	rows, err := rt.pool.Query(r.Context(),
		`SELECT c.id::text, count(*)::int FROM conversations c
		 JOIN messages m ON m.thread_id = c.id AND m.read_at IS NULL AND m.sender_id <> $2
		 WHERE `+mine+` GROUP BY c.id ORDER BY max(m.created_at) DESC LIMIT 200`, claims.OrgID, claims.UserID)
	if err != nil {
		writeErr(w, fmt.Errorf("realtime: unread: %w", err))
		return
	}
	defer rows.Close()
	total, threads := 0, map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			writeErr(w, fmt.Errorf("realtime: unread row: %w", err))
			return
		}
		threads[id] = n
		total += n
	}
	if err := rows.Err(); err != nil {
		writeErr(w, fmt.Errorf("realtime: unread rows: %w", err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"total": total, "threads": threads})
}

func (rt *Router) member(ctx context.Context, orgID, userID, threadID string) error {
	var one int
	err := rt.pool.QueryRow(ctx, `SELECT 1 FROM conversations c WHERE `+mine+` AND c.id = $3`, orgID, userID, threadID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotFound
	}
	if err != nil {
		return fmt.Errorf("realtime: thread access: %w", err)
	}
	return nil
}

func (rt *Router) markRead(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if err := rt.member(r.Context(), claims.OrgID, claims.UserID, id); err != nil {
		writeErr(w, err)
		return
	}
	if _, err := rt.pool.Exec(r.Context(),
		`UPDATE messages SET read_at = now() WHERE thread_id = $1 AND sender_id <> $2 AND read_at IS NULL`, id, claims.UserID); err != nil {
		writeErr(w, fmt.Errorf("realtime: mark read: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *Router) typing(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if err := rt.member(r.Context(), claims.OrgID, claims.UserID, id); err != nil {
		writeErr(w, err)
		return
	}
	if allowed, _ := rt.limiter.Allow(r.Context(), "rl:typing:"+claims.UserID, typingPerMinute, time.Minute); allowed {
		if _, err := rt.pool.Exec(r.Context(),
			`SELECT pg_notify($3, p.id::text || '|typing|' || c.id::text)
			 FROM conversations c, LATERAL (SELECT DISTINCT unnest(ARRAY[c.requester_id, c.counterpart_id, c.assigned_to]) AS id) p
			 WHERE c.id = $1 AND p.id IS NOT NULL AND p.id <> $2`, id, claims.UserID, channel); err != nil {
			writeErr(w, fmt.Errorf("realtime: typing: %w", err))
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
