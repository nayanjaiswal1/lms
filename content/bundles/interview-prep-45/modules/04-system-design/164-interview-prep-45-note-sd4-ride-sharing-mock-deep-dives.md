---
kind: lesson
stable_key: interview-prep-45/note-sd4-ride-sharing-mock-deep-dives
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Ride-Sharing Mock Round, the Deep Dives Done in Code'
position: 164
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day35-system-design-mock.md
---

"Design Uber/Lyft" already covers requirements, estimates, the API, the data model, geospatial cells, batched matching, surge locked at match time and async payment. "Mock Design Rounds" covers how to run and grade a 40-minute round. This note picks up where those stop, at the deep dives an interviewer pushes on in a ride-sharing mock. It shows the actual Redis GEO commands and two traps in them: members cannot expire on their own, and `GEORADIUS` is deprecated. It shows double-assignment prevention in Redis and PostgreSQL, and why the database has to stay the source of truth. It gives a race-free way to build the surge counters, explains what really breaks when Redis fails over, and covers why a queue does not help when stale ride requests pile up. It ends with a few phrases for the conversation itself: handling "it depends", pushback, and a closing summary.

## Driver locations in Redis GEO: the commands

Redis GEO is a sorted set. Each member's score is a 52-bit geohash of its coordinates. Note the order: **longitude comes before latitude**.

```text
# Driver ping (every ~4 s): upsert the driver's position
GEOADD geo:drivers:{london} -0.1276 51.5074 driver:abc123

# Rider request: nearest 20 available drivers within 5 km, closest first
GEOSEARCH geo:drivers:{london} FROMLONLAT -0.1278 51.5080 BYRADIUS 5 km ASC COUNT 20 WITHDIST

# Driver assigned: remove from the matchable set
ZREM geo:drivers:{london} driver:abc123
```

`GEORADIUS` still shows up in older write-ups. It has been deprecated since Redis 6.2 in favour of `GEOSEARCH`, which also supports box searches (`BYBOX`). Saying `GEOSEARCH` shows the interviewer your knowledge is current.

Keep matchable drivers in their own key. A driver on a trip gets `ZREM`'d out of the available set, so the matching query never has to filter them out.

### Trap: a sorted-set member cannot have a TTL

A common answer is "put a 30-second TTL on each driver's geo entry so offline drivers disappear". Redis cannot do that. `EXPIRE` works on a whole key, never on one member of a sorted set. If you expire the key, every driver in the city vanishes at once.

The working pattern keeps a second sorted set that holds each driver's last-seen time:

```text
# On every ping (pipelined or in one Lua script)
GEOADD geo:drivers:{london}  <lon> <lat> driver:abc123
ZADD   seen:drivers:{london} <unix_ts>   driver:abc123

# Sweeper, every few seconds
stale = ZRANGEBYSCORE seen:drivers:{london} -inf (<now - 30>)
ZREM geo:drivers:{london}  <stale...>
ZREM seen:drivers:{london} <stale...>
```

Matching can also check last-seen at read time and skip anyone older than the cutoff, which covers the gap between sweeps. The `{london}` hash tag makes Redis Cluster put both keys in the same slot, so one Lua script can update both atomically. Whatever sits inside the braces decides the slot, so the hash tag must match the shard granularity (see below).

### Sharding the location store: get the arithmetic right

At 250,000 writes a second, one Redis node is at or past its limit. A single node handles roughly 100K to 200K simple commands a second without pipelining. So you shard by region. With 20 shards, each one takes about **12,500 writes a second** (250K / 20) and holds about **50,000 drivers** (1M / 20). Those are different numbers, and mixing them up is a common slip.

Load is not even across cities. One shard per city fails for the largest metros, so split those further by geohash prefix: `geo:drivers:{london:gcpv}`, `geo:drivers:{london:gcpu}`, and so on. Put the prefix **inside** the hash tag. With `geo:drivers:{london}:gcpv`, Redis Cluster hashes only `london`, so every London sub-key lands in the same slot and the split does nothing. The matching last-seen key uses the same tag (`seen:drivers:{london:gcpv}`). That adds two follow-ups you should raise yourself:

- **Boundary queries.** A rider near a cell edge needs drivers from the neighbouring cells too. Search the rider's cell plus its neighbours, then merge the results by distance.
- **Drivers crossing cells.** The location service remembers each driver's current cell. When a ping lands in a new cell, it runs `GEOADD` on the new key and `ZREM` on the old one. If it only adds, the driver appears in two places.

Put each regional Redis cluster next to that region's API servers. A London driver's ping should never cross an ocean.

## Never assigning one driver to two rides

Two riders request at the same instant, and both see driver A as the nearest. There are two standard guards. Know both, and know which one is the source of truth.

**Redis: set-if-absent with a TTL.**

```text
SET lock:driver:abc123 ride:789 NX PX 15000
```

`NX` succeeds for one caller only. The loser gets `nil` and moves on to the next candidate. The TTL frees the lock if the matcher crashes. Release it with a compare-and-delete Lua script (covered in the Foundations coordination lesson), never a bare `DEL`. A bare `DEL` can delete a lock that has since passed to someone else.

This is a single-node lock, **not Redlock**. Redlock is a separate algorithm that takes a majority across several independent Redis nodes, and whether it is safe is still debated. Do not use the two names as if they meant the same thing.

**PostgreSQL: a conditional update as compare-and-swap.**

```sql
UPDATE drivers
SET    status = 'ASSIGNED', current_ride_id = $1
WHERE  driver_id = $2 AND status = 'AVAILABLE'
RETURNING driver_id;
```

Two transactions race on the same row. The second one blocks on the row lock. When the first commits, the second re-checks the `WHERE` clause against the new row version, which is now `ASSIGNED`, and updates 0 rows. Zero rows returned means "you lost, pick another driver". This works under the default READ COMMITTED isolation. No explicit lock is needed.

**Why the database must stay the source of truth.** Redis replication is asynchronous. If the primary fails right after granting a lock, the promoted replica may never have seen it, and a second matcher can take the same lock. The conditional `UPDATE` still rejects the second assignment. Use Redis to pick candidates quickly and the database to confirm the assignment. Order the steps like this:

```text
1. GEOSEARCH                -> candidate drivers (fast, may be stale)
2. UPDATE ... WHERE AVAILABLE -> commit the assignment (the truth)
3. ZREM from available set  -> clean up the fast index
```

If step 3 fails, the driver stays visible in Redis for a while. The next matcher to pick them fails at step 2 and moves on, so the system recovers without any repair job.

## Surge counters without races

Surge needs demand and supply per cell over the last minute or so.

**Why hexagons (H3).** In a hexagon grid, all six neighbours sit the same distance from the centre. A square grid has 4 edge neighbours and 4 corner neighbours at different distances, which skews "nearby" demand. H3 resolution 7 cells cover about 5 km², and resolution 8 cells about 0.7 km². Either size works for surge.

**The race in "read the counter, then reset it".** A job that runs `GET demand`, computes, then sets the counter back to 0 loses every request that arrives between the read and the reset. Use time-bucketed keys instead. Nothing ever gets reset:

```text
INCR   surge:demand:{cell}:{minute}     # on every ride request
EXPIRE surge:demand:{cell}:{minute} 600 # old buckets clean themselves up
```

The surge job adds up the last few minute buckets, which gives a sliding window. Supply can reuse the last-seen idea from above: keep a per-cell sorted set of driver last-seen timestamps and count the recent entries with `ZCOUNT`. Offline drivers then drop out of supply on their own.

```python
import redis

r = redis.Redis(decode_responses=True)
WINDOW_MIN = 5
STALE_S = 30
MAX_MULT = 3.0
ALPHA = 0.3  # smoothing: how fast the multiplier follows the raw ratio


def surge_multiplier(cell: str, now_s: int, prev: float) -> float:
    minute = now_s // 60
    keys = [f"surge:demand:{cell}:{m}" for m in range(minute - WINDOW_MIN + 1, minute + 1)]
    demand = sum(int(v) for v in r.mget(keys) if v is not None)  # missing bucket -> None
    supply = r.zcount(f"supply:{cell}", now_s - STALE_S, "+inf")

    ratio = demand / max(supply, 1)
    target = min(MAX_MULT, max(1.0, ratio))  # floor at 1.0x, hard cap
    smoothed = prev + ALPHA * (target - prev)  # avoid flapping every cycle
    return round(smoothed * 4) / 4  # show riders 0.25 steps

# The caller stores the result with SETEX surge:multiplier:{cell} 120 <value>.
# If the key expires because the job died, fares fall back to 1.0x, not to an error.
```

Three details here usually get missed. `MGET` returns `None` for a missing bucket, so you cannot add it up directly. A raw ratio with no smoothing makes the price jump on every cycle. And with no cap, a cell with 40 requests and 1 driver produces a 40x price.

## Payment retries: what the idempotency key should cover

"Design a Payment System" covers idempotency keys in general. The ride-specific question is what the key should cover:

- **One key per ride** (`ride:789:charge`). A redelivered `ride.completed` event can never charge twice. The catch: some providers return the stored result for a reused key, so after a card decline a retry with the same key just returns the same decline.
- **One key per attempt** (`ride:789:attempt:2`). Allows a real new attempt after the rider updates their card. You must check that the ride is not already `PAID` before you start attempt N+1, and you must never run two attempts at once.

A ride-scoped `UNIQUE` row in your own payments table is the guarantee that lasts. Provider-side keys expire (Stripe prunes them after at least 24 hours), so they cannot protect a late retry or a reconciliation job that runs days later. A reasonable schedule: retry after 5 min, 15 min and 1 hour, then mark the ride `DELINQUENT` and notify the rider.

## Reaching the driver within the SLA

First pin down what the 5-second target measures: request to **offer sent**, or request to **driver accepted**. A human accept window is usually 10 to 15 seconds, so "accepted in 5 s" cannot be guaranteed. Say this out loud. It is a requirements catch, and interviewers reward it.

- **Primary channel:** the driver app's WebSocket. Push the offer to the gateway that holds that socket, routed through a connection registry, the same way the chat design routes messages. Latency is well under 100 ms.
- **Fallback:** if the socket is down, for example because the app is in the background, send an FCM or APNs push. Delivery takes 1 to 3 seconds and is best effort.
- **No answer:** when the accept window expires, offer the ride to the next candidate. Lower the priority of the non-responding driver for a few minutes so the same driver does not keep stalling requests.

## Failure modes the interviewer will ask about

**"Redis fails over. What breaks?"** Go through each kind of data separately, because each one recovers differently:

| Data in Redis | Effect of losing a few seconds of writes | Recovery |
|---|---|---|
| Driver locations | Positions a few seconds stale | Recovers in one ping cycle (~4 s) |
| Assignment locks | A lock may vanish | Harmless, because the PostgreSQL conditional update still blocks double assignment |
| Surge counters / multiplier | Surge briefly under-counts or resets | Fall back to the last multiplier cached in the service, or 1.0x |

Add a circuit breaker on the location service. While Redis is down, it should fail fast instead of piling up blocked requests. Run separate Redis clusters per region so a failure in one region stays there.

**"New Year's Eve in one city."** Treat predictable and unpredictable spikes differently.

- *Predictable:* add capacity to that city's shards ahead of time, shorten the surge interval (60 s to 15 s) so prices react faster, and offer driver incentives before the spike so supply is already there.
- *Unpredictable:* autoscale the stateless matching tier on queue depth, not only CPU, and turn off non-critical features (promotions, recommendations) when the system gets close to capacity.
- **The queue trap.** "Kafka will buffer the excess requests" is only half right. A ride request is worth nothing after the rider gives up, usually within a minute or two. Give every request a deadline and have matchers **drop expired requests** instead of working through a backlog of riders who are already gone. If you match a two-minute-old request, a driver gets sent to someone who has left.

## Conversation moves that score points

- **"It depends" needs a second half.** Say: "It depends on X. We said X is Y, so I'd choose Z."
- **On pushback,** neither cave nor dig in. "Good challenge, let me think. Your concern is X. I'd still pick Y because Z, but if we weighted latency over cost, your option wins." If you were wrong, say so and change the design.
- **On a topic you don't know,** say what problem the tool solves and how you would approach it. Do not bluff the internals.
- **Close with a summary and a trade-off.** For example: "In short, a sharded Redis GEO store for live locations, assignment committed by compare-and-swap in PostgreSQL, and async idempotent payment. The main trade-off is that locations can be a few seconds stale in exchange for availability. Which part would you like to go deeper on?"

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd4-ride-q1", "type": "mcq",
      "prompt": "A matcher acquires a Redis lock on a driver with SET NX, then the Redis primary fails over before the lock replicates. A second matcher acquires the same lock on the new primary. What prevents the driver from being assigned twice?",
      "options": [
        {"id":"a","text":"Nothing; this is why Redis must never be used in matching"},
        {"id":"b","text":"The lock's TTL expires before the second matcher can act"},
        {"id":"c","text":"The durable conditional UPDATE ... WHERE status = 'AVAILABLE' in PostgreSQL, which only one transaction can win"},
        {"id":"d","text":"GEOSEARCH stops returning assigned drivers immediately"}
      ],
      "correct": "c",
      "explanation": "Redis replication is asynchronous, so a lock can be lost on failover. The Redis lock is only a fast filter. The compare-and-swap UPDATE in the database is what decides the assignment: the second transaction re-checks the row after the first commits and updates 0 rows." },
    { "id": "ip45-note-sd4-ride-q2", "type": "mcq",
      "prompt": "You want offline drivers to disappear from a Redis GEO set 30 seconds after their last ping. What works?",
      "options": [
        {"id":"a","text":"EXPIRE each driver member for 30 seconds on every ping"},
        {"id":"b","text":"EXPIRE the whole geo key for 30 seconds on every ping"},
        {"id":"c","text":"Keep a parallel sorted set of last-seen timestamps, sweep members older than 30 s with ZRANGEBYSCORE and ZREM, and filter by last-seen at read time"},
        {"id":"d","text":"Use GEORADIUS with a TTL argument"}
      ],
      "correct": "c",
      "explanation": "Sorted-set members have no TTL of their own. EXPIRE on the key would remove every driver in the region at once. A last-seen index plus a sweeper, with a read-time filter, gives per-driver expiry." }
] }
```
