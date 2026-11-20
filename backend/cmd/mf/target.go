package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/contentrelease"
	idb "github.com/mindforge/backend/internal/db"
	"github.com/mindforge/backend/internal/storage"
)

// target is the database and blob storage a DB-touching subcommand works on.
type target struct {
	ctx  context.Context
	pool *pgxpool.Pool
	svc  *contentrelease.Service
}

func (t *target) close() { t.pool.Close() }

// openTarget connects to DATABASE_URL and the MINIO_* blob storage and prints
// them before any write, so a wrong environment is caught here. write (the
// command will upload blobs) ensures the bucket; confirmed says --yes or a
// rehearsal was given: without it openTarget refuses, after printing the target.
func openTarget(write, confirmed bool) (*target, error) {
	_ = godotenv.Load()
	cfg := config.LoadMinioOnly()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := idb.Connect(ctx, dbURL)
	if err != nil {
		return nil, err
	}
	fmt.Printf("target database: %s\ntarget storage:  %s bucket %s\n", describeDB(dbURL), cfg.MinioEndpoint, cfg.MinioPrivateBucket)
	if !confirmed {
		pool.Close()
		return nil, errors.New("refusing to write without --yes (use --dry-run to rehearse)")
	}
	store, err := storage.NewPrivateMinioClient(cfg)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("blob storage: %w", err)
	}
	if write {
		if err := store.EnsureBucket(ctx); err != nil {
			pool.Close()
			return nil, fmt.Errorf("blob storage: %w", err)
		}
	}
	return &target{ctx: ctx, pool: pool, svc: contentrelease.New(pool, store)}, nil
}

// describeDB names a Postgres URL's host and database, never its credentials.
func describeDB(dbURL string) string {
	u, err := url.Parse(dbURL)
	if err != nil || u.Host == "" {
		return "(unparseable DATABASE_URL)"
	}
	return fmt.Sprintf("host %s db %s", u.Host, u.Path[min(1, len(u.Path)):])
}
