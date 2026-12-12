---
kind: lesson
stable_key: interview-prep-45/note-sd2-key-value-store
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Design a Distributed Key-Value Store'
position: 120
estimated_minutes: 30
source:
  - knowledge/System Design/Rough/alex-xu-vol1-notes.md
---

"Design a key-value store like Dynamo or Cassandra" is a classic case study that this module does not otherwise cover. Most of its ingredients are taught separately in the Foundations module: consistent hashing and virtual nodes (Replication and Sharding), quorums, read repair, anti-entropy and conflict resolution (CAP and Consistency), and the LSM-tree write path (Choosing Storage). This note assembles them into one end-to-end design and adds the pieces those lessons do not teach: how replicas are placed on the ring, how nodes detect failures with gossip, how a sloppy quorum keeps writes flowing during an outage, how vector clocks actually detect a conflict, and the full read and write paths on a single node.

## Requirements

- API: `put(key, value)` and `get(key)`. Values are small (under ~10 KB).
- Store more data than fits on one machine; scale by adding nodes, with automatic rebalancing.
- Highly available: keep accepting reads and writes even when some nodes or a network link fail.
- Tunable consistency: callers choose per request how strong a read or write must be.
- Low latency (single-digit ms at p99).

Because availability during failures is a hard requirement, this is an **AP-leaning** design that offers stronger consistency on request. Say that early: it explains every later choice.

## Building blocks at a glance

| Goal | Technique |
| --- | --- |
| Spread data across nodes | Consistent hashing with virtual nodes |
| Survive node and DC failures | Replicate each key to N nodes in distinct failure domains |
| Tune consistency per request | Quorum: N, W, R |
| Keep writing through a temporary failure | Sloppy quorum + hinted handoff |
| Detect conflicting concurrent writes | Vector clocks (or LWW if loss is acceptable) |
| Detect failed nodes without a master | Gossip protocol |
| Repair replicas after long failures | Anti-entropy with Merkle trees |
| Fast writes on each node | Commit log + memtable + SSTables (LSM-tree) |

## Partitioning and replica placement

Keys are hashed onto a ring; each physical node owns many virtual-node positions. The node owning a key's position is its **coordinator**, but the key is stored on **N** nodes.

To choose the N replicas, walk clockwise from the key's position and take the first N **distinct physical nodes**, skipping virtual nodes that belong to a server already chosen. Without that skip, two of the three "replicas" could live on the same machine, and one disk failure would lose two copies. The list of N nodes for a key range is called its **preference list**.

Extend the same rule to failure domains: prefer replicas in different racks, and for disaster tolerance, different data centers.

Any node can receive a client request. It either acts as coordinator for that key or forwards to one (a "partition-aware" client library can route directly and save a hop).

## Quorum settings in practice

With N replicas, a write waits for W acknowledgements and a read for R responses. `W + R > N` makes the read and write sets overlap, so a read sees the latest acknowledged write (absent sloppy quorum, below).

| Setting | Effect |
| --- | --- |
| N=3, W=2, R=2 | Balanced default; tolerates one slow or failed replica on both paths |
| W=1, R=3 | Fast writes, slow reads |
| W=3, R=1 | Fast reads, slow writes; a single failed replica blocks writes |
| W=1, R=1 | Fastest, eventual consistency only |

The coordinator sends the request to all N replicas and returns as soon as W (or R) reply, so latency is set by the W-th fastest replica, not the slowest.

## Sloppy quorum and hinted handoff

A strict quorum requires W acknowledgements from the key's *own* N replicas. If two of three are down, writes fail: unacceptable for an always-writable store.

A **sloppy quorum** accepts acknowledgements from the first W *healthy* nodes further along the ring. Example with N=3, preference list `[A, B, C]`, and B down: the write goes to A, C, and D. D stores the value with a **hint**: "this belongs to B." When gossip reports B healthy again, D pushes the value to B and deletes its copy. This is **hinted handoff**.

The trade-off to state plainly: during the outage, a read quorum drawn from `[A, B, C]` might not overlap the write set `{A, C, D}` in the way `W + R > N` assumes, so sloppy quorum weakens the consistency guarantee in exchange for availability. Hinted handoff covers short outages; for long ones, anti-entropy repairs the gaps.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-kv-q1", "type": "mcq", "prompt": "When choosing N replicas by walking the ring, why skip virtual nodes that belong to an already chosen server?",
      "options": [
        {"id":"a","text":"To make the ring smaller"},
        {"id":"b","text":"Otherwise several replicas could land on one physical machine, so one hardware failure loses multiple copies"},
        {"id":"c","text":"Virtual nodes cannot store data"},
        {"id":"d","text":"To reduce gossip traffic"}],
      "correct": "b",
      "explanation": "Replicas only protect you if they fail independently; that requires distinct physical nodes, ideally in distinct racks or DCs." },
    { "id": "ip45-notes-sd2-kv-q2", "type": "mcq", "prompt": "Replica B is down. Under a sloppy quorum, what happens to a write for B's key range?",
      "options": [
        {"id":"a","text":"The write is rejected"},
        {"id":"b","text":"Another healthy node accepts it with a hint and forwards it to B when B recovers"},
        {"id":"c","text":"The write is queued on the client"},
        {"id":"d","text":"B's data is permanently moved to another node"}],
      "correct": "b",
      "explanation": "That is hinted handoff: availability now, delivery to the rightful owner later." }
] }
```

## Detecting failures with gossip

With hundreds of nodes and no master, how does a node learn that another one is dead? All-to-all heartbeats cost O(n²) messages. **Gossip** scales instead:

1. Each node keeps a membership list: `node_id → (heartbeat_counter, last_updated_local_time)`.
2. Each node periodically increments its own counter.
3. Every second or so, each node sends its list to a few random peers.
4. A receiver merges: for each node, keep the higher heartbeat counter and stamp it with local time.
5. If a node's counter has not increased for a timeout period, mark it as suspected down.

Information spreads epidemically in O(log n) rounds, and one node's opinion is never trusted alone: a node is declared down only when its heartbeat stops advancing *everywhere*, which avoids false positives from a single broken link.

```python
def merge_membership(local: dict, incoming: dict, now: float) -> None:
    """local/incoming: node_id -> (heartbeat, last_seen_local_time)."""
    for node, (hb, _) in incoming.items():
        if node not in local or hb > local[node][0]:
            local[node] = (hb, now)          # newer heartbeat: refresh local timestamp

def suspected_down(local: dict, now: float, timeout: float) -> list[str]:
    return [n for n, (_, seen) in local.items() if now - seen > timeout]
```

## Detecting conflicts with vector clocks

Because writes can succeed on different replicas during a partition, two clients can update the same key concurrently. A **vector clock** is a list of `(node, counter)` pairs attached to each value. A node handling a write increments its own counter.

Worked example:

```text
1. Client writes D1 via node Sx          D1 = {Sx:1}
2. Client updates via Sx                 D2 = {Sx:2}          (D2 descends from D1)
3. Partition. Client A updates via Sy    D3 = {Sx:2, Sy:1}
4.            Client B updates via Sz    D4 = {Sx:2, Sz:1}
5. A read sees D3 and D4.
```

Version X is an **ancestor** of Y if every counter in X is less than or equal to the matching counter in Y; then Y simply replaces X. If neither dominates (D3 has `Sy:1` that D4 lacks, and vice versa), they are **siblings**: a real conflict. The store returns both to the client, which merges them (for example, a shopping cart takes the union) and writes back `{Sx:3, Sy:1, Sz:1}` via Sx.

```python
def compare(a: dict, b: dict) -> str:
    keys = a.keys() | b.keys()
    a_le_b = all(a.get(k, 0) <= b.get(k, 0) for k in keys)
    b_le_a = all(b.get(k, 0) <= a.get(k, 0) for k in keys)
    if a_le_b and b_le_a:
        return "equal"
    if a_le_b:
        return "a_before_b"      # b supersedes a
    if b_le_a:
        return "b_before_a"
    return "concurrent"          # siblings: application must merge
```

Downsides to mention: the client must implement merge logic, and the clock grows with every node that ever coordinated a write (Dynamo trims the oldest entries past a threshold, accepting rare false conflicts). Many systems pick last-write-wins instead and accept silent data loss on concurrent writes; say which one your product can tolerate.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-kv-q3", "type": "mcq", "prompt": "Version A has clock {S1:2, S2:1} and version B has {S1:2, S3:1}. What is their relationship?",
      "options": [
        {"id":"a","text":"A is an ancestor of B"},
        {"id":"b","text":"B is an ancestor of A"},
        {"id":"c","text":"They are concurrent siblings; a conflict the application must resolve"},
        {"id":"d","text":"They are equal"}],
      "correct": "c",
      "explanation": "A has S2:1 which B lacks, and B has S3:1 which A lacks. Neither dominates." },
    { "id": "ip45-notes-sd2-kv-q4", "type": "mcq", "prompt": "Why use gossip for failure detection instead of every node pinging every other node?",
      "options": [
        {"id":"a","text":"Gossip is strongly consistent"},
        {"id":"b","text":"All-to-all heartbeats cost O(n²) messages; gossip spreads membership in O(log n) rounds with a few messages per node per round, and avoids trusting a single node's view"},
        {"id":"c","text":"Gossip needs a master node"},
        {"id":"d","text":"Pings do not work across data centers"}],
      "correct": "b",
      "explanation": "Gossip scales and is decentralised; a node is declared down only when its heartbeat stops advancing across the cluster." }
] }
```

## Permanent failures: anti-entropy with Merkle trees

Hinted handoff only covers short outages. After a node is down for hours (or replaced), its replicas have drifted. Comparing every key between two replicas would move the whole dataset over the network.

Instead, each replica builds a **Merkle tree** per key range: leaves are hashes of buckets of keys, each parent is the hash of its children. Two replicas compare root hashes; if equal, the range is identical. If not, they compare children and descend only into subtrees whose hashes differ, ending at the few buckets that actually need syncing. Data transferred is proportional to the *differences*, not the dataset size.

## Inside one node: write and read paths

**Write path**

1. Append the write to the **commit log** on disk (sequential write, for durability).
2. Insert into the **memtable**, an in-memory sorted structure.
3. When the memtable fills, flush it to disk as an immutable, sorted **SSTable**.
4. Background **compaction** merges SSTables and drops overwritten values and tombstones.

**Read path**

1. Check the memtable; if found, return.
2. Otherwise, for each SSTable from newest to oldest, ask its **Bloom filter** "might this key be here?" and skip files that answer "definitely not."
3. Read the key from the first SSTable that has it (a sparse index inside the file locates the block).

A row cache in front of step 1 is optional for hot keys.

## Trade-offs and follow-up questions

| Decision | Gain | Cost |
| --- | --- | --- |
| Leaderless replication with quorums | No failover step; any replica can serve | Conflicts are possible and must be resolved |
| Sloppy quorum | Writes succeed through node failures | Weaker guarantee than `W + R > N` during outages |
| Vector clocks | Never silently lose a concurrent write | Client-side merge logic; clock growth |
| LSM storage | Very fast sequential writes | Read amplification, compaction overhead |

**Q: How do you add a node without downtime?**
A: It takes ownership of new virtual-node positions on the ring; only the key ranges adjacent to those positions stream over from their current owners (about 1/n of the data), while reads and writes continue against the old owners until the transfer completes.

**Q: How would you offer a strongly consistent read for one critical key?**
A: Use `R = N` (or `W + R > N` with a strict, not sloppy, quorum), and accept that the read fails or waits if enough replicas are unreachable. That is choosing CP for that request.

**Q: How do you handle a data-center outage?**
A: Replicate each key to nodes in multiple DCs, use DC-local quorums (like Cassandra's `LOCAL_QUORUM`) for normal latency, and let async cross-DC replication plus anti-entropy converge the regions.

## Key takeaways

- Assemble the design from: consistent hashing, N distinct-physical-node replicas, quorum (N, W, R), sloppy quorum + hinted handoff, vector clocks, gossip, Merkle-tree anti-entropy, LSM storage.
- Replica placement must skip virtual nodes of servers already chosen.
- Gossip gives decentralised failure detection; vector clocks distinguish "newer" from "concurrent."
- Sloppy quorum trades consistency for availability during failures; say so explicitly.
