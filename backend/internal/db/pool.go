package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	kitdb "github.com/nayanjaiswal1/kit/db"

	"github.com/mindforge/backend/internal/metrics"
	"github.com/mindforge/backend/internal/tenant"
)

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	ready, err := kitdb.Connect(ctx, databaseURL, kitdb.WithTracer(metrics.App.Tracer()))
	if err != nil {
		return nil, err
	}
	cfg := ready.Config()
	ready.Close()
	cfg.PrepareConn = tenant.BindConn
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: create pool: %w", err)
	}
	metrics.App.RegisterPool(pool)
	return pool, nil
}
