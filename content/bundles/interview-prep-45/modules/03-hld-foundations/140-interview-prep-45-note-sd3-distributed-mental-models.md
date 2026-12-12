---
kind: lesson
stable_key: interview-prep-45/note-sd3-distributed-mental-models
course: interview-prep-45
section: hld-foundations
section_title: Foundations
section_position: 3
section_group: System Design
title: 'Notes: Mental Models the Foundations Leave Out'
position: 140
estimated_minutes: 30
source:
  - knowledge/System Design/Rough/interview-guide.md
  - knowledge/System Design/Rough/roadmap-mental-models.md
  - knowledge/System Design/Rough/roadmap-implementation.md
---

The foundation lessons already cover scaling, caching, storage, consistency, messaging, reliability and observability in depth. This note adds six tools that sit between them and come up as senior-level follow-ups: the fallacies of distributed computing, Little's Law for sizing pools and spotting overload, multi-window burn-rate alerting (building on the error budget from "Reliability, Resilience, and Rate Limiting"), how to split a monolith into services, Lambda vs Kappa data pipelines, and how search ranking works (BM25 and hybrid search). Each section ends with the sentence to say in an interview.

## The eight fallacies of distributed computing

These are eight assumptions that engineers moving from one machine to many tend to make without noticing. Every one of them is false, and most production incidents trace back to one of them.

| Fallacy | What is actually true | What the design needs |
|---|---|---|
| The network is reliable | Packets drop, connections reset, whole zones go dark | Timeouts, retries with backoff, idempotent operations |
| Latency is zero | A cross-region call costs ~150 ms, many times more than a local call | Batch calls, cache, keep chatty calls inside one region |
| Bandwidth is infinite | Large payloads saturate links and cost money | Compression, pagination, sending deltas instead of full objects |
| The network is secure | Traffic inside your own data centre can be read or spoofed | TLS everywhere, mTLS between services, zero-trust |
| Topology doesn't change | Instances come and go every minute with autoscaling | Service discovery and health checks, never hardcoded IPs |
| There is one administrator | Many teams, vendors and clouds each own a piece | Clear ownership, contracts, versioned APIs |
| Transport cost is zero | Serialisation burns CPU, and egress traffic is billed | Efficient formats (Protobuf), co-locating chatty services |
| The network is homogeneous | Mixed hardware, protocols, client versions | Standard protocols, backward-compatible changes |

**Interview line:** "Because the network is not reliable, every remote call in this design has a timeout, a bounded retry with jitter, and an idempotency key, so a retry can never double-apply."

## Little's Law: sizing pools and seeing overload coming

For any stable system:

```text
L = λ × W

L = average number of requests in flight (concurrency)
λ = arrival rate (requests per second)
W = average time each request spends in the system (seconds)
```

It needs no assumptions about the traffic shape, which is why it is so useful on a whiteboard.

**Sizing a pool.** An API receives 2,000 requests per second and each request takes 200 ms. In-flight requests = 2,000 × 0.2 = **400**. You need at least 400 worker slots (threads, coroutines or connections) across the fleet, plus headroom for peaks.

**Sizing a database connection pool.** The service runs 5,000 queries per second at 10 ms each: 5,000 × 0.01 = **50** connections busy on average. A pool of 500 per instance is waste; it also makes the database itself slower, since each connection costs it memory and context switches.

**Why a slow dependency takes everything down.** Keep λ at 2,000/s but let a downstream call slow from 200 ms to 2 s. L jumps from 400 to **4,000**. Threads, sockets and memory run out, new requests queue, W grows further, and the service falls over even though its own code did nothing wrong. This is the arithmetic behind timeouts and load shedding: capping W caps L.

```python
def required_concurrency(rps: float, latency_ms: float, headroom: float = 1.5) -> int:
    """Little's Law with a safety margin for bursts."""
    in_flight = rps * (latency_ms / 1000)
    return int(in_flight * headroom) + 1

required_concurrency(2_000, 200)   # 601
required_concurrency(2_000, 2_000) # 6001: why a slow dependency exhausts the pool
```

**Interview line:** "By Little's Law, at 2,000 RPS and 200 ms we hold about 400 requests in flight, so I'd size the worker pool around 600 and put a 1-second timeout on the downstream call so a slowdown can't push us to thousands."

## Multi-window burn-rate alerting

An error budget says how much failure the SLO allows. **Burn rate** says how fast you are spending it:

```text
burn rate = observed error rate / error rate the SLO allows

SLO 99.9%  -> allowed error rate 0.1%
observed 1.44% errors -> burn rate 14.4
```

A burn rate of 1 uses exactly the whole budget over the SLO window (say 30 days). A burn rate of 14.4 sustained for one hour spends 14.4 × 1 / 720 hours = **2%** of the month's budget in that hour.

Alerting on a single threshold fails both ways: a low threshold pages on every blip, and a high one misses a slow leak. The standard fix pairs a long window (is this real?) with a short window (is it still happening?):

| Severity | Burn rate | Long window | Short window | Budget spent when it fires |
|---|---|---|---|---|
| Page | 14.4 | 1 hour | 5 minutes | 2% |
| Page | 6 | 6 hours | 30 minutes | 5% |
| Ticket | 1 | 3 days | 6 hours | 10% |

An alert fires only when **both** windows exceed the burn rate. The long window stops a 30-second spike from paging anyone; the short window makes the alert clear quickly once the problem is fixed.

**Interview line:** "I'd alert on SLO burn rate, not raw error count: page when we burn budget 14 times faster than allowed over both the last hour and the last five minutes, and open a ticket for a slow burn over three days."

## Splitting a monolith into services

"Notes: Scaling Evolution, Microservices Trade-offs, and Write-path Gotchas" covers when to split (gains, costs, the modular monolith default). This section covers how to draw the boundaries and migrate.

**Start from the domain, not the tech layers.** A *bounded context* is a part of the business where words have one meaning: "order" in Checkout (items, price, payment) is not the same thing as "order" in Shipping (parcels, address, carrier). Each bounded context is a candidate service. Splitting by technical layer (a "database service", a "validation service") produces services that must all change together for every feature.

**Conway's Law.** A system's structure ends up mirroring the communication structure of the teams that build it. Use it on purpose: one team owns one service end to end. Three teams sharing one service will produce a tangled service; one team owning six tiny services will produce a slow team.

**Each service owns its data.** The *shared database anti-pattern* is two services reading and writing the same tables. It looks convenient, but any schema change now needs both teams, and neither service can be deployed or scaled on its own. Other services get data through the owner's API or by consuming its events.

**Migrate with the Strangler Fig pattern.** Never rewrite everything at once.

```text
                ┌──────────────► New Billing service (owns billing DB)
Client ─► Router/Gateway
                └──────────────► Monolith (everything else)

1. Put a router in front of the monolith.
2. Build one capability (e.g. billing) as a new service.
3. Route that capability's traffic to the new service; keep the rest on the monolith.
4. Repeat until the monolith is empty, then delete it.
```

Pick the first service to extract by: a clear boundary, few inbound dependencies, and a real reason to separate (different scaling needs, different release cadence, or a team blocked by the monolith).

**Anti-corruption layer (ACL).** When a new service has to talk to the old monolith or a legacy vendor, put a translation layer between them so the old model's odd names and shapes don't leak into the new domain model.

**Backend for Frontend (BFF).** A mobile app and a web dashboard need different shapes of the same data. Instead of one general API that fits neither, each client type gets a thin backend that aggregates calls and returns exactly what that screen needs. Keep business rules in the core services; the BFF only composes and reshapes.

**Interview line:** "I'd start as a modular monolith with module boundaries along bounded contexts, and extract a service with the Strangler Fig pattern only when one context needs independent scaling or release cadence, giving it its own database."

## Lambda vs Kappa architecture

The "Design an Analytics Pipeline" case study introduces Lambda (a stream path plus a batch path). Kappa is the alternative interviewers push on. Both answer: how do you get fresh results from a stream and correct results over history?

| | Lambda | Kappa |
|---|---|---|
| Paths | Batch layer (recompute everything periodically) + speed layer (stream, approximate, recent) merged at query time | One streaming path only |
| Reprocessing | Rerun the batch job | Replay the log (e.g. Kafka with long retention) through a new version of the stream job |
| Cost | Two codebases with the same logic, which drift apart | One codebase; needs a replayable log and a stream engine (Flink, Kafka Streams) |
| Pick when | Batch logic is heavy (ML training, complex joins over years of data) | The logic can be expressed as a stream and the log can be retained or tiered |

**Interview line:** "I'd go Kappa: one Flink job reading from Kafka with long retention; if the logic changes, I deploy a new job that replays from offset zero into a new table, then switch reads over."

## How search ranking works: inverted index, BM25, hybrid search

The case studies use an inverted index (a map from each word to the list of documents containing it) without explaining ranking. Finding matching documents is the easy part; ordering them is the actual product.

**BM25** is the default scoring function in Elasticsearch, OpenSearch and Lucene. For each query term it combines three ideas:

```text
score(doc, query) = Σ over terms t in query:
    IDF(t) × tf × (k1 + 1) / (tf + k1 × (1 − b + b × doc_len / avg_doc_len))

tf      = how often t appears in this document
IDF(t)  = rarer terms count more ("raft" beats "the")
k1≈1.2  = term-frequency saturation: the 10th mention adds far less than the 2nd
b≈0.75  = length normalisation: a long document isn't rewarded just for being long
```

BM25 is lexical: it matches exact words. It fails on synonyms ("car" vs "automobile") and on meaning ("how do I cancel" vs "stop my subscription").

**Semantic (vector) search** embeds the query and documents as vectors and finds nearest neighbours with an approximate index such as HNSW. It catches meaning but misses exact identifiers like error codes, SKUs and names.

**Hybrid search** runs both and merges the ranked lists. The simplest robust merge is **Reciprocal Rank Fusion (RRF)**, which uses only positions, so you never need to compare a BM25 score with a cosine similarity:

```python
def rrf(rankings: list[list[str]], k: int = 60) -> list[str]:
    """Merge several ranked lists of doc ids. k dampens the weight of top ranks."""
    scores: dict[str, float] = {}
    for ranking in rankings:
        for rank, doc_id in enumerate(ranking, start=1):
            scores[doc_id] = scores.get(doc_id, 0.0) + 1.0 / (k + rank)
    return sorted(scores, key=scores.get, reverse=True)

rrf([["d3", "d1", "d7"],     # BM25 results
     ["d1", "d9", "d3"]])    # vector results
# ['d1', 'd3', 'd9', 'd7']: documents both retrievers like rise to the top
```

A production pipeline usually adds a third stage: a **cross-encoder re-ranker** that scores the top 50 to 100 merged candidates against the query. It is too slow to run over the whole corpus but far more accurate on a short list.

**Zero-downtime reindexing.** Changing analysers or mappings means rebuilding the index. Build a new index in the background, dual-write new documents to both, then flip an alias from the old index to the new one in one atomic step.

**Interview line:** "Retrieval is BM25 plus vector search merged with reciprocal rank fusion, then a cross-encoder re-ranks the top 50; reindexing goes to a new index behind an alias so we can swap with no downtime."

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd3-mm-q1", "type": "mcq",
      "prompt": "A service handles 1,000 requests per second at 100 ms each. A dependency slows so each request now takes 3 seconds. By Little's Law, roughly how many requests are in flight now?",
      "options": [
        {"id":"a","text":"100"},
        {"id":"b","text":"300"},
        {"id":"c","text":"3,000"},
        {"id":"d","text":"30,000"}
      ], "correct": "c",
      "explanation": "L = λ × W = 1,000 × 3 = 3,000, up from 100. That jump is what exhausts thread and connection pools, which is why timeouts cap W." },
    { "id": "ip45-note-sd3-mm-q2", "type": "mcq",
      "prompt": "Why do burn-rate alerts require both a long window and a short window to exceed the threshold?",
      "options": [
        {"id":"a","text":"The long window filters out brief spikes; the short window makes the alert stop soon after the problem is fixed"},
        {"id":"b","text":"Two windows double the error budget"},
        {"id":"c","text":"The short window measures latency and the long window measures errors"},
        {"id":"d","text":"It lets the SLO target change during an incident"}
      ], "correct": "a",
      "explanation": "The long window proves the problem is significant; the short window proves it is still happening, so the alert resets quickly after recovery." },
    { "id": "ip45-note-sd3-mm-q3", "type": "mcq",
      "prompt": "Two services read and write the same orders table. What is the main problem?",
      "options": [
        {"id":"a","text":"Postgres cannot handle two clients"},
        {"id":"b","text":"Neither service can change the schema, deploy or scale independently; they are one service split in two"},
        {"id":"c","text":"Reads become eventually consistent"},
        {"id":"d","text":"It forces the use of two-phase commit"}
      ], "correct": "b",
      "explanation": "This is the shared database anti-pattern. One service should own the table and expose it through an API or events." },
    { "id": "ip45-note-sd3-mm-q4", "type": "mcq",
      "prompt": "Why does reciprocal rank fusion use rank positions instead of raw scores?",
      "options": [
        {"id":"a","text":"Raw scores are always zero for vector search"},
        {"id":"b","text":"BM25 scores and cosine similarities are on different, incomparable scales; ranks are comparable"},
        {"id":"c","text":"Ranks are cheaper to store"},
        {"id":"d","text":"It removes the need for an inverted index"}
      ], "correct": "b",
      "explanation": "A BM25 score of 12 and a cosine of 0.83 cannot be added meaningfully. RRF sums 1/(k + rank) from each list, which needs no score calibration." }
] }
```

## Quick recap

```text
8 fallacies   : network unreliable, latency > 0, bandwidth finite, insecure,
                topology changes, many admins, transport costs, heterogeneous
Little's Law  : L = λ × W  -> pool size; slow dependency => L explodes => cap W
Burn rate     : error rate / allowed rate; page 14.4x (1h & 5m), 6x (6h & 30m);
                ticket 1x (3d & 6h)
Microservices : split by bounded context, one team per service, own your data,
                Strangler Fig to migrate, ACL for legacy, BFF per client type
Lambda/Kappa  : batch+speed (two codebases) vs one stream + replayable log
Search        : inverted index -> BM25 (IDF, tf saturation, length norm)
                + vectors (HNSW) -> RRF merge -> cross-encoder re-rank
```
