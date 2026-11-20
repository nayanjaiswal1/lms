# Public path: guest progress, community stats, and AI access

Status: built (steps 1-10) on `feat/roadmap-sheet-merge`; extended to system lists and a single URL space. Deviations from the first draft are folded in below.

## Goal

Anyone can open a public path without logging in and:

1. Tick items off. Progress stays in their browser.
2. See how many people are learning the path and how far along they are.
3. Use the path from their own AI assistant over MCP, with no sign-in.

We store no personal data for guests. Counts are anonymous and eventually consistent.

## What already exists

- A "public path" is whatever `publicPathSQL` admits: a roadmap with `is_public` (`roadmapPublicSQL`), or a system list (`kind='list' AND is_system`) with `is_public`. System lists are public: migration `025_public_system_lists.sql` (and the dev seed fixture) sets `is_public = true` on every one; user-made lists stay private. `GET /api/paths/{slug}/items` serves them anonymously (no per-user progress), `GET /api/paths/catalog` lists the public system lists, and presence, the public MCP and `canViewSQL` all use `publicPathSQL`.
- One address: `/paths` is the public catalog for a signed-out visitor and the app page for a member; `/paths/<slug>` is the guest view (local progress, stats, signup nudge) or the app page, chosen on the server by session (`ViewerSwitch`; routes listed in `frontend/lib/public-view.ts`; slim shell via `AdaptiveShell`). A non-public slug sends a guest to `/login`. The old `/paths/public` and `/paths/public/<slug>` redirect permanently. Every generated link (progress link, exported skill, "Use with your AI") uses `/paths/<slug>`.
- A list is tracked by subscribing, not forking: on `/paths/join/<slug>` a signed-in user subscribes and the guest's ticked refs (`topic_tag`s, which key progress directly) are imported with `POST /api/progress/bulk` against the list.
- `router.go` has a `public` rate-limit bucket for `/api/public/`, `/mcp` and similar prefixes.
- Redis, the `ratelimit` package and the jobs scheduler are in place.
- `POST /api/progress/bulk` already batches progress writes (reused for import).
- `apimiddleware.OptionalAuth` exists (used by `gitlab`).
- `POST /mcp` needs an OAuth bearer token, so it can't serve guests as is.
- Migration `024_presence`. New env: `PRESENCE_ID_SECRET` (required, >= 32 bytes, the server exits without it) and `PUBLIC_MCP_RATE_LIMIT_MAX` (default 600).

## Design

### A generic `presence` package

It knows nothing about paths. A subject is `(kind, ref)`, for example `("path", "<slug>")`. A resolver registered per kind turns `ref` into a subject ID and says whether it is public. A new feature (course, lab, sheet) registers a kind and gets all of this for free.

### Two endpoints

| Endpoint | Auth | Purpose |
|---|---|---|
| `POST /api/public/presence` | `OptionalAuth` | One call for issue, visit and progress. Body: `{kind, ref, id?, percent?}` (older clients send `bucket?`) |
| `GET /api/public/presence/{kind}/{ref}` | none, cached | Stats for a subject |

Behaviour of the POST:

- No session and no `id`: issue a new signed anonymous ID and return it. Issuance is limited per IP (about 20 per day).
- Session present: key is `u:<user>` from the session. The client `id`, `percent` and `bucket` are ignored: a signed-in learner's progress is read from their account (no learner row, so nobody is counted twice).
- Valid signed `id`: key is `a:<uuid>`. A forged signature is rejected.
- No `percent` or `bucket`: it is a visit. One Redis `PFADD`, no DB write.
- With `percent` (guests only, 0-100; its bucket is derived) or a bare `bucket`: above 0 upserts the learner row, 0 deletes it.

Both endpoints return 404 for unknown kinds and non-public subjects.

### Guest import

Reuse `POST /api/progress/bulk`. The request may carry `guest_id` (the old anonymous id); after the import succeeds the handler deletes that learner row on a best-effort basis. No new route.

A public roadmap cannot be tracked in place (progress rides on `topic_tag`s of the user's own copy), so the import happens when a signed-in user presses "Start & import N items" on the roadmap: fork, then `importGuestProgressAction` maps the guest's positions onto the fork's items (a fork keeps the order) and sends them in chunks of 100 (the bulk limit), each chunk one transaction.

### Data

- `presence_learners(kind, subject_id, visitor_key, bucket, percent, updated_at)` (`percent` NULL for rows from bucket-only clients), PK `(kind, subject_id, visitor_key)`, index on `updated_at`. Guest rows only; `subject_id` is text (the path id).
- `presence_stats(kind, subject_id, visitors_month, learners, active_7d, median_progress, buckets jsonb, updated_at)`. This is the current snapshot shown on the page. No row means hidden (below k).
- `presence_visitor_history(kind, subject_id, period text, period_start date, visitors int)`, PK `(kind, subject_id, period, period_start)`, where `period` is `day` or `month`. One row per subject per day and per month, so history is small and kept long term.
- Redis: `hll:v:<kind>:<subject>:<yyyymmdd>` HyperLogLog, 40-day TTL, for unique visitors. The TTL outlasts the longest month plus job delay, so a month can always be finalized.

### Counting rules

- Visitor: anyone who opened the page. Counted in the HyperLogLog (about 1% error). Logged-in users are keyed by user ID, guests by browser.
- Unique visitors **per day**: `PFCOUNT` of that day's key. Unique visitors **per month**: `PFCOUNT` of all that calendar month's daily keys together, which is a true union. Someone who visits on 20 days counts once for the month and once for each day. Monthly numbers are never the sum of daily numbers, which would count repeat visitors many times.
- Days and months use UTC.
- Learner: a guest with bucket above 0, or a logged-in user with at least one item of the path done.
- Active (7d): learners with activity in the last 7 days (guests: row updated; users: latest `solved_at`).
- Buckets (one rule, `presence.BucketOf`; a guest's bucket is derived from its reported percent): 0 none, 1 up to 24%, 2 25-49%, 3 50-74%, 4 75-99%, 5 done. Median progress is the median learner's exact percent: signed-in learners from their account, guests from the `percent` their browser reports (a row from an older client that sent only a bucket counts at its midpoint: 13, 38, 63, 88, 100).
- AI/MCP calls never count as visitors or learners.

### Hourly job

Loops over registered kinds. For each, in one transaction:

1. Count today's and yesterday's daily visitors and upsert both into `presence_visitor_history`. Yesterday is recounted so late pings are included.
2. Count the current month's union and upsert it as the month row. The month of yesterday is recounted too, so on the 1st the month that just ended gets its final value.
3. Aggregate learners (guest rows plus logged-in progress), apply the k-threshold, and upsert `presence_stats` with the current month's visitors.
4. Delete learner rows older than 60 days (once per run, across subjects).

Registered as `presence.rollup`, cron `5 * * * *`. A subject failing does not stop the others.

History rows are never deleted by the job.

Stats are up to an hour old. That is accepted.

## Guest browser behaviour

- Progress is stored in `localStorage` under `mf:guest:v1:<kind>:<ref>` as a set of item refs (`topic_tag`s). Unknown refs are dropped on load.
- The signed anonymous ID is stored once. Local data is cleared after a year without a visit.
- One debounced ping goes out only when the progress percent changes. A heartbeat goes out at most once per 7 days per path.
- Guests get checkboxes and a progress bar. Revision schedules and replans need login.
- On signup or login, show "Import N items". One batched request, then clear local state.
- If storage is blocked, checkboxes still work for the session and a note says progress won't be remembered.

## UI

Four numbers, one bar, one optional chart.

```
 Path title                              [Save progress — free]

 ┌──────────────┬──────────────┬──────────────┬──────────────┐
 │ 1.2k         │ 340          │ 120          │ 38%          │
 │ learners     │ active (7d)  │ questions    │ median done  │
 └──────────────┴──────────────┴──────────────┴──────────────┘
 ~4.8k visitors this month                     (muted)

 Your progress  14 / 120
 [██████░░░░░░░░░░░│░░░░░░░░░░░░░░░░░░░░░░░░]
                   ▲ median learner

 ▸ How others are doing          (collapsed)
 ▸ Use with your AI              (collapsed, MCP URL + copy)

 Items list (checkboxes)
```

- Stats are rendered into the ISR page (`revalidate = 600`), so the client makes no stats request.
- Under 100, show exact numbers. Above that, use compact form (`1.2k`). Visitors always carry `~`.
- Below the privacy threshold, the strip is replaced by one line ("Be one of the first to learn this path"). Questions still show.
- If stats fail to load, render the page without the strip.
- Two-by-two grid on phones. The histogram has a text fallback for screen readers. Animations respect `prefers-reduced-motion`.
- Built from existing shadcn components and design tokens, with no chart library.
- Histogram is collapsed by default (`<details>`).

## MCP without sign-in

A second endpoint, `POST /mcp/public`. It is read-only, has no OAuth and no identity, and reuses the existing JSON-RPC helpers. The authenticated `/mcp` is untouched.

Tools (generic through the `presence` resolvers):

| Tool | Returns |
|---|---|
| `list_public_subjects(kind="path")` | Public catalog: slug, name, item count |
| `get_public_subject(kind, ref)` | Metadata plus items |
| `get_public_stats(kind, ref)` | The same stats row the page shows |
| `suggest_next(kind, ref, completed[])` | Next 5 unfinished items, percent done, median marker. `completed` is the list of finished 1-based item positions (cap 1000). Stateless, the AI holds the progress |

Safeguards:

- Public subjects only, resolved in one place.
- Add a dedicated `/mcp/public` rate-limit entry ahead of `/mcp` (`PUBLIC_MCP_RATE_LIMIT_MAX`, default 600/min vs 120), because requests come from shared AI vendor IPs. The frontend rewrites `/mcp/public` to the backend like `/mcp`.
- Cache results in Redis for 5 minutes, keyed by tool and args.
- Path text is user-authored and reaches the model as tool output. Return plain fields only, cap string lengths, and strip markup.
- Cap `completed[]` length (1000) and request body size (32 KB).

## Exportable skill

An "Export skill" button on the public page downloads a `SKILL.md` that any agent can load. It is generated in the browser from one template (path slug, MCP URLs), so there is no new endpoint and no server load. It contains no tokens or secrets.

The skill works in two modes, because a guest has no account to email or write to:

| | Guest mode (no sign-in) | Connected mode (OAuth to `/mcp`) |
|---|---|---|
| Read the path and stats | `/mcp/public` | `/mcp` |
| Create a plan | Agent builds it from the public items and the user's deadline, with no questions beyond date and daily time | User presses "Start this roadmap" (roadmaps cannot be subscribed to over MCP, there is no fork tool); agent finds the copy with `list_paths` and sets the schedule with `save_calendar_event` |
| Daily reminder | Agent sets up email or calendar reminders with its own tools (see below). MindForge sends nothing | Existing MindForge digest and calendar email to the verified account email |
| Update progress | Agent gives the user a progress link that updates the browser only (see below) | Agent calls `update_problem_progress` (and `get_mistake_history` with `summary`) |

### One skill, two modes

There is a single `SKILL.md`. Its first step is: if the MindForge connector is available and signed in, use connected mode and do everything there. Otherwise use guest mode. Logged-in users never see the guest steps.

### Guest plan lives in the browser, not the agent

An agent's memory is unreliable across sessions and across different agents. So the plan is two values, not a document: a start date and items per day. Items follow path order, so these two values define every day.

- The progress link carries them: `#p=<positions>&s=<start date>&n=<items per day>&c=<item count>`. On confirm they are saved to `localStorage` with the progress.
- The page then shows "Today: items 15–19" and highlights them, with no agent needed.
- Each `.ics` reminder event links back to the page, so a reminder opens the user's current day.
- The same link works as a backup and as a device transfer.

### Guest limits (stated plainly in the skill)

- Email reminders from MindForge need an account. A guest gets calendar or agent-sent reminders only. The skill offers a free account for emailed reminders that adapt to progress.
- The agent only knows progress the user pastes via "Copy my progress".
- Clearing browser data loses local progress unless the user saved the link.
- On later login, the guest link or string is applied once through the existing bulk progress call, and the skill switches to connected mode.

### What the skill tells the agent to do (guest mode)

1. Read the path with `get_public_subject`. Ask only for the target date and the daily study time.
2. Build a day-by-day plan from the items, in path order, sized to the time available. Show it once for approval.
3. Reminders:
   - If the agent has a mail, calendar or scheduler tool, ask which email to use and set up one daily reminder with that day's items. The email address stays on the agent's side and is never sent to MindForge.
   - If it has none, produce a recurring `.ics` calendar file with one event per day. This works in any calendar app and needs no tool.
4. When the user reports finished items, give them a progress link (with start date and items per day) and ask them to open it. Do this only if the user wants progress synced to the browser.

### Progress link (browser only, no server write)

- Link shape: `https://<host>/<path-page>#p=<finished positions>&s=<start date>&n=<items per day>&c=<item count>`, for example `#p=1-14,20&s=2026-11-01&n=5&c=120`. Positions are 1-based places in path order, written as ranges. Roadmap item refs are `rm:<uuid>` (39 characters), so even a base64 list of refs overflows 8 KB at about 200 items; positions never do, and an agent can write them without computing base64. `c` is the path's item count: a link made for a different count is refused, so a changed path cannot tick the wrong items. The fragment is never sent to the server, so nothing is stored or logged.
- The page reads the fragment on load, validates it, and shows "Apply N items from this link?". On confirm it merges (union, never removes) into the guest `localStorage` state. Then it clears the fragment from the URL.
- Validation: positions outside the path are dropped, the fragment is capped at 8 KB, and `c` must match. Nothing is applied without the confirm, so a crafted link can't silently change someone's progress.
- Reverse direction: a "Copy my progress" button on the page gives the user a string to paste to their agent, so the agent knows what is already done.
- If the agent can drive a browser, it may tick items directly. The skill does not depend on that.

The skill ends the guest flow with a prompt to connect an account for synced progress and emailed reminders. That is the signup funnel.

MindForge does **not** accept an email address from a guest and send to it. An unauthenticated send endpoint is a spam relay and needs verification and unsubscribe handling. Reminder email goes only to a verified account email.

Limits to state in the skill:

- A skill is instructions. It cannot schedule anything. The agent needs its own scheduler or mail tool for guest reminders.
- Connected-mode tool names in the template must match the real `/mcp` tools. The template writes every tool as `name(...)` and `TestSkillTemplateToolsExist` reads `frontend/lib/paths/skill-template.ts` and checks each one exists in `/mcp` or `/mcp/public`.

## Privacy and abuse

- No IP is stored against an ID. No PII is stored. Item lists never leave the browser.
- The anonymous ID (32 random hex chars plus an HMAC-SHA256 tag) is signed with `PRESENCE_ID_SECRET`. The server refuses to boot without it. A rejected id (400) makes the browser drop it and get a new one.
- Stats under k=10 are hidden and never stored.
- Only `is_public` subjects are exposed, so private and org paths can't leak.
- Known limit: a botnet can still inflate counts. Add a captcha only if the data shows abuse.
- "Visitors" means browsers. One person on two devices counts twice as a guest.
- Needs a privacy policy line for the stored ID. Check whether an EU consent banner is required.
- If Redis is down, pings fail softly. The page and local progress keep working.

## Tests

Five, one per behaviour (1 and 2 in `internal/presence/presence_db_test.go`, 3 and 4 in `internal/mcpconnect`, 5 in `frontend/lib/paths/progress-link.test.ts`):

1. Stats: k-threshold suppression, and non-public subjects return 404. Plus the visitor rollup: a visitor on several days counts once in the month, once per day.
2. Ping and import: forged signature rejected, and the learner count is distinct on `visitor_key`.
3. Public MCP: `tools/list` returns only public tools, a private path returns not found, and an unknown kind is rejected.
4. Skill template: every tool name it references exists in the `/mcp` or `/mcp/public` registry.
5. Progress link: unknown positions dropped, oversized or stale fragment rejected, and the merge is a union that never removes finished items.

## Build order

1. Migration `024`: `presence_learners`, `presence_stats`.
2. Signed ID, resolver registry, and the POST endpoint (`OptionalAuth` wired in `router.go`).
3. Stats GET endpoint with cache headers.
4. Hourly job.
5. Guest delete in `BulkProgress`.
6. Frontend: guest store, ping hook, stats strip, ISR page, import banner.
7. Public MCP endpoint, tools, rate-limit entry, "Use with your AI" block.
8. Skill template and "Export skill" button.
9. Progress link import and "Copy my progress" button.
10. The five tests.

## Decisions

- Histogram collapsed by default: yes. `suggest_next`: included. k=10, learner retention 60 days, visitors per UTC day and calendar month.
- Daily and monthly history is stored; the public page shows only "this month". A read endpoint for admins and the path owner (behind a permission code) is not built yet.
- Guest reminders stay with the agent's own tools; MindForge sends nothing to a typed-in address.

## Still open

- Whether an EU consent banner is required for the stored anonymous id (the cookies page now describes it).
- Every environment needs `PRESENCE_ID_SECRET` set (including the local `.env`) or the server will not start.
- Daily and monthly history is returned by the same stats endpoint and the `get_public_stats` tool: `daily_visitors` (last 30 UTC days) and `monthly_visitors` (last 12 months), oldest first. It is hidden under the same k-threshold as the snapshot. The page still shows only "this month".
