---
kind: lesson
stable_key: interview-prep-45/note-sd4-url-shortener-rate-limiter-follow-ups
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: URL Shortener and Rate Limiter, the Follow-up Questions'
position: 160
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day21-system-design-framework.md
  - learning/interview-prep-60days/day22-design-url-shortener.md
  - learning/interview-prep-60days/day23-design-rate-limiter.md
---

"Design a URL Shortener" and "Design a Rate Limiter" already cover the main designs: requirements, base-62 codes, the Key Generation Service, cache-aside, 301 vs 302, the five limiter algorithms and Redis counters. "Rate limiting: the four algorithms" in the Foundations section adds a Python token bucket and the response headers. This note covers the follow-up questions that come after the main design. It does the collision math for hashed codes correctly, which most write-ups get wrong. It explains how the KGS survives an outage, how to handle aliases, expiry and abuse, and how to keep the redirect path up during failures. For the limiter, it gives a complete atomic token bucket in Lua, fixes a crash bug in the usual fixed-window recipe, and covers which client identity you can trust.

## Hashed short codes: the collision math done right

The usual advice is "hash the URL with MD5, base-62 encode it, keep 7 characters". A follow-up is almost guaranteed: how often will codes collide?

The key space for 7 base-62 characters is `N = 62^7 ≈ 3.5 × 10^12`. With `n` codes stored, the birthday approximation gives the **expected number of colliding pairs**:

```
expected collisions ≈ n² / (2N)

n = 10^9 URLs, 7 chars:  10^18 / (7.0 × 10^12) ≈ 140,000 collisions
n = 10^9 URLs, 8 chars:  10^18 / (4.4 × 10^14) ≈ 2,300 collisions
n = 10^9 URLs, 9 chars:  10^18 / (2.7 × 10^16) ≈ 37 collisions
```

`n²/2N` is a count, not a probability. With 7 characters and a billion URLs, the chance of **at least one** collision is essentially 100%. Some write-ups quote a figure like "14%", which mixes up these two quantities.

The number that matters for the write path is the **chance that one new insert collides**: about `n / N`. At a billion stored URLs that is `10^9 / 3.5 × 10^12 ≈ 0.03%`. So collisions are certain over the life of the table, but each one is rare and cheap to handle:

```python
import hashlib

ALPHABET = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

def b62(num: int, length: int) -> str:
    out = []
    for _ in range(length):
        num, rem = divmod(num, 62)
        out.append(ALPHABET[rem])
    return "".join(reversed(out))

def short_code(long_url: str, attempt: int, length: int = 7) -> str:
    # Salt with the attempt number so a retry produces a different code.
    digest = hashlib.sha256(f"{long_url}#{attempt}".encode()).digest()
    return b62(int.from_bytes(digest[:8], "big"), length)

def create(db, long_url: str, max_attempts: int = 5) -> str:
    for attempt in range(max_attempts):
        code = short_code(long_url, attempt)
        # The UNIQUE constraint on short_code is the real collision check.
        inserted = db.execute(
            "INSERT INTO urls (short_code, long_url) VALUES (%s, %s) "
            "ON CONFLICT (short_code) DO NOTHING RETURNING short_code",
            (code, long_url),
        )
        if inserted:
            return code
    raise RuntimeError("could not allocate a short code")
```

Two things to say out loud. First, the database's unique constraint is what detects the collision. Running a `SELECT` first and then inserting leaves a race between the two statements. Second, hashing gives you one thing for free: the same long URL always produces the same first code, so you can deduplicate repeat submissions. Counter-based and KGS codes cannot do that without a separate lookup on `long_url`.

**Base 62 or base 64?** Standard base64 uses `+`, `/` and `=`, which have special meanings in URLs. URL-safe base64 swaps in `-` and `_`, but those characters still get mangled when a link is pasted into some chat apps, line-wrapped in an email, or read aloud. Base 62 is letters and digits only. It needs about 1% more characters for the same key space, which makes no practical difference.

## Making the Key Generation Service survive an outage

The main lesson has the KGS hand blocks of keys to app servers. The follow-up is "what if the KGS goes down?"

- The KGS keeps two tables, `unused_keys` and `used_keys`. It moves keys between them **in the same transaction that hands a block out**, so two servers can never receive the same block.
- Each app server holds a **local buffer** of, say, 10,000 keys and asks for a new block when the buffer drops below a low-water mark. If the KGS is down, writes keep working until the buffer runs out. At 40 writes a second, 10,000 keys last about four minutes per server. Size the buffer for the longest outage you want to ride through.
- If an app server crashes, the unused keys in its buffer are lost forever. That is fine: the key space is trillions, and reusing keys would risk handing out a code twice.
- The KGS itself is small and almost stateless: one table plus a lock. Run it as a primary with a standby.

## Custom aliases, expiry, and abuse

**Custom aliases** skip key generation and go straight into the `short_code` column. Validate them before inserting:

- Limit the length (for example 3 to 30 characters) and the characters allowed (letters, digits, hyphen).
- Check against a reserved list (`api`, `admin`, `login`, `static`, and your own route names). Otherwise a user could claim a path your app needs.
- Rely on the unique constraint for "already taken", the same way generated codes do.
- Consider giving custom aliases their own namespace, or a minimum length longer than generated codes. Otherwise a user can claim a code your generator would produce later, and the generator then hits a collision.

**Expiry.** When a redirect finds a link that has expired, return **410 Gone**, not 404. A 410 tells clients and crawlers the link existed and was removed on purpose. Set the cache TTL to `min(default_ttl, expires_at - now)`, so a link is never served from cache after it has expired.

**Abuse.** A public shortener is a ready-made tool for hiding phishing links. Defend in layers:

| Layer | What it does |
|---|---|
| Rate limit on `POST /shorten` | Per user if logged in, per IP if anonymous; CAPTCHA for anonymous bursts |
| Validate on create | Well-formed URL, scheme `http`/`https` only (block `javascript:` and `data:`), no links to your own domain (prevents redirect loops) |
| Blocklist check | Look up the destination in a malware/phishing reputation feed before accepting |
| Async rescan | Re-check new links after creation; destinations can turn malicious later |
| Report and disable | A `disabled` flag that the redirect path checks, plus cache invalidation for that code |

## Keeping the redirect path up: 99.99% means degrading, not failing

99.99% availability allows about 4.3 minutes of downtime a month. You cannot reach that by hoping nothing fails, so walk through what happens when each dependency goes down:

- **Redis down:** read straight from the database or its replicas. Latency goes up, but the service stays up. Run Redis with replicas and automatic failover so this lasts seconds, not minutes.
- **Primary database down:** redirects only need reads, so serve from cache and from replicas. Only *creating* links fails. Say this split out loud: the read path and the write path have different availability.
- **One region down:** DNS or anycast routes users to another region, which has its own cache and its own read replica.
- **Analytics pipeline down:** the redirect must not notice. Click events go into a queue with a bounded local buffer. If the buffer fills, drop click events rather than slowing down redirects.

## Click analytics in more detail

The main lesson says to move analytics off the hot path. Interviewers then ask what happens next:

1. The redirect handler publishes a small event: code, timestamp, IP, `User-Agent`, `Referer`. Redis Streams, Kafka and SQS all work.
2. A consumer enriches the event. It looks up the IP's location in a **local** geo-IP database (an in-process lookup, not a network call), parses the device type from the user agent, and **then hashes or truncates the IP**. After that, the raw IP is never stored. This is a common privacy requirement.
3. Write the enriched rows to a table partitioned by time: PostgreSQL range partitions for moderate volume, a columnar store (ClickHouse, Druid) for billions of rows. Keep raw rows for a limited window and roll older data up into daily aggregates.
4. For a live "total clicks" number, use a Redis counter (`INCR clicks:{code}`) rather than counting rows. For a viral link, have the consumer add up clicks per second in memory and write one row per second, not one row per click.

## Rate limiter: a complete atomic token bucket in Redis

The rate limiter lesson shows only a Lua *sketch*: it never refills tokens and never stores the last refill time. A working version keeps two fields per client, `tokens` and `ts`, and does the refill, the check and the update in one atomic script:

```lua
-- KEYS[1] = bucket key, e.g. "rl:tb:user:42"
-- ARGV[1] = capacity (burst size), ARGV[2] = refill rate (tokens/sec), ARGV[3] = cost
local capacity = tonumber(ARGV[1])
local rate     = tonumber(ARGV[2])
local cost     = tonumber(ARGV[3])

-- Use Redis's own clock so app servers with skewed clocks agree.
local t   = redis.call('TIME')
local now = tonumber(t[1]) * 1000 + math.floor(tonumber(t[2]) / 1000)   -- ms

local state  = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(state[1]) or capacity
local ts     = tonumber(state[2]) or now

-- Lazy refill: add the tokens earned since the last call, capped at capacity.
tokens = math.min(capacity, tokens + (math.max(0, now - ts) / 1000.0) * rate)

local allowed, retry_after = 0, 0
if tokens >= cost then
  tokens  = tokens - cost
  allowed = 1
else
  retry_after = math.ceil((cost - tokens) / rate)        -- seconds, for Retry-After
end

redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
-- An idle bucket refills completely after capacity/rate seconds, so it can expire then.
redis.call('EXPIRE', KEYS[1], math.ceil(capacity / rate) + 1)

-- Lua numbers become integers when returned to Redis, so send tokens back as a string.
return { allowed, tostring(tokens), retry_after }
```

```python
import redis

r = redis.Redis()
token_bucket = r.register_script(open("token_bucket.lua").read())

def check(client_key: str, capacity: int = 10, rate: float = 2.0, cost: int = 1):
    allowed, tokens, retry_after = token_bucket(
        keys=[f"rl:tb:{client_key}"], args=[capacity, rate, cost]
    )
    return bool(allowed), float(tokens), int(retry_after)
```

Details worth mentioning:

- **The script uses one key**, so it works on Redis Cluster unchanged. Scripts that touch several keys need hash tags such as `rl:{user:42}:a` and `rl:{user:42}:b`, so all their keys land on the same slot.
- **Redis's own clock (`TIME`) is used, not the caller's**, so two app servers with drifting clocks cannot refill the same bucket by different amounts. Calling `TIME` inside a script is allowed on Redis 5+, which replicates a script's effects rather than re-running the script on replicas.
- **`cost`** lets an expensive endpoint (a report export) spend 10 tokens while a cheap one spends 1, all from the same bucket.

## The fixed-window recipe has a crash bug

The common recipe is "`INCR`, and if the result is 1, `EXPIRE`". These are two separate commands. If the process dies between them, the key never expires and that client stays blocked forever once it hits the limit. There are two fixes:

```python
# Option 1: create the key with its TTL atomically, then increment.
pipe = r.pipeline()                       # MULTI/EXEC
pipe.set(key, 0, ex=window_s, nx=True)    # no-op if the key already exists
pipe.incr(key)
_, count = pipe.execute()
```

The second option is to do both steps in one Lua script, as above. For a **sliding window counter**, give each window's key a TTL of **two** window lengths, because the formula still reads the previous window during the whole current one.

## Which identity to limit on, and which you can trust

- **The authenticated user or API key** is the fair key: one quota per customer, whatever network they are on. Limits by plan tier come from a cached config (`HGETALL tenant_limits:{tenant_id}` → `rps`, `burst`, `daily_quota`), with a short TTL so plan changes take effect quickly.
- **IP address** is for unauthenticated endpoints only (login, signup, password reset). Carrier-grade NAT and office proxies put thousands of real users behind one IP. Set IP limits generous enough to allow for that, and answer a breach with a CAPTCHA rather than a hard block.
- **`X-Forwarded-For` can be spoofed.** The client can set any value it likes. Trust only the entries added by proxies you run: take the address that *your* load balancer appended, which is the rightmost untrusted hop, and never the leftmost value.
- **Layer the limits:** a coarse per-IP limit at the edge to stop floods, a per-API-key limit at the gateway, and per-user, per-endpoint business limits in the application ("5 exports a day on the free plan").
- **When Redis is unreachable,** fall back to an in-memory bucket on each server with `limit / number_of_servers`. That keeps rough protection in place instead of choosing between failing fully open or fully closed.

## Two framework questions that come up alongside these designs

**"How do you approach a system you have never built?"** Say plainly that the framework is built for exactly this case. Ask about users, scale, data sizes and freshness. Then build the design from standard parts: load balancer, stateless services, a database for metadata, object storage for large files, a cache, a queue, a CDN. Almost every system is these same parts arranged differently. Admitting "I haven't built this exact system" costs nothing. Going quiet does.

**"Monolith or microservices?"** Start with a modular monolith when the team is small, the domain boundaries are still changing, and shipping speed matters most. One deploy, in-process calls, one database transaction. Split out a service only when there is a concrete reason: one part has very different scaling needs (a CPU-heavy pipeline next to a light API), separate teams need to deploy independently, or one part's failure must not take down the rest. Every split adds network calls that can fail, distributed transactions (sagas), service discovery and tracing. Name those costs when you propose a split.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd4-urlrl-q1", "type": "mcq",
      "prompt": "A shortener stores 1 billion links using 7-character base-62 codes taken from a truncated hash. Which statement is correct?",
      "options": [
        {"id":"a","text":"There is about a 14% chance that any collision ever occurs, so collision handling is optional"},
        {"id":"b","text":"Collisions are effectively certain over the table's life (about 140,000 expected), but each new insert collides only about 0.03% of the time, so a retry on the unique constraint is cheap"},
        {"id":"c","text":"Collisions are impossible because SHA-256 has no collisions"},
        {"id":"d","text":"Each insert has a 14% chance of colliding, so hashing cannot be used at this scale"}
      ],
      "correct": "b",
      "explanation": "n²/2N gives the expected number of colliding pairs (about 1.4 × 10^5), not a probability, so at least one collision is essentially certain. The cost per write depends on n/N, the chance that a single new code is already taken, which is about 0.03%. A unique constraint plus a salted retry handles that cheaply. Truncating the hash to 7 characters is what makes collisions possible, whatever hash function is used." }
] }
```
