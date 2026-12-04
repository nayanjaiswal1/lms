package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	kitdb "github.com/nayanjaiswal1/kit/db"

	"github.com/mindforge/backend/internal/metrics"
)

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return kitdb.Connect(ctx, databaseURL, kitdb.WithTracer(metrics.App.Tracer()), kitdb.OnPool(metrics.App.RegisterPool))
}
