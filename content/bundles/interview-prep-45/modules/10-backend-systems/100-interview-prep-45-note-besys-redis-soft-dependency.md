---
kind: lesson
stable_key: interview-prep-45/note-besys-redis-soft-dependency
course: interview-prep-45
section: backend-systems
section_title: Caching, Queues & Distributed Systems
section_position: 10
section_group: Backend
title: 'Notes: Redis as a Soft Dependency, Memcached, Bitmaps and HyperLogLog'
position: 100
estimated_minutes: 20
source:
  - learning/interview-prep-60days/day29-caching-redis.md
---

The Redis Caching lesson covers cache-aside, eviction policies, locks and rate limiting. The Caching and CDNs lesson covers the four caching patterns, stampedes and CDN headers. This note answers the follow-up interviewers like to ask next: "Redis just went down. What happens to your app?" It also covers group invalidation with versioned keys, Redis versus Memcached, the two compact counting structures (bitmaps and HyperLogLog), and the commands for running Redis safely in production.

## "Redis goes down": design it so the app slows down instead of failing

If every `cache.get()` can raise, a Redis outage turns into a full outage, even though PostgreSQL is perfectly healthy. A cache is an accelerator, so a cache failure should cost latency, not availability.

```python
import json
import logging

import redis
from redis.exceptions import RedisError

log = logging.getLogger(__name__)

# Short timeouts are the whole trick: the redis-py default is no socket timeout,
# so a hung Redis would hang every request that touches it.
cache = redis.Redis(host="redis", port=6379,
                    socket_connect_timeout=0.05, socket_timeout=0.05)

def get_profile(user_id: int) -> dict:
    key = f"user:{user_id}:profile"
    try:
        raw = cache.get(key)
        if raw is not None:
            return json.loads(raw)
    except RedisError:
        log.warning("cache read failed, falling back to DB", exc_info=True)

    profile = load_profile_from_db(user_id)

    try:
        cache.set(key, json.dumps(profile), ex=300)
    except RedisError:
        pass  # a failed cache fill must never fail the request
    return profile
```

That covers one request. The full answer has more layers:

- **Stop calling a dead Redis.** Even with a 50 ms timeout, every request pays 50 ms of waiting. Wrap Redis calls in a circuit breaker (see the Reliability, Resilience, and Rate Limiting lesson) so the app skips Redis entirely for a few seconds after repeated failures.
- **Expect a stampede on recovery.** When Redis comes back empty, every key misses at the same moment. Pre-warm the hottest keys from a background job, add jitter to TTLs so they don't all expire together, and coalesce identical misses with a short lock or single-flight.
- **Decide fail-open or fail-closed per use case, not globally.** Caches fail open: read from the database. Rate-limit counters usually fail open too, since briefly letting traffic through beats blocking every user. If sessions live only in Redis, an outage logs everyone out. Either accept that or keep sessions in a durable store.
- **Remove the single point of failure.** Redis Sentinel promotes a replica automatically. Redis Cluster also shards the data. Managed offerings provide multi-AZ failover.
- **Alert on the leading indicators:** memory close to `maxmemory`, a rising `evicted_keys` count, connection count, and replication lag.

A related mistake is to treat Redis as the source of truth. RDB and AOF persistence reduce data loss on restart, but they do not make Redis a database: with `appendfsync everysec` you can still lose about a second of writes. Canonical data belongs in PostgreSQL.

## Invalidating a whole group: versioned keys

Deleting one key on write works when you know the key. It breaks down when one change should invalidate many keys, such as every cached page of a product listing. Put a **generation number** in the key:

```python
def listing_key(category_id: int, page: int) -> str:
    gen = cache.get(f"gen:category:{category_id}") or b"0"
    return f"category:{category_id}:g{gen.decode()}:page:{page}"

def on_product_changed(category_id: int) -> None:
    # One INCR makes every old page key unreachable at once
    cache.incr(f"gen:category:{category_id}")
```

The old keys are never deleted. They simply stop being read and expire through their TTL, so every key needs a TTL. The cost is one extra lookup per read and some wasted memory until the old keys expire.

## Redis vs Memcached

| | Redis | Memcached |
|---|---|---|
| Data types | Strings, hashes, lists, sets, sorted sets, streams, bitmaps, HyperLogLog, geo | Strings (opaque blobs) only |
| Persistence | Optional RDB snapshots and AOF log | None; a restart empties it |
| Replication and failover | Built in (replicas, Sentinel, Cluster) | None built in |
| Sharding | Redis Cluster (server-side hash slots) | Client-side consistent hashing |
| Threading | Commands run on one main thread (I/O threads optional) | Multi-threaded |
| Extras | Lua scripts, transactions, pub/sub, streams | None |

The interview answer: choose Redis by default, because the data structures, persistence and failover cover far more use cases. Memcached is still a reasonable choice for a very large, simple, string-only cache where its multi-threading uses many-core machines well and you never need anything beyond get, set and delete.

## Counting at scale: bitmaps and HyperLogLog

Two structures answer "how many?" questions in a tiny fraction of the memory a set would use.

**Bitmaps** use one bit per integer ID. They work well for daily active users when user IDs are dense integers.

```text
SETBIT active:2026-12-12 1042 1          # user 1042 was active today
BITCOUNT active:2026-12-12               # how many users were active today
BITOP AND active:both active:2026-12-11 active:2026-12-12
BITCOUNT active:both                     # active on both days (retention)
```

100 million user IDs take 100M bits, which is about 12.5 MB per day. That holds only if IDs are dense: a single ID of 4 billion forces Redis to allocate about 512 MB.

**HyperLogLog** estimates the number of *distinct* items in a fixed 12 KB, with roughly 0.81% standard error, no matter whether you add a thousand items or a billion.

```text
PFADD visitors:page:42 "ip:1.2.3.4" "ip:5.6.7.8"
PFCOUNT visitors:page:42                 # approximate unique visitors
PFMERGE visitors:week visitors:mon visitors:tue ...
```

Use it for unique visitors and unique search terms, anywhere an approximate count is fine. You cannot ask a HyperLogLog whether a particular item was added. For membership checks, use a set (exact) or a Bloom filter (probabilistic).

## Operating Redis safely

```text
INFO stats      # keyspace_hits / (keyspace_hits + keyspace_misses) = server-wide hit rate
INFO memory     # used_memory vs maxmemory, fragmentation ratio
SCAN 0 MATCH user:* COUNT 100   # iterate keys in batches; safe in production
redis-cli --bigkeys             # find oversized keys that slow down commands and eviction
```

- **Never run `KEYS *` in production.** It is O(N) on a single-threaded server and blocks every other client while it runs. Use `SCAN`.
- **`MONITOR` streams every command** and can cut throughput sharply. Use it in development only.
- The hit rate from `INFO` is server-wide. Track the hit rate for each cache in your own metrics, because one bad cache can hide behind a good average.
- Key design: always include the entity ID (`user:42:profile`, never `user_profile`). A key without the ID serves one user's data to another.

```knowledge-check
{ "questions": [
    { "id": "ip45-besys-redis-q1", "type": "mcq", "prompt": "Redis is unreachable and every request now takes several seconds before failing over to the database. What is the most likely cause?",
      "options": [
        {"id":"a","text":"The Redis client has no (or a very long) socket timeout, so each call blocks before raising"},
        {"id":"b","text":"PostgreSQL is overloaded"},
        {"id":"c","text":"The eviction policy is allkeys-lru"},
        {"id":"d","text":"HyperLogLog keys are too large"}],
      "correct": "a",
      "explanation": "Graceful fallback needs short connect and read timeouts, plus a circuit breaker so the app stops trying a dead dependency." },
    { "id": "ip45-besys-redis-q2", "type": "mcq", "prompt": "You need the approximate number of unique visitors per page, for millions of pages, in bounded memory. Which structure fits?",
      "options": [
        {"id":"a","text":"HyperLogLog (PFADD/PFCOUNT), 12 KB per counter regardless of cardinality"},
        {"id":"b","text":"A set per page"},
        {"id":"c","text":"A list per page"},
        {"id":"d","text":"A sorted set per page"}],
      "correct": "a",
      "explanation": "Sets give exact counts but grow with the number of visitors; HyperLogLog trades about 1% error for constant memory." },
    { "id": "ip45-besys-redis-q3", "type": "mcq", "prompt": "One product edit must invalidate every cached page of its category listing. What is the cheapest robust approach?",
      "options": [
        {"id":"a","text":"Embed a per-category generation number in the keys and INCR it on change; old keys expire by TTL"},
        {"id":"b","text":"Run KEYS category:* and delete the matches"},
        {"id":"c","text":"FLUSHALL on every product edit"},
        {"id":"d","text":"Remove TTLs so pages never go stale"}],
      "correct": "a",
      "explanation": "A single INCR makes the old keys unreachable in O(1). KEYS blocks the server, and FLUSHALL throws away every other cache." }
] }
```

## Key takeaways

- A cache must fail open. Use short client timeouts, catch `RedisError`, add a circuit breaker, and plan for a stampede when Redis comes back.
- Decide per use case what a Redis outage means: caches fall back to the database, rate limits usually fail open, and Redis-only sessions log users out.
- Generation numbers in keys invalidate a whole group with one `INCR`.
- Redis is the default choice. Memcached fits a huge, string-only, multi-threaded cache.
- Bitmaps count dense integer IDs. HyperLogLog counts distinct items approximately in 12 KB.
- Use `SCAN`, never `KEYS`. Track hit rate for each cache, not only server-wide.
