# Database scaling

When to add PgBouncer, then a read replica, and how to size the pool and find slow queries. Sharding is out of
scope: one Postgres is enough far past the thresholds below.

## Pool settings

Every process that talks to Postgres (`cmd/server`, `cmd/labproxy`, and `mf` when it runs) opens its own pool
through kit's `db.Connect`. Pool settings ride on `DATABASE_URL` as pgx query parameters, so they come from the
environment (the Secret on k3s, `.env` elsewhere) with no extra variables:

| Parameter | Default when absent | Meaning |
|---|---|---|
| `pool_max_conns` | 25 | Most connections one process holds |
| `pool_min_conns` | 2 | Connections kept open while idle |
| `pool_max_conn_lifetime` | `1h` | A connection is replaced after this |
| `pool_max_conn_idle_time` | `30m` | An idle connection above the minimum is closed after this |
| `statement_timeout` | `60000` (ms) | A query running longer is cancelled |

Example: `postgres://u:p@db:5432/mindforge?sslmode=disable&pool_max_conns=15&pool_max_conn_lifetime=30m`.

`pool_max_conns` is the one that matters. Kit honored it from the start. The other three are honored from the kit
release with nayanjaiswal1/kit#13. Before that release they are fixed at the defaults.

Budget rule: the sum over every process of `pool_max_conns × replicas` must stay under Postgres
`max_connections` (100 by default) minus about 10 for superuser and maintenance sessions. On the ideapad today
that is backend 1 × 25 + labproxy 1 × 25 = 50 of 90.

The pool's own metrics are on `/metrics` (registered by `metrics.App.RegisterPool`). Watch acquire wait time and
acquired versus max connections.

## When to add PgBouncer

Add PgBouncer, in transaction pooling mode, in front of Postgres when either of these holds for a week:

- the connection budget above no longer fits, because backend replicas (HPA) times `pool_max_conns` passes
  `max_connections - 10`; or
- pool acquire wait p95 is above 50 ms while Postgres CPU is below 60% (requests are waiting for a
  connection, not for the database).

pgx with PgBouncer in transaction mode needs `default_query_exec_mode=cache_describe` (or `exec`) on the URL,
because prepared statements do not survive across pooled server connections. Advisory locks taken at session
level (the migration runner) must keep a direct connection: run migrations against Postgres, not PgBouncer.
Transaction mode also breaks [tenant row security](tenant-row-security.md), which keeps the organization on the
connection: disable those policies, or set the value per transaction, before adding PgBouncer.

## When to add a read replica

Add a streaming replica only after PgBouncer, and only when reads (not connections) are the limit:

- primary CPU above 70% at peak for a week, and
- `pg_stat_statements` shows that most of the total time is in read-only queries (analytics, leaderboards,
  catalog listings) that tolerate a few seconds of staleness.

Route only those reads to the replica, through a second pool. Never route a read that follows a write in the
same request. Once a replica exists, export its replication lag and alert when it is above 30 s:
`SELECT EXTRACT(EPOCH FROM now() - pg_last_xact_replay_timestamp())` on the replica, or
`pg_stat_replication.replay_lag` on the primary (postgres_exporter exposes both).

## Slow queries

The in-cluster Postgres (chart `postgres.args`) and `docker-compose.prod.yml` start the server with:

- `shared_preload_libraries=pg_stat_statements`, `pg_stat_statements.track=top`;
- `log_min_duration_statement=500`, so any statement slower than 500 ms is written to the Postgres log
  (with its duration) and reaches log aggregation with the rest of the pod logs.

Migration `093_pg_stat_statements` creates the extension when the role is a superuser, as it is for the
in-cluster database. On a managed database without superuser rights, enable it from the provider's console.
The server flags take effect on the next Postgres restart, and a deploy rolls the pod when the chart
changes.

Top queries by total time:

```sql
SELECT round(total_exec_time) AS total_ms, calls, round(mean_exec_time, 1) AS mean_ms, left(query, 120)
FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT 20;
```

`SELECT pg_stat_statements_reset();` starts a fresh measurement window, for example after a fix ships.

## When to add app replicas

Decision (Dec 2026): one replica of each app on the single k3s node, scaled by these triggers and not in advance.
Shared state already lives in Postgres and Redis, so a second replica needs no code change.

| Part | Add a replica when | Limit |
|---|---|---|
| Backend | p95 latency (`HighP95Latency`) fires for a day while pod CPU is above 70%, or a restart must cause no downtime | replicas x `pool_max_conns` + 10 must stay below `max_connections` |
| Frontend | pod CPU above 0.7 of a core at peak for a week (one Node process renders on about one core, so it never gets near its 2-core limit) | memory on the node; set `replicas.frontend: 2` in `values-ideapad.yaml` |
| Job workers | `JobQueueStalled` fires with no failing handler | raise worker concurrency before adding a backend replica |
| Node | requested memory above 80% of the node with every limit already measured | add a second k3s node, then turn on `autoscaling` in the chart |
