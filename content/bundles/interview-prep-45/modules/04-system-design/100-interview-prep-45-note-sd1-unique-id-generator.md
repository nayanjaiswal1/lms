---
kind: lesson
stable_key: interview-prep-45/note-sd1-unique-id-generator
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Design a Distributed Unique ID Generator'
position: 100
estimated_minutes: 30
source:
  - knowledge/System Design/ID Generatore.md
---

"Replication, Partitioning, and Sharding" and "Design a Social Media Feed (Twitter/X)" each mention Snowflake-style IDs in one line: timestamp bits, machine bits, and a sequence packed into one integer. This note treats ID generation as a full case study: the requirements and the math behind the bit layout, every common alternative with the reason it loses, a working Snowflake generator, the three failure modes interviewers always probe (clock rollback, sequence overflow, machine-ID reuse after a restart), and the segment-based fallback for when clock dependence is not acceptable.

## Requirements

**Functional**
- Every call returns an ID that is unique across all machines and data centers.
- IDs are roughly sortable by creation time (useful for pagination, "newest first", and append-friendly index inserts).

**Non-functional**
- No collisions, ever.
- No single point of failure: ID generation sits on the write path, so if it fails, every write fails.
- Low latency: no network round trip per ID in the common case.
- Scales horizontally: adding a machine adds capacity.
- Fixed 64-bit numeric value, so it fits a database `bigint`. 128-bit values bloat every index that contains them.

**Capacity, said out loud.** At 10,000 IDs per second system-wide, that is 10 per millisecond. Spread over 10 machines, it is about 1 per millisecond per machine, far below Snowflake's limit of 4,096 per millisecond per machine. Storage is irrelevant here (8 bytes × 10,000/s = 80 KB/s). The hard part is uniqueness and ordering, not volume. Stating this justifies the bit widths instead of just quoting them.

## The alternatives, and why each loses

| Approach | Unique | Time-sortable | Size | Coordination per ID | Main weakness |
|---|---|---|---|---|---|
| Single DB auto-increment | Yes | Yes | 64-bit | One DB | Single point of failure and write bottleneck |
| Multi-master, step k with different offsets | Yes | No, not across servers | 64-bit | None | Adding or removing a server means changing k on every server |
| UUIDv4 | Probabilistically | No | 128-bit | None | Not numeric, not sortable, random inserts fragment B-tree indexes |
| UUIDv7 / ULID | Probabilistically | Yes, to the millisecond | 128-bit | None | Still 128-bit and not a plain integer |
| Redis `INCR` | Yes | Yes | 64-bit | Network call | One logical counter; durability risk on restart |
| Ticket server (Flickr) | Yes | Yes | 64-bit | Network call | Single point of failure; clustering brings back the coordination problem |
| **Snowflake** | Yes | Yes | 64-bit | **None** | Depends on a clock that never goes backwards |
| Segment / range allocation | Yes | Loosely | 64-bit | One call per batch | Weaker ordering across machines |

**Multi-master offsets.** With k servers, server 1 issues 1, k+1, 2k+1, and server 2 issues 2, k+2, 2k+2. Simple, but IDs from different servers interleave out of time order, and changing k is a live migration across every server.

**UUIDv4** is still the right tool when a client must create an ID with no server round trip and order does not matter: idempotency keys and offline-first apps.

**Redis `INCR`** is the answer candidates reach for, because it is atomic and fast. The rebuttal:
- It is one logical counter. Even in Redis Cluster, the counter key lives on one shard, so you have recreated a single point of coordination and failure.
- Durability is a correctness problem, not just a performance one. With AOF fsync every second, a crash can lose the last second of increments. After restart the counter hands out IDs that were already issued.
- It scales only as far as one Redis node's operations per second.

It is fine for low-scale internal tools, not for a no-single-point-of-failure generator.

**UUIDv7 and ULID** put a millisecond timestamp in the high bits followed by random bits, so they sort roughly by time and insert near the end of an index. The correct interview position: "If the requirement were just sortable and unique, UUIDv7 would be a strong zero-coordination choice. Given a 64-bit numeric requirement, it does not qualify."

## Snowflake: the bit layout

```text
| 1 bit | 41 bits                  | 5 bits        | 5 bits     | 12 bits  |
|   0   | ms since custom epoch    | datacenter id | machine id | sequence |
```

- **Sign bit, always 0**, so the value is positive in a signed 64-bit integer.
- **41 bits of timestamp:** 2^41 milliseconds is about 69.7 years.
- **Use a custom epoch,** such as the service's launch date. Counting from the Unix epoch (1970) would already have used more than 55 of those 69.7 years, so the timestamp would overflow around 2039.
- **5 + 5 bits:** 32 data centers × 32 machines = 1,024 generators.
- **12 bits of sequence:** 4,096 IDs per millisecond per machine. It resets to 0 every new millisecond.

Throughput ceiling: 4,096 × 1,000 × number of machines per second. For 10,000 IDs per second, a single machine has more than enough headroom; run a few for availability.

```python
import threading
import time

EPOCH_MS = 1_704_067_200_000      # 2024-01-01T00:00:00Z, the service's own epoch
MAX_SEQ = (1 << 12) - 1           # 4095


class ClockMovedBackwards(Exception):
    pass


class Snowflake:
    def __init__(self, datacenter_id: int, machine_id: int, max_wait_ms: int = 10):
        if not (0 <= datacenter_id < 32 and 0 <= machine_id < 32):
            raise ValueError("datacenter_id and machine_id must be in 0..31")
        self.dc = datacenter_id
        self.machine = machine_id
        self.max_wait_ms = max_wait_ms
        self.last_ms = -1
        self.seq = 0
        self.lock = threading.Lock()

    @staticmethod
    def _now_ms() -> int:
        return time.time_ns() // 1_000_000

    def next_id(self) -> int:
        with self.lock:
            now = self._now_ms()
            if now < self.last_ms:                       # clock rolled back
                drift = self.last_ms - now
                if drift > self.max_wait_ms:
                    raise ClockMovedBackwards(f"clock is {drift} ms behind")
                while now < self.last_ms:                # short rollback: wait it out
                    now = self._now_ms()
            if now == self.last_ms:
                self.seq = (self.seq + 1) & MAX_SEQ
                if self.seq == 0:                        # 4096 IDs used this ms
                    while now <= self.last_ms:           # spin until the next ms
                        now = self._now_ms()
            else:
                self.seq = 0
            self.last_ms = now
            return ((now - EPOCH_MS) << 22) | (self.dc << 17) | (self.machine << 12) | self.seq


def decode(snowflake_id: int) -> dict:
    return {
        "ms": (snowflake_id >> 22) + EPOCH_MS,
        "datacenter": (snowflake_id >> 17) & 0x1F,
        "machine": (snowflake_id >> 12) & 0x1F,
        "seq": snowflake_id & 0xFFF,
    }


gen = Snowflake(datacenter_id=1, machine_id=7)
ids = [gen.next_id() for _ in range(10_000)]
assert len(set(ids)) == len(ids) and ids == sorted(ids)
print(decode(ids[-1]))
```

## The three failure modes

### 1. The clock goes backwards

NTP corrections, VM migrations, or a manual change can move the wall clock back. Reusing a past millisecond with a sequence number already issued produces a duplicate.

- **Detect:** keep `last_ms` in memory; `now < last_ms` means a rollback.
- **Mitigate:** for a short rollback, wait until the clock catches up (the default). For a long one, refuse to issue IDs and let the load balancer route around this node. Some production forks keep a small "rollback counter" in spare bits instead of blocking.
- **Prevent at the infrastructure level:** configure NTP to slew (adjust gradually) rather than step the clock.
- **The restart case:** `last_ms` lives in memory and is lost on a crash. If the clock stepped back while the process was down, a fresh start would happily reissue old IDs. Fix: periodically write `last_ms` to local disk, and on startup refuse to serve until the clock is past the saved value.

### 2. More than 4,096 IDs in one millisecond

The 12-bit sequence would wrap to 0 and collide with an ID from the same millisecond. The generator instead spins until the clock ticks to the next millisecond, then resets the sequence. That makes 4,096 per millisecond a hard per-machine cap; more throughput means more machines or a wider sequence field (taken from other bits).

### 3. Two machines with the same machine ID

Two live generators sharing a datacenter and machine ID will collide.

- **Static configuration** is simple but one copy-paste mistake creates duplicates.
- **Registration in ZooKeeper or etcd at boot** is better: the machine claims a free ID as an ephemeral node, once, off the hot path.
- **The container trap:** an ephemeral node lives as long as its ZooKeeper session, not its process. A pod that crashes and restarts quickly may find its old ID still held by the not-yet-expired session, or race another pod for a "first free" slot. Bind the ID to a stable identity instead, such as a StatefulSet ordinal or a value stored on a persistent volume, so a restarted pod deterministically reclaims its own ID.
- If the registry is briefly down during a restart, use the locally cached ID and retry registration with backoff rather than blocking startup forever.

## When clock dependence is unacceptable: segment allocation

A central database-backed allocator hands each app node a range, such as 100,001 to 200,000. The node issues IDs from memory and only calls the allocator when a range runs out. Meituan's Leaf adds **double buffering**: once a fixed share of the current segment is used (10% by default), it fetches the next segment in the background so the node never blocks.

- Pros: no clock dependency, numeric, simple, one network call per thousands of IDs.
- Cons: IDs are ordered within one node's segment but not across nodes at the same instant. The allocator database is a soft dependency, softened by the prefetch.

The same idea appears as a **Key Generation Service** in "Design a URL Shortener".

## Multiple data centers

The datacenter bits already handle this. Each data center has its own value and machine IDs are scoped within it, so no cross-region coordination is needed per ID.

## Quick answers to the usual follow-ups

**Q: Why not UUID?**
A: 128-bit, not numeric, not sortable, and random primary keys fragment B-tree indexes.

**Q: Why not UUIDv7?**
A: It fixes sortability, but it is still 128-bit and not a plain integer, so it fails a `bigint` requirement. If that requirement were relaxed, it would be a good choice.

**Q: Why not a single Redis counter?**
A: It is a single coordination point, and a crash can lose recent increments and reissue IDs.

**Q: What if the clock moves backwards while running?**
A: Detect it with `last_ms`; wait out short rollbacks, refuse to serve on long ones.

**Q: What if the clock was behind after a restart?**
A: Checkpoint `last_ms` to disk and refuse to serve until the clock passes it.

**Q: How does a machine get its ID?**
A: Registration in ZooKeeper or etcd at boot, tied to a stable identity rather than the first free slot.

**Closing summary to say:** "Single-server auto-increment neither scales nor survives failure. A central counter reintroduces coordination and a durability risk. UUIDs give up compactness and ordering; UUIDv7 fixes ordering but not size. Snowflake gives 64-bit, time-ordered IDs with no coordination per ID. Its risks, clock rollback and sequence overflow, are handled with bounded detection logic. If clock dependence is unacceptable, segment allocation is the fallback."

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd1-idgen-q1", "type": "mcq",
      "prompt": "A Snowflake generator restarts after a crash. While it was down, NTP stepped the machine's clock back by 2 seconds. What prevents duplicate IDs?",
      "options": [
        {"id":"a","text":"Nothing is needed, because the sequence counter resets to 0 on restart"},
        {"id":"b","text":"The in-memory last timestamp check catches it"},
        {"id":"c","text":"Periodically checkpointing the last used timestamp to local disk, and refusing to serve on startup until the clock passes that value"},
        {"id":"d","text":"Using the Unix epoch instead of a custom epoch"}
      ],
      "correct": "c",
      "explanation": "The in-memory last timestamp is lost in the crash, so the restarted process cannot detect the rollback. Only a value persisted before the crash tells it that the current clock is behind IDs it already issued." }
] }
```
