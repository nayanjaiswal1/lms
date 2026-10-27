package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/metrics"
)

// Connect creates and returns a validated pgxpool using the given databaseURL.
// Applies production-safe connection pool limits.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("db: parse config: %w", err)
	}

	cfg.MaxConns = 25
	cfg.MinConns = 2
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.ConnConfig.Tracer = metrics.DBTracer{}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: create pool: %w", err)
	}
	metrics.RegisterPool(pool)

	if err := pingUntilReady(ctx, pool.Ping, startupPingInterval, startupPingTimeout); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: ping: %w", err)
	}

	return pool, nil
}

// A freshly started pod can fail to resolve the database host for a few seconds
// (cluster DNS not ready yet) and a redeploy briefly takes the database away, so
// startup waits instead of exiting and crash-looping.
const (
	startupPingInterval = 2 * time.Second
	startupPingTimeout  = 60 * time.Second
)

// pingUntilReady retries ping every interval until it succeeds, ctx ends or timeout passes; returns the last error.
func pingUntilReady(ctx context.Context, ping func(context.Context) error, interval, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		err := ping(ctx)
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(interval):
		}
	}
}

// Ping verifies the pool can reach the database.
func Ping(ctx context.Context, pool *pgxpool.Pool) error {
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("db: ping: %w", err)
	}
	return nil
}
