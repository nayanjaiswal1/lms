---
kind: lesson
stable_key: interview-prep-45/note-beh-technical-star-stories
course: interview-prep-45
section: behavioral
section_title: Behavioral & Interview Day
section_position: 13
title: 'Notes: Model STAR Answers for Engineering Stories, and How Behavioral Rounds Are Scored'
position: 102
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day56-behavioural-star.md
  - learning/interview-prep-60days/day59-full-mock-interview.md
---

"Failures, Incidents, and Obstacles" and "Growth and Handling Ambiguity" give the STAR skeletons for mistakes, learning fast, and ambiguity. "Conflict and Difficult Coworkers" covers disagreements. This note adds five complete model answers built on real backend scenarios, each followed by the technical follow-ups an engineer interviewer is likely to ask. Those follow-ups are where stories fall apart. The note ends with a hired-versus-rejected rubric you can use to grade your own recordings. Swap in your own facts and numbers. The value is in the structure and in being ready for the probes.

## Model 1: the migration that broke running workers (mistake)

> **Situation**: "Our background workers processed customer documents from a `tasks` table. I wrote a migration that renamed a column on that table."
>
> **Task**: "The migration ran before the new application code finished deploying. For about four minutes the old workers kept querying the old column name, and around 30 in-flight jobs failed. It was my change, so the recovery and the fix were mine."
>
> **Action**: "Our error alerts caught it within five minutes. I chose to roll forward rather than back: reverting the migration would have broken the new code that was already partly deployed, so I pushed the code deploy through to close the window. Then I re-queued every failed job from the dead-letter queue and messaged the affected customers that processing had been delayed by about 20 minutes. In the post-mortem the root cause was clear: schema change and code deploy weren't atomic, and nothing in our process required them to be compatible. I proposed that every breaking schema change be done in expand-and-contract steps."
>
> **Result**: "All 30 jobs completed within 20 minutes and no data was lost. The team adopted expand-and-contract for every breaking change after that, and we had no repeat incidents."

**Probes to prepare for.**

*"What is expand and contract?"* The full technique is in "Migrations and Schema Changes" in the databases section. In this story, give the one-line version: add the new column, dual-write and backfill, move every reader to it, and only then drop the old one, so each step works with both old and new code.

*"Why roll forward instead of back?"* Rolling back is safe only if the old code works against the current schema. Here the rename had already happened, and new code was partly live. The fastest way back to a consistent state was to finish the deploy. As a general rule, prefer rollback when it returns you to a known-good state, and roll forward when the rollback path is itself untested or breaking.

*"Why did workers break if the web servers were fine?"* Long-running workers are often deployed separately from, or later than, the web tier, so they run old code for longer. That's why the contract step waits until *every* consumer of the old column has been upgraded.

## Model 2: an async ingestion pipeline (technical challenge)

> **Situation**: "Customers needed to upload documents up to 50 MB and have them indexed for semantic search. Processing took minutes, and several customers uploaded at the same time."
>
> **Task**: "I owned the ingestion pipeline. It couldn't block the web server, and users needed to see progress."
>
> **Action**: "The upload endpoint stores the file in object storage and immediately returns `202 Accepted` with a task ID. A worker extracts the text, splits it into chunks of roughly 500 tokens, calls the embeddings API in batches, and writes the vectors to Postgres with pgvector. The worker reports progress at each stage, and the frontend receives it through Server-Sent Events. Transient API failures retry with exponential backoff and jitter. After five attempts a job goes to a dead-letter queue for inspection."
>
> **Result**: "A 20-page PDF indexed in under 30 seconds end to end, the main API never blocked, and when the embeddings provider rate-limited us, retries absorbed it with no lost documents."

**Probes to prepare for.**

- *"What happens if a job is retried halfway through?"* It must be **idempotent**. Write chunks with an upsert keyed on `(document_id, chunk_index)`, or delete that document's chunks before re-inserting them, so a retry can't create duplicate vectors.
- *"Why SSE and not WebSockets?"* Progress only flows from server to client. SSE is plain HTTP, reconnects automatically, and is simpler to operate. WebSockets are worth it only when the client also streams data to the server.
- *"Why 202 and not 200?"* 202 means the request was accepted but processing hasn't finished. The client then polls a status endpoint or subscribes to the task ID.
- *"Why add jitter to backoff?"* Without it, every worker that failed at the same moment retries at the same moment, and they hit the recovering provider together.

## Model 3: disagreeing in writing (conflict / influence)

> **Situation**: "The team planned to add an in-process memory cache in the application layer. We ran several app servers behind a load balancer."
>
> **Task**: "I thought each server would end up with its own stale copy, so two requests could get different data after a write. I needed to raise this without derailing the discussion or putting anyone on the defensive."
>
> **Action**: "Instead of arguing in the meeting, I wrote a one-page note. It walked through one concrete scenario: server A handles a write and updates its cache, then server B serves the old value for the same key. A short table compared an in-process cache with a shared Redis cache on consistency, operational cost, and implementation effort. I showed it to the tech lead privately first and folded in his concerns. Then I raised it at standup as 'a risk I want to flag, with one possible path'."
>
> **Result**: "We went with Redis. It took a little longer up front and removed a whole class of inconsistency bugs that would have been painful to debug in production. The lead said later that the written comparison made the discussion much shorter."

Two details make this a strong conflict story: the private pre-read with the lead (respecting the process), and a concrete failure scenario rather than an opinion.

**Probe**: *"Is an in-process cache ever the right call?"* Yes. Use it for data that is effectively immutable or that tolerates staleness, such as configuration or feature-flag snapshots with a short TTL, or as a small L1 cache in front of Redis. Saying so shows you weren't being dogmatic.

## Model 4: learning a new technology on a deadline (learning agility)

> **Situation**: "We had two weeks to ship semantic search. I knew Postgres well but had never worked with vector search."
>
> **Task**: "I had to choose an approach, learn it, and deliver a working feature by the end of the second week."
>
> **Action**: "I time-boxed the first two days to learning only. I read the pgvector documentation end to end and built a throwaway proof of concept. Then I benchmarked the two index types on a synthetic data set at our expected size. HNSW gave better recall at our latency target, so I chose it and accepted the slower index build. Before writing production code I wrote up what I'd learned and gave a 20-minute demo to the team."
>
> **Result**: "Shipped on time, with p95 query latency under 100 ms on 500K vectors. Two other engineers later used my write-up when they extended the feature."

**Probe**: *"HNSW versus IVFFlat?"* HNSW is a graph index. It usually gives the best speed-to-recall trade-off and can be built on an empty table, but it builds more slowly and uses more memory. IVFFlat clusters vectors into lists. It builds faster and uses less memory, but it should be built after representative data is loaded, because the clusters are trained on existing rows, and recall depends on tuning `lists` and `probes`.

## Model 5: the slow dashboard (performance / dive deep)

> **Situation**: "Customer dashboards took over four seconds to load at peak, and we had enterprise demos coming up."
>
> **Task**: "Find the cause and fix it without weakening per-customer data isolation."
>
> **Action**: "I profiled the slowest endpoints and found 40 to 50 queries per page: a classic N+1 from ORM relations being loaded lazily. I rewrote the querysets with `select_related` for foreign keys and `prefetch_related` for reverse and many-to-many relations, which brought it down to three or four queries. I added a Redis cache for per-customer aggregates with a 60-second TTL, with the customer ID in every cache key. I shipped it behind a feature flag and compared latency in staging before rollout."
>
> **Result**: "Load time went from over 4 seconds to under 800 ms, about 5x faster. We then applied the same query pattern to every customer-facing view."

**Probes**: *"Why is the customer ID in the cache key?"* Without it, one customer's cached aggregate could be served to another, which is a data leak. *"How did you know the cache wasn't hiding the real problem?"* Measure the query fix alone first, then add the cache. Report both numbers separately.

## How behavioral rounds are scored

Grade a recording of yourself against this table. Interviewers fill in something very close to it.

| Dimension | Gets you hired | Gets you rejected |
|---|---|---|
| Structure | All four STAR parts, with Action as the largest | A rambling story with no clear outcome |
| Specificity | Real numbers, named tools, concrete outcome | "We improved things significantly" |
| Ownership | "I designed", "I proposed", "I traced" | "We did this as a team" with no personal part |
| Self-awareness | Owns the mistake and shows a systemic fix | Deflects blame, or has no failure story at all |
| Technical depth | Survives two levels of "why" on any claim | Collapses at the first technical probe |
| Fit | Genuine, researched interest in this role | Answers that could apply to any company |

To review your own performance across interviews, see "After the Interview".

```knowledge-check
{ "questions": [
    { "id": "ip45-note-beh-tech-q1", "type": "mcq",
      "prompt": "In the broken-migration story, an interviewer asks why you rolled forward instead of reverting the migration. What's the strongest answer?",
      "options": [
        {"id":"a","text":"Rolling forward is always safer than rolling back"},
        {"id":"b","text":"Rollback is safe only if it returns you to a known-good state; here the new code was already partly live against the renamed column, so finishing the deploy was the fastest way to a consistent state"},
        {"id":"c","text":"Reverting a migration always loses data"},
        {"id":"d","text":"The dead-letter queue made rollback unnecessary"}
      ],
      "correct": "b",
      "explanation": "Neither direction is always right. Prefer rollback when it leads to a known-good state, and roll forward when the rollback path would itself break running code, as reverting the rename would have here." },
    { "id": "ip45-note-beh-tech-q2", "type": "mcq",
      "prompt": "An interviewer asks what happens if your ingestion job retries after writing half its chunks. What's the right answer?",
      "options": [
        {"id":"a","text":"Retries are rare, so it doesn't matter"},
        {"id":"b","text":"The job is idempotent: chunks are upserted by (document_id, chunk_index), or cleared before re-insert, so a retry can't duplicate vectors"},
        {"id":"c","text":"The dead-letter queue prevents duplicates"},
        {"id":"d","text":"Exponential backoff prevents duplicates"}
      ],
      "correct": "b",
      "explanation": "At-least-once execution is normal in task queues. Only idempotent writes make retries safe. Backoff and dead-letter queues control timing and failures, not duplication." }
] }
```

> **Remember:** a story about technical work is only as strong as your answer to the second "why". Prepare those probes as carefully as you prepare the story itself.
