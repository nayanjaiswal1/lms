---
kind: lesson
stable_key: engineering-playbook/db-scaling/connections-and-caching
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 6: Connections and Caching'
position: 6
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/06 - Connections and Caching.md
---


# 06 · Connections and Caching

> **Where we are:** ShopKart's queries are efficient now. For Diwali, we scale the web tier from 10 to 200 app servers. Within minutes the DB starts refusing connections: `FATAL: sorry, too many clients already`. The database isn't busy computing — it's drowning in *connections*. After fixing that, we'll stop sending the most repeated reads to the database at all (caching), and finally protect it from write floods.

---

## Part A — Why Postgres connections are expensive
Postgres gives **each connection its own operating-system process**. When a client connects, the main Postgres process forks a new backend process for it.
- Each process uses several MB of RAM, plus `work_mem` for every sort/hash it runs.
- Opening a connection costs a fork, authentication, and maybe a TLS handshake — milliseconds each time.
- Most importantly: when hundreds of processes are **active at once**, they fight over CPU cores and shared internal structures (locks, snapshot lists). Throughput rises with active connections up to roughly **2–4× the CPU core count**, then flattens, then actually **drops**.

Now do the Diwali math: 200 app servers × a pool of 20 connections each = 4,000 connections. `max_connections` is 100–500. Even if we raised it to 4,000, the DB would spend its time switching between processes and run out of memory.

The insight: app servers hold connections that are **idle most of the time** (waiting for the user, for Redis, for an external API). We need many *client* connections but few *active database* connections.

---

## Part B — Connection pooling with pgBouncer
**pgBouncer** is a tiny proxy that sits between the apps and Postgres. Apps open thousands of cheap connections to pgBouncer; pgBouncer keeps a small pool of real Postgres connections and lends them out.
```
200 app servers ──(4,000 client conns)──▶ pgBouncer ──(80 server conns)──▶ Postgres
```
How it lends them out depends on the **pool mode**:
| Mode | A server connection is lent for… | Effect |
|---|---|---|
| Session | the client's whole session | Safe, but barely reduces connections |
| **Transaction** | one transaction, returned at COMMIT/ROLLBACK | Huge reduction — the common choice |
| Statement | one statement | No multi-statement transactions; rarely used |

**The catch with transaction mode:** your next transaction may run on a *different* Postgres connection. Anything that lives on the connection between transactions breaks:
- `SET` session settings (use `SET LOCAL` inside the transaction instead),
- session-level advisory locks (use `pg_advisory_xact_lock`, module 03),
- `LISTEN/NOTIFY`, temporary tables kept across transactions,
- prepared statements on old pgBouncer versions (supported since 1.21).

Sizing rule: (app instances × app pool size) goes to pgBouncer; pgBouncer's pool to Postgres stays around a few × CPU cores.

---

## Part C — Firefighting "too many connections"
When it's happening right now:
1. Get in — Postgres reserves a few slots for superusers (`superuser_reserved_connections`).
2. See who holds connections:
   ```sql
   SELECT usename, application_name, state, count(*)
   FROM pg_stat_activity GROUP BY 1,2,3 ORDER BY 4 DESC;
   ```
3. Look for `idle in transaction` — connections that opened a transaction and went quiet (usually an app bug or an exception path that never commits). They hold connections, locks and old snapshots (bloat, module 01). Kill them: `SELECT pg_terminate_backend(pid);`

The lasting fix:
- pgBouncer in transaction mode.
- Right-size app pools.
- Timeouts: `idle_in_transaction_session_timeout` (e.g. 60 s) and `idle_session_timeout`.
- Reconnect with **exponential backoff + jitter** — after a deploy or failover, thousands of clients reconnecting at the same instant (a **connection storm**) can knock the DB over again.
- Resist simply raising `max_connections` to thousands — it trades one outage for memory pressure and contention.

---

## Part D — Caching: not asking the database at all
ShopKart's product page is viewed 50,000 times a minute, but the product changes maybe once a day. Asking Postgres 50,000 times for the same answer is wasted work. Put a fast in-memory store — **Redis** — in front.

### Cache-aside (the standard pattern)
```
read:   app → Redis?  hit → return
                      miss → read Postgres → store in Redis with TTL → return
write:  app → update Postgres → DELETE the Redis key
```
```python
def get_product(pid):
    key = f"product:{pid}"
    cached = redis.get(key)
    if cached:
        return deserialize(cached)
    product = db.fetch_product(pid)
    redis.set(key, serialize(product), ex=300)   # TTL 5 min
    return product
```
Why *delete* on write rather than update the cache? Two concurrent writers updating the cache can leave it with the older value; deleting forces the next read to fetch fresh data. The **TTL** is a safety net so any stale value eventually disappears.

With a 95% hit rate, Postgres sees one read in twenty. That's often a bigger win than any hardware upgrade.

Other patterns you should be able to name:
- **Write-through** — write to cache and DB together; cache always fresh, writes slower.
- **Write-behind** — write to the cache, flush to the DB later in batches; very fast writes but data can be lost if the cache dies (useful for counters, module 03).

### Problem 1: cache stampede (thundering herd)
The homepage's "top products" key expires at 8:00:00. At 8:00:00, 3,000 requests miss at the same moment, and all 3,000 run the same heavy query against Postgres. The DB spikes, queries slow down, more requests pile up — the cache that was protecting the DB just caused an outage.

Fixes:
- **Only one rebuilds (locking / request coalescing)** — the first miss takes a short lock (`SET lock:top NX EX 10`) and recomputes; the others wait briefly or get the old value.
- **Serve stale while revalidating** — keep the old value a bit longer and refresh it in the background.
- **Jitter TTLs** — 300 s ± random 30 s, so thousands of keys don't expire together.
- **Refresh early** — recompute shortly *before* expiry, with a probability that rises as expiry approaches (XFetch).
- **Pre-warm** hot keys after deploys or failovers.

### Problem 2: cache penetration
Requests for things that don't exist (`product:999999999`, often bots) always miss the cache and hit the DB. Cache the "not found" result briefly, or use a Bloom filter of valid IDs.

### Problem 3: stale data
Caches trade freshness for speed. Decide per data type what staleness is acceptable: product descriptions (minutes) vs. stock count at checkout (never cache — read the DB).

---

## Part E — When writes spike
Caches help reads. What about a 10× **write** spike (flash sale, viral campaign, a partner bulk-syncing)? Think in five moves, in this order:

1. **Absorb** — put a queue between the API and the DB (Kafka, SQS, RabbitMQ, Redis Streams). The API accepts the request, enqueues it, returns `202 Accepted`. Consumers write to Postgres at a rate it can handle. The spike becomes a backlog instead of an outage.
2. **Batch** — consumers write many rows per statement (COPY / multi-row INSERT, module 05); counters are summed in Redis and flushed every few seconds.
3. **Shed** — rate-limit per client (token bucket in Redis or at the API gateway), prioritise important writes (orders over analytics events), return `429 Too Many Requests` for the rest.
4. **Make each write cheaper** — drop unused indexes, avoid hot rows, and for data you can afford to lose a few milliseconds of on crash (analytics events), `SET LOCAL synchronous_commit = off` so commits don't wait for the WAL flush.
5. **Scale** — bigger machine; if sustained, shard (module 13).

Watch during spikes: WAL generation rate, checkpoint frequency, replication lag, disk IOPS.

---

## Recap in plain words
- One Postgres connection = one process; past a few × cores, more active connections make things slower.
- pgBouncer in transaction mode lets thousands of clients share a few dozen connections — but session state breaks.
- "Too many connections": kill idle-in-transaction sessions now, pool + timeouts + backoff for good.
- Cache-aside with Redis removes repeated reads; delete keys on write, use TTLs.
- Protect against stampedes (locking, stale-while-revalidate, jitter), penetration and staleness.
- Write spikes: absorb, batch, shed, cheapen, scale.

**Next:** some reads can't be cached simply because they're *expensive to compute* — a dashboard summing a billion rows. We'll precompute them. → **7. Precomputing Expensive Reads**

---

## Interview questions
> [!question]- Postgres throws "too many connections" during a traffic spike. Fix it.
> Right now, kill leaked and idle-in-transaction sessions. For good: pgBouncer in transaction mode, right-sized pools, idle timeouts, backoff with jitter. Don't just raise max_connections. (Parts B, C)

> [!question]- Why are Postgres connections expensive?
> One process per connection: memory, fork/auth/TLS cost, and contention once active connections pass a few × cores. (Part A)

> [!question]- How does a cache reduce DB load, and what is a cache stampede?
> Cache-aside serves repeated reads from memory, so the DB only sees misses. A stampede is a hot key expiring and causing mass simultaneous misses. Fix with single-flight locking, stale-while-revalidate, jittered TTLs, early refresh and pre-warming. (Part D)

> [!question]- Writes are spiking 10x. How do you protect the DB?
> Absorb with a queue, batch writes, shed load with rate limits, make writes cheaper, then scale or shard. (Part E)

## Self-check
- [ ] I can explain why throughput drops with too many active connections.
- [ ] I can explain pgBouncer transaction mode and four things it breaks.
- [ ] I can write cache-aside and explain delete-on-write.
- [ ] I can give four stampede fixes.
- [ ] I can list the five write-spike moves in order.
