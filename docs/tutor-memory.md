# AI tutor memory (#300)

A short, capped note the AI tutor keeps per learner per org, so a later session can pick up where an earlier one
left off. Code: `backend/internal/tutormemory`; migration `098_tutor_memory`.

## Data

`tutor_memory (org_id, user_id)`: `enabled` (default on), `summary` (max 2000 chars, CHECK), `weak_topics`
(max 10, CHECK), `merged_until` (newest tutor turn already folded in), `updated_at`. No transcripts are copied here;
the note is written by the model from the learner's tutor chat turns.

## Where it comes from and where it goes

- Source: the system design tutor chat (`system_design_chat_messages`), joined to the module's course and limited
  to that course's org. It is the only conversational tutor; lab hints and highlight explanations are cached and
  shared between learners, so a personal note is never put in their prompts.
- After each chat reply, a `llm.task` job `tutor_memory_merge` is queued for the end of the current 30-minute
  window (idempotency key per org, user and window), so a burst of messages costs one merge. The merge sends the
  current note plus up to 40 new turns (`TutorMemoryMergeSystemPrompt`), bounds the answer server-side
  (`tutormemory.Bound`), and saves only if the row did not change meanwhile (a clear or switch-off wins).
- The merge call runs under `llm.WithQuotaUser`, so it counts against the learner's AI quota and the org budget;
  when the quota is exhausted the merge is skipped and the turns are folded in by the next one.
- The note goes into the chat prompt through `ai.LearnerMemoryBlock`, inside a `<learner_memory>` block marked as
  untrusted data; fence tags inside stored text are stripped so it cannot close the block.

## Learner controls

Settings → Privacy → "AI tutor memory":

| Method | Path | Effect |
|---|---|---|
| `GET` | `/api/tutor/memory` | `{enabled, summary, weak_topics, updated_at}` for the caller in their current org |
| `DELETE` | `/api/tutor/memory` | Empties the note and moves `merged_until` to now, so old turns are not summarised again |
| `PUT` | `/api/tutor/memory` | `{enabled}`. Switching off also empties the note; switching on starts from now |

These routes act only on the caller's own row (signed-in claims, no permission code), like `/api/privacy/*`.

## Privacy

Included in the data export (`tutor_memory` key). Erasure deletes it with every other user-keyed table. Every
query filters by `org_id`, so a learner in two orgs has two separate notes.
