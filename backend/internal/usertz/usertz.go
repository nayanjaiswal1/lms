// Package usertz resolves the timezone a user's dates should be cut in.
package usertz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Querier is satisfied by *pgxpool.Pool and pgx.Tx.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Location returns userID's saved user_profiles.timezone, or time.UTC when it
// is unset or not a valid IANA zone name.
func Location(ctx context.Context, q Querier, userID string) (*time.Location, error) {
	var name *string
	err := q.QueryRow(ctx, `SELECT timezone FROM user_profiles WHERE user_id = $1`, userID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (name == nil || *name == "")) {
		return time.UTC, nil
	}
	if err != nil {
		return nil, fmt.Errorf("usertz: load timezone: %w", err)
	}
	loc, err := time.LoadLocation(*name)
	if err != nil {
		return time.UTC, nil
	}
	return loc, nil
}

// Today returns the current date (YYYY-MM-DD) where userID is.
func Today(ctx context.Context, q Querier, userID string) (string, error) {
	loc, err := Location(ctx, q, userID)
	if err != nil {
		return "", err
	}
	return time.Now().In(loc).Format(time.DateOnly), nil
}
