package usertz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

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

func Today(ctx context.Context, q Querier, userID string) (string, error) {
	loc, err := Location(ctx, q, userID)
	if err != nil {
		return "", err
	}
	return time.Now().In(loc).Format(time.DateOnly), nil
}
