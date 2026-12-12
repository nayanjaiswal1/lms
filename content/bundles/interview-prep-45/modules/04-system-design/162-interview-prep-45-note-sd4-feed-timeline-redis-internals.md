---
kind: lesson
stable_key: interview-prep-45/note-sd4-feed-timeline-redis-internals
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Feed Timelines in Redis, Commands, Cursors and Fan-out Workers'
position: 162
estimated_minutes: 20
source:
  - learning/interview-prep-60days/day25-design-twitter-newsfeed.md
  - learning/interview-prep-60days/day27-rest-day-system-design-review.md
---

"Design a Social Media Feed (Twitter/X)" already covers the main design: fan-out on write vs. on read, the celebrity hybrid, Snowflake IDs, consistent-hash sharding, cold start, deletes and unfollows. It says to keep the feed in "a Redis sorted set" without showing how. This note fills in that level. It covers the exact commands, why a sorted set beats a list, a precision trap when Snowflake IDs are used as scores, building a cursor that survives ties, how the fan-out worker is batched and scaled, and which users get a precomputed timeline at all.

## The timeline as a sorted set

One key per user. Members are post IDs, scores are timestamps, and only the newest entries are kept:

```
# fan-out write: add the post, then trim to the newest 800
ZADD   timeline:{user_id} 1765540800123 "1867412345678901234"
ZREMRANGEBYRANK timeline:{user_id} 0 -801

# first page: newest 20, highest score first (Redis >= 6.2 syntax)
ZRANGE timeline:{user_id} +inf -inf BYSCORE REV LIMIT 0 20 WITHSCORES

# next page: strictly older than the cursor score ("(" means exclusive)
ZRANGE timeline:{user_id} (1765540700000 -inf BYSCORE REV LIMIT 0 20 WITHSCORES
```

With `BYSCORE REV`, the **maximum comes first** in the range arguments. `ZREVRANGEBYSCORE key max min` is the older form of the same query and still works. `ZRANGE ... BYSCORE REV` is the form Redis recommends now.

**Store IDs, not posts.** The timeline holds only post IDs. A second step **hydrates** them: one `MGET` (or a pipeline of `HGETALL`) against a separate post cache, with a database fallback for misses. Storing the full post in every follower's timeline would copy it thousands of times. And when a like count or an edit changes, you would have to rewrite every copy.

**Why a sorted set and not a list?**

- A list supports `LPUSH` and `LRANGE` by position only. Paging means finding the cursor's position by scanning. A sorted set seeks straight to a score in O(log N).
- Posts that arrive out of order (a delayed fan-out, a backfill after a new follow) still sort correctly in a sorted set. A list would put them in the wrong place.
- Adding the same member twice to a sorted set just updates its score. A retried fan-out job cannot create a duplicate entry, while `LPUSH` would.

## Trap: Snowflake IDs lose precision as scores

It is tempting to use the post's Snowflake ID as the score, since it is already time-ordered. But **Redis scores are 64-bit floating-point numbers**, which store integers exactly only up to 2^53 (about 9 × 10^15). Snowflake IDs are 63-bit integers, around 10^18. Stored as a score, nearby IDs get rounded to the same value and the order inside a millisecond is lost.

Use the **millisecond timestamp** as the score (about 1.7 × 10^12, well within the exact range) and keep the ID as the member. Ties are then possible: several posts can share a millisecond. Members with equal scores sort by their bytes, so put a `(score, post_id)` pair in the cursor and handle the tie explicitly:

```python
import base64, json

def encode_cursor(score: int, post_id: str) -> str:
    return base64.urlsafe_b64encode(json.dumps([score, post_id]).encode()).decode()

def decode_cursor(cursor: str) -> tuple[int, str]:
    score, post_id = json.loads(base64.urlsafe_b64decode(cursor))
    return score, post_id

def page(r, user_id: int, cursor: str | None, limit: int = 20):
    key = f"timeline:{user_id}"
    if cursor is None:
        rows = r.zrange(key, "+inf", "-inf", byscore=True, desc=True,
                        offset=0, num=limit + 1, withscores=True)
    else:
        score, last_id = decode_cursor(cursor)
        # Inclusive on the cursor score, then drop entries already shown.
        # Equal-score members come back in descending byte order with REV,
        # so "already shown" means member >= last_id at that same score.
        # Fixed-width (zero-padded) IDs keep byte order equal to numeric order.
        rows = r.zrange(key, score, "-inf", byscore=True, desc=True,
                        offset=0, num=limit + 50, withscores=True)
        rows = [(m, s) for m, s in rows
                if s < score or m.decode() < last_id][: limit + 1]
    has_more = len(rows) > limit
    rows = rows[:limit]
    next_cursor = encode_cursor(int(rows[-1][1]), rows[-1][0].decode()) if has_more else None
    return [m.decode() for m, _ in rows], next_cursor, has_more
```

The response should include an explicit `has_more` flag, not just a missing cursor, so clients know for certain when to stop. Keep the cursor **opaque**: clients just send it back. That lets you change its contents later without breaking anyone. The `limit + 50` over-fetch assumes no more than 50 posts share one millisecond in a single timeline. For one user's feed that is a safe bound, but say it out loud.

When a reader pages past the end of the cached timeline (beyond the 800 newest), fall back to the database query `WHERE (created_at, id) < (:score, :id) ORDER BY created_at DESC, id DESC LIMIT 20`. That is the same keyset logic, served by the `(author_id, created_at)` index.

## The fan-out worker, batched

```python
def fan_out(post_id: str, author_id: int, ts_ms: int, r, db, batch: int = 1000):
    for follower_ids in db.follower_batches(author_id, batch):    # keyset-paged
        pipe = r.pipeline(transaction=False)                       # one round trip per batch
        for fid in follower_ids:
            key = f"timeline:{fid}"
            pipe.zadd(key, {post_id: ts_ms})
            pipe.zremrangebyrank(key, 0, -801)
        pipe.execute()
```

- **Only active users get a precomputed timeline.** Users who have not opened the app for, say, 30 days have no `timeline:` key. The worker checks each follower against a set of active user IDs and skips the rest. (Don't reach for `ZADD XX` here: it skips new *members*, not missing keys, so it would block every new post.) When an inactive user returns, their timeline is rebuilt once with a fan-out-on-read query. On a large network, this removes a big share of all fan-out writes.
- **Partial fan-out for big-but-not-celebrity accounts.** Between "normal" and "celebrity" there is a middle tier. Push to that account's *recently active* followers only, and let everyone else pick the post up through the read-time merge.
- **Backfill on follow.** When a user follows someone, copy that account's last N posts into their timeline right away. Do it synchronously or as a high-priority job. Otherwise the follow looks broken until the next post arrives.

## Scaling the workers during a spike

- The post service publishes `post_created` events to Kafka and does not wait for fan-out. During a breaking-news spike, Kafka holds the burst and the workers drain it at their own pace.
- Scale out by adding consumers to the group, up to one per partition. Size the partition count with that ceiling in mind.
- **Consumer lag is the key metric for feed freshness.** Lag in seconds is roughly how stale every timeline is. Alert on lag, and autoscale workers on it.
- **Backpressure:** if Redis write latency climbs, workers slow down instead of piling more writes on. A circuit breaker around Redis stops a struggling cluster from being pushed into a full outage.
- **Raise the celebrity threshold dynamically:** an account that suddenly posts far more than usual can be switched to the read-time merge path temporarily.

## Trending topics, briefly

The main lesson covers sliding-window counts with decay. Here is one concrete way to build it. A stream processor (Flink or Kafka Streams) extracts hashtags and keeps per-minute counts per region. Every minute or two it writes the top 50 to `trending:{region}` as a sorted set with a short TTL. Reads come only from that key. A spam filter flags hashtags whose growth curve looks automated before they reach the list.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd4-feed-q1", "type": "mcq",
      "prompt": "An engineer stores Snowflake post IDs (about 1.8 × 10^18) as Redis sorted-set scores to order a timeline. What goes wrong?",
      "options": [
        {"id":"a","text":"Nothing; Redis scores are 64-bit integers"},
        {"id":"b","text":"Scores are 64-bit floats, exact only up to 2^53, so nearby IDs round to the same score and the order inside a millisecond is lost; use the millisecond timestamp as the score and put a (score, id) pair in the cursor"},
        {"id":"c","text":"Redis rejects scores larger than 2^32"},
        {"id":"d","text":"Sorted sets cannot hold more than 1,000 members"}
      ],
      "correct": "b",
      "explanation": "Sorted-set scores are IEEE-754 doubles. Integers above 2^53 cannot all be represented exactly, so 63-bit Snowflake IDs collapse onto shared rounded values. A millisecond timestamp fits exactly, and a composite cursor handles posts that share a millisecond." }
] }
```
