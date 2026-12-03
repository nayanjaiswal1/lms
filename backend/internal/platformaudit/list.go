package platformaudit

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool" //nolint:staticcheck // shared pool type

	"github.com/mindforge/backend/internal/pagination"
)

// Row is one audit entry as shown in the viewer.
type Row struct {
	ID         int64           `json:"id"`
	ActorID    string          `json:"actor_id"`
	ActorName  *string         `json:"actor_name"`
	ActorEmail *string         `json:"actor_email"`
	Action     string          `json:"action"`
	TargetType *string         `json:"target_type"`
	TargetID   *string         `json:"target_id"`
	Before     json.RawMessage `json:"before_state"`
	After      json.RawMessage `json:"after_state"`
	CreatedAt  time.Time       `json:"created_at"`
}

// Filter narrows a listing; zero fields are ignored. From is inclusive, To exclusive.
type Filter struct {
	ActorID    string
	Action     string
	TargetType string
	TargetID   string
	From, To   *time.Time
}

// Repo reads platform_audit_logs.
type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// List pages newest-first.
func (r *Repo) List(ctx context.Context, f Filter, p pagination.Params) (pagination.Page[Row], error) {
	where, args := "WHERE TRUE", []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		where += fmt.Sprintf(" AND "+cond, len(args))
	}
	if f.ActorID != "" {
		add("l.actor_user_id = $%d", f.ActorID)
	}
	if f.Action != "" {
		add("l.action = $%d", f.Action)
	}
	if f.TargetType != "" {
		add("l.target_type = $%d", f.TargetType)
	}
	if f.TargetID != "" {
		add("l.target_id = $%d", f.TargetID)
	}
	if f.From != nil {
		add("l.created_at >= $%d", *f.From)
	}
	if f.To != nil {
		add("l.created_at < $%d", *f.To)
	}
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[Row]{
		Select: `SELECT l.id, l.actor_user_id::text, u.name, u.email, l.action, l.target_type, l.target_id,
		                l.before_state, l.after_state, l.created_at
		           FROM platform_audit_logs l JOIN users u ON u.id = l.actor_user_id ` + where,
		Args:    args,
		TimeCol: "l.created_at",
		IDCol:   "l.id",
		IDCast:  "bigint",
		Scan: func(rows pgx.Rows) (Row, error) {
			var x Row
			err := rows.Scan(&x.ID, &x.ActorID, &x.ActorName, &x.ActorEmail, &x.Action, &x.TargetType,
				&x.TargetID, &x.Before, &x.After, &x.CreatedAt)
			return x, err
		},
		Key: func(x Row) (time.Time, string) { return x.CreatedAt, strconv.FormatInt(x.ID, 10) },
	})
	if err != nil {
		return page, fmt.Errorf("platformaudit: list: %w", err)
	}
	return page, nil
}

// Actions returns the distinct action names, for the viewer's filter dropdown.
func (r *Repo) Actions(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT DISTINCT action FROM platform_audit_logs ORDER BY action`)
	if err != nil {
		return nil, fmt.Errorf("platformaudit: actions: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("platformaudit: scan actions: %w", err)
	}
	if out == nil {
		out = []string{}
	}
	return out, nil
}
