package testdb

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	migrate "github.com/mindforge/backend/db"
	dbconn "github.com/mindforge/backend/internal/db"
)

const postgresImage = "postgres:16-alpine"

const containerName = "mindforge-testdb"

const windowsDockerHost = "npipe:////./pipe/docker_engine"

const (
	buildDBName     = "testdb_template_build"
	templateLockKey = 7412903551
)

const testdbURLEnv = "TESTDB_URL"

func init() {
	if _, set := os.LookupEnv("TESTCONTAINERS_RYUK_DISABLED"); !set {
		_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}

	if _, set := os.LookupEnv("DOCKER_HOST"); !set && runtime.GOOS == "windows" {
		_ = os.Setenv("DOCKER_HOST", windowsDockerHost)
	}
}

var (
	setupOnce sync.Once
	setupErr  error

	maintenanceDSN string

	templateName = "testdb_template_" + migrate.MigrationsHash()[:12]

	dbSeq atomic.Int64
)

func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	setupOnce.Do(func() { setupErr = setup(ctx) })
	if setupErr != nil {
		t.Fatalf("testdb: setup: %v", setupErr)
	}

	dbName := fmt.Sprintf("test_%d_%d", os.Getpid(), dbSeq.Add(1))

	maintConn, err := pgx.Connect(ctx, maintenanceDSN)
	if err != nil {
		t.Fatalf("testdb: connect to maintenance db: %v", err)
	}
	defer maintConn.Close(ctx)

	createSQL := fmt.Sprintf(`CREATE DATABASE %s TEMPLATE %s`,
		pgx.Identifier{dbName}.Sanitize(), pgx.Identifier{templateName}.Sanitize())
	if _, err := maintConn.Exec(ctx, createSQL); err != nil {
		t.Fatalf("testdb: create database %s: %v", dbName, err)
	}

	dsn, err := withDatabase(maintenanceDSN, dbName)
	if err != nil {
		t.Fatalf("testdb: build dsn for %s: %v", dbName, err)
	}

	pool, err := dbconn.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("testdb: connect to %s: %v", dbName, err)
	}

	t.Cleanup(func() {
		pool.Close()

		dropCtx := context.Background()
		conn, err := pgx.Connect(dropCtx, maintenanceDSN)
		if err != nil {
			t.Errorf("testdb: connect to maintenance db to drop %s: %v", dbName, err)
			return
		}
		defer conn.Close(dropCtx)

		dropSQL := fmt.Sprintf(`DROP DATABASE IF EXISTS %s WITH (FORCE)`, pgx.Identifier{dbName}.Sanitize())
		if _, err := conn.Exec(dropCtx, dropSQL); err != nil {
			t.Errorf("testdb: drop database %s: %v", dbName, err)
		}
	})

	return pool
}

func setup(ctx context.Context) error {
	if testdbURL := os.Getenv(testdbURLEnv); testdbURL != "" {
		if err := checkTestDBURL(testdbURL); err != nil {
			return err
		}
		maintenanceDSN = testdbURL
	} else {
		c, err := tcpostgres.Run(ctx, postgresImage,
			testcontainers.WithReuseByName(containerName),
			tcpostgres.BasicWaitStrategies(),
			testcontainers.WithTmpfs(map[string]string{"/var/lib/postgresql/data": ""}),
			testcontainers.WithCmd("postgres",
				"-c", "fsync=off",
				"-c", "full_page_writes=off",
				"-c", "synchronous_commit=off",
				"-c", "max_connections=500",
			),
		)
		if err != nil {
			return fmt.Errorf("start postgres container: %w", err)
		}
		dsn, err := c.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			return fmt.Errorf("get container connection string: %w", err)
		}
		maintenanceDSN = dsn
	}

	return ensureTemplate(ctx)
}

func ensureTemplate(ctx context.Context) error {
	maintConn, err := pgx.Connect(ctx, maintenanceDSN)
	if err != nil {
		return fmt.Errorf("connect to maintenance db: %w", err)
	}
	defer maintConn.Close(ctx)

	if _, err := maintConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, templateLockKey); err != nil {
		return fmt.Errorf("acquire template lock: %w", err)
	}

	defer func() { _, _ = maintConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, templateLockKey) }()

	var exists bool
	if err := maintConn.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, templateName,
	).Scan(&exists); err != nil {
		return fmt.Errorf("check template database: %w", err)
	}
	if exists {
		return nil
	}

	build := pgx.Identifier{buildDBName}.Sanitize()
	if _, err := maintConn.Exec(ctx, `DROP DATABASE IF EXISTS `+build+` WITH (FORCE)`); err != nil {
		return fmt.Errorf("drop stale build database: %w", err)
	}
	if _, err := maintConn.Exec(ctx, `CREATE DATABASE `+build); err != nil {
		return fmt.Errorf("create build database: %w", err)
	}

	buildDSN, err := withDatabase(maintenanceDSN, buildDBName)
	if err != nil {
		return fmt.Errorf("build template dsn: %w", err)
	}
	pool, err := dbconn.Connect(ctx, buildDSN)
	if err != nil {
		return fmt.Errorf("connect to build database: %w", err)
	}
	err = migrate.RunMigrations(ctx, pool)

	pool.Close()
	if err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	if _, err := maintConn.Exec(ctx, `ALTER DATABASE `+build+` RENAME TO `+pgx.Identifier{templateName}.Sanitize()); err != nil {
		return fmt.Errorf("publish template database: %w", err)
	}
	return nil
}

func withDatabase(dsn, name string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("parse dsn: %w", err)
	}
	u.Path = "/" + name
	return u.String(), nil
}

var localTestHosts = map[string]bool{
	"localhost": true, "127.0.0.1": true, "::1": true, "host.docker.internal": true,
}

func checkTestDBURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%s is not a valid URL: %w", testdbURLEnv, err)
	}
	if !localTestHosts[u.Hostname()] {
		return fmt.Errorf("%s host %q is not local; refusing to run destructive tests against it", testdbURLEnv, u.Hostname())
	}
	if app, err := url.Parse(os.Getenv("DATABASE_URL")); err == nil && app.Hostname() == u.Hostname() && u.Port() == app.Port() && u.Path == app.Path {
		return fmt.Errorf("%s points at the same database as DATABASE_URL", testdbURLEnv)
	}
	return nil
}
