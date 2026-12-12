---
kind: lesson
stable_key: engineering-playbook/db-scaling/multi-tenancy-and-security
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 15: Multi-Tenancy and Security'
position: 15
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/15 - Multi-Tenancy and Security.md
---


# 15 · Multi-Tenancy and Security

> **Where we are:** ShopKart's seller platform hosts 40,000 sellers. Most are small shops; a few are huge brands that bring 30% of the traffic. Three new problems appear: a bug in one query could show **seller A's orders to seller B**; one big seller's Black-Friday reports slow down everybody; and an enterprise customer's security team sends a 200-question audit. This module covers how to host many customers in one system, and how to secure it.

---

## Part A — Three ways to host many tenants
A **tenant** is one customer organization (here, a seller). You can place their data in three ways:

**1. Shared schema (the "pool")** — everyone in the same tables, with a `tenant_id` column on every row.
- ✅ Cheapest and simplest: one schema, one migration, one set of servers. Scales to millions of small tenants. Shards naturally by tenant_id (module 13).
- ❌ Isolation depends on every query remembering `WHERE tenant_id = ?` — one missed filter is a data leak. Big tenants affect small ones (noisy neighbours). Restoring a single tenant's data is hard.

**2. Schema per tenant** — each tenant gets its own Postgres schema (namespace) with identical tables inside (e.g. django-tenants).
- ✅ Better logical isolation; per-tenant restore and customization are easier.
- ❌ Every migration runs N times. Tens of thousands of schemas means a huge system catalog, slow `pg_dump`, slower planning. Doesn't scale to very many tenants.

**3. Database per tenant (the "silo")** — each tenant has its own database (or server).
- ✅ Strongest isolation; per-tenant performance tuning, backups, encryption keys, and data residency (module 16); easy to move.
- ❌ Most expensive; per-database connection overhead; you need automation to migrate and monitor a fleet.

**What most real systems do: a hybrid.** The long tail of small tenants share a schema; large or regulated enterprise tenants get their own shard or database, selected through a tenant directory (module 13). You can say that in an interview and explain the trade-offs above.

---

## Part B — Row-Level Security: let the database enforce isolation
In the shared-schema model, the scariest bug is a forgotten tenant filter. **Row-Level Security (RLS)** makes Postgres add the filter itself, on every query, no matter what the app sends:
```sql
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders FORCE ROW LEVEL SECURITY;   -- applies even to the table owner

CREATE POLICY tenant_isolation ON orders
  USING (tenant_id = current_setting('app.tenant_id')::bigint);
```
At the start of each request's transaction, the app tells Postgres who the tenant is:
```sql
SET LOCAL app.tenant_id = '42';
```
Now `SELECT * FROM orders` returns only tenant 42's rows — even if a developer forgot the WHERE clause.

Details that matter:
- Use **`SET LOCAL`** (lasts only for the transaction), not `SET` — with pgBouncer in transaction mode (module 06), the next transaction may run on a different connection, and a session-level setting would leak to another tenant's request.
- The app's database role must **not** be a superuser or have `BYPASSRLS`.
- Index `tenant_id` (usually as the first column of composite indexes) — the policy adds it to every query.
- Write tests that try to read across tenants.

---

## Part C — The noisy neighbour
One big seller runs heavy exports during a sale; everybody's pages slow down. Handle it in layers:
1. **Identify it.** Tag queries and metrics with the tenant (application_name, logs, `pg_stat_statements` + app metrics per tenant).
2. **Contain it quickly.**
   - Per-tenant rate limits and concurrency limits at the API.
   - A `statement_timeout` for heavy endpoints.
   - Move their reports and exports to a read replica (module 08) or the warehouse (module 07).
   - Cache their heavy reads (module 06).
3. **Fix the queries** — big tenants often expose missing indexes or plans that only break at their data size.
4. **Isolate them** — move the tenant to its own shard or database (Part D).
5. **Make it a product decision** — an enterprise plan with dedicated resources.

---

## Part D — Moving one tenant to its own shard, live
This is resharding (module 13) for a single tenant:
1. Create the target database/shard with the same schema.
2. **Copy** the tenant's current rows (`WHERE tenant_id = 42`) to it.
3. **Stream** that tenant's ongoing changes: logical replication with a row filter (PG 15+: `CREATE PUBLICATION ... FOR TABLE orders WHERE (tenant_id = 42)`), or a CDC pipeline filtered by tenant (module 14).
4. **Verify** row counts and checksums per table.
5. Pause writes **for that tenant only** (a short maintenance flag), wait until the target has caught up.
6. **Flip the directory**: tenant 42 → new shard. Resume.
7. Later, delete their rows from the old shard in batches (module 12).

Prerequisites: routing through a tenant directory, and globally unique IDs (Snowflake/UUIDv7, module 13) so the moved rows don't collide with existing IDs on the target.

---

## Part E — Securing the database
The enterprise customer's security audit will ask about these. Each one is a layer; you want all of them.

**1. Encryption in transit** — all connections use TLS. In `pg_hba.conf` use `hostssl` lines; clients connect with `sslmode=verify-full` so they also verify the server's certificate (prevents man-in-the-middle).

**2. Encryption at rest** — disk/volume encryption (LUKS, or the cloud provider's KMS), and **encrypted backups** (pgBackRest supports it — backups are often the easiest data to steal). For very sensitive fields (card numbers, Aadhaar/PAN, API tokens), add column-level or application-level encryption so even a DB dump doesn't reveal them.

**3. Least privilege** — separate roles for separate jobs:
- a migration/owner role that can change the schema (used only by deploys),
- an app role that can only read/write its tables,
- a read-only role for analysts, pointed at replicas.
No application ever connects as a superuser. Remove default broad grants (`REVOKE ALL ON SCHEMA public FROM PUBLIC`).

**4. Network isolation** — the DB sits in a private network with no public port; `pg_hba.conf` only accepts known app subnets.

**5. Secrets management** — passwords come from a secret manager or environment, never from code or git; rotate them.

**6. Auditing** — `pgaudit` logs who read or changed sensitive tables; log connections and failed logins.

**7. SQL injection** — always use parameterized queries / the ORM; never build SQL by string concatenation. RLS (Part B) is a second line of defence for tenant data.

---

## Recap in plain words
- Shared schema is cheap but relies on filters; schema-per-tenant is in between; DB-per-tenant isolates best but costs most. Hybrid is common.
- RLS makes Postgres enforce tenant filters; use SET LOCAL with poolers.
- Noisy neighbours: identify, contain, fix queries, isolate, price.
- Moving a tenant live = copy + filtered streaming + short per-tenant pause + directory flip.
- Security is layered: TLS, encryption at rest and in backups, least-privilege roles, private network, managed secrets, auditing, parameterized SQL.

**Next:** ShopKart is expanding to the US. Indian and American users both expect fast pages and fast checkouts — but light takes time to cross the planet. → **16. Going Multi-Region**

---

## Interview questions
> [!question]- What are the trade-offs between the three multi-tenancy models?
> Shared schema: cheapest and most scalable, weakest isolation, noisy neighbours. Schema-per-tenant: better isolation, but per-tenant migrations and catalog bloat. DB-per-tenant: strongest isolation and flexibility at the highest cost. Hybrid is common. (Part A)

> [!question]- One big tenant is slowing down everyone else. What do you do?
> Identify it with per-tenant metrics, contain it (rate limits, timeouts, replicas, cache), fix its queries, then isolate it on its own shard. Consider an enterprise tier. (Part C)

> [!question]- How do you move one tenant to its own shard while it is live?
> Copy, then stream changes with row-filtered logical replication or CDC, verify, pause writes for that tenant only, flip the directory entry, and clean up the old shard later. (Part D)

## Self-check
- [ ] I can compare the three tenancy models in one line each.
- [ ] I can write an RLS policy and explain why SET LOCAL matters.
- [ ] I can give the five-layer noisy-neighbour answer.
- [ ] I can list six database security controls.
