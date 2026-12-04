package testdb

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/db/dbtest"

	migrate "github.com/mindforge/backend/db"
)

var template = &dbtest.Template{
	Container: "mindforge-testdb",
	Hash:      migrate.MigrationsHash(),
	LockKey:   7412903551,
	Migrate:   migrate.RunMigrations,
}

func New(t *testing.T) *pgxpool.Pool { return template.New(t) }
