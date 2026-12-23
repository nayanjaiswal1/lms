package platformoverview

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

type QueueItem struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	OrgName   string    `json:"org_name"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type queueSpec struct {
	sql     string
	timeCol string
	idCol   string
}

var queues = map[string]queueSpec{
	"tickets": {
		sql: `SELECT c.id::text, o.id::text, o.name, COALESCE(c.subject, ''), COALESCE(c.category, ''), c.status, c.created_at
			FROM conversations c JOIN organizations o ON o.id = c.org_id
			WHERE c.kind = 'support' AND c.status IN ('open', 'in_progress')`,
		timeCol: "c.created_at",
		idCol:   "c.id",
	},
	"reports": {
		sql: `SELECT r.id::text, o.id::text, o.name, r.content_type, r.reason, r.status, r.created_at
			FROM content_reports r JOIN organizations o ON o.id = r.org_id
			WHERE r.status IN ('pending', 'reviewing')`,
		timeCol: "r.created_at",
		idCol:   "r.id",
	},
}

func scanQueueItem(rows pgx.Rows) (QueueItem, error) {
	var q QueueItem
	err := rows.Scan(&q.ID, &q.OrgID, &q.OrgName, &q.Title, &q.Detail, &q.Status, &q.CreatedAt)
	return q, err
}

func ListQueue(ctx context.Context, pool *pgxpool.Pool, kind string, p pagination.Params) (pagination.Page[QueueItem], bool, error) {
	spec, ok := queues[kind]
	if !ok {
		return pagination.Page[QueueItem]{}, false, nil
	}
	page, err := pagination.Query(ctx, pool, p, pagination.Keyset[QueueItem]{
		Select:  spec.sql,
		TimeCol: spec.timeCol,
		IDCol:   spec.idCol,
		Scan:    scanQueueItem,
		Key:     func(q QueueItem) (time.Time, string) { return q.CreatedAt, q.ID },
	})
	if err != nil {
		return pagination.Page[QueueItem]{}, true, fmt.Errorf("platformoverview.ListQueue %s: %w", kind, err)
	}
	return page, true, nil
}

func (rt *Router) queue(w http.ResponseWriter, r *http.Request) {
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	page, ok, err := ListQueue(r.Context(), rt.pool, chi.URLParam(r, "kind"), p)
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "Unknown queue.")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "platformoverview: queue", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load the queue.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}
