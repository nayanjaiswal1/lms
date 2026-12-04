package servable

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var ErrNotServable = errors.New("servable: course has no verified active release")

type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func Resolve(ctx context.Context, q Querier, courseID string) (*string, error) {
	var bundle bool
	var rid *string
	var status string
	err := q.QueryRow(ctx, `SELECT c.source = 'bundle', c.active_release_id::text, COALESCE(r.status, '')
		FROM courses c LEFT JOIN content_releases r ON r.id = c.active_release_id
		WHERE c.id = $1`, courseID).Scan(&bundle, &rid, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("servable.Resolve: %w", err)
	}
	if !bundle {
		return nil, nil
	}
	if rid == nil || status != "verified" {
		return nil, ErrNotServable
	}
	return rid, nil
}

func IsTenant(ctx context.Context, q Querier, releaseID string) (bool, error) {
	var tenant bool
	if err := q.QueryRow(ctx, `SELECT COALESCE(manifest->>'id_namespace', '') <> '' FROM content_releases WHERE id = $1`, releaseID).Scan(&tenant); err != nil {
		return false, fmt.Errorf("servable.IsTenant: %w", err)
	}
	return tenant, nil
}

const (
	WhereSQL     = `(sc.source <> 'bundle' OR sr.status = 'verified')`
	ReleaseIDSQL = `CASE WHEN sc.source = 'bundle' THEN sc.active_release_id END`
)

func JoinSQL(courseExpr string) string {
	return `JOIN courses sc ON sc.id = ` + courseExpr + ` LEFT JOIN content_releases sr ON sr.id = sc.active_release_id`
}
