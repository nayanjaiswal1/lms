---
kind: lesson
stable_key: interview-prep-45/note-besys-multitenant-operations
course: interview-prep-45
section: backend-systems
section_title: Caching, Queues & Distributed Systems
section_position: 10
section_group: Backend
title: 'Notes: Running a Multi-Tenant Backend: RLS Pitfalls, Noisy Neighbors, Migrations'
position: 101
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day31-multitenant-saas.md
---

Design a Multi-tenant SaaS Architecture covers the Pool, Bridge and Silo models, resolving the tenant from the request, a basic Row-Level Security (RLS) policy and per-tenant RBAC. The recall sheet "Notes: Redis, Messaging and Multi-Tenant Recall Sheet" lists the same ideas in short form. This note picks up where they stop. It covers the RLS details that quietly defeat isolation in production, a layered answer to the noisy-neighbor question, keeping tenant context inside background jobs, running migrations across thousands of schemas, moving one tenant to dedicated infrastructure, and provisioning tenants idempotently.

## RLS pitfalls that silently turn isolation off

The policy from the design lesson is a good start. Four details decide whether it actually protects you.

**1. Table owners and superusers bypass RLS.** If the app connects as the role that owns the tables (common with a Django or Alembic setup), the policies never apply. Fix both sides:

```sql
ALTER TABLE resources ENABLE ROW LEVEL SECURITY;
ALTER TABLE resources FORCE ROW LEVEL SECURITY;   -- apply policies to the owner too

-- Better: run the app as a separate, non-owner role without BYPASSRLS;
-- only the migration role owns the tables.
CREATE ROLE app_user LOGIN NOBYPASSRLS;
GRANT SELECT, INSERT, UPDATE, DELETE ON resources TO app_user;
```

**2. A plain `SET` leaks through connection pools.** `SET app.tenant_id = '123'` lasts for the whole *connection*. A pooled connection, whether from the app's own pool or from PgBouncer in transaction mode, is handed to the next request with tenant 123 still set. Scope the setting to the transaction instead:

```sql
BEGIN;
SELECT set_config('app.tenant_id', '123', true);   -- true = local to this transaction (same as SET LOCAL)
-- ... the request's queries ...
COMMIT;                                            -- setting disappears with the transaction
```

So run every request inside a transaction that sets the tenant first.

**3. Fail closed when the tenant is missing.** Write the policy with `current_setting('app.tenant_id', true)`. The second argument means "missing is OK" and returns NULL. `tenant_id = NULL` is never true, so a code path that forgot to set the tenant sees zero rows instead of raising an error you might catch and ignore.

**4. Guard writes as well as reads.** `USING` filters the rows you can see and touch. `WITH CHECK` validates the rows you write. A policy with only `USING` reuses it as the check, but being explicit makes the intent clear in review:

```sql
CREATE POLICY tenant_isolation ON resources
  USING      (tenant_id = current_setting('app.tenant_id', true)::bigint)
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true)::bigint);
```

Also make `tenant_id` the leading column of the indexes the policy relies on. Otherwise the RLS predicate turns every query into a wider scan.

## Noisy neighbors: a layered answer

One tenant's export makes everyone else slow. No single mechanism solves this. Name the layers:

| Layer | Mechanism |
|---|---|
| Edge | Per-tenant rate limits keyed by `tenant_id`, sized by plan |
| Database time | `statement_timeout` per plan tier, e.g. `ALTER ROLE app_starter SET statement_timeout = '10s'`, or `SET LOCAL statement_timeout` per request |
| Database connections | A cap on concurrent connections or in-flight queries per tenant (a semaphore in the app, or separate pools for large tenants) |
| Background work | Separate Celery queues and worker pools (`realtime` vs `heavy`, or per tier), so one tenant's bulk job cannot block everyone's quick tasks |
| Reads | Send reports and exports to a read replica |
| Visibility | Per-tenant query counts and latency; alert when one tenant uses more than X% of database time |
| Escalation | Move a persistent heavy tenant to a dedicated schema or database, usually as a paid tier |

One trap with the visibility layer: putting `tenant_id` as a Prometheus label is fine for hundreds of tenants. With tens of thousands it causes a cardinality explosion. At that scale, keep per-tenant detail in logs or traces and export metrics only for the top-N tenants.

To find who is hurting the database *right now*, tag each connection: `SET LOCAL application_name = 'tenant:123'`, or add a SQL comment that carries the tenant ID. Then `pg_stat_activity` shows the tenant next to each running query. `pg_stat_statements` ignores comments when it groups queries, so use it for query shapes and use activity snapshots or logs for tenant attribution.

## Tenant context in background jobs

A Celery worker processes tasks from every tenant one after another. If a task depends on some ambient "current tenant", it either crashes or, worse, runs against the previous task's tenant. Pass the tenant explicitly and set the context in one place:

```python
from contextvars import ContextVar
from celery import Celery, Task

app = Celery("app")
current_tenant: ContextVar[int | None] = ContextVar("current_tenant", default=None)

class TenantTask(Task):
    def __call__(self, *args, **kwargs):
        tenant_id = kwargs.pop("tenant_id")          # required: a missing tenant raises KeyError
        token = current_tenant.set(tenant_id)
        try:
            return super().__call__(*args, **kwargs)
        finally:
            current_tenant.reset(token)              # the next task on this worker starts clean

@app.task(base=TenantTask)
def build_report(report_id: int) -> None:
    ...  # DB session setup reads current_tenant and runs set_config(..., true)

build_report.delay(42, tenant_id=123)
```

Apply the same rule everywhere tenant data lives: Redis keys get a tenant prefix (`t:123:config`), and S3 objects sit under `tenants/123/...` so IAM policies can be scoped to a prefix.

## Migrations across many schemas or databases

With one shared schema, a migration runs once. With a schema or database per tenant, one migration becomes N migrations, and some of them will fail.

- **Run a canary first:** an internal tenant, then a small batch, then everyone else.
- **Limit concurrency.** Running 10,000 schema migrations in parallel overwhelms the database. Use a worker pool of N.
- **Record status per tenant** in a table such as `(tenant_id, migration, status, error)`, so a rerun skips finished tenants and you can retry only the failures.
- **Set `lock_timeout`** so a migration blocked behind a long tenant query fails fast and gets retried, instead of queueing every other query on that table behind its lock.
- **Keep the app compatible with both versions** (expand, migrate, contract, from the Migrations and Schema Changes lesson). For a while, some tenants run the new schema and some the old one.

In Django, `django-tenants` provides `migrate_schemas`, which includes a parallel executor. With raw Alembic, a loop that sets `search_path` for each tenant does the same job.

## Moving one tenant from the shared pool to a dedicated schema

Add a `tenancy_model` column (`shared` or `isolated`) to `tenants`. Every database session looks it up, from a cached value, to decide where to route. Then, for each tenant:

1. Create the target schema or database and run migrations on it.
2. Bulk-copy the tenant's rows.
3. **Handle writes that happen during the copy.** A plain copy-then-flip loses them. Either freeze that one tenant's writes for the final delta copy (seconds of read-only mode for one tenant), or stream changes with logical replication or change data capture until the target catches up.
4. Verify row counts and checksums for each table.
5. Flip `tenancy_model` and invalidate the cached routing value.
6. Keep the old rows for a rollback window, then delete them.

Because you move one tenant at a time, the blast radius is small and rolling back means flipping the flag back.

## Idempotent tenant onboarding

Signup is a short transaction plus an async provisioning job. The job will be retried, so every step must be safe to run twice:

```text
status: pending -> provisioning -> active   (or -> failed, with the error stored)

CREATE SCHEMA IF NOT EXISTS tenant_123;
run migrations                         -- already idempotent
seed defaults with INSERT ... ON CONFLICT DO NOTHING
create billing customer with an idempotency key derived from tenant_id
send welcome email only if welcome_sent_at IS NULL, then set it
mark active
```

## Interview Q&A

<details>
<summary>"One tenant says their dashboard is slow only on Monday mornings. How do you debug it?"</summary>

Check whether other tenants are also slow in that window. If they are, it is platform-wide contention. Look at `pg_stat_activity` snapshots, tagged by tenant, to see who is running heavy queries at that time. Often it is another tenant's scheduled bulk job. If only this tenant is slow, look at their own pattern: a Monday cron or import, or a query plan that degrades for their data volume. Fixes, matching the cause: throttle or move the noisy tenant, send their dashboard to a replica, add the missing index, or precompute the dashboard.
</details>

<details>
<summary>"Why not make tenant_id the first column of every primary key?"</summary>

You can, and some systems do it to colocate a tenant's rows. But it makes every foreign key composite and complicates ORMs. The common middle ground: a surrogate primary key (bigint or UUID), `tenant_id` as the leading column of the secondary indexes, uniqueness scoped as `UNIQUE (tenant_id, natural_key)`, and RLS for enforcement.
</details>

```knowledge-check
{ "questions": [
    { "id": "ip45-besys-tenant-q1", "type": "mcq", "prompt": "RLS is enabled with a correct policy, yet the app can read every tenant's rows. What is the most likely cause?",
      "options": [
        {"id":"a","text":"The app connects as the table owner (or a BYPASSRLS role), and FORCE ROW LEVEL SECURITY is not set"},
        {"id":"b","text":"RLS only works on tables with fewer than one million rows"},
        {"id":"c","text":"The tenant_id column is not indexed"},
        {"id":"d","text":"RLS requires schema-per-tenant"}],
      "correct": "a",
      "explanation": "Owners and superusers bypass RLS by default. Run the app as a separate non-owner role, and add FORCE ROW LEVEL SECURITY." },
    { "id": "ip45-besys-tenant-q2", "type": "mcq", "prompt": "Why use set_config('app.tenant_id', id, true) (or SET LOCAL) instead of a plain SET?",
      "options": [
        {"id":"a","text":"A plain SET lives for the whole pooled connection and leaks into the next request; the local form ends with the transaction"},
        {"id":"b","text":"Plain SET is not supported for custom settings"},
        {"id":"c","text":"SET LOCAL is faster to parse"},
        {"id":"d","text":"There is no difference"}],
      "correct": "a",
      "explanation": "Connection pools reuse connections across requests, so tenant context must be scoped to the transaction." },
    { "id": "ip45-besys-tenant-q3", "type": "mcq", "prompt": "You copy a tenant's rows to a new dedicated schema and then flip the routing flag. What can go wrong if you do nothing else?",
      "options": [
        {"id":"a","text":"Writes made during the copy are lost unless you freeze that tenant's writes for a final delta or stream changes until cutover"},
        {"id":"b","text":"Nothing; copy-then-flip is always safe"},
        {"id":"c","text":"Every other tenant goes down during the copy"},
        {"id":"d","text":"The new schema cannot have indexes"}],
      "correct": "a",
      "explanation": "A live migration has to account for writes that happen during the copy: a short write freeze for that tenant, or change data capture." }
] }
```

## Key takeaways

- RLS only protects you if the app runs as a non-owner role (or with `FORCE`), the tenant is set per transaction, missing context fails closed, and writes are checked with `WITH CHECK`.
- Noisy neighbors need several layers: rate limits, statement timeouts, connection caps, queue isolation, replicas, per-tenant visibility, and dedicated tiers.
- Background tasks take `tenant_id` explicitly and reset their context afterward. Redis keys and S3 prefixes carry the tenant too.
- Schema-per-tenant migrations need a canary, a concurrency limit, per-tenant status and `lock_timeout`.
- Moving one tenant is a live migration: copy, handle the delta, verify, flip a flag, and keep a rollback window.
