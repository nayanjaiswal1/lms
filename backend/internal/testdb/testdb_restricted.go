package testdb

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/tenant"
)

const envRestricted = "TESTDB_RESTRICTED"

func NewRestricted(t *testing.T) (owner, app *pgxpool.Pool) {
	t.Helper()
	owner = template.New(t)
	return owner, restrict(t, owner)
}

func restrict(t *testing.T, owner *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	name := "app_" + owner.Config().ConnConfig.Database
	role := pgx.Identifier{name}.Sanitize()
	if _, err := owner.Exec(ctx, `CREATE ROLE `+role+` NOLOGIN NOSUPERUSER NOBYPASSRLS;
		REVOKE CREATE ON SCHEMA public FROM PUBLIC;
		GRANT USAGE ON SCHEMA public TO `+role+`;
		GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO `+role+`;
		GRANT USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA public TO `+role+`;
		REVOKE INSERT, UPDATE, DELETE ON schema_migrations FROM `+role+`;
		GRANT pg_read_all_stats TO `+role); err != nil {
		t.Fatalf("testdb: create restricted role: %v", err)
	}
	cfg := owner.Config()
	cfg.ConnConfig.RuntimeParams["role"] = name
	cfg.PrepareConn = tenant.BindConn
	app, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("testdb: restricted pool: %v", err)
	}
	t.Cleanup(func() {
		app.Close()
		if _, err := owner.Exec(ctx, `DROP OWNED BY `+role+`; DROP ROLE `+role); err != nil {
			t.Errorf("testdb: drop restricted role: %v", err)
		}
	})
	return app
}
