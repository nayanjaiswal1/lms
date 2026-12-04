package db

import (
	"context"
	"embed"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	kitdb "github.com/nayanjaiswal1/kit/db"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

var migrations, _ = fs.Sub(migrationFS, "migrations")

const migrationLockID int64 = 0x4D464D4947524154

func MigrationsHash() string { return kitdb.Hash(migrations) }

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	return kitdb.Migrate(ctx, pool, kitdb.MigrateConfig{FS: migrations, Table: "schema_migrations", LockID: migrationLockID})
}
