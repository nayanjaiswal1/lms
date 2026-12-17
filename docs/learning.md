# Learning

Everything about the student learning experience: coding challenges, in-browser compiler, quiz, spaced repetition, revision plans, and certificates.

---

## Student Learning Flow

```
1. Enroll (free or paid)
2. Work through sections in order:
   └─ Read lesson / Watch video
   └─ Solve coding problem (in-browser compiler)
   └─ Take module assessment (practice or knowledge check)
   └─ Complete lab
3. Mentor interaction (if assigned):
   └─ Ask questions in mentor chat
   └─ Submit code for mentor review
4. Complete all sections
   └─ AI generates Revision Plan (based on assessment scores + weak modules)
   └─ Follow revision plan (spaced repetition cards resurface due items)
5. Take Final Test (when ready)
   └─ Pass → certificate issued
   └─ Fail → revision plan updated, retry allowed
```

---

## Coding Challenge UI

### Resizable Split-Pane Layout

```
┌─────────────────────────────────────────────────────────────────┐
│  Navbar: Course > Section > Problem Title          [Submit] [Run]│
├───────────────────────┬─────────────────────────────────────────┤
│  LEFT PANEL           ║  RIGHT PANEL (top)                      │
│  (resizable)          ║  Language selector + Monaco Editor       │
│                       ║                                          │
│  Tabs:                ║  def twoSum(nums, target):               │
│  [Description]        ║      pass                                │
│  [Submissions]        ║                                          │
│  [Solutions]          ╠═════════════════════════════════════════╣
│  [Discussion]         ║  RIGHT PANEL (bottom)                   │
│                       ║  Tabs: [Test Cases] [Result] [Console]   │
│  Problem text,        ║  ✓ Test 1 passed (12ms)                  │
│  examples,            ║  ✗ Test 2 failed: expected [2,0] got []  │
│  constraints          ║                                          │
└───────────────────────┴─────────────────────────────────────────┘
```

- Resize: drag vertical divider (min 300px each side); drag horizontal divider in right panel (min 200px)
- Layout preference saved to `localStorage` per user
- Collapse left panel button for full-screen editor mode
- Mobile: stacked layout (no split pane)
- Library: `react-resizable-panels`

### Monaco Editor

- Syntax highlighting, auto-complete, bracket matching, line numbers
- Font size control; follows system dark/light theme
- `Ctrl+Enter` = Run · `Ctrl+Shift+Enter` = Submit
- **Component:** `components/shared/code-editor.tsx` — lazy-loaded via `next/dynamic` (ssr: false) with `<Skeleton>` fallback; uses `var(--font-jetbrains-mono)` from the design system
- Props: `language`, `value`, `onChange`, `readOnly`, `height`, `className`

### Run vs Submit

- **Run**: executes against visible test cases only — client-side where possible (instant, no server round-trip)
- **Submit**: executes against all test cases including hidden ones — always server-side for fairness

---

## In-Browser Compiler

Strategy: run in browser via WebAssembly wherever possible. Server only for heavy/unsafe languages.

| Language | Execution | Server Load |
|---|---|---|
| Python | Pyodide (WASM) | Zero |
| JavaScript / TypeScript | Native browser execution | Zero |
| SQL | sql.js (SQLite WASM) | Zero |
| HTML / CSS | Browser iframe sandbox | Zero |
| Go | Docker sandbox (server) | Low |
| Java | Docker sandbox (server) | Low |
| C / C++ | Docker sandbox (server) | Low |
| Rust | Docker sandbox (server) | Low |

### Client-side flow (Python/JS/SQL)

1. Student writes code in Monaco Editor
2. Code sent to Web Worker (no UI freeze)
3. WASM runtime executes code + runs test cases
4. Results returned instantly — no network round-trip

### Server-side flow (Go/Java/C++)

1. Code submitted to `POST /api/code/run`
2. Server forwards to **Piston** (`PISTON_URL`) or Judge0 (`JUDGE0_URL`) — Piston takes priority when both are set
3. Executor runs all test cases, captures stdout/stderr per case
4. Returns `RunResult` with per-case pass/fail and aggregate status
5. Rate limit: 20 submissions per user per hour

**Executor selection** (`internal/assessment/executor.go`):
- `PISTON_URL` set → `pistonExecutor` (self-hosted, free, supports 15+ languages)
- `JUDGE0_URL` set → `judge0Executor` (fallback)
- Neither set → `unavailableExecutor` — coding grading deferred to instructor manual review; MCQ unaffected

Self-host Piston: `docker run -p 2000:2000 ghcr.io/engineer-man/piston`

### Problem data format

```json
{
  "title": "Reverse a Linked List",
  "description": "Given head of linked list...",
  "difficulty": "medium",
  "starter_code": {
    "python": "def reverseList(head):\n    pass",
    "go": "func reverseList(head *ListNode) *ListNode {\n}"
  },
  "test_cases": [
    { "input": "[1,2,3,4,5]", "expected": "[5,4,3,2,1]", "is_hidden": false },
    { "input": "[1,2]", "expected": "[2,1]", "is_hidden": true }
  ],
  "time_limit_ms": 1000,
  "memory_limit_mb": 256
}
```

---

## Quiz (Module Assessment)

- Module assessment: MCQ and short answer, time-limited, scored immediately on submit
- Per-module: one knowledge-check assessment per module
- Attempt recorded with answers + score + pass/fail via `assessment_attempts`
- Results inform the AI revision plan (low-scoring modules get more revision weight)
- Assessment type: `knowledge_check` (parent_type='module')

---

## Spaced Repetition (SM-2)

Pure SM-2 algorithm — no AI, no ML. Math only.

Cards come from wrong answers, logged mistakes (`source_type = 'mistake'`), highlights saved for revision (`source_type = 'highlight'`), captures, and the daily AI batch below (AI once, then served from DB). Each card has:
- `ease_factor` (starts at 2.5)
- `interval_days` (days until next review)
- `repetitions` (number of times seen)
- `due_at` (next scheduled date)

On each review, student grades recall 0–3. SM-2 updates `ease_factor`, `interval_days`, `due_at`.

The dashboard shows all cards `due_at <= now()` as a review session.

Every review is also logged to `completions` (card_id, user_id, quality, interval_days, ease_factor, reviewed_at) — `srs_items` itself only ever holds current scheduling state, so this is the only history of past reviews. Written atomically with the `srs_items` update inside `srs.ReviewCard` (backend/internal/srs), shared by both `POST /api/srs/review` and the MCP `mark_revision_result` tool. Feeds the `card_reviewed` entries in the activity timeline — see [docs/activity.md](activity.md).

### Daily AI cards

Each `flashcards`-entitled student gets up to 6 new cards a day, written from what they studied. Hourly cron `srs.daily_cards` fans out to users whose local clock reads 05:00 (`srsDailyHourLocal`) and enqueues `srs.daily_cards_user` (idempotency key `srs_daily:{date}:{user}`). That job reads the last 3 days of `activity` (module/quiz/reflection/lab entries, not card reviews), makes one cheap-tier AI call, drops any card whose front matches one of the student's latest 300 cards (case/punctuation-insensitive), and stores the rest in one transaction as `source_type = 'ai_daily'`. No study activity means no cards and no AI call; a retry after cards exist is a no-op. Code: `backend/internal/srs/daily.go`, `backend/internal/jobs/handlers/srs_daily.go`.

### Revision loop: mistakes and highlights

Mistakes and "save for revision" highlights are `learning_annotations` rows; each owns at most one card, linked by `srs_items.annotation_id` (unique, `ON DELETE CASCADE`).

- Logging a mistake writes the annotation and a templated card in one transaction. Saving a highlight for revision does the same, with front `Explain in your own words: "<first ~200 chars>"` and back = the passage. Un-saving deletes the card only if it was never reviewed.
- After commit, one `annotation_card_generate` LLM job per annotation rewrites the templated card with a prompt chosen by `annotation_type` (mistake vs highlight). It runs once (`meta.card_ai` flag); if the AI is unavailable or fails, the templated card stays. The old `mistake_card_generate` task name is still accepted until queued jobs drain.
- A mistake is **resolved** when its card is mastered: `interval_days >= 21`. This is derived on read; there is no resolve endpoint.

### Weakest-first queue

`GET /api/srs/due` (`content.srs` gate) returns up to 200 due cards (the largest review round), ranked weakest-first: score = overdue days + 3 × `lapses`, ties by lowest `ease_factor`. `lapses` (also a field on every card) is the count of that card's `completions` with `quality <= 1`. `GET /api/srs/struggling` returns up to 5 cards (due or not) with `lapses >= 4`, most lapses first. Both respond `{cards, total}`, where `total` counts every match; both are computed on read, no AI. Answering goes through `POST /api/srs/review`, so SM-2 stays in one place.

---

## Revision Plan + Final Test + Certificates

- AI generates one revision plan per course completion (stored, never auto-regenerated)
- Plan identifies weak modules + schedules review sessions using card due dates
- Final test: time-limited MCQ + coding, must pass to receive certificate
- Certificate: issued with a unique `cert_uuid`; publicly verifiable at `/certificates/:uuid`
- Max retry attempts and passing score are configurable per course

---

## API Endpoints

```
POST /api/code/run                   body: {code, language, problem_id} → result

GET  /api/assessments/:id            assessment detail (type, questions, time limit, etc.)
POST /api/assessments/:id/attempt/start   start an assessment attempt
POST /api/assessments/:id/attempt/:attemptId/submit  body: {answers} → {score, passed}
GET  /api/assessments/:id/attempts/me     my attempt history for this assessment

GET  /api/assessments/grading-queue   ?limit=10 (1-50) → {total, limit, items[{attempt_id, assessment_id, assessment_title,
                                      user_id, user_name, status, submitted_at, ungraded_answers}]}
                                      assessments.view_results; mentors (no groups.manage) see only
                                      attempts by members of groups they mentor (and their descendants). There is no "pending grading" status:
                                      an item is a submitted/eval_failed attempt with at least one answer whose
                                      evaluated_at is NULL (coding with no executor, failed AI evaluation). A score
                                      override sets evaluated_at, which clears it. Oldest submitted first.

GET  /api/cards/due                  cards due for review today
POST /api/cards/review               body: {card_id, grade: 0-5} → updated schedule

POST /api/courses/:id/revision        generate AI revision plan (if not already exists)
GET  /api/courses/:id/revision        current revision plan

GET  /api/certificates/me             my certificates
GET  /api/certificates/:uuid          public verification (no auth)

POST /api/highlights                 body: {source_type, source_id, selected_text, position_start?, position_end?, save_for_revision} → Highlight
POST /api/highlights/explain         body: {source_type, source_id, selected_text} → {highlight_id, explanation}
GET  /api/highlights/me              ?saved_only=true → [Highlight]
PATCH /api/highlights/:id/revision   body: {save_for_revision} → Highlight
GET  /api/admin/highlights/analytics ?limit=50 → [AnalyticsEntry]  (super_admin only)
```

---

## Highlight Flow

Students can highlight text in any wiki page, lesson, or coding problem description.

### DB Tables
- `highlights` — per-user text selection anchors (source_type, source_id, selected_text, text_hash, saved_for_revision)
- `highlight_explanations` — shared AI explanation cache keyed by `hash(text + source_type)`. `serve_count` tracks how many times each explanation was served (token-savings analytics).

### Cache key
`SHA-256(normalize(selected_text) + "|" + source_type)` — same text in the same surface type (e.g., all wiki pages) shares one cached explanation. Same text in a lesson vs a wiki page gets separate context-aware explanations.

### Assessment restriction
The `HighlightProvider` component must **not** be mounted on assessment attempt pages. `source_type` does not accept `"assessment"` (DB CHECK constraint enforces this). AI assist during a live exam is cheating.

### Frontend
- `<HighlightProvider sourceType="lesson" sourceId={id}>` wraps any reading surface
- On text selection: `HighlightPopup` appears with "Save for revision" and "Explain now"
- "Explain now" → cached or fresh AI explanation in `ExplanationPanel` (bottom-right slide-up)
- Saved highlights visible at `/highlights` (My Saved Highlights page)

### Analytics
`GET /api/admin/highlights/analytics` returns top N most-served explanations, ranked by `serve_count` — shows which concepts students find most confusing.

---

## Database Schema

Core assessment structure for all test types (final_test, practice, offline, knowledge_check):

```sql
assessments (
  id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id                UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  title                 TEXT NOT NULL,
  description           TEXT,
  type                  TEXT NOT NULL,  -- 'final_test' | 'offline' | 'practice' | 'knowledge_check'
  parent_type           TEXT,  -- 'module' | 'course' | NULL (for standalone)
  parent_id             UUID,  -- course_modules.id or courses.id
  time_limit_minutes    INT,
  passing_score_percent INT NOT NULL DEFAULT 70,
  max_attempts          INT DEFAULT 3,  -- NULL = unlimited
  is_draft              BOOLEAN DEFAULT false,
  created_by            UUID NOT NULL REFERENCES users(id),
  created_at            TIMESTAMPTZ DEFAULT now(),
  updated_at            TIMESTAMPTZ DEFAULT now()
)

assessment_questions (
  id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  assessment_id      UUID NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
  question_type      TEXT NOT NULL,  -- 'multiple_choice' | 'coding' | 'short_answer'
  question_text      TEXT NOT NULL,
  options            JSONB,  -- for multiple choice: {a, b, c, d}
  correct_answer     JSONB NOT NULL,
  explanation        TEXT,
  content_version_id UUID,  -- for version tracking
  order_index        INT NOT NULL DEFAULT 0
)

assessment_attempts (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  assessment_id   UUID NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
  user_id         UUID,  -- NULL for anonymous attempts
  org_id          UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  started_at      TIMESTAMPTZ DEFAULT now(),
  submitted_at    TIMESTAMPTZ,
  percentage      INT,
  passed          BOOLEAN,
  time_spent_ms   INT
)

attempt_answers (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  assessment_attempt_id UUID NOT NULL REFERENCES assessment_attempts(id) ON DELETE CASCADE,
  question_id         UUID NOT NULL REFERENCES assessment_questions(id),
  user_answer         JSONB,
  is_correct          BOOLEAN,
  points              INT
)

srs_items (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  module_id     UUID NOT NULL REFERENCES course_modules(id) ON DELETE CASCADE,
  front         TEXT NOT NULL,
  back          TEXT NOT NULL,
  ease_factor   FLOAT NOT NULL DEFAULT 2.5,
  interval_days INT NOT NULL DEFAULT 1,
  repetitions   INT NOT NULL DEFAULT 0,
  due_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at    TIMESTAMPTZ DEFAULT now()
)

completions (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  card_id       UUID NOT NULL REFERENCES srs_items(id) ON DELETE CASCADE,
  user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  quality       INT NOT NULL,  -- 0-5 (SM-2 rating)
  ease_factor   FLOAT NOT NULL,
  interval_days INT NOT NULL,
  reviewed_at   TIMESTAMPTZ DEFAULT now()
)

revision_plans (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL REFERENCES users(id),
  course_id    UUID NOT NULL REFERENCES courses(id),
  plan         JSONB NOT NULL,
  generated_at TIMESTAMPTZ DEFAULT now()
)

certificates (
  id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id               UUID NOT NULL REFERENCES users(id),
  course_id             UUID NOT NULL REFERENCES courses(id),
  assessment_attempt_id UUID NOT NULL REFERENCES assessment_attempts(id),
  issued_at             TIMESTAMPTZ DEFAULT now(),
  cert_uuid             UUID NOT NULL UNIQUE DEFAULT gen_random_uuid()
)
```
