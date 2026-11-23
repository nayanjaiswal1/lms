# Knowledge memory: session context (read this, then start Phase 1)

When the user says "start": read this file and `docs/knowledge-memory-plan.md`, then begin Phase 1. Follow project rules (CLAUDE.md), invoke `ai-bug-guard` before coding, track phases with TaskCreate/TaskUpdate. User prefers short simple explanations and free-text over AskUserQuestion. Cost is no concern; correct scalable design, no shortcuts.

## Why this exists

When the user learns or does a mock interview through Claude (or any MCP client), the AI repeats what they already know and does not study from where they are. Wanted:

- Never re-ask known things; if re-asked, expect more than last time (higher level).
- Partial answer: focus only on the missed points.
- A fixed mistake stays fixed everywhere, including the nightly digest email.
- Year-old knowledge gets re-checked cheaply, no 200-item backlog.
- The AI updates the user's state every session (write-back), and MCP reads stay small and flat as history grows (token saving).
- No new models, no extra LLM calls.

## Decisions already made (do not re-ask)

User-scoped knowledge; "taught" does not count toward mastery; vet repeats warn, not reject; unit is the key point; server picks targets, AI gets a small session plan; one new MCP tool (`record_knowledge`, 53 -> 54); fixed = correct at a higher level after the last miss; digest and revision mail read the same status table. Full detail in the plan.

## Open items

- None blocking. Assumption: "this also comes in a mail" meant the nightly digest email (`digest/mistakes.go`) and revision reminders. Confirm with the user if they meant another email.
- Optional later: `goal_date`/`importance` UI on paths if the user wants it surfaced beyond ranking.

## Where to start

Phase 1: migration `backend/db/migrations/045_knowledge.sql` (+ down), `backend/internal/knowledge/rules.go` and its table-driven test. Grep for existing coverage and helpers first (`srs.SM2`, `textsim.Similarity`, `content_fingerprint()`, `mistakes.MasteredIntervalDays`). Branch: new branch off master (current `refactor/mcp-tool-consolidation` is a separate unmerged change).
