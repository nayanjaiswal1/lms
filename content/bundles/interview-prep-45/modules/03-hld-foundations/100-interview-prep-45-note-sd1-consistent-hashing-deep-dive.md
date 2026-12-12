---
kind: lesson
stable_key: interview-prep-45/note-sd1-consistent-hashing-deep-dive
course: interview-prep-45
section: hld-foundations
section_title: Foundations
section_position: 3
section_group: System Design
title: 'Notes: Consistent Hashing in Code, Its Limits, and Its Alternatives'
position: 100
estimated_minutes: 25
source:
  - knowledge/System Design/Consistent Hashing.md
---

The lesson "Replication, Partitioning, and Sharding" already explains why `hash(key) % N` breaks, how the hash ring works, why virtual nodes matter, and how replicas are placed by walking clockwise. This note goes further. It builds a working ring in Python, gives the cost of each operation, explains who actually moves the data when the ring changes, names the one problem consistent hashing does not solve (hot keys), and covers the alternatives a senior interviewer may ask about: bounded loads, rendezvous hashing, jump hash, Maglev, multi-probe, and Redis Cluster's hash slots.

## How bad is `hash % N`, exactly?

When N changes, a key stays put only if `hash % N_old == hash % N_new`. Going from 4 to 5 servers, that is true for only about 1 key in 5, so about 80% of keys move. In general, going from N to N+1 servers remaps about `N/(N+1)` of all keys.

- **For a cache**, that means nearly every lookup misses at the same moment, and all of that traffic falls through to the database. This is a self-inflicted cache stampede.
- **For a database**, it means almost the entire dataset has to be copied to new machines.

With a ring, adding or removing one node moves only about `K/N` keys (K keys, N nodes), and only to or from the node that changed.

## A working ring in Python

The ring is a sorted list of positions plus a map from position to physical node. Lookup is a binary search for the first position after the key's hash, wrapping to index 0 at the end.

```python
import bisect
import hashlib


class ConsistentHashRing:
    def __init__(self, nodes=None, vnodes=150):
        self.vnodes = vnodes
        self.ring = {}            # position -> physical node
        self.sorted_keys = []     # sorted positions
        for node in nodes or []:
            self.add_node(node)

    def _hash(self, key: str) -> int:
        # md5 is fine here: we need an even spread, not security
        return int(hashlib.md5(key.encode()).hexdigest(), 16)

    def add_node(self, node: str) -> None:
        for i in range(self.vnodes):
            pos = self._hash(f"{node}#{i}")
            if pos not in self.ring:          # ignore the (astronomically rare) position clash
                bisect.insort(self.sorted_keys, pos)
            self.ring[pos] = node

    def remove_node(self, node: str) -> None:
        for i in range(self.vnodes):
            pos = self._hash(f"{node}#{i}")
            if self.ring.get(pos) == node:
                del self.ring[pos]
                self.sorted_keys.pop(bisect.bisect_left(self.sorted_keys, pos))

    def get_node(self, key: str):
        if not self.sorted_keys:
            return None
        idx = bisect.bisect_right(self.sorted_keys, self._hash(key))
        if idx == len(self.sorted_keys):      # past the last position: wrap to the start
            idx = 0
        return self.ring[self.sorted_keys[idx]]

    def get_nodes(self, key: str, replicas: int):
        """First `replicas` distinct physical nodes clockwise (a preference list)."""
        result = []
        n = len(self.sorted_keys)
        if n == 0:
            return result
        idx = bisect.bisect_right(self.sorted_keys, self._hash(key))
        for step in range(n):
            node = self.ring[self.sorted_keys[(idx + step) % n]]
            if node not in result:
                result.append(node)
                if len(result) == replicas:
                    break
        return result


ring = ConsistentHashRing(["cache-a", "cache-b", "cache-c"])
keys = [f"user:{i}" for i in range(10_000)]
before = {k: ring.get_node(k) for k in keys}
ring.add_node("cache-d")
moved = sum(before[k] != ring.get_node(k) for k in keys)
print(f"moved {moved / len(keys):.0%} of keys")   # about 25%: only cache-d's new share
print(ring.get_nodes("user:42", replicas=3))      # three distinct physical nodes
```

Going from 3 to 4 nodes moves about a quarter of the keys, all of them onto the new node. With `hash % N`, the same change would move about three quarters.

| Operation | Cost (N nodes, V virtual nodes each) |
|---|---|
| Lookup | O(log(N·V)) binary search |
| Add or remove a node | O(V·log(N·V)) with a balanced tree; `insort` on a Python list is O(N·V) per insert, fine for small rings |
| Memory | O(N·V) |
| Keys moved per change | about K/N |

**Two rules every client must follow.** All clients must use the same hash function and the same node identifiers. If one client hashes `10.0.0.5` and another hashes `cache-a`, they disagree on where every key lives. Pick a fast, evenly spreading non-cryptographic hash (MurmurHash3, xxHash); MD5 shows up in older systems such as memcached's ketama clients.

## The ring says who owns a key, not who moves the data

When membership changes, something still has to act on it.

- **Caches** usually do nothing. The keys that moved miss once and refill from the source of truth.
- **Databases** stream the affected ranges to the new owner (Cassandra calls this bootstrap streaming). During the handoff, reads may need to check both the old and new owner.
- **Agreeing on membership** is its own problem. Dynamo and Cassandra spread the ring through gossip between nodes. Other systems keep it in a coordination service such as ZooKeeper or etcd, or hide it behind a routing proxy so clients never see the ring at all.

## What consistent hashing does not fix

**Hot keys.** The ring balances the *number of keys* per node, not the *traffic* per key. One viral key still lands on one node and can overload it, whatever hashing scheme you use. The fixes (cache it, split it into salted copies, isolate it) are the hot-spot playbook from "Replication, Partitioning, and Sharding"; they sit outside the ring.

Some load variance also remains even with virtual nodes, and the ring metadata has to stay in sync across every client and node.

## Variants and alternatives

| Variant | Idea | Trade-off |
|---|---|---|
| **Consistent hashing with bounded loads** (Google, 2017) | Each node gets a cap, such as 1.25 times the average load. If the owner is full, keep walking clockwise to the next node with room. | Gives a hard upper bound on any node's load. Used by HAProxy and by Vimeo for video caching. |
| **Rendezvous hashing** (highest random weight) | For each key, compute `hash(key, node)` for every node and pick the highest score. Replication takes the top R scores. | No ring and no virtual nodes, naturally even, minimal movement. Lookup is O(N), fine for tens to hundreds of nodes. |
| **Jump consistent hash** (Google, 2014) | A few lines of arithmetic map a key to a bucket `0..N-1` with no stored state. | Near-perfect balance and no memory, but buckets can only be added or removed at the end. Good for numbered storage shards, not for arbitrary servers that can fail. |
| **Maglev hashing** (Google's load balancer) | Builds a fixed-size lookup table so each lookup is O(1) and very evenly spread. | Slightly more keys move when a backend changes. Envoy offers both `RING_HASH` and `MAGLEV`. |
| **Multi-probe consistent hashing** | One point per node, but each key is hashed several times and goes to the closest node. | Balance similar to virtual nodes with far less memory. |

```python
import hashlib

def rendezvous(key: str, nodes: list[str]) -> str:
    """Highest random weight: every node scores the key, the best score wins."""
    return max(nodes, key=lambda n: hashlib.md5(f"{key}:{n}".encode()).digest())

print(rendezvous("user:42", ["a", "b", "c"]))
```

**Redis Cluster is related but different.** It splits the key space into 16,384 fixed hash slots, computes `CRC16(key) % 16384`, and assigns ranges of slots to nodes. Rebalancing moves whole slots between nodes, not positions on a ring. Hash tags (`{user:42}:cart` and `{user:42}:profile`) force related keys into the same slot so multi-key operations work.

**Where the ring shows up in practice:** Amazon's Dynamo paper (partitioning, preference lists, virtual nodes), Cassandra (token ring, `num_tokens`), Riak, ScyllaDB, memcached client libraries, CDNs mapping content to edge caches, and Nginx, HAProxy and Envoy hash-based load balancing.

## Follow-ups

After the basics (ring, virtual nodes, replicas on the next R distinct nodes), close with the limits and alternatives: hot keys need separate handling, bounded loads give a hard cap, and rendezvous, jump hash, Maglev, or Redis hash slots fit specific cases. When placing replicas, also skip nodes in the same rack or zone.

**Q: How do clients learn the current ring?**
A: Gossip between nodes, a coordination service such as ZooKeeper or etcd, or a routing proxy that owns the ring so clients don't need to.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd1-ch-q1", "type": "mcq",
      "prompt": "A consistent-hash cache cluster has 150 virtual nodes per server and keys are spread evenly, yet one server is overloaded. Monitoring shows a single key receiving 40% of all reads. What is the right fix?",
      "options": [
        {"id":"a","text":"Increase the number of virtual nodes to 500"},
        {"id":"b","text":"Switch from MD5 to MurmurHash3"},
        {"id":"c","text":"Treat it as a hot key: split it into several salted copies, add replicas, or cache it in-process in front of the cluster"},
        {"id":"d","text":"Switch to jump consistent hash"}
      ],
      "correct": "c",
      "explanation": "Consistent hashing balances how many keys each node owns, not how much traffic each key gets. No hashing scheme can spread one key's traffic, so the key itself has to be split, replicated, or cached closer to the callers." }
] }
```
