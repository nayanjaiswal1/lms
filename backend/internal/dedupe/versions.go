package dedupe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	RefEntry      = "entry"
	RefTopicNotes = "topic_notes"
	RefPathItem   = "path_item"
	RefCategory   = "category"
)

const (
	SourceWeb    = "web"
	SourceMCP    = "mcp"
	SourceSystem = "system"
)

const editCoalesce = 10 * time.Minute

const maxVersions = 50

var ErrVersionNotFound = errors.New("dedupe: version not found")

type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type sourceKey struct{}

func WithSource(ctx context.Context, src string) context.Context {
	return context.WithValue(ctx, sourceKey{}, src)
}

func SourceOf(ctx context.Context) string {
	if s, ok := ctx.Value(sourceKey{}).(string); ok && s != "" {
		return s
	}
	return SourceWeb
}

func SaveEditVersion(ctx context.Context, db DB, userID, refType, refID string, snapshot any) error {
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("dedupe.SaveEditVersion: %w", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO knowledge_versions (user_id, ref_type, ref_id, action, snapshot, source)
		 SELECT $1, $2, $3, 'edit', $4::jsonb, $5
		  WHERE NOT EXISTS (SELECT 1 FROM knowledge_versions
		                     WHERE user_id = $1 AND ref_type = $2 AND ref_id = $3 AND action = 'edit'
		                       AND source = $5 AND created_at > now() - $6::interval)`,
		userID, refType, refID, raw, SourceOf(ctx), fmt.Sprintf("%d seconds", int(editCoalesce.Seconds()))); err != nil {
		return fmt.Errorf("dedupe.SaveEditVersion: %w", err)
	}
	return nil
}

func SaveVersion(ctx context.Context, db DB, userID, refType, refID, action string, batch *string, snapshot any) error {
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("dedupe.SaveVersion: %w", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO knowledge_versions (user_id, ref_type, ref_id, action, batch_id, snapshot, source)
		 VALUES ($1, $2, $3, $4, $5::uuid, $6::jsonb, $7)`,
		userID, refType, refID, action, batch, raw, SourceOf(ctx)); err != nil {
		return fmt.Errorf("dedupe.SaveVersion: %w", err)
	}
	return nil
}

type Version struct {
	ID        string          `json:"id"`
	Action    string          `json:"action"`
	Source    string          `json:"source"`
	CreatedAt time.Time       `json:"created_at"`
	Snapshot  json.RawMessage `json:"snapshot"`
}

func ListVersions(ctx context.Context, db DB, userID, refType, refID string) ([]Version, error) {
	rows, err := db.Query(ctx,
		`SELECT id::text, action, source, created_at, snapshot FROM knowledge_versions
		  WHERE user_id = $1 AND ref_type = $2 AND ref_id = $3 AND action IN ('edit', 'restore')
		  ORDER BY created_at DESC LIMIT $4`, userID, refType, refID, maxVersions)
	if err != nil {
		return nil, fmt.Errorf("dedupe.ListVersions: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Version, error) {
		var v Version
		err := r.Scan(&v.ID, &v.Action, &v.Source, &v.CreatedAt, &v.Snapshot)
		return v, err
	})
	if err != nil {
		return nil, fmt.Errorf("dedupe.ListVersions: %w", err)
	}
	return out, nil
}

func GetVersion(ctx context.Context, db DB, userID, refType, refID, id string) (Version, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Version{}, ErrVersionNotFound
	}
	var v Version
	err := db.QueryRow(ctx,
		`SELECT id::text, action, source, created_at, snapshot FROM knowledge_versions
		  WHERE id = $1::uuid AND user_id = $2 AND ref_type = $3 AND ref_id = $4`, id, userID, refType, refID).
		Scan(&v.ID, &v.Action, &v.Source, &v.CreatedAt, &v.Snapshot)
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrVersionNotFound
	}
	if err != nil {
		return Version{}, fmt.Errorf("dedupe.GetVersion: %w", err)
	}
	return v, nil
}
