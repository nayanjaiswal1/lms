---
kind: lesson
stable_key: interview-prep-45/note-sd2-web-crawler
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Design a Web Crawler'
position: 121
estimated_minutes: 30
source:
  - knowledge/System Design/Rough/alex-xu-vol1-notes.md
---

"Design a web crawler" is a frequently asked case study that this module's other designs do not cover. It reuses tools you already know (queues, Bloom filters from the Caching lesson, consistent hashing, content hashing like the File Storage design), but its hard part is unique: crawling the whole web fast while being *polite* to every individual website and not getting trapped by pages designed to never end. This note walks the full design in the module's usual order.

## Requirements

Clarify the purpose first: search indexing, web archiving, data mining, or copyright monitoring each change priorities. Assume search indexing.

**Functional**

- Start from a set of seed URLs, download pages, extract links, and keep going.
- Store HTML for the indexer; HTML only (no images or video).
- Re-crawl pages periodically to keep content fresh.
- Skip duplicate content.

**Non-functional**

- **Scalable**: billions of pages, crawled in parallel by many workers.
- **Robust**: survives malformed HTML, unresponsive servers, crashes, and malicious traps.
- **Polite**: never floods a single website.
- **Extensible**: adding a new content type (say, PDFs) should mean adding a module, not redesigning.

## Estimates

- 1 billion pages per month: `10^9 / (30 × 86,400) ≈ 400` pages/sec; peak ~800.
- Average page ~500 KB: `10^9 × 500 KB = 500 TB` per month.
- Five-year retention: `500 TB × 12 × 5 = 30 PB`.

Bandwidth: `400 × 500 KB ≈ 200 MB/s` ≈ 1.6 Gbps sustained, which tells you the download tier must be spread across many machines and, ideally, regions.

## High-level design

```text
Seed URLs
   │
   ▼
URL Frontier ──► HTML Downloader ◄──► DNS Resolver (cached)
   ▲                  │
   │                  ▼
   │            Content Parser ──► Content Seen? ──(new)──► Content Storage
   │                                                     │
   │                                                     ▼
   │                                               URL Extractor
   │                                                     │
   │                                                     ▼
   │                                                URL Filter
   │                                                     │
   └──────────────(new)─────────── URL Seen? ◄────────────┘
                                       │
                                  URL Storage
```

| Component | Job |
| --- | --- |
| Seed URLs | Starting points; chosen per country or per topic to reach the web quickly |
| URL Frontier | The to-download queue; enforces politeness, priority, and freshness |
| HTML Downloader | Fetches pages; checks `robots.txt` first |
| DNS Resolver | Hostname to IP; cached, because DNS lookups (10–200 ms) are a classic crawler bottleneck |
| Content Parser | Validates and parses HTML; malformed pages are dropped here |
| Content Seen? | Skips pages whose content duplicates one already stored |
| URL Extractor | Pulls links out of HTML and resolves relative URLs to absolute |
| URL Filter | Drops blacklisted sites, unwanted file types, and error-prone URLs |
| URL Seen? | Skips URLs already visited or already queued |

## Traversal: BFS, not DFS

The web is a directed graph. DFS can dive arbitrarily deep into one site, so crawlers use BFS with a FIFO queue. Plain BFS has two problems, and the URL Frontier exists to fix both:

1. **Impoliteness.** Most links on a page point to the same host. Plain BFS would then hammer that host with hundreds of parallel requests.
2. **No priority.** A random forum post and a major news homepage get equal treatment.

## Deep dive: the URL Frontier

The frontier is two layers of queues.

**Front queues: priority.** A **prioritizer** scores each URL (PageRank, traffic, update frequency) and places it in one of several front queues, one per priority level. A **queue selector** picks from front queues with a bias toward high priority, so important pages go first without starving the rest.

**Back queues: politeness.** Each back queue holds URLs for exactly **one host**. A mapping table `host → back queue` routes each URL. Each back queue is drained by one worker thread, which downloads a page, then waits a delay (a few seconds, or what the site's `Crawl-delay` asks for) before the next request to that host. Thousands of hosts are crawled in parallel, but each individual host sees at most one request at a time.

```python
import heapq
import time
from collections import defaultdict, deque

class PoliteFrontier:
    """Per-host FIFO queues plus a heap ordered by when each host may be contacted next."""

    def __init__(self, delay_s: float = 2.0):
        self.delay = delay_s
        self.queues: dict[str, deque] = defaultdict(deque)
        self.ready: list[tuple[float, str]] = []      # (next_allowed_time, host)

    def add(self, host: str, url: str) -> None:
        if not self.queues[host]:
            heapq.heappush(self.ready, (time.monotonic(), host))
        self.queues[host].append(url)

    def next_url(self) -> str | None:
        if not self.ready or self.ready[0][0] > time.monotonic():
            return None                                # no host is allowed yet
        _, host = heapq.heappop(self.ready)
        url = self.queues[host].popleft()
        if self.queues[host]:
            heapq.heappush(self.ready, (time.monotonic() + self.delay, host))
        return url
```

**Freshness.** Pages change at different rates. Re-crawl based on each page's observed update history (a page that changed on every visit gets revisited sooner) and its importance.

**Storage.** The frontier holds hundreds of millions of URLs: too many for memory, too slow if every enqueue hits disk. Keep the bulk on disk with in-memory buffers at the head and tail of each queue, flushed in batches.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-crawl-q1", "type": "mcq", "prompt": "How does the URL Frontier guarantee that no single website receives many concurrent requests?",
      "options": [
        {"id":"a","text":"It uses DFS instead of BFS"},
        {"id":"b","text":"Each back queue holds URLs for one host and is drained by one worker that waits between requests"},
        {"id":"c","text":"It shuffles the global queue randomly"},
        {"id":"d","text":"It limits total crawl QPS to 1"}],
      "correct": "b",
      "explanation": "Host-to-queue mapping plus one worker per queue serialises requests per host while many hosts are crawled in parallel." },
    { "id": "ip45-notes-sd2-crawl-q2", "type": "mcq", "prompt": "Why do crawlers prefer BFS over DFS?",
      "options": [
        {"id":"a","text":"DFS cannot follow links"},
        {"id":"b","text":"DFS can descend extremely deep into a single site (or a trap) before visiting anything else"},
        {"id":"c","text":"BFS needs no memory"},
        {"id":"d","text":"BFS guarantees politeness by itself"}],
      "correct": "b",
      "explanation": "BFS spreads coverage across the web; the frontier then adds the politeness and priority that plain BFS lacks." }
] }
```

## Deep dive: the downloader

- **robots.txt.** Before crawling a site, fetch `https://host/robots.txt` and obey its `Disallow` rules (and `Crawl-delay` if present). Cache it per host and refresh it periodically; do not refetch it for every page.
- **DNS cache.** Resolver calls are often synchronous and slow; keep a hostname-to-IP cache refreshed by a background job.
- **Locality.** Run downloaders in several regions; a downloader near the target host fetches faster.
- **Short timeouts.** Give up on slow or unresponsive servers quickly and move on.
- **Distribution.** Partition the URL space across downloader machines by hashing the *host* (consistent hashing, so adding a machine moves only a slice of hosts). Hashing by host, not URL, keeps all of one site's politeness state on one machine.

## Deep dive: avoiding duplicates and traps

**URL Seen?** Before enqueueing, normalize the URL (lowercase scheme and host, drop the fragment, remove default ports, sort or strip tracking query parameters) so trivially different spellings map to one key. Check membership with a **Bloom filter** in front of a persistent hash set. A Bloom filter false positive means occasionally skipping a URL you never actually crawled: acceptable for a crawler. It never produces false negatives, so you never crawl a URL twice because of it.

**Content Seen?** About 30% of web pages are duplicates (mirrors, syndicated copies). Compare a hash (e.g. 64-bit fingerprint or SHA-256) of the page content against stored hashes instead of comparing full documents. Exact hashes catch identical copies only; for near-duplicates (same article, different ad block), use a similarity fingerprint such as SimHash, where similar documents produce hashes that differ in few bits.

**Spider traps.** Pages that generate infinite URLs, such as a calendar with a "next month" link forever, or `site.com/a/b/a/b/a/b/...`. Defences: cap URL length, cap crawl depth and page count per host, detect repeating path segments, and let operators blacklist trap sites they discover.

**Data noise.** Ads, code snippets, and spam pages add little value; filter them where possible.

```python
from urllib.parse import urlsplit, urlunsplit, parse_qsl, urlencode

TRACKING = {"utm_source", "utm_medium", "utm_campaign", "gclid", "fbclid"}

def normalize(url: str) -> str:
    p = urlsplit(url)
    host = (p.hostname or "").lower()
    if p.port and not ((p.scheme == "http" and p.port == 80) or (p.scheme == "https" and p.port == 443)):
        host = f"{host}:{p.port}"
    query = urlencode(sorted((k, v) for k, v in parse_qsl(p.query) if k not in TRACKING))
    return urlunsplit((p.scheme.lower(), host, p.path or "/", query, ""))   # fragment dropped
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-crawl-q3", "type": "mcq", "prompt": "What is the consequence of a Bloom filter false positive in the URL Seen? check?",
      "options": [
        {"id":"a","text":"The same page is crawled twice"},
        {"id":"b","text":"A URL that was never crawled is skipped; an acceptable loss for a crawler"},
        {"id":"c","text":"The crawler crashes"},
        {"id":"d","text":"The URL is added to the blacklist"}],
      "correct": "b",
      "explanation": "Bloom filters can say 'maybe seen' wrongly but never 'not seen' wrongly, so the only error is an occasional missed page." },
    { "id": "ip45-notes-sd2-crawl-q4", "type": "mcq", "prompt": "Which defence best handles an infinitely deep calendar of 'next month' links?",
      "options": [
        {"id":"a","text":"A bigger DNS cache"},
        {"id":"b","text":"Content hashing"},
        {"id":"c","text":"Limits on URL length, crawl depth, and pages per host, plus pattern detection"},
        {"id":"d","text":"Switching to DFS"}],
      "correct": "c",
      "explanation": "Each calendar page has unique content and a unique URL, so dedup does not stop it; bounding depth and per-host volume does." }
] }
```

## Robustness

- **Checkpoint state.** Periodically persist the frontier and seen-sets so a crashed crawler restarts where it stopped instead of from the seeds.
- **Isolate failures.** A parser exception on one malformed page must not kill the worker.
- **Validate everything.** Size limits on downloads, content-type checks, timeouts on every network call.

## Trade-offs and follow-up questions

| Decision | Gain | Cost |
| --- | --- | --- |
| BFS with per-host back queues | Broad coverage, polite to every site | Frontier bookkeeping; per-host delays cap speed on big sites |
| Bloom filter for URL Seen? | Tiny memory for billions of URLs | Occasional skipped page |
| Partition by host hash | Politeness state stays local to one machine | A huge site concentrates on one machine |
| Content fingerprints | Skips ~30% duplicate storage | Exact hashes miss near-duplicates unless SimHash is added |

**Q: How do you crawl JavaScript-rendered pages?**
A: Route URLs that need rendering to a separate pool of headless-browser renderers. Rendering costs 10–100x more than a plain fetch, so only send pages whose raw HTML lacks the content.

**Q: How would you support PDFs or images later?**
A: Add a module after the downloader that routes by content type (a PDF extractor, an image downloader) feeding its own storage. That pluggable pipeline is the "extensible" requirement.

**Q: How do you decide when to re-crawl a page?**
A: Track how often its content hash changed on past visits and weight by importance; frequently changing, important pages get short revisit intervals, static pages long ones.

## Key takeaways

- Pipeline: seeds → frontier → downloader (robots.txt, cached DNS) → parser → content dedup → link extraction → URL filter → URL dedup → back into the frontier.
- The frontier's front queues handle priority; back queues (one host each) handle politeness.
- Normalize URLs, dedup with Bloom filters and content fingerprints, and bound depth and per-host volume to escape traps.
- Partition downloaders by host with consistent hashing and checkpoint state for restarts.
