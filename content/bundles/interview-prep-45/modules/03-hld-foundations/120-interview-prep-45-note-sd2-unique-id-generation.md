---
kind: lesson
stable_key: interview-prep-45/note-sd2-unique-id-generation
course: interview-prep-45
section: hld-foundations
section_title: Foundations
section_position: 3
section_group: System Design
title: 'Notes: Distributed Unique ID Generation'
position: 120
estimated_minutes: 20
source:
  - knowledge/System Design/Rough/alex-xu-vol1-notes.md
  - knowledge/System Design/Rough/hld-deep-dive.md
  - knowledge/System Design/HLD/hld-designs.md
---

The Replication and Sharding lesson tells you that once a table is sharded you need "a Snowflake-style ID or a UUIDv7" instead of an auto-increment column, and several case studies (URL shortener, chat, feed) simply assume such an ID exists. This note fills in the design question interviewers ask on its own: "design a unique ID generator." It compares the four classic approaches, lays out the Snowflake bit budget with the arithmetic behind it, and covers the failure cases (clock going backwards, sequence overflow, machine-ID assignment) that separate a memorised answer from an understood one.

## The requirements that drive the choice

A typical prompt: IDs must be **unique**, **numeric and 64-bit** (fits a `BIGINT`, cheap to index), **roughly sortable by creation time** (so "newest first" is an index scan, and B-tree inserts stay append-only), and generated at **10,000+ per second** without a single coordinator in the hot path.

Each of those words eliminates something. "64-bit" rules out UUIDs. "Sortable by time" rules out random IDs. "No coordinator" rules out a single database sequence.

## The four classic approaches

| Approach | How it works | Pros | Cons |
| --- | --- | --- | --- |
| Multi-master auto-increment | `k` database servers, each increments by `k` (server 1 issues 1, k+1, 2k+1...) | Numeric, uses existing DBs | Not time-ordered across servers; adding or removing a server breaks the stride |
| UUID (v4) | 128 random bits generated locally | Zero coordination, trivially scalable | 128 bits, not numeric, not sortable; random keys scatter B-tree inserts across pages |
| Ticket server | One central DB row whose auto-increment hands out IDs (Flickr's approach) | Numeric, simple, strictly increasing | The ticket server is a single point of failure and a throughput ceiling; running two (odd/even) reintroduces the ordering problem |
| Snowflake | Each node composes `timestamp + machine id + sequence` locally | 64-bit, time-sortable, no coordination per ID | Depends on reasonably correct clocks; machine IDs must be assigned uniquely |

Two modern alternatives worth naming:

- **UUIDv7**: a 128-bit UUID whose leading 48 bits are a millisecond timestamp, so it sorts by time and keeps B-tree inserts sequential. The right answer when 128 bits is acceptable and you want zero machine-ID management.
- **Segment (range) allocation**: each app server grabs a block of IDs (say 1,000) from a database row in one transaction (`UPDATE seq SET max_id = max_id + 1000 RETURNING max_id`) and hands them out from memory. One DB round trip per thousand IDs; IDs are numeric and roughly ordered. Used as a fallback when clocks cannot be trusted.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-idgen-q1", "type": "mcq", "prompt": "Why is a random UUIDv4 a poor primary key for a large, write-heavy B-tree table?",
      "options": [
        {"id":"a","text":"UUIDs can collide frequently"},
        {"id":"b","text":"Random keys land on random index pages, causing page splits and poor cache locality, and the key is 128 bits"},
        {"id":"c","text":"Databases cannot index UUID columns"},
        {"id":"d","text":"UUIDs require a central coordinator"}],
      "correct": "b",
      "explanation": "Time-ordered keys append to the right edge of the B-tree; random keys touch pages all over the index. UUIDv7 fixes the ordering, not the size." },
    { "id": "ip45-notes-sd2-idgen-q2", "type": "mcq", "prompt": "A ticket server issues strictly increasing numeric IDs. What is its main weakness?",
      "options": [
        {"id":"a","text":"IDs are not numeric"},
        {"id":"b","text":"It is a single point of failure and a throughput bottleneck"},
        {"id":"c","text":"IDs are 128 bits"},
        {"id":"d","text":"It needs synchronised clocks"}],
      "correct": "b",
      "explanation": "Every ID needs a round trip to one database. Doubling it up (odd/even) restores availability but loses global ordering." }
] }
```

## The Snowflake bit budget

```text
| 1 bit | 41 bits                   | 5 bits     | 5 bits     | 12 bits  |
| sign  | ms since custom epoch     | datacenter | machine    | sequence |
```

- **Sign bit (1):** always 0, so the ID stays positive in signed 64-bit types.
- **Timestamp (41 bits):** milliseconds since a *custom* epoch (Twitter used 4 Nov 2010), not since 1970. `2^41 ms ≈ 2.2 × 10^12 ms ≈ 69.7 years`. Choosing a recent epoch is what buys those 69 years; starting at 1970 would waste about 40 of them.
- **Datacenter + machine (10 bits):** 32 datacenters × 32 machines = 1,024 generators. The split is a choice; one 10-bit "worker id" is equally valid.
- **Sequence (12 bits):** 4,096 IDs per millisecond per machine, about 4 million per second per machine. Resets to 0 every millisecond.

Because the timestamp occupies the high bits, sorting IDs numerically sorts them by creation time (to millisecond precision, and across machines only as well as their clocks agree). You can also extract the creation time from any ID: `(id >> 22) + epoch`.

Bits are a budget you can rebalance. A system with fewer machines but more burst per machine might use 8 machine bits and 14 sequence bits. Say this out loud: it shows you understand the layout instead of reciting it.

```python
import threading
import time

EPOCH_MS = 1288834974657          # custom epoch (Twitter's); pick your own launch date
WORKER_BITS, SEQ_BITS = 10, 12
MAX_WORKER = (1 << WORKER_BITS) - 1
MAX_SEQ = (1 << SEQ_BITS) - 1


class Snowflake:
    def __init__(self, worker_id: int):
        if not 0 <= worker_id <= MAX_WORKER:
            raise ValueError("worker_id out of range")
        self.worker_id = worker_id
        self.last_ms = -1
        self.seq = 0
        self.lock = threading.Lock()

    def next_id(self) -> int:
        with self.lock:
            now = int(time.time() * 1000)
            if now < self.last_ms:
                # Clock moved backwards (NTP step, VM migration). Never issue IDs
                # from the past: they could duplicate IDs already handed out.
                raise RuntimeError(f"clock moved back {self.last_ms - now} ms")
            if now == self.last_ms:
                self.seq = (self.seq + 1) & MAX_SEQ
                if self.seq == 0:                      # 4,096 used this ms
                    while now <= self.last_ms:         # spin until the next ms
                        now = int(time.time() * 1000)
            else:
                self.seq = 0
            self.last_ms = now
            return ((now - EPOCH_MS) << (WORKER_BITS + SEQ_BITS)) \
                | (self.worker_id << SEQ_BITS) | self.seq
```

## The three failure cases interviewers probe

**1. The clock goes backwards.** NTP can step a clock back, and a VM can resume with a stale clock. If the generator keeps issuing IDs, it can reproduce a `(timestamp, worker, sequence)` triple it already used: a duplicate. Options, in order of preference:

- For a small skew (a few ms), wait until the clock catches up to `last_ms`.
- For a large skew, refuse to issue IDs and alert, or fall back to segment allocation.
- Run NTP in *slew* mode (adjust speed gradually) rather than *step* mode, so time never jumps backwards in the first place.

**2. Sequence overflow.** More than 4,096 requests in one millisecond on one machine: wait for the next millisecond (the spin above). If that happens often, you need more machines or more sequence bits.

**3. Two machines with the same worker ID.** This silently produces duplicates and is the most dangerous failure because nothing errors. Worker IDs must be assigned, not configured by hand:

- **ZooKeeper / etcd**: on startup, each node creates an ephemeral sequential node and derives its worker ID from it; the ID is released when the session dies.
- **Kubernetes StatefulSet**: the stable pod ordinal (`app-0`, `app-1`) is the worker ID.
- **Lease in a database**: claim a row `(worker_id, owner, lease_expires_at)` and renew it; refuse to generate if the lease lapses.

Also guard restarts: if a node restarts within the same millisecond it last used (rare but possible), persist `last_ms` or sleep a few ms on startup.

**Multi-datacenter.** Give each datacenter its own range of the worker bits. IDs from two regions remain unique without any cross-region call; ordering across regions is only as good as clock agreement, which is fine for "roughly newest first" and wrong for anything that needs strict causality (use a logical clock or a single sequencer for that).

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-idgen-q3", "type": "mcq", "prompt": "Why does Snowflake use a custom epoch instead of the Unix epoch?",
      "options": [
        {"id":"a","text":"The Unix epoch is not in milliseconds"},
        {"id":"b","text":"41 bits of milliseconds only cover about 69 years, so starting near the system's launch maximises the usable range"},
        {"id":"c","text":"It makes IDs random"},
        {"id":"d","text":"It avoids the need for a sequence number"}],
      "correct": "b",
      "explanation": "2^41 ms is about 69.7 years. Counting from 1970 would already have spent most of that budget." },
    { "id": "ip45-notes-sd2-idgen-q4", "type": "mcq", "prompt": "A generator's clock jumps back 2 seconds after an NTP correction. What should it do?",
      "options": [
        {"id":"a","text":"Keep generating with the new timestamp"},
        {"id":"b","text":"Reset the sequence to 0 and continue"},
        {"id":"c","text":"Stop issuing IDs (or wait/fall back) until time passes the last used timestamp, because continuing could reissue duplicate IDs"},
        {"id":"d","text":"Switch to a different worker ID chosen at random"}],
      "correct": "c",
      "explanation": "Timestamps already used could be reused with the same worker and sequence values. Waiting, refusing, or falling back to range allocation keeps IDs unique." },
    { "id": "ip45-notes-sd2-idgen-q5", "type": "mcq", "prompt": "How many IDs per second can one Snowflake worker produce with a 12-bit sequence?",
      "options": [
        {"id":"a","text":"4,096"},
        {"id":"b","text":"About 4 million"},
        {"id":"c","text":"About 4 billion"},
        {"id":"d","text":"1,024"}],
      "correct": "b",
      "explanation": "4,096 per millisecond × 1,000 ms ≈ 4.1 million per second." }
] }
```

## Interview script

> "I'll use a Snowflake-style 64-bit ID: 41 bits of milliseconds since our own epoch, which lasts about 69 years, 10 bits of worker ID, and a 12-bit per-millisecond sequence, so each worker can mint about 4 million IDs a second with no network call. IDs sort by time, which keeps our B-tree inserts sequential and makes 'newest first' cheap. Worker IDs come from ZooKeeper ephemeral nodes or StatefulSet ordinals, never manual config. If the clock goes backwards, the generator waits or refuses rather than risk a duplicate. If we could accept 128 bits, UUIDv7 would remove worker-ID management entirely."

## Key takeaways

- Four options: multi-master stride, UUID, ticket server, Snowflake; plus UUIDv7 and segment allocation as modern alternatives.
- Snowflake = 1 + 41 + 10 + 12 bits: ~69 years, 1,024 workers, 4,096 IDs per ms per worker.
- Time in the high bits makes IDs sortable and index-friendly; the bit split is a tunable budget.
- The real risks are a backwards clock, sequence overflow, and duplicate worker IDs; assign worker IDs through a coordinator.
