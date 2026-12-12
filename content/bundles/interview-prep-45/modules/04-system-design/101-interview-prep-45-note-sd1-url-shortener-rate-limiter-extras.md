---
kind: lesson
stable_key: interview-prep-45/note-sd1-url-shortener-rate-limiter-extras
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: URL Shortener and Rate Limiter, Extra Deep Dives'
position: 101
estimated_minutes: 25
source:
  - knowledge/System Design/URL Shortener.md
  - knowledge/System Design/Rate Limiter.md
---

"Design a URL Shortener" and "Design a Rate Limiter" cover requirements, estimates, APIs, the core algorithms, and the main trade-offs, and "Reliability, Resilience, and Rate Limiting" covers the four rate-limiting algorithms with code. This note collects what those lessons leave out: the actual collision math behind random short codes, the hash-and-retry flow with a Bloom filter, how to scramble sequential IDs, who actually caches a 301, a few common factual slips to avoid; and for the rate limiter, the vocabulary around it, where each layer enforces limits, policy design, a complete atomic token-bucket script for Redis, and the operational edge cases.

## URL shortener: the collision math you can actually show

Never quote a collision count from memory. Derive it. For `n` random codes drawn from a space of `m` values, the expected number of colliding pairs is about `n² / (2m)` (the birthday problem).

| Code length | Space `m` (62^len) | Expected collisions at 1 billion codes | Chance the next write collides at 1 billion |
|---|---|---|---|
| 6 chars | about 5.7 × 10^10 | about 8.8 million | about 1.8% |
| 7 chars | about 3.5 × 10^12 | about 140,000 | about 0.03% |

The point to make: even with a space only 2% full, millions of collisions happen along the way, so a random scheme needs a uniqueness check on every write. That check is a database read on the write path, which is why a counter-based or pre-generated key scheme is the stronger default.

## Hash the long URL, then retry on collision

If you take the hashing route instead:

```text
long URL -> hash (MD5, SHA-1, CRC32) -> take the first 7 base-62 chars
         -> already in the database?
              yes -> append a fixed salt to the input and hash again
              no  -> insert and return the short code
```

- Output sizes are in **bits**: CRC32 is 32 bits, MD5 is 128 bits (16 bytes), SHA-1 is 160 bits (20 bytes). All are truncated to about 7 characters, which is what creates collisions.
- One genuine advantage: the same long URL always produces the same code, so duplicate submissions deduplicate for free (unless you add per-user codes).
- Put a **Bloom filter** in front of the existence check. It answers "definitely not present" from memory, so most writes skip the database read. A "maybe present" falls through to the real lookup.
- Keep a **unique constraint** on the short-code column regardless. Two concurrent writers can both pass the Bloom filter and the read check; the constraint makes the second insert fail and retry.

## Base-62 ordering, stated correctly

With the alphabet `0-9`, then `a-z`, then `A-Z`: values 0 to 9 are digits, 10 is `a`, 35 is `z`, 36 is `A`, and 61 is `Z`. Any fixed ordering works as long as encoding and decoding agree.

## Making sequential IDs unguessable

Base-62 of an incrementing counter is unique by construction but enumerable: code `aaab` is obviously one after `aaaa`. "Just don't shorten private links" is not a mitigation, because users can't know or control it. Real fixes:

- **A reversible scramble** of the ID before encoding. Libraries such as Hashids and its successor Sqids do this. A keyed permutation, for example a small block cipher over the 64-bit space, is the stronger version. Either way the mapping stays one-to-one, so uniqueness is preserved.

Treat this, like shuffled ID blocks, as obfuscation, not access control. Anything truly private needs authentication behind the link.

## 301 caching, precisely

A 301 is cached by browsers, CDNs, and other HTTP caches, not by DNS resolvers. If you want some of the 301 latency win without losing control of the link forever, send the redirect with an explicit short `Cache-Control: max-age`.

## Other decisions to state explicitly

- **Storage engine:** the access pattern is a single key lookup with no joins, so a key-value store such as DynamoDB or Cassandra, partitioned by short code, is a natural alternative to the relational default. Justify whichever you pick.
- **One service or two:** at about 1,000 redirects per second on average and 10,000 to 100,000 at peak, one stateless fleet can serve both reads and writes. Split read and write services only when their scaling or validation needs diverge. Give that reason rather than saying "it seems like overkill".
- **Sizing slips to avoid:** a timestamp is 8 bytes; a hash output is measured in bits; a record is roughly 150 to 550 bytes depending on URL length, so 500 bytes × 1 billion ≈ 500 GB is a fair round number.

## Rate limiter: the vocabulary

| Term | Behaviour |
|---|---|
| Rate limiting | Reject requests over the limit with `429` |
| Throttling | Slow down or queue excess requests instead of rejecting them |
| Quota | A hard cap over a long period, such as per day or per month |
| Backpressure | A downstream component signals upstream producers to slow down |

## Where limits are enforced

```text
Client -> CDN/edge -> API gateway -> load balancer -> app server -> database
```

1. **CDN or edge** (Cloudflare, Fastly, AWS Shield): blocks floods before they cost you anything. Coarse, usually per IP.
2. **API gateway** (Kong, AWS API Gateway, Nginx): per route, per API key, per tier. The practical default.
3. **Load balancer** (Envoy, HAProxy): connection-level limits.
4. **Application:** custom Redis-backed logic, the most flexible, for business rules.
5. **Database:** connection pools and query limits as the last line of defence.

A client-side limiter is a user-experience nicety that reduces wasted calls; it is trivially bypassed and never replaces server-side enforcement.

## Policy design

- **Identifier:** IP (simplest, easily bypassed, too coarse behind carrier NAT or a university network), user or API key (accurate, needs authentication), tenant (per organisation in SaaS), endpoint (`/login` far stricter than `/feed`), or a composite of these.
- **Tiers:** for example free at 10 requests per minute, pro at 100, enterprise custom.
- **Adaptive limits:** tighten limits automatically when the backend is unhealthy, for example when CPU stays above 80% or error rates climb.
- **Allowlist** internal services and health checks so the limiter cannot take down your own monitoring.
- **Rules distribution:** keep limit rules in a configuration store, cache them in every gateway, and refresh them every few seconds or push changes through a queue, so a rule change never needs a redeploy and the rules store is not on the request path.

## A complete, atomic token bucket in Redis

The case-study lesson sketches this script; here is a full version. One script call refills, checks, and spends in a single atomic step, using Redis's own clock so gateway clock skew cannot matter.

```lua
-- KEYS[1] = bucket key, e.g. "rl:{user_id}:{endpoint}"
-- ARGV[1] = capacity, ARGV[2] = refill rate in tokens per second, ARGV[3] = cost
local capacity = tonumber(ARGV[1])
local rate     = tonumber(ARGV[2])
local cost     = tonumber(ARGV[3])

local t   = redis.call('TIME')                       -- server time, not gateway time
local now = tonumber(t[1]) + tonumber(t[2]) / 1000000

local state  = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(state[1]) or capacity
local ts     = tonumber(state[2]) or now

tokens = math.min(capacity, tokens + math.max(0, now - ts) * rate)

local allowed     = 0
local retry_after = 0
if tokens >= cost then
  tokens  = tokens - cost
  allowed = 1
else
  retry_after = (cost - tokens) / rate
end

redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
redis.call('EXPIRE', KEYS[1], math.ceil(capacity / rate) + 1)   -- idle buckets clean themselves up
-- Lua numbers returned to Redis are truncated to integers, so send fractions as strings
return {allowed, tostring(tokens), tostring(retry_after)}
```

Notes on the script:
- Calling `TIME` before a write is allowed on Redis 5 and later, which replicate the script's effects rather than the script itself.
- The `EXPIRE` is the time a bucket takes to refill completely, so a deleted idle bucket comes back full, which is exactly what it would have been.
- The third return value feeds the `Retry-After` header directly.

## Operational edge cases

- **Clock skew:** use Redis server time (as above), not each gateway's clock.
- **Approximation:** the sliding window counter can let a few percent over the limit through; say so if precision matters.
- **Retry storms:** clients should back off exponentially with jitter after a `429`.
- **Monitor:** the rate of `429` responses, the p99 latency of the limiter check itself, and Redis errors.

## Public examples to anchor numbers

- GitHub's REST API allows 5,000 requests per hour for authenticated users and 60 per hour for unauthenticated ones.
- LLM APIs typically limit both requests per minute and tokens per minute, because a request's cost depends on its size.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd1-url-rl-q1", "type": "mcq",
      "prompt": "A shortener uses random 6-character base-62 codes and has stored 1 billion links. Roughly what fraction of new writes collide with an existing code, and what follows from it?",
      "options": [
        {"id":"a","text":"Essentially zero, so no uniqueness check is needed"},
        {"id":"b","text":"About 1.8%, so every write still needs a uniqueness check or a design that avoids collisions by construction"},
        {"id":"c","text":"About 50%, because of the birthday paradox"},
        {"id":"d","text":"Exactly 880,000 collisions per day"}
      ],
      "correct": "b",
      "explanation": "The chance a new random code hits an existing one is the fill ratio: 1e9 / 62^6 ≈ 1.8%. Small per write, but across a billion writes it adds up to millions of collisions, so either check every write or generate codes that are unique by construction." }
] }
```
