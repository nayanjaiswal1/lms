// Package servable answers one question for every path that starts new
// learner activity on a course (enrolling, starting a lab session): is the
// course's content currently servable? It depends only on pgx so the courses
// and labs packages can import it without a cycle through the verify runtime.
package servable

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ErrNotServable is returned for a bundle course that has no verified active
// release (never activated, or its release was yanked with no replacement).
// Running sessions and existing enrollments are not affected: only entry
// points call Resolve.
var ErrNotServable = errors.New("servable: course has no verified active release")

// Querier is satisfied by *pgxpool.Pool and pgx.Tx.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Resolve returns the release a new enrollment or lab session must be pinned
// to: the course's active release for a bundle course (ErrNotServable when it
// is missing or not verified), nil for legacy courses and unknown ids.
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

// IsTenant reports whether releaseID is a tenant (org-namespaced) release, as
// opposed to a first-party one.
func IsTenant(ctx context.Context, q Querier, releaseID string) (bool, error) {
	var tenant bool
	if err := q.QueryRow(ctx, `SELECT COALESCE(manifest->>'id_namespace', '') <> '' FROM content_releases WHERE id = $1`, releaseID).Scan(&tenant); err != nil {
		return false, fmt.Errorf("servable.IsTenant: %w", err)
	}
	return tenant, nil
}

// Set-based enrollment inserts (group assignment, bundles) cannot call Resolve
// per course, so they embed Resolve's rule as SQL: JoinSQL(courseExpr) adds the
// course and its active release as sc/sr, WhereSQL keeps only servable courses
// (legacy, or bundle with a verified active release) and ReleaseIDSQL is the
// release_id to store (NULL for legacy courses).
const (
	WhereSQL     = `(sc.source <> 'bundle' OR sr.status = 'verified')`
	ReleaseIDSQL = `CASE WHEN sc.source = 'bundle' THEN sc.active_release_id END`
)

// JoinSQL is the FROM-clause fragment for WhereSQL / ReleaseIDSQL.
func JoinSQL(courseExpr string) string {
	return `JOIN courses sc ON sc.id = ` + courseExpr + ` LEFT JOIN content_releases sr ON sr.id = sc.active_release_id`
}
