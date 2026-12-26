# Labs

Interactive, sandboxed lab environments attached to course modules. Students get a real terminal or code environment, complete verifiable tasks, and receive AI-driven hints and explanations. KodeKloud-style.

---

## Position in Learning Flow

Labs slot after the module quiz and before the next section:

```
Read lesson → Solve coding problem → Take quiz → Complete lab → Next section
```

Labs are optional per module — instructor decides whether a module has one. When required, the next section unlocks only once the student has a **completed** session for the lab — meaning *every non-optional task passed*, not just one. Passing some-but-not-all tasks records partial score but does not unlock. (See Progress & Scoring for the exact rule.)

**Required is per placement, not per lab** (migration 044): "required" lives on `course_modules.lab_is_required`, not `lab_definitions.is_required` — the same published lab can be required in one course and optional in another once it's placed via the [course library](courses.md#course-library-add-from-library). `lab_definitions.is_required` still exists (the `required_lab_has_module` CHECK still applies to it) but is only the org-wide default a lab is created with; every resolution/completion/unlock path reads the placement's value instead. `PATCH /api/modules/{moduleID}/lab-required` toggles it per placement.

---

## Lab Types

| Type | Description | Execution |
|---|---|---|
| `terminal` | Browser terminal → isolated Linux container | Docker + ttyd |
| `code` | In-browser editor + sandboxed runner | Piston (already wired) |
| `playground` | No tasks, free exploration, TTL only | Docker + ttyd |
| `guided` | Step-by-step tasks with inline AI hints | Docker + ttyd |
| `sandbox` | CodeSandbox-style IDE: multi-terminal, auto-detected ports, Run/Submit | Docker + ttyd |
| `debug` | Real-debugging lab: broken Django/FastAPI/React app in a browser IDE, graded by a clean-room grader (see "Debug labs / pluggable lab kinds" below) | Docker/k8s, `mindforge/lab-debug:1`, `debug-ide` profile |

`terminal` and `guided` use the same container infrastructure. `code` reuses the existing Piston executor. `playground` is a `terminal` with no `lab_tasks` rows.

**`sandbox` labs** (migration 009) share the container infrastructure but replace the
task-checklist workspace with a VS Code-like IDE: file tree + editor, up to 4 terminal
tabs (each its own WS → ttyd connection — ttyd spawns a bash per client), a Ports bar
fed by `GET /sessions/:id/ports` (parses `/proc/net/tcp{,6}` in-container every 15s,
client-side visibility-gated so background tabs don't defeat idle-pause), and a
multi-port preview (`/preview/{token}/{port}/{path}` on labproxy; port validated
1–65535 and ≠7681; `mf_preview_port` cookie routes absolute-path assets — one active
preview port at a time, subdomain-per-port is the upgrade path). Grading is
HackerEarth-style instead of per-task Check: **Run** (`POST /sessions/:id/run`,
3s cooldown) executes the instructor's `run_script` (nullable column on
`lab_definitions`; only a `has_run_script` boolean reaches the client) and shows raw
output; **Submit** (`POST /sessions/:id/submit`, 10s cooldown) batch-verifies every
task's hidden `verification_script` through the same `finalizeTaskPass`
scoring/completion pipeline, returning per-task pass/fail with stdout/stderr hint
context. Tasks are optional for `sandbox` (like `playground`); `playground` labs also
render the IDE shell, just with no Run/Submit.

**`code`-type labs diverge from the container model — make this explicit so handlers branch on `lab_type`:**
- No Docker container, no `cmd/labproxy`, no WebSocket/PTY, no `ttyd`, no idle-pause/reset/egress.
- A `lab_sessions` row is still created (for scoring, progress, analytics) but `container_id`/
  `container_host` stay NULL and `status` goes straight `provisioning → running` with no readiness wait.
- Verification runs the student's submitted code through Piston (the existing sandboxed runner),
  not `docker exec`. `verification_script` for a `code` task is interpreted as the test harness/
  expected-output spec the Piston runner uses, not bash-in-container.
- Concurrency caps, hint/explanation AI, snapshot pinning, scoring, and usage metering
  (`ai_tokens` only — no `container_seconds`) all still apply. Container-specific edge cases
  (OOM, disk, ttyd, WS) do not.

---

## Architecture

```
Browser (xterm.js)
      │  WebSocket
      ▼
Lab Proxy Service (Go, :8081)   ←→   ttyd inside container (PTY over WS)
      │
      ▼
Main API (Go, :8080)
      │
      ├── PostgreSQL (session state, task completions, AI cache)
      ├── Redis (rate-limit windows, AI circuit-breaker state, WS-proxy pub/sub) — shared, never in-process
      ├── Docker Engine (container lifecycle)
      └── Claude API (hints, explanations, diagnosis, generation)
```

Redis holds all cross-replica state: verify/hint/session-start rate-limit windows, the AI
circuit-breaker open/closed flag, and the lab-proxy node↔session registry. None of this lives
in process memory — it must stay correct across multiple API and proxy replicas.

### Lab Proxy Service

Separate Go binary (`cmd/labproxy`). Responsibilities:
- Accepts WS connections from browser with a short-lived `session_token` (sent as the `Sec-WebSocket-Protocol` subprotocol `mf-lab, <token>`, never in the URL)
- Validates token against `lab_sessions` table before upgrading
- If the session is `paused`, calls the API to `docker unpause` and flip to `running` before upgrading
- Proxies bytes between browser WS and the container's ttyd WS
- Reports a `last_active_at` heartbeat on each WS message (debounced to ≤1 per 5s per session) to Redis (`internal/labheartbeat`); the lab jobs flush it to the DB each minute
- **Implemented (Phase 0, 2026-09-29):** preview traffic (HTTP passthrough and the WebSocket
  upgrade alike — both resolve through `previewTarget` in `preview.go`) heartbeats the same way.
  Previously only the terminal relay's own ticker wrote `last_active_at`, so a student working only
  in the preview pane between WS-token mints (each token is a 5-minute JWT reused for many requests)
  could read as idle and get paused mid-work. `ProxyHandler.heartbeatPreview` (`proxy.go`) debounces
  via the same Redis `SetNX` pattern `VerifyTask`'s rate limit uses (`lab:preview-heartbeat:
  <sessionID>`, `previewHeartbeatDebounce` = 5s, matching the terminal ticker's own cadence) before
  calling the now-shared `writeHeartbeat` helper — at most one DB write per session per window no
  matter how many preview requests land inside it.
- Kills connection and marks session `expired` when TTL is hit

The proxy never runs user code directly. It relays to the container only.

**WS token lifecycle.** `session_token` is a 5-minute JWT, but sessions live up to 120 minutes.
The token only needs to be valid at the moment of WS upgrade — once upgraded, the connection
persists regardless of token expiry. For reconnects after the token has expired, the client
fetches a fresh one from `POST /api/labs/sessions/:sessionId/ws-token` (authenticated with the
user's main JWT, returns a new 5-minute `session_token`). The proxy never reads the user's main
JWT — only the scoped `session_token`.

### Container Runtime

- One Docker container per active `lab_session`
- Container name: `mindforge-lab-{session_id}-{reset_count}` — the `reset_count` suffix prevents a name
  collision during a staged reset, when the new container must exist before the old is removed.
  All runtime operations (exec, pause, stats, kill) address the container by the stored
  `lab_sessions.container_id`, never by name; the name exists only for the prefix-based
  `cleanup_dead_containers` sweep (`mindforge-lab-*`).
- Base images pre-built per lab type (stored in private registry):
  - `mindforge/lab-linux:24.04` — Ubuntu 24.04, terminal only (`lab-images/lab-linux/Dockerfile`, about 250 MB, idle about 3 MB RAM). No systemd, cron daemon not running. Used by the Linux and Git days of `docs/100-days-devops.md`
  - `mindforge/lab-k8s:1.31` — kubectl + helm against a real control plane (etcd, apiserver, controller-manager, scheduler) with kwok simulating the nodes; no real container processes, so no exec/logs. Enabled controllers and known gaps: `docs/content-pipeline.md` "Known Constraints When Authoring Lab Tasks"
  - `mindforge/lab-iac:1` — Terraform 1.9 (offline provider mirror: local, null, random) + ansible-core, for the 100 Days IaC block (`lab-images/lab-iac/`).
  - `mindforge/lab-obs:1` — Prometheus, Alertmanager, node_exporter, promtool/amtool, jq (no Grafana), for the observability block.
  - `mindforge/lab-cloud:1` — moto (mock AWS API on 127.0.0.1:5566) + AWS CLI v2 + Terraform aws provider mirror; verifiers read the mock API via `/opt/moto/bin/python`.
  - `mindforge/lab-docker-static:1` — docker CLI + compose (no daemon), hadolint, skopeo, crane and a local registry on 127.0.0.1:5050. No longer used by the 100 Days Docker block (days 21-30 moved to `mindforge/lab-docker-sysbox:27`, a real daemon); kept for daemonless exercises.
  - `mindforge/lab-ci:1` — Gitea + host-mode runner with actionlint/yamllint/shellcheck; `ci-up` starts it (see `docs/100-days-devops-spikes.md` S1).
  - `mindforge/lab-sec:1` — trivy (trimmed offline DB), conftest/OPA, cosign 2.x, gitleaks, semgrep, kubeconform.
  - `mindforge/lab-sre:1` — PostgreSQL 16, ApacheBench, python3, make, for backup/restore, load and capstone days.
  - `mindforge/lab-netsec:1` — nmap, tshark/tcpdump (read pcaps only), john, hydra, sqlmap, scapy, Flask; for the networking, ethical-hacking, blue-team and AI-security courses. No raw sockets: scans are `nmap -sT` against 127.0.0.1.
  - `mindforge/lab-docker:27` — Docker-in-Docker, rootless (see "Nested Docker labs" below — NOT privileged; requires operator + org opt-in, off by default)
  - `mindforge/lab-terraform:1.9` — Terraform, cloud CLIs
  - `mindforge/lab-python:3.12` — Python with common packages
- Image pulls (Kubernetes runtime): with `LABS_IMAGE_REGISTRY` set, lab Pods use `imagePullPolicy: Always`, because lab tags are rebuilt in place and `IfNotPresent` would keep serving the old build; on a local registry that costs a manifest check, not a download. The slow part of a cold start is a full pull and unpack after kubelet image GC removed an idle image. Chart value `labs.prepullImages` (empty by default) runs `lab-image-prepull`, a DaemonSet in the labs namespace that keeps the listed images on every node; images it holds can never be garbage-collected, so list only the most-used images that fit next to production on the node's disk. `scripts/push-lab-images.sh` restarts it after pushing a new build.
- Resource limits enforced at container creation (`buildRunArgs`): 1 CPU, 512 MB RAM with swap disabled (`--memory-swap` = `--memory`), `--pids-limit` (`LABS_PIDS_LIMIT`, default 512; nested-docker 2048), `nofile` ulimit 65536, core dumps off. **Not enforced on the Docker runtime:** the "3 GB disk" figure (`--storage-opt size` needs an xfs/pquota host; the Kubernetes runtime uses emptyDir sizes) and a read-only rootfs (setup scripts install packages as root, so it is incompatible).
- Network (Docker runtime): by default all standard labs share the external `mindforge-labs` bridge, which has **no isolation between sessions and no egress filtering** — Docker's ICC-off cannot be used because labproxy is itself a container on that bridge. Set `LABS_NETWORK_PER_SESSION=true` (+ `LABS_PROXY_CONTAINER=<labproxy container name>`) to give every session its own network containing only that lab and labproxy; add `LABS_NETWORK_INTERNAL=true` to create those networks `--internal` (no internet egress at all; labs that need `apt install` will not work). Networks are removed in `Kill` and labelled `mindforge.lab-session=1` for `docker network prune --filter label=mindforge.lab-session=1`. The backend needs the docker-proxy `NETWORKS` API group for this (enabled in `docker-compose.prod.yml`). No whitelisted egress proxy exists.
- `setup_script` runs once via `docker exec --user root` after container starts (so it can install
  packages / start services); the interactive shell and all verification scripts run as the
  unprivileged `labuser`. The two user contexts are deliberate — setup provisions, verify cannot tamper.
- ttyd runs as the non-root `labuser` inside the container
- **`/home/labuser` permission gotcha**: `--cap-drop ALL` strips `CAP_DAC_OVERRIDE` even from the
  root user, so a root-run `setup_script` cannot traverse `labuser`'s home directory at its default
  `0750` mode to reach a workdir underneath it — root isn't the owner, isn't in the group, and has
  no override capability to bypass the missing "other" permission bit. Every lab image's entrypoint
  must `chmod 755 /home/labuser` and pre-create a world-writable workdir (e.g. `/home/labuser/work`,
  `chmod 777`) before any root-run script tries to write starter files there — see
  `lab-images/lab-k8s/entrypoint.sh` for the reference fix. Skipping this silently breaks every
  multi-file lab (the setup script's file-write commands fail with "Permission denied" but the
  container still starts, so the failure only surfaces once a student's workdir is empty).

### Task Verification

Verification is always server-side. Flow:

```
Student clicks "Check" in UI
      ↓
POST /api/labs/sessions/:id/tasks/:taskId/verify
      ↓
Backend: docker exec --user labuser {container_id} bash -c "timeout <verify_timeout_seconds, default 10> <verification_script>"
         (addresses the container by stored container_id, not name — survives staged resets)
      ↓
exit 0  → task marked passed, score updated, explanation AI call queued,
          then completion check: if every non-optional task in the session's
          pinned version is now passed → session.status = 'completed',
          completed_at = now(), course progress updated (see Progress & Scoring)
exit ≠0 → attempts++; stderr returned as hint context; failure diagnosis triggered at attempt 3
```

Verification scripts are bash. They check real container state (file presence, service status, command output). Never trust client claims.

**Implementation status.** `backend/internal/labs/service.go`'s `VerifyTask` is a public dispatcher
that loads the session/lab once, then branches on `lab.LabType`: `verifyCodeTask` (Piston, `code`
labs — unchanged from the original implementation) or `verifyContainerTask` (`docker exec` via
`ContainerService.Exec`, `terminal`/`guided`/`playground` labs — the path described in this
section). Both funnel into a shared `finalizeTaskPass` for the score/completion transaction
described under Atomicity below. The paused-container resume described next lives in a shared
`ensureContainerResumed` helper, reused by both verification and the file-management endpoints
(see API Endpoints → Student).

**Atomicity.** Every verify mutates `lab_task_completions` (attempts/status) and possibly
`lab_sessions` (score, status) — these run in a single DB transaction. `attempts` and `hints_used`
are incremented with `UPDATE ... SET attempts = attempts + 1 RETURNING attempts` (atomic,
race-free), never read-modify-write in app code. The completion check uses `SELECT ... FOR UPDATE`
on the session row so two concurrent verifies can't both flip it to `completed`.

**Verify on a paused container.** If the session is `paused`, the verify handler unpauses the
container (and flips status to `running`) before `docker exec`, otherwise the exec hangs. This is
the same unpause path the proxy uses on reconnect — shared helper, not duplicated.

**The session always runs the pinned snapshot.** `docker exec` runs the `verification_script`
from `lab_task_versions.tasks` (pinned at session start), never the live `lab_tasks` row. An
instructor editing or republishing the lab cannot change a running session's behavior.

---

## Database Schema

```sql
-- Lab template — instructor creates once, attached to a course module (or standalone).
CREATE TABLE lab_definitions (
  id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id           UUID        NOT NULL REFERENCES orgs(id),
  course_id        UUID        REFERENCES courses(id),       -- NULL for standalone labs
  module_id        UUID        REFERENCES course_modules(id),-- legacy; a placement resolves through course_modules.lab_id instead (044), never this column — see the note after this block
  scope            TEXT        NOT NULL DEFAULT 'module'
                     CHECK (scope IN ('module','course','standalone')),  -- standalone = practice lab, not gated to progress
  title            TEXT        NOT NULL,
  description      TEXT,
  lab_type         TEXT        NOT NULL CHECK (lab_type IN ('terminal','code','playground','guided')),
  environment      TEXT        NOT NULL,         -- Docker image (pinned by digest in prod) or 'piston:{language}'
  setup_script     TEXT,                         -- runs once on container start (as root)
  max_duration     INT         NOT NULL DEFAULT 60,   -- minutes
  max_resets       INT         NOT NULL DEFAULT 3,
  hint_penalty_pct INT         NOT NULL DEFAULT 0 CHECK (hint_penalty_pct BETWEEN 0 AND 100), -- % of a task's points docked per hint used
  is_required      BOOLEAN     NOT NULL DEFAULT false, -- legacy org-wide default; a placement's course_modules.lab_is_required is authoritative (044)
  is_published     BOOLEAN     NOT NULL DEFAULT false,
  published_version_id UUID,   -- the version new sessions pin; NULL until first publish (FK added after lab_task_versions exists)
  library_visibility TEXT      NOT NULL DEFAULT 'org'
                     CHECK (library_visibility IN ('private','org','platform')), -- 044: placement eligibility for "Add from library" — see courses.md
  created_by       UUID        NOT NULL REFERENCES users(id),
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  -- A required lab MUST belong to a module (nothing to gate otherwise):
  CONSTRAINT required_lab_has_module CHECK (NOT is_required OR module_id IS NOT NULL),
  CONSTRAINT scope_module_consistency CHECK (
    (scope = 'standalone' AND module_id IS NULL) OR
    (scope = 'course'     AND course_id IS NOT NULL) OR
    (scope = 'module'     AND module_id IS NOT NULL)
  )
);
```

**Lab resolution goes through `course_modules.lab_id`, not `lab_definitions.module_id`** (migration 044 — see `courses.md#course-library-add-from-library`). `GetLabByModuleID` joins `course_modules → courses → lab_definitions` on `cm.lab_id`, scoped to `courses.org_id = caller's org` and `(lab_definitions.org_id = caller's org OR library_visibility = 'platform')`. This is what lets one published lab be placed (referenced, never copied) into more than one module/course — the old `module_id`-keyed lookup couldn't, and silently broke a forked course's lab modules entirely (`docs/debug-labs.md` L0). `lab_definitions.module_id`/`is_required` are kept for the CHECK constraints above and for standalone/course-scoped labs with no placement, but no student-facing read path uses them anymore.

```sql
-- Ordered tasks within a lab. These rows are the *live editable* copy used by
-- the instructor builder. Running sessions never read this table directly — they
-- read an immutable snapshot in lab_task_versions (see below).
CREATE TABLE lab_tasks (
  id                    UUID  PRIMARY KEY DEFAULT gen_random_uuid(),
  lab_id                UUID  NOT NULL REFERENCES lab_definitions(id) ON DELETE CASCADE,
  position              INT   NOT NULL,
  title                 TEXT  NOT NULL,
  description           TEXT  NOT NULL,          -- markdown shown to student
  verification_script   TEXT  NOT NULL,          -- bash, runs inside container
  hint_context          TEXT,                    -- extra context fed to AI for hints
  explanation_context   TEXT,                    -- extra context fed to AI post-pass
  points                INT   NOT NULL DEFAULT 10,
  is_optional           BOOLEAN NOT NULL DEFAULT false,
  is_stateful           BOOLEAN NOT NULL DEFAULT false,  -- verify depends on state from earlier tasks
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (lab_id, position)
);

-- Immutable snapshot of a lab's full task set, cut every time the lab is published.
-- A session pins exactly one version at start, so an instructor editing/republishing
-- a lab never changes the tasks, scripts, or scoring of any in-flight session.
CREATE TABLE lab_task_versions (
  id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  lab_id        UUID        NOT NULL REFERENCES lab_definitions(id) ON DELETE CASCADE,
  version       INT         NOT NULL,            -- monotonically increasing per lab
  tasks         JSONB       NOT NULL,            -- frozen array of full task rows (incl. scripts)
  published_by  UUID        NOT NULL REFERENCES users(id),
  published_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (lab_id, version)
);

-- Resolve the circular reference now that both tables exist.
ALTER TABLE lab_definitions
  ADD CONSTRAINT lab_definitions_published_version_fk
  FOREIGN KEY (published_version_id) REFERENCES lab_task_versions(id);

-- One session per user attempt; maps 1:1 to a container lifecycle
CREATE TABLE lab_sessions (
  id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  lab_id           UUID        NOT NULL REFERENCES lab_definitions(id),
  task_version_id  UUID        NOT NULL REFERENCES lab_task_versions(id),  -- pinned snapshot
  user_id          UUID        NOT NULL REFERENCES users(id),
  org_id           UUID        NOT NULL REFERENCES orgs(id),
  container_id     TEXT,                          -- Docker container ID
  container_host   TEXT,                          -- internal host:port for proxy
  status           TEXT        NOT NULL DEFAULT 'provisioning'
                     CHECK (status IN ('provisioning','running','paused','completed','expired','failed','terminated_abuse')),
  reset_count      INT         NOT NULL DEFAULT 0,
  score            INT         NOT NULL DEFAULT 0,
  is_test          BOOLEAN     NOT NULL DEFAULT false,  -- instructor test sessions
  started_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at       TIMESTAMPTZ NOT NULL,          -- HARD wall-clock deadline: started_at + min(lab.max_duration, org.max_session_duration)
  paused_seconds   INT         NOT NULL DEFAULT 0,    -- cumulative idle-paused time (cost metric only; does NOT extend expires_at)
  completed_at     TIMESTAMPTZ,
  last_active_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  module_id        UUID        REFERENCES course_modules(id) -- 044: the placement this session was launched from; nil for a standalone/library "try" start. finalizeTaskPass completes THIS module, not lab_definitions.module_id, so one lab placed in two courses completes the right one in each
);
-- Status semantics: reset is an *action* (reset_count++, re-provision), not a status —
-- a reset session stays 'running'. Terminal states: completed | expired | failed | terminated_abuse.
-- expires_at is a FIXED wall-clock deadline set at start and never moved. Idle-pause is purely a
-- compute-cost optimization (it stops CPU billing) — it does NOT extend the student's deadline, so
-- a paused session still expires exactly at expires_at. paused_seconds is recorded for cost
-- accounting only. (This avoids the bug where a session paused near expiry would either die early
-- or, if the clock were extended, live unboundedly past the org hard cap.)
-- At most one non-terminal (provisioning|running|paused) session per (user_id, lab_id):
CREATE UNIQUE INDEX lab_sessions_one_active
  ON lab_sessions (user_id, lab_id)
  WHERE status IN ('provisioning','running','paused');

-- Per-task completion state within a session
CREATE TABLE lab_task_completions (
  id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  session_id    UUID        NOT NULL REFERENCES lab_sessions(id) ON DELETE CASCADE,
  task_id       UUID        NOT NULL,  -- task id from the session's pinned snapshot (lab_task_versions.tasks).
                                       -- Deliberately NO FK to live lab_tasks: the snapshot is the source of
                                       -- truth, and a live task may be edited/deleted while this row persists.
  status        TEXT        NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending','passed','skipped')),
  attempts      INT         NOT NULL DEFAULT 0,
  hints_used    INT         NOT NULL DEFAULT 0,
  completed_at  TIMESTAMPTZ,
  UNIQUE (session_id, task_id)
);

-- AI interaction log — hints and explanations are cached forever (called once)
CREATE TABLE lab_ai_interactions (
  id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  session_id        UUID        NOT NULL REFERENCES lab_sessions(id) ON DELETE CASCADE,
  task_id           UUID,       -- snapshot task id (no FK to live lab_tasks; same reasoning as lab_task_completions)
  interaction_type  TEXT        NOT NULL CHECK (interaction_type IN ('hint','explain','diagnose','generate')),
  hint_level        INT,                         -- 1=nudge, 2=specific, 3=near-answer
  cache_key         TEXT,                        -- sha256(session_id + task_id + hint_level) for dedup
  prompt            TEXT        NOT NULL,
  response          TEXT        NOT NULL,
  tokens_used       INT,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Org-level lab capacity config (enforced at session start).
-- A row is NOT guaranteed to exist for every org. When absent, the backend falls back to
-- platform defaults (defined as constants in config, not magic numbers): the column DEFAULTs
-- below are those same platform defaults, applied via COALESCE at read time.
CREATE TABLE lab_org_config (
  org_id                    UUID  PRIMARY KEY REFERENCES orgs(id),
  max_concurrent_sessions   INT   NOT NULL DEFAULT 20,
  max_session_duration      INT   NOT NULL DEFAULT 120,  -- minutes, hard cap
  allowed_images            TEXT[],              -- NULL = platform default images only (NOT all images)
  egress_proxy_enabled      BOOLEAN NOT NULL DEFAULT false,
  updated_at                TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Per-lab egress allowlist. Only consulted when egress_proxy_enabled is true for the org.
-- The egress proxy permits a container to reach ONLY these destinations; everything else is
-- denied. This is the allowlist counterpart to the global SSRF *deny*list in docs/infrastructure.md —
-- both are enforced: a host in the denylist is rejected even if an instructor allowlists it.
CREATE TABLE lab_egress_rules (
  id          UUID  PRIMARY KEY DEFAULT gen_random_uuid(),
  lab_id      UUID  NOT NULL REFERENCES lab_definitions(id) ON DELETE CASCADE,
  host        TEXT  NOT NULL,           -- FQDN or CIDR, e.g. 'archive.ubuntu.com', 'registry.npmjs.org'
  port        INT,                      -- NULL = any port
  protocol    TEXT  NOT NULL DEFAULT 'https' CHECK (protocol IN ('http','https','tcp')),
  reason      TEXT,                     -- instructor note: why this host is needed
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (lab_id, host, port)
);

-- Usage ledger for cost attribution and abuse forensics. One row per metered event.
-- Append-only; never updated. A future billing system consumes this; for now it powers
-- per-org cost dashboards and the "this org is burning compute" alerts. (Katacoda lesson:
-- never run unlimited free compute blind — measure every session-second and AI token.)
CREATE TABLE lab_usage_events (
  id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id        UUID        NOT NULL REFERENCES orgs(id),
  session_id    UUID        REFERENCES lab_sessions(id) ON DELETE SET NULL,
  event_type    TEXT        NOT NULL CHECK (event_type IN ('container_seconds','ai_tokens','validation_seconds')),
  quantity      BIGINT      NOT NULL,   -- seconds, or tokens, depending on event_type
  image         TEXT,                   -- for container_seconds: which image (cost varies by image)
  recorded_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Daily-rolled analytics per lab (populated by lab_analytics_rollup job).
-- Pre-aggregated so the instructor analytics endpoint never scans raw session tables.
CREATE TABLE lab_analytics (
  lab_id              UUID        NOT NULL REFERENCES lab_definitions(id) ON DELETE CASCADE,
  day                 DATE        NOT NULL,
  sessions_started    INT         NOT NULL DEFAULT 0,
  sessions_completed  INT         NOT NULL DEFAULT 0,
  avg_duration_sec    INT         NOT NULL DEFAULT 0,
  avg_score           NUMERIC(6,2) NOT NULL DEFAULT 0,
  total_hints_used    INT         NOT NULL DEFAULT 0,
  per_task_pass_rate  JSONB       NOT NULL DEFAULT '{}',  -- { task_id: pass_rate_0_to_1 }
  computed_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (lab_id, day)
);

-- Indexes
CREATE INDEX ON lab_definitions (course_id, module_id) WHERE is_published; -- section-unlock + "labs in module" lookup
CREATE INDEX ON lab_sessions (user_id, lab_id, status);  -- "has this user a completed session for this lab?" (unlock check)
CREATE INDEX ON lab_sessions (status, expires_at);       -- expiry/idle cleanup jobs (covers running AND paused)
CREATE INDEX ON lab_sessions (org_id, status);           -- concurrency check
CREATE INDEX ON lab_task_completions (session_id);
CREATE INDEX ON lab_egress_rules (lab_id);
CREATE INDEX ON lab_usage_events (org_id, recorded_at);  -- per-org cost rollups over a time window
-- cache_key is UNIQUE, not just indexed: the "AI called once" rule is enforced at the DB,
-- so two concurrent hint requests can't both insert. The handler does INSERT ... ON CONFLICT
-- (cache_key) DO NOTHING then reads the winning row — no app-level locking needed.
CREATE UNIQUE INDEX ON lab_ai_interactions (cache_key) WHERE cache_key IS NOT NULL;
```

---

## API Endpoints

### Student

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/labs/:labId` | Lab overview, **student-safe projection only**: title, type, duration, and per-task `{position, title, description, points, is_optional}`. **Never** returns `verification_script`, `hint_context`, `explanation_context`, or `solution_script` — exposing the verification script reveals the expected end-state (the answer). Those fields are instructor-only. |
| `POST` | `/api/labs/:labId/sessions` | Start session (idempotent via `Idempotency-Key`). Returns `202` + session in `provisioning` — **no WS token yet** (container not ready). Client waits for `running` via the events/poll path below. |
| `GET` | `/api/labs/sessions/:sessionId` | Session state + per-task completion status (same student-safe task projection — no scripts). Poll target for readiness. |
| `GET` | `/api/labs/sessions/:sessionId/events` | SSE stream: emits a single `ready` or `failed` event when provisioning resolves |
| `POST` | `/api/labs/sessions/:sessionId/ws-token` | Mint a fresh 5-min `session_token` for (re)connecting; only valid once `status='running'`; auth'd with the user's main JWT |
| `GET` | `/api/labs/sessions/:sessionId/ws` | WebSocket upgrade (lab proxy handles; validates `session_token`) |
| `POST` | `/api/labs/sessions/:sessionId/tasks/:taskId/verify` | Run verification script |
| `POST` | `/api/labs/sessions/:sessionId/verify-all` | Run every task's verification in order (cumulative for stateful labs) |
| `POST` | `/api/labs/sessions/:sessionId/tasks/:taskId/hint` | AI hint (level 1→2→3) |
| `POST` | `/api/labs/sessions/:sessionId/tasks/:taskId/skip` | Skip optional task |
| `POST` | `/api/labs/sessions/:sessionId/reset` | Reset container (staged: new container healthy before old is killed; costs 1 reset_count) |
| `POST` | `/api/labs/sessions/:sessionId/end` | End session early. Kills the container AND sets a terminal status in one transaction: `completed` if all non-optional tasks passed, else `expired` (partial score kept). Never leaves the session `running` — otherwise the one-active index and expiry job would leak it. |

#### Mentor attach and recording (issue #301)

A mentor or instructor can watch a learner's running lab terminal, with the learner's consent each time. A learner can also record a session and replay it.

| Method | Path | Who | Description |
|---|---|---|---|
| `GET` | `/api/labs/sessions/:sessionId/sharing` | learner | Pending requests, people attached now, recording state |
| `POST` | `/api/labs/attachments/:id/decisions/:action` | learner | `accept`, `decline`, `grant` (typing), `revoke`, `end` |
| `PUT` | `/api/labs/sessions/:sessionId/recording` | learner | `{on}`. Off until the learner turns it on |
| `GET` | `/api/labs/recordings` | learner | Own recordings, paginated |
| `GET` | `/api/labs/recordings/:id` | learner, or whoever may attach | Replay events. Refused in a view-as session |
| `DELETE` | `/api/labs/recordings/:id` | learner | Delete the recording |
| `GET` | `/api/labs/attach/sessions` | `labs.attach` | Running labs the caller may ask to watch, paginated |
| `GET` | `/api/labs/attach/recordings` | `labs.attach` | Recordings the caller may replay, paginated |
| `POST` | `/api/labs/sessions/:sessionId/attachments` | `labs.attach` | Ask to watch. Asking twice returns the same open request |
| `GET` | `/api/labs/attachments/:id` | `labs.attach` | The caller's own request |
| `POST` | `/api/labs/attachments/:id/ws-token` | `labs.attach` | Single-use, 1-minute token for `wss://<labproxy>/attach` |
| `POST` | `/api/labs/attachments/:id/leave` | `labs.attach` | Stop watching, or withdraw the request |

**Who may ask.** The code `labs.attach` alone is not enough. The caller and the learner must both be active members of the session's org, and one of these must hold (`watchableBy` in `labs/share.go`): an open mentorship conversation assigned to the caller; the learner is a student in a group the caller mentors, or in a group below it; or the lab is in a course the caller created and the learner is enrolled in. `groups.manage` does not lift this, so an admin cannot watch a learner they do not teach.

**Consent.** A request runs out after 5 minutes. After a decline the same person must wait 5 minutes to ask again. Accepting only allows watching; typing is a second, separate grant. The lab shows everyone attached, with "Stop typing" and "Stop watching", until they are gone. If the lab cannot load that list it says so.

**Enforcement.** `labproxy` reads the attachment row for every input frame and drops the frame unless the row is active with `can_write`; a failed read drops it too. A decision nudges open viewers through Redis, and each viewer also re-reads its row every 2 seconds, so ending a session closes the socket even if the nudge is lost. The sweep job ends attachments whose session ended, whose mentor lost the permission or relationship, or who closed the page.

**Audit.** `audit_logs` gets a row (target `lab_session`) for each request, decline, expiry, accept, connect, typing grant, typing revoke and end, for recording on and off, for a deletion, and for each replay by someone other than the learner. Terminal content is never written to the audit log.

**What a recording holds.** Terminal output and size changes with their times. Key presses are never stored: a password typed at a prompt that does not echo is not in the recording. Whatever the terminal prints is, so an echoed secret can be. Common secret shapes are masked on a best-effort basis, the same way as terminal history. The live view is not masked: a mentor who is allowed to watch sees the terminal as it is.

**Storage.** While the lab runs, events are buffered in Redis (cap 5 MB for a session; recording stops there and the replay says so). When the session ends or expires, the sweep writes one object, `lab-recordings/<id>.jsonl`, to the private bucket and marks the `lab_recordings` row `ready`. Recordings are deleted 30 days after they were started.

#### File management (implemented)

All operate on a fixed workdir (`/home/labuser/work`) inside the session's container via
`ContainerService.Exec` — no new container capabilities. Every path is validated by
`resolveWorkdirPath` (`backend/internal/labs/service_files.go`) to reject absolute paths and any
`..` traversal before it ever reaches a shell command. File content is written via a quoted
heredoc (`<<'MF_LABFILE_EOF'`), which disables shell expansion so student content is never
interpreted (`$VAR`, `` `cmd` ``, `$()` are written byte-for-byte).

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/labs/sessions/:sessionId/files` | List every file/dir under the workdir: `[{path, type}]` |
| `GET` | `/api/labs/sessions/:sessionId/files/read?path=` | Read one file: `{content}` |
| `PUT` | `/api/labs/sessions/:sessionId/files` | Create/overwrite a file. Body: `{path, content}` |
| `POST` | `/api/labs/sessions/:sessionId/files/rename` | Move/rename. Body: `{from, to}` |
| `DELETE` | `/api/labs/sessions/:sessionId/files?path=` | Delete a file |
| `POST` | `/api/labs/sessions/:sessionId/files/validate` | `kubectl apply --dry-run=server -f <path>` against the real apiserver — no separate YAML linter. Body: `{path}`. Response: `{valid, stdout, stderr}` (stdout/stderr always returned, even on failure, so the student sees kubectl's real error) |
| `GET` | `/api/labs/sessions/:sessionId/resources` | `kubectl get all,ns,pv,pvc,cm,secret -A -o json`, refresh-on-demand only (no watch/stream) |

### Instructor

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/instructor/labs` | Create lab definition |
| `PUT` | `/api/instructor/labs/:labId` | Update lab metadata |
| `POST` | `/api/instructor/labs/:labId/publish` | Publish lab. Validates: image exists (`docker manifest inspect`); ≥1 task **except `playground`** (task-free by design); and if `is_required`, at least one **non-optional** task must exist (else completion would be vacuously true and unlock for free — so a `playground` can never be `is_required`). Then **cuts a new `lab_task_versions` snapshot** (frozen tasks; empty array for playground) and sets `is_published=true` + `published_version_id`. New sessions pin the latest version; in-flight sessions keep their old pinned version. Re-publishing cuts a new version — never mutates an existing one. |
| `POST` | `/api/instructor/labs/:labId/tasks` | Add task |
| `PUT` | `/api/instructor/labs/:labId/tasks/:taskId` | Edit task |
| `DELETE` | `/api/instructor/labs/:labId/tasks/:taskId` | Remove task |
| `POST` | `/api/instructor/labs/:labId/reorder` | Reorder tasks (body: `[{task_id, position}]`) |
| `POST` | `/api/instructor/labs/:labId/generate` | **One-shot** AI task-list draft for an *existing* lab (quick "fill this lab with tasks" shortcut). Distinct from the conversational creation flow below — no session, no revision loop, no validation. Returns a draft the instructor pastes/edits. For full authoring use `/labs/creation`. |
| `GET`/`PUT` | `/api/instructor/labs/:labId/egress` | View / set the lab's `lab_egress_rules` allowlist (only effective when org egress proxy is enabled) |
| `POST` | `/api/instructor/labs/:labId/test-session` | Start instructor test session (is_test=true) |
| `GET` | `/api/instructor/labs/:labId/analytics` | Completion rates, avg time, common failure tasks |
| `GET` | `/api/admin/labs/usage` | Org-admin (`admin.manage_org`): per-org lab compute + AI-token usage from `lab_usage_events` over a window. `?days=` (30, 1-365), `?student_limit=` (50, 1-200) → `{window_days, org, by_course[], by_student[]}`. Also the source for the admin dashboard tile |

---

## AI Integration

All AI responses are cached forever. First call stores in `lab_ai_interactions`. Subsequent identical requests (`cache_key` match) return the stored row. No re-generation.

### Hint System (3 levels)

**Implemented (Phase 0, 2026-09-29).** `POST /api/labs/sessions/:sessionId/tasks/:taskId/hint`
(`backend/internal/labs/hint.go`, `Service.RequestHint`) — the generic endpoint documented here
since labs Phase 3 but never built until now.

```
cache_key = sha256(session_id + task_id + hint_level)

Level 1 (first hint): Conceptual nudge — what approach to take
Level 2 (second hint): More specific — what command category or file to look at
Level 3 (third hint): Near-answer — the exact syntax with one gap for student to fill

Max 3 hints per task per session. A 4th request returns ErrMaxHintsReached (429) — the level-3
hint text was already delivered to the client on the 3rd call and stays visible in the drawer;
this endpoint only refuses generating a nonexistent 4th level.
```

Each call auto-advances the level: `level = hints_used + 1`, computed after the existing
`IncrementHintsUsed` (already used by the pre-existing scoring path) atomically bumps the
counter — so there is no client-supplied level and no way to skip ahead. The cache key is scoped
to `session_id`, not `user_id`, per this section's original reasoning. A per-`(session, task)`
Redis `SetNX` (`HintRateLimitSeconds`, same pattern as `VerifyTask`'s own rate limit) collapses an
accidental double-click before either the level advances or any AI call happens.

The shared Redis-backed circuit breaker described under **Runaway AI retry storms** below gates
every hint generation: a request that would need a fresh AI call while the breaker is open, or
that gets `ErrAICircuitOpen`/`ErrAIUnavailable` from a real provider failure, returns that error
**without incrementing `hints_used`** — a flaky provider never burns a student's hint budget for
nothing. `hints_used` only advances once real content exists (a cache hit, or a freshly generated
and successfully stored response) — the same "count completed requests, not attempts" precedent
`VerifyTask`'s `attempts` counter already sets.

Prompt context actually includes (`backend/internal/labs/hint.go`'s `buildHintUserPrompt`):
- Task title + description + the task's authored `hint_context` (if any)
- Current attempt count (`lab_task_completions.attempts`)
- Hint level

**Deviation from this section's original design:** terminal/grader output is NOT yet included.
That requires the PTY ring buffer described below (**Terminal history source**), which does not
exist yet — nothing in `cmd/labproxy` currently captures ttyd's PTY traffic anywhere. Wiring the
hint prompt to real terminal history is follow-up work once that buffer is built; today's prompt
uses only the task's own authored content plus the attempt count, which is honest but weaker than
the original design. `lab_tasks` has no per-level authored-hint field (only the single
`hint_context` extra-context column), so every level is AI-generated — there is no
authored/static-hint branch to implement.

> **Terminal history source (not yet implemented).** ttyd serves an interactive **PTY**; its I/O
> does not appear in `docker logs` (which only captures the container's PID-1 stdout/stderr). The
> lab proxy would need to be the component that captures PTY traffic — maintaining a bounded
> per-session **ring buffer** (last ~200 lines, capped in bytes) in Redis keyed by `session_id` —
> for AI features to read via an internal proxy/Redis call. For `code`-type labs (no PTY), the
> "history" would instead be the student's last submitted source + Piston run output. None of this
> exists yet; see the deviation note above.

### Debug labs / pluggable lab kinds

**Implemented (Phase 1a, 2026-09-30):** the runtime half. Design: `docs/debug-labs.md` ("Generic lab-kind architecture").

- **`lab_type` vs `lab_kind`.** `lab_definitions.lab_type` (DB CHECK, now including `debug`) is the closed **runtime/workspace shape** (image/profile, which frontend workspace). `lab_recipes.lab_kind` is the open **authoring plugin** identity. They are 1:1 for `debug` today but independent by design.
- **Plugin seam:** `backend/internal/labkinds` (`Kind` interface + registry, `debug.go` the only implementation, self-registering via `init()`). Core `labs` code only ever does `labkinds.Get(lab.LabType)`: variant pick and workspace seeding at session start, grading dispatch (`VerifyTask`/`SubmitAll`), the session's workspace block, debrief, write-up rubric, hint ground truth.
- **Where builds come from:** instructor (org) recipes build in the app (`lab.recipe_build` / `lab.recipe_verify`). Platform recipes (course content, `lab_recipes.is_platform`) are verified in CI into a labset and published by `coursegen blocks import` on deploy; the app refuses to build them (409 `platform_recipe`) and has no fallback. See `docs/debug-labs.md` "Platform labs: CI artifacts".
- **Variants:** a lab with a `build_id` picks `variant_key = variants[sha256(user_id|lab_id) % N]` at `StartSession`, pinned on `lab_sessions.variant_key`.
- **Bundles are private and content-addressed.** `lab_build_variants` stores `workspace_bundle_key/_sha256` and `grader_bundle_key/_sha256` (`lab-bundles/<sha256>.tar.gz`) in the **private** MinIO bucket (`MINIO_PRIVATE_BUCKET`, default `<MINIO_BUCKET>-private`; `storage.PrivateStore`, no public-read policy, no presigned URLs). Server-side `Download` only, sha256 re-verified on every download; `lab.bundle_gc` deletes unreferenced keys after 24 h. The public bucket policy (`MinioClient.EnsureBucket`) grants anonymous `s3:GetObject` for the whole bucket, which is why bundles must never use it.
- **Seeding:** `prepareLabEnvironment` streams the pristine workspace bundle via `ExecStdin` (`tar -xzf - -C /home/labuser/work`, as labuser), then runs `setup_script`.
- **Clean-room grading (`labs.GradeInCleanRoom`).** A Check starts a separate `mindforge-validate-grade-*` sandbox (`ContainerRuntime.StartValidation`, swept by `lab.cleanup_containers`), seeds it with the pristine workspace, overlays only the student's editable regular files (captured from their container with the trusted `ExecCapture`, 16 MB cap; `.git`, dependency dirs and `protected` manifest paths excluded, no symlinks), streams the grader bundle to `/opt/mindforge/grade.sh <mode> --seed <crypto-random>`, then kills the sandbox. Hidden tests never exist in the student's container. Bounded by `LABS_CLEANROOM_MAX_CONCURRENT` (default 4 per backend process; 2 on a 4-CPU node), `DebugGradeTimeoutSeconds` (90 per mode), a 30 s per-session Redis cooldown (`DebugGradeCooldownSeconds`, released on infrastructure errors), and metered as `validation_seconds`. `SubmitAll` (the Check button) grades all pending script tasks in ONE sandbox.
- **`grade.sh` contract.** stdin = grader bundle (tar.gz, <=1 MB cap, path-safe, no symlinks). Modes are defined by the bundle's `grader.json` (engine: `/opt/mindforge/grader/run_grade.py`; probe kinds P/Q/C/M/L/H/T in `lib/probes/`, parameterised by JSON). stdout = one JSON object `{mode, passed, checks:[{name, passed, message?}], error?}` with author messages only. The debug kind's modes are `symptom`, `regression`, `student-test` (`labkinds.DebugKind.GradeModes`); a task's `verification_script` holds the mode, `grader='script'`. `grader='writeup_review'` tasks are never run by Check.
- **IDE credential.** `labs.DeriveIDECredential` = HMAC-SHA256(secret, `"mindforge/container-credential/ide/v1:"+session_id)`, a different domain from ttyd's, written raw to `/home/labuser/.mf-ide-cred` by `writeContainerCredentials` at the same three points as the ttyd credential (warm claim, cold start, reset replacement). `services.d/ide.sh` waits for it and passes `--connection-token-file`. labproxy recomputes it and injects it (`vscode-tkn` cookie on every request, plus the `tkn` query on WebSocket upgrades only: openvscode 302s any plain request carrying `tkn`) **only** on requests to the variant's `ide_port`, overwriting any client value, and scrubs `tkn` from redirects. The `vscode-tkn` Set-Cookie is passed through: the web client reads it to authenticate its workbench WebSocket. Silent cookie refresh: `/__mf/preview-auth?t=<fresh>&next=/__mf/ok` (the `/__mf/ok` path answers 204 on the preview origin).
- **Image** `lab-images/lab-debug/` (`mindforge/lab-debug:1`, profile `debug-ide`: 2 CPU / 2048 MB / 5 GB target, **not** elevated — map with `LABS_IMAGE_PROFILES=mindforge/lab-debug:1:debug-ide`). Postgres 16 (as labuser, `pg_stat_statements`), Redis, openvscode-server, ttyd, `/opt/wheels`, `/opt/scaffold`. Image-local supervisor `mf-supervisor`/`mf-svc` runs `/opt/mindforge/services.d/*.sh` and the workspace's `.lab/services/*.sh`, logging to `/var/log/mindforge-lab/<svc>.log`.
- **Endpoints (student router):** `GET /api/labs/sessions/{id}` gains a block keyed by kind name (`debug`: `{brief, ide_port, app_ports}`); `GET /api/labs/sessions/{id}/debrief` (completed only); `POST /api/labs/sessions/{id}/writeup-review` (rubric scoring via the AI provider, cached `sha256(session+"writeup"+sha256(content))`, <=3 fresh reviews/session, student text delimited as untrusted); `GET /api/labs/catalog?kind=&stack=&category=&difficulty=&q=` (any lab with a `lab_catalog_meta` row; `kind` filters `lab_type`; `q`, at most 100 characters, matches the title or a skill, case-insensitive; the catalog page's search box sets it).
- **Completion policy (`labkinds.Kind.CompletionPolicy`).** `CompleteOnRequiredPass` (default; every hand-authored lab type) completes the session the instant the last required task passes. `CompleteOnFinish` (debug) only records `lab_sessions.required_passed_at` at that moment and credits the course module then (once), but keeps the session active so the optional write-up can still be submitted; the student's **Finish** (`POST /sessions/{id}/end`: completed when the required tasks passed, expired otherwise) or the deadline closes it. Expiry (`requireSessionLive`, the `lab.expire_sessions` reaper) closes a session with `required_passed_at` set as `completed`, everything else as `expired`; idle-pause and the hard deadline still apply. The debrief unlocks only at `completed`. Migration `046_lab_completion_policy.sql` adds `required_passed_at`, `writeup_review` (latest review JSON, shown in the debrief) and `student_diff` (captured by `SandboxCloser` before the sandbox is killed on EVERY close path: Finish, the request-time deadline check, the reaper incl. the idle-kill fallback; bounded 12 s, best-effort, 4 concurrent in the reaper). Reset clears `required_passed_at` and `writeup_review`. A request that notices the deadline gets 409 with code `lab_session_completed_at_deadline` ("Time's up — your lab was completed.") when the session closed as completed, vs 409 `lab_session_expired` when it truly expired (409, not 410: the session resource still exists; the code, not the status, carries the meaning). Check, write-up review and hints in the debug workspace toast and route to the result page for both. Error codes live in `internal/labs/codes.go` (`lab_session_already_ended`, `rate_limited`, `grader_busy`, `hint_not_supported`, `max_hints_reached`, `writeup_review_limit`, `ai_unavailable`) and are mirrored in `LAB_ERROR_CODES` (`frontend/lib/labs.ts`).
- **Retry-After.** Every labs SetNX cooldown goes through `Service.acquireCooldown`, returning `*RateLimitedError` (still `errors.Is(ErrRateLimited)`) with the key's remaining TTL; `writeDomainError` sets `Retry-After`. The frontend `apiAction` exposes it as `ActionResult.retryAfter` for every failure.
- **Task grader on the API.** Lab task views (`GET /api/labs/{id}`, library preview) carry `grader` (`script`/`writeup_review`); the hint endpoint answers 422 for a `writeup_review` task and the UI hides Hint for it.
- **Hints (all labs):** `Idempotency-Key` header replays the original result for 10 min (a double-submit cannot burn two levels); the terminal history ring buffer (labproxy `termhistory.go` writes output frames to Redis list `lab:term:<session_id>`, newest first, <=100 chunks x 2 KB, 2 h TTL) feeds the last ~4 KB (ANSI-stripped, delimited as untrusted) into hint prompts. For lab kinds, level 1 is the authored ladder (no AI), levels 2-3 add ground truth, the ladder, the student's git diff vs baseline (<=8 KB), the last grader output, and a leak filter (regenerate once, then authored fallback) against lines the reference fix adds. There is still no failure-diagnosis path (`InteractionTypeDiagnose` is unused), so nothing feeds terminal history there yet.

- **Mission UI (per-org).** `org_settings.labs.debug_ui` (`old` default / `new`) switches debug labs between the side-panel workspace and
  the mission workspace (briefing + Start gate, deadline auto-submit, rail, activity tracking). Endpoints: `POST /sessions/{id}/mission/start`,
  `POST|GET /sessions/{id}/activity`, admin `GET|PATCH /api/admin/labs/settings`, `GET /api/admin/labs/sessions/{id}/activity`;
  `GET /sessions/{id}` returns `lab_ui`. Tables/columns: `lab_sessions.mission_started_at`, `lab_activity_events` (migration 005). Design:
  `docs/debug-labs.md` "Mission UI".

### Post-Completion Explanation (auto-triggered on task pass)

Queued as a background job after verification passes. Stored in `lab_ai_interactions` with `type='explain'`. Shown in the task panel when student clicks "Why did this work?".

Context: task description + what the student ran (slice of the PTY ring buffer from task start to pass time — see Terminal history source above; `docker logs` is not used).

### Failure Diagnosis (auto-triggered from attempt 3)

Triggered when a verify call fails with `attempts >= 3` **and** no diagnosis has been generated yet
for this (session, task) — guarded by the `lab_ai_interactions` cache so it fires once, not on
every failure past 3 (an exact `attempts = 3` check would silently never fire if attempts jumped
past 3 due to a prior diagnosis failure or a concurrent verify). Returns inline in the verify
response under the `diagnosis` field.

Context: verification script source + verification stderr + last 30 lines from the PTY ring buffer.

### Instructor Lab Generation (one-shot)

```
POST /api/instructor/labs/:labId/generate
Body: { "topic": "Kubernetes pod scheduling with taints and tolerations", "task_count": 5 }

Returns: [{ title, description, verification_script, hint_context, position }]
```

Output is a draft. Instructor reviews, edits scripts, then saves. AI output is never auto-committed to `lab_tasks`.

**Relationship to the conversational creation flow.** This endpoint is the lightweight path:
one Claude call, no conversation state, no self-validating containers, no version history. It is for
an instructor who already created a lab shell and wants tasks scaffolded quickly. The full
**AI Lab Creation Flow** (`/api/instructor/labs/creation/...`, below) is the rich path: stateful
conversation, cheap-plan-before-expensive-draft, delta revisions, script self-validation, rollback.
Both share the same `submit_draft` tool schema and the same post-generation static-analysis pass
(package-existence check, `bash -n`, `shellcheck`) so generated scripts get identical safety
treatment regardless of path. Neither auto-commits.

---

## Frontend Components

| Component | File path | Description |
|---|---|---|
| `LabLauncher` | `components/labs/lab-launcher.tsx` | Button + overview modal in module page; "Start Lab" CTA |
| `LabEnvironment` | `components/labs/lab-environment.tsx` | Full-screen layout wrapper |
| `LabTaskPanel` | `components/labs/lab-task-panel.tsx` | Left pane: task checklist + current task description |
| `LabTerminal` | `components/labs/lab-terminal.tsx` | Right pane: xterm.js terminal connected to WS |
| `LabTimer` | `components/labs/lab-timer.tsx` | Countdown from expires_at; red at 10 min remaining |
| `HintDrawer` | `components/labs/hint-drawer.tsx` | Slides in from right; shows AI hint; previous hints scrollable |
| `LabResetModal` | `components/labs/lab-reset-modal.tsx` | Confirm reset; shows resets remaining |
| `LabCompletionScreen` | `components/labs/lab-completion-screen.tsx` | Score, time, tasks passed/skipped, AI summary |
| `InstructorLabBuilder` | `components/instructor/lab-builder.tsx` | Drag-to-reorder tasks, script editor, AI generate, test session |

Terminal uses `xterm.js` + `@xterm/addon-fit` + `@xterm/addon-web-links`. Loaded via `next/dynamic` (client only, no SSR).

---

## Background Jobs

| Job | Schedule | Action |
|---|---|---|
| `expire_lab_sessions` | Every 60s | Find `status IN ('running','paused')` where `expires_at < now()` → if `container_id IS NOT NULL`, kill (or unpause-then-kill) the container; mark `expired`; record any passed-task score to course progress. Must include `paused`, or idle-paused sessions never expire and leak containers. `code` sessions (no container) are just marked `expired`. |
| `idle_pause_sessions` | Every 5 min | Find `status='running'`, `container_id IS NOT NULL` sessions with `last_active_at < now() - 15min` and no active WS in the proxy's Redis connection registry → `docker pause`; status → `paused`; record pause start |
| `resume_on_connect` | On WS connect / verify | If session is `paused`, `docker unpause`, add the just-ended pause duration to `paused_seconds` (cost metric — `expires_at` is NOT moved), status → `running`, before serving the request |
| `cleanup_dead_containers` | Every 10 min | Find containers named `mindforge-lab-*` with no matching `provisioning/running/paused` session → `docker rm -f`. Includes `provisioning` so a container mid-startup is never reaped as an orphan; only reaps containers whose session reached a terminal state or never existed. A 2-min grace on container age guards the provisioning window. |
| `lab.warm_pool_reconcile` | Every 60s | Metrics-driven warm pool planner (`labs/warmpool.go`). Each tick, **per image**: gather the signal matrix (platform-active users, enrolled-active, starts in last 60m, historical expected starts for this hour/day-of-week, scheduled cohort starts in next 60m, EWMA measured warm-up seconds, current ready/warming/claimed counts) → compute a target warm count by Little's Law (`ceil(λ×W×safety)`; mode `auto`, or `fixed`/`off` from the operator's `LABS_WARM_POOL_OVERRIDES`) capped by `LABS_WARM_POOL_GLOBAL_MAX` → start/stop `mindforge-warm-*` containers to converge. Each warm start is timed to real readiness (`lab-ready` probe) and folded into `lab_image_warmup_stats`, so W is measured rather than assumed. Every tick writes a `lab_warm_pool_decisions` row whose `inputs` jsonb is the exact metrics snapshot the decision used — the admin UI renders this matrix. |
| `test_session_cleanup` | Hourly | Delete `is_test=true` sessions older than 2 hours; kill their containers |
| `monitor_container_resources` | Every 60s | Over all non-terminal sessions **with `container_id IS NOT NULL`** (incl. playground; excludes container-less `code` labs): `docker stats` for CPU, `docker exec df` for disk. >90% CPU for >5 min with no WS activity → kill + `terminated_abuse`. Disk ≥95% → flag session, surface "disk full" on next interaction. Covers labs that never call verify. |
| `lab_analytics_rollup` | Daily 02:00 | Aggregate pass rates, avg time, hint usage per lab into `lab_analytics` table (UPSERT on `(lab_id, day)`) |
| `meter_usage` | On session/validation teardown + every 60s for live sessions | Append `container_seconds` (and `validation_seconds`) to `lab_usage_events`; AI token events are written inline when each AI call returns. Drives cost dashboards + over-budget alerts. |
| `lab.share_sweep` | Every 60s | Expire unanswered attach requests, end attachments that lost their session, access or viewer, store recordings of ended sessions, delete recordings older than 30 days, and remove the objects of deleted recordings |
| `purge_ai_interactions` | Daily 04:00 | Redact `prompt`/`response` on `lab_ai_interactions` older than 90 days (terminal history is PII); keep tokens/cache_key/timestamps for analytics. |

---

## Edge Cases

### Session Lifecycle

| Case | Handling |
|---|---|
| **TTL expires mid-task** | `expire_lab_sessions` job kills container, marks `expired`. Completed tasks are kept. No resume after expiry — user starts a new session from scratch. |
| **Browser tab closed / disconnect** | Container keeps running until `expires_at`. WS reconnect re-attaches via session_id + fresh WS token. `last_active_at` gap triggers idle pause at 15 min. |
| **User opens lab in two tabs** | Second WS connection is accepted (proxy allows multiple readers). Both tabs share the same PTY. This is fine — KodeKloud allows it too. |
| **User navigates away and returns** | `GET /sessions/:id` returns current state. If `running`, show "Resume Lab" button. If `expired`, show "Start New Attempt". |
| **Session stuck in `provisioning`** | Container start timeout is 30s. If container doesn't reach `running` in 30s, mark session `failed`, surface error to user, allow retry. |

### Container / Environment

| Case | Handling |
|---|---|
| **User corrupts the environment** | Reset button: kill container, provision new one with same image + setup_script. Deducts from `reset_count`. Completed tasks persist. At `max_resets`, reset button is disabled — user must end session. |
| **Reset wipes state a passed stateful task depended on** | A reset rebuilds the container from `setup_script` only — any state a student created (a running container, a file, a configured service) is gone, even though the `passed` row for the task that created it persists. Later `is_stateful` tasks can then fail because their prerequisite is missing. Handling: on reset, the verify endpoint re-evaluates downstream stateful tasks lazily — when the student next verifies a stateful task whose upstream state is absent, the UI shows "This task depends on earlier setup that the reset cleared; re-run the earlier steps." Passed scores are never revoked, but the student must rebuild state to progress. Labs with heavy cross-task state should mark those tasks `is_stateful: true` so the builder warns the instructor that reset is destructive for them. |
| **Verification script hangs** | Wrapped with `timeout N bash -c "..."`, `N` = the task's optional `verify_timeout_seconds` (default 10, max 120; `labs.TaskSnapshot.VerifyTimeout`), plus a context deadline of N+5 s as a backstop. Only a verifier that must run a real workflow (push to a throwaway repo, wait for CI) sets it; every other task keeps 10 s. Returns "Verification timed out — check if the process is still running" as the error. |
| **Container OOM killed** | Docker restart policy is `no`. Session detects dead container on next verify/WS call → auto-mark `failed` with "Environment crashed — please reset". |
| **Disk quota exceeded** | Docker `--storage-opt size=3G`. Container pauses on limit. Verify returns "Disk full — reset or delete files". |
| **setup_script fails** | Captured stdout/stderr logged to session. Session marked `failed`. Error shown to student: "Lab environment failed to initialize". Instructor sees full stderr in test sessions. |
| **Container image not found** | Validated at lab publish time (`docker manifest inspect`). Publish blocked if image pull fails. Students never hit this at runtime. |
| **Docker daemon unreachable** | Provision call returns 503. Student sees "Lab service unavailable". No session created. Retryable. |

### Verification

| Case | Handling |
|---|---|
| **Student clicks verify before doing anything** | Script runs, fails fast (exit ≠ 0). `attempts++`. Normal failure path. |
| **Student clicks verify repeatedly (spam)** | Rate limit: 1 verify per task per 3 seconds (Redis sliding window). 429 returned otherwise. |
| **Double-click races on verify button** | Button disabled immediately on first click, re-enabled on response. Server-side: if task already `passed`, verify returns cached pass immediately (idempotent). |
| **Verification script has a bug** | Instructor catches this in test sessions. If a student hits a broken script, they can skip the task (if optional) or contact instructor. Analytics will show 0% pass rate, flagging it. |
| **Malicious verification script** | Instructors are org-admins (trusted). Verification runs inside the user container — no host mount, no bare `--privileged`. Worst case for an ordinary lab: student's own container is affected. For a nested-Docker lab (see "Nested Docker labs" below), the container holds real elevated capabilities — worst case is host-level, which is why that image class is operator- and org-gated separately from ordinary trust-the-instructor reasoning. |

### AI

| Case | Handling |
|---|---|
| **Hint request spam** | Max 3 hints per task per session (enforced in DB: `hints_used` column). Beyond level 3, return level 3 cached response. No new AI calls. |
| **Same prompt, different sessions** | `cache_key = sha256(session_id + task_id + hint_level)` — per-session cache. The same user retrying a lab in a new session gets fresh hints generated against that session's terminal state; a stale hint from a prior attempt is never replayed. |
| **Claude API down** | Hint/explain endpoints return 503 with `"AI service unavailable"`. Verify still works — verification is independent of AI. |
| **Explanation job fails** | Queued as a background job. On failure, retried 3 times with exponential backoff. If all retries fail, explanation simply won't appear in the UI. Non-blocking. |
| **AI generates bad verification script** | Generate endpoint returns a draft only. Instructor must review and save explicitly. No auto-commit. Instructor test session validates scripts before publishing. |

### Multi-tenancy / Concurrency

| Case | Handling |
|---|---|
| **Org exceeds concurrent session limit** | `POST /sessions` enforces the cap atomically, not check-then-insert (which races: two simultaneous starts both pass a naive count). The handler takes a Postgres advisory lock keyed on `org_id` (`pg_advisory_xact_lock(hashtext(org_id))`), counts non-terminal sessions for the org inside the same transaction, inserts the new session, then releases on commit. Two concurrent starts serialize; the second sees the first's row and gets 429 "Lab capacity reached, try again shortly." The org cap falls back to the platform default when no `lab_org_config` row exists (COALESCE). |
| **User exceeds per-user concurrency** | The partial unique index `lab_sessions_one_active (user_id, lab_id) WHERE status IN ('provisioning','running','paused')` makes a duplicate active session for the same lab a DB-level constraint violation, not an app-level check. The 2-concurrent-sessions-across-all-labs cap is enforced inside the same advisory-locked transaction as the org cap. |
| **Two users start same lab at same time** | Each gets their own container and session. No shared state. Fully isolated. |
| **Same user POSTs /sessions again while one is active** | Whether via a repeated `Idempotency-Key` or a fresh one, the handler must return the existing active session (200 with that session), not surface the raw `lab_sessions_one_active` unique-violation as a 500. The handler catches the conflict and resolves to the current active session. |
| **`verify` / `verify-all` spam** | Per-task verify is 1/3s (Redis). `verify-all` has its own limit (1 per 10s per session) since one call fans out to every task's `docker exec`; otherwise it's a cheap way to spawn many execs. |
| **Instructor edits lab while student is in session** | `lab_tasks` is the live editable copy; sessions never read it. Each session pins `task_version_id` → an immutable `lab_task_versions` snapshot cut at publish time. An instructor editing tasks and re-publishing cuts a *new* version; in-flight sessions keep their pinned version for their whole lifetime — same scripts, same scoring, same task order. There is no live-read path that could change a running session. |
| **Lab deleted while sessions are active** | Soft-delete only (`is_published = false`). Active sessions run to completion. Hard-delete blocked if any `status IN ('running','paused')` sessions exist. |

### Progress & Scoring

| Case | Handling |
|---|---|
| **Student ends session without completing all tasks** | Partial score (sum of passed tasks' points, after any hint penalty) is always recorded to progress. But a *required* lab only counts toward **section unlock** when the session is `completed` (all non-optional tasks passed) — partial passes never unlock. Optional labs never gate unlock regardless. |
| **Required lab blocks section unlock** | "Required tasks" = tasks with `is_optional=false`. A session reaches `status='completed'` (set by the verify handler's completion check, not a job) when every non-optional task in its pinned version is passed. Section unlock requires: for **every** module with `course_modules.lab_is_required=true` (per placement — 044), the user has at least one `completed` session recorded against *that module* (`lab_sessions.module_id`, not just any session for the underlying lab). Multiple required lab placements in one module → all must be completed. |
| **Who transitions a session to `completed`** | The verify handler. After marking a task passed, inside the same transaction it checks (under `SELECT ... FOR UPDATE`) whether all non-optional tasks in the pinned version are now passed; if so it sets `status='completed'`, `completed_at`, and writes course progress. `POST /sessions/:id/end` also lands a terminal status (`completed` if all non-optional passed, else `expired`) so no path leaves a session stuck in `running`. No background job ever sets `completed` — only verify and end do. |
| **Session expired before all tasks done** | Expired sessions still count earned score. Course progress updated with partial score. Required lab remains unblocked (student must start new session and pass remaining required tasks). |
| **Instructor test sessions** | `is_test=true` sessions never update course progress, never count toward analytics, container removed within 2 hours. |

### Terminal & WebSocket (xterm.js Production Issues)

| Case | Handling |
|---|---|
| **PTY WebSocket closes silently** | The WS `onclose` event is not always fired on network drop or container restart. Implement a heartbeat ping/pong every 15s. If 2 consecutive pings are missed, treat as disconnected and trigger reconnect. |
| **Terminal becomes unresponsive (blinking cursor, no input)** | Reported on KodeKloud and in xterm.js issues. Caused by a stale PTY state after WS reconnection. On reconnect, send a `\r` (carriage return) to the PTY to reset the prompt state. If still unresponsive after 3s, offer "Refresh terminal" button that tears down and recreates the xterm.js instance without ending the session. |
| **Blacked-out / corrupt cell artifacts** | xterm.js rendering bug on resize. Fix: debounce terminal resize events by 150ms using `@xterm/addon-fit`. Never call `fit()` during a WS write. |
| **Raw control JSON appearing in terminal output** | Control frames (resize commands, metadata) are prefixed with a `0x00` byte. The proxy must filter these before writing to xterm. Filter: if `data[0] === 0x00`, parse as control; else write to terminal. |
| **Double-send to WebSocket** | Known xterm.js issue — `onData` fires twice for some paste events. Deduplicate on the proxy side: discard if identical payload received within 10ms on same session. |
| **WS reconnect exponential backoff** | On disconnect: retry after 1s, 2s, 4s, 8s, then give up and show "Connection lost — reconnect" button. Don't retry indefinitely (burns connections on a dead container). |
| **Terminal resize after reconnect wrong size** | xterm.js loses track of terminal dimensions after reconnect. On every WS reconnect, immediately send a resize control frame with the current `cols` × `rows` from `addon-fit`. |
| **Copy-paste large text into terminal** | Large pastes (~10KB+) can flood the PTY input buffer and hang the terminal. Chunk large pastes into 512-byte segments with 50ms delay between chunks via the proxy. |

### Container Security (Hardening Beyond Defaults)

| Case | Handling |
|---|---|
| **Container escape via runC / kernel exploit** | Every container starts with `--cap-drop ALL`. Ordinary labs add nothing back (`--security-opt no-new-privileges`, no `--cap-add`). Nested-Docker labs are the one exception — see "Nested Docker labs" below for exactly what they add and why that's still treated as a live, unresolved risk rather than a solved one. |
| **Docker socket mounted into container** | The Docker socket (`/var/run/docker.sock`) must never be mounted into any *lab* container. This gives the container full host Docker API access — game over. Blocked at container creation time; any image that specifies a socket mount in its entrypoint is rejected. (The backend *service* container itself does mount the host socket, to drive `docker run`/`exec` for lab provisioning — that mount is on the trusted backend, not on any student-reachable container.) |
| **Oversized HTTP requests bypass auth plugins** | CVE-2026-34040 class: attackers send oversized requests to the Docker API to bypass authorization. Mitigate: run the Docker daemon behind a reverse proxy with request body size limits (max 1MB for API calls), and use `--authorization-plugin` with an allowlist of permitted operations. |
| **Privilege escalation via SUID binaries** | Lab images must not contain SUID binaries beyond what the base OS ships. Custom images go through an automated scan (`trivy` or `grype`) before being allowed in `lab_org_config.allowed_images`. Any image with unexpected SUID binaries is rejected. |
| **Capabilities creep** | The capability set is decided entirely by operator config (`LABS_IMAGE_PROFILES` / `LABS_NESTED_DOCKER_RUNTIME`), never by anything instructor-authored (not the `environment` string, not a per-lab column) — an image with no profile mapping gets zero added capabilities no matter what a lab's frontmatter claims. See "Nested Docker labs" below for the one image class this applies to. |
| **Namespace collision between containers** | Unless `LABS_NETWORK_PER_SESSION=true` (see Resource limits / Network above), all lab containers are on the shared `mindforge-labs` bridge network (nested-Docker containers use a separate `mindforge-labs-dind` bridge instead — see below); no per-session subnet allocation exists today. Do not cite `--userns-remap` as implemented — it is not currently configured on either runtime. |
| **Container metadata service access** | On cloud-hosted deployments (AWS/GCP), the instance metadata service (169.254.169.254) must be blocked via iptables rules on the host (e.g. `iptables -I DOCKER-USER -d 169.254.169.254 -j DROP`), not just the container network. **No such rule is installed by this repo and no host bootstrap script exists** — it is an operator task; `LABS_NETWORK_INTERNAL=true` also removes the path. |

### AI Hallucination & Structured Output Failures

| Case | Handling |
|---|---|
| **AI invents non-existent packages in setup_script** | Research shows 19.7% of LLM-recommended packages are fabricated. After generation, statically scan `setup_script` and all verification scripts for `apt install`, `pip install`, `npm install` calls. For each package name, query the respective registry API to confirm existence before validation runs. Flag unresolved packages as `hallucinated_dependency`. |
| **Verification script is schema-valid but semantically wrong** | Claude's `tool_use` strict parameter does not guarantee semantic correctness — only shape. A script can exit 0 for any input if the logic is wrong. This is exactly what validation (step 5) catches. Do not skip validation on "simple" labs. |
| **Claude's tool_use doesn't enforce strict schema** | Claude makes best effort but does not guarantee argument schema compliance for tool definitions. Every tool response must be validated against the schema with a Go struct unmarshalling pass before use. On unmarshal failure: retry the AI call once with the error appended to the prompt ("Previous response failed schema validation: <error>. Retry."). On second failure: return 422 to the frontend with the raw response for instructor inspection. |
| **Markdown code fences wrapping JSON output** | Even with tool_use, Claude occasionally wraps JSON in ` ```json ``` ` fences. Strip fence markers before unmarshalling. Trim leading/trailing whitespace and ` ```json ` / ` ``` ` patterns. |
| **Trailing commas / single quotes in generated scripts** | Static bash linting: run `bash -n <script>` as part of the post-generation static analysis pass. Scripts that fail `bash -n` are sent back to the AI for correction before showing to instructor. |
| **AI hallucinates a working path that doesn't exist in the image** | Verification script references `/usr/local/bin/somecli` that isn't in the image. Caught during validation (command not found → exit non-zero). Self-correction prompt includes the exact stderr: "Command not found: /usr/local/bin/somecli. Verify this binary exists in mindforge/lab-linux:24.04 or use an alternative." |
| **AI generates verification logic that is always-true** | Static analysis detects single-statement scripts that can only exit 0 (e.g., `echo "done"`). Pattern: parse the AST with `shellcheck --format=json`; flag scripts with no conditional exit. Flagged scripts are auto-rejected and sent back to AI before showing to instructor. |
| **AI generates security vulnerabilities in scripts** | Research: 29–45% of LLM-generated code contains security vulnerabilities. Run `shellcheck` on all generated scripts. Flag: command injection patterns (`eval`, unquoted variables in exec contexts), world-writable file creation, `chmod 777`. Flagged patterns are highlighted inline in the Monaco editor for instructor review. |
| **Schema-valid but semantically hallucinated content** | e.g., AI returns a verification script that tests the wrong thing (checks nginx is running instead of checking the correct port). This is not detectable by static analysis or schema validation. Caught only by: (a) validation against the AI's own solution_script, (b) instructor's test session, (c) post-publish analytics (abnormally high or low pass rates). |
| **AI partial_revision corrupts task positions** | If a revision response omits the `position` field for a task, merging the delta would create a position collision. Validate delta before merging: all returned positions must exist in the current draft. Missing positions are rejected; AI is retried with the current draft state. |
| **Context window overflow on large creation sessions** | Long revision chains (20+ rounds) may push the message history past Claude's context window. Strategy: after 10 rounds of revision, summarize earlier conversation turns into a single "History summary" system message using a separate Claude call (haiku, cheap). Full recent messages (last 5) remain verbatim. |

### Resource Abuse & Cost Control

| Case | Handling |
|---|---|
| **Container farming** (spinning up containers without doing lab work) | Rate limit `POST /sessions`: max 5 session starts per user per hour. Max 2 concurrent active sessions per user across all labs. Org-level cap enforced separately via `lab_org_config.max_concurrent_sessions`. |
| **Cryptocurrency mining inside containers** | CPU throttling enforced at Docker level (`--cpus 1.0`). Background job monitors per-container CPU usage every 60s via `docker stats`. Any container sustaining >90% CPU for >5 minutes without any WS activity is flagged and killed. Session marked `terminated_abuse`. |
| **Runaway AI retry storms** (exponential backoff misimplemented) | All AI calls use a circuit breaker whose state lives in **Redis**, not process memory — at 2+ API replicas an in-process breaker would be inconsistent (one replica open, another still hammering Claude). After 3 consecutive Claude failures within 60s the shared circuit opens for 2 minutes; all AI endpoints across all replicas return 503 during the open state. Prevents cascading spend when the API is degraded. **Implemented (Phase 0, 2026-09-29)** for the hint endpoint — `aiCircuitOpen`/`recordAIFailure`/`recordAISuccess` in `backend/internal/labs/hint.go`, `AICircuitFailureThreshold`/`Window`/`OpenDuration` constants in `models.go`; the next AI endpoint built reuses the same three functions. |
| **Instructor runs validation in a loop** (repeated validate clicks) | Validate endpoint is idempotent per draft version: if `current_draft` hasn't changed since last validation, return cached `validation_results` immediately. No new containers spun up. |
| **Student leaves container idle for entire TTL** | Idle detection: if `last_active_at < now() - 15min` and no open WS connection, `docker pause`. This stops CPU billing without destroying state. Container is unpaused on next WS connect. At `expires_at`, container is killed regardless. |
| **Playground / no-task labs escape verify-triggered monitoring** | Disk and abuse checks are described as "triggered by verify calls," but `playground` labs have no tasks and never call verify. So those checks must not hang off the verify path alone. The `docker stats` CPU job (every 60s) and a dedicated `monitor_container_resources` job (disk via `docker exec df`, every 5 min, over ALL non-terminal sessions regardless of type) cover playgrounds. Verify-time checks are an optimization, not the only path. |
| **Cost spike from many concurrent validation runs** | Validation containers are resource-limited (0.5 CPU, 256 MB RAM, 1 GB disk) since they run scripts briefly and are discarded. Org-level cap: max 5 simultaneous validation containers per org (queue others). |
| **Token cost runaway on creation sessions** | `total_tokens_used` tracked per session. Soft limit 100k: warning shown. Hard limit 200k: AI calls blocked. Instructor must approve current draft or start a new session. This prevents a single bad revision loop from consuming the org's entire AI budget. |
| **Abuse via AI generation endpoint** (mass lab generation) | `POST /creation` rate-limited to 3 new creation sessions per instructor per day. AI message endpoint rate-limited to 30 messages per creation session per hour. |

---

## Security

- **Container isolation**: Each container gets its own network namespace. No inter-container routing. Bridge network has no host access.
- **No bare `--privileged` mode for ordinary labs, ever.** Nested-Docker labs get the scoped `--cap-add`/rootless-dind grant first, always — nested labs never fall back to `--privileged`: if the scoped grant fails the start fails (audit H-11). See "Nested Docker labs" below, plus the Kubernetes `RuntimeClass` alternative. Both paths are gated by operator config + org allowlist, off by default.
- **WS auth**: Lab proxy validates `session_token` (short-lived JWT, 5-minute TTL, issued at `POST /sessions` and `POST /sessions/:id/ws-token`) before upgrading. Token is not the user's main JWT. Claims are bound to `{ session_id, user_id }`, so a token minted for one session cannot be replayed against another, and a token cannot be used by a different user.
- **Verification runs as non-root**: `docker exec --user labuser` — verification script cannot write to system paths. `setup_script` is the only thing that runs as root, and only once at provision.
- **SSRF denylist**: Containers on isolated network by default. Egress proxy (for labs that need internet) enforces the global SSRF denylist from `docs/infrastructure.md`.
- **Image allowlist, actually enforced**: `Service.StartSession` denies unless the lab's `environment` is in the requesting org's `lab_org_config.allowed_images` — empty means "no restriction" for an ordinary image, but a nested-Docker image (below) is never covered by that default and always needs an explicit entry.
- **Rate limits**: Verify: 1/3s per task. Hints: 3 total per task. Session start: 5/hour per user (prevents container farming).
- **Object-level authorization (IDOR)**: every `/sessions/:id/*` endpoint (verify, hint, skip, reset, end, ws-token, GET) verifies `session.user_id == caller` before acting — a valid JWT for user A must never operate on user B's session. Every `/instructor/labs/:labId/*` endpoint verifies the lab's `org_id == caller.org_id` and the caller holds the instructor role (`RequireRole`). Org scoping is checked in the query (`WHERE org_id = $caller_org`), not just middleware.
- **`solution_script` is never exposed**: it exists only inside `lab_creation_sessions.current_draft` / `lab_draft_versions` for validation. It is stripped on `approve` — never written to `lab_tasks`, never copied into `lab_task_versions`, never present in any student- or proxy-facing payload. Leaking it would hand students every answer.

### Nested Docker labs (Docker-in-Docker)

One lab image class needs to run a real `docker build`/`docker run` inside the student's own sandbox — teaching Docker itself requires Docker *inside* the lab container. Every other lab's isolation model (`--cap-drop ALL`, no added capabilities, no `--privileged`) makes that impossible by design, so this is a deliberate, narrowly-scoped exception, not a relaxation of the default. **Two image variants exist and are not interchangeable** — which one an operator builds and deploys must match `LABS_NESTED_DOCKER_RUNTIME` on that host, since that env var picks the mechanism for every nested-docker image platform-wide (see below), not per-image:

- `mindforge/lab-docker:27` (`lab-images/lab-docker/Dockerfile`, `docker:27-dind-rootless` base) — the default, for the scoped `--cap-add` mechanism (no `sysbox-runc` on the host).
- `mindforge/lab-docker-sysbox:27` (`lab-images/lab-docker/Dockerfile.sysbox`, plain `docker:27-dind` base, root dockerd, `su-exec` drops to `labuser` only for ttyd) — for hosts with `LABS_NESTED_DOCKER_RUNTIME=sysbox-runc`. Sysbox already gives the container's root user a real (safely virtualized) root, so nesting the rootless image's rootlesskit on top of that fails at startup — confirmed interactively: `[rootlesskit:parent] error: failed to setup UID/GID map: newuidmap ... Operation not permitted`. Both variants share the same `preload/*.tar` directory and `labuser` (uid 1000) convention the backend's `docker exec --user labuser` depends on.

- **Off by default, two independent switches must both be set.** Operator config: `LABS_IMAGE_PROFILES` — a comma-separated `image:profileName` list mapping lab environment images to a named `labs.ImageProfile` from the small in-code catalog built in `cmd/server/main.go` (today just `nested-docker`, `labs.ImageProfileNestedDocker`); empty = no image is classified, the feature does not exist on this deploy. Example: `LABS_IMAGE_PROFILES=mindforge/lab-docker:27:nested-docker,mindforge/lab-k8s:1.31:nested-docker` (the image itself may contain its own `:` tag — only the *last* colon in each entry separates the profile name). Optionally `LABS_NESTED_DOCKER_RUNTIME=sysbox-runc` / `LABS_NESTED_DOCKER_RUNTIME_CLASS` (Kubernetes) still control which elevation mechanism the `nested-docker` profile uses on this host — unchanged from before. Org config: the same image must also be in that org's `lab_org_config.allowed_images` — an operator enabling the image platform-wide does not itself grant any org access to it. See `internal/labs/profile.go` (`ImageProfile`) for the generic mechanism a second profile type would plug into — CPU/mem/network, pre-warm eligibility, org-allowlist requirement, and each runtime's elevation knobs are all per-profile fields, not a one-off boolean. **`Elevated bool` split from `Name` (Phase 0, 2026-09-29):** elevation (the Kubernetes `RuntimeClassName` requirement in `KubernetesContainerService.startPod`, via the pure `requiresRuntimeClass` helper) now keys off `ImageProfile.Elevated`, not "any non-empty `Name`" — a resource-only profile like the future `debug-ide` (2 CPU / 2 GB / 5 GB, `docs/debug-labs.md`) can have a `Name` without being forced through RuntimeClass provisioning it doesn't need. `nested-docker`'s catalog entry (`cmd/server/main.go`) sets `Elevated: true`; existing behavior for it is unchanged.
- **What a nested-image container actually gets** (`internal/labs/container.go` `buildRunArgs`/`startNamed`, verified interactively against `mindforge/lab-docker` — `docker:27-dind-rootless`): on a host with `sysbox-runc` installed, `--cap-drop ALL --runtime sysbox-runc` with no added capabilities at all (strictly better; set `LABS_NESTED_DOCKER_RUNTIME=sysbox-runc` to use it). Otherwise, every attempt starts with the scoped grant: `--cap-drop ALL --cap-add SYS_ADMIN --cap-add SETUID --cap-add SETGID --cap-add NET_ADMIN --device /dev/fuse --device /dev/net/tun --security-opt seccomp=unconfined --security-opt apparmor=unconfined`. `SETUID`/`SETGID` are both required, not just `SYS_ADMIN` — rootless dockerd's startup calls the setuid-root `newuidmap`/`newgidmap` helpers to build its user-namespace UID/GID map, and those fail with "operation not permitted" without them; `/dev/net/tun` is needed because rootlesskit's default `vpnkit` network driver creates a tap interface at startup and dockerd never reaches a running state without it. `NET_ADMIN` is separate from all three — it's not needed to start the nested dockerd itself, only for the containers *that dockerd* then creates: libnetwork needs it to configure a new container's veth pair and interface sysctls (e.g. disabling IPv6 on `eth0`), and without it every `docker run` a student issues inside the lab fails at that step with `failed to configure ipv6: failed to disable IPv6 on container's interface eth0: unknown`, even though the nested dockerd itself started fine. Resource limits step up to 2 CPU / 1.5 GB (`NestedContainerCPU`/`NestedContainerMemoryMB`) — a nested dockerd plus a student `docker build` does not fit in the default 1 CPU / 512 MB.
- **Rootless-dind's unresolved bridge-networking bug — this is why the sysbox image variant above exists**: on nested/virtualized Docker hosts (confirmed on Docker Desktop's WSL2 backend, kernel `*-microsoft-standard-WSL2`), every ordinary bridge-networked `docker run` a student issues inside the rootless-dind image fails with `failed to add interface veth... to sandbox: ... failed to disable IPv6 on container's interface eth0: unknown` — i.e. the exact thing the core Docker curriculum exercise does (`docker run -it alpine sh` with default networking). This is not a missing capability (`NET_ADMIN` above is required for other operations but does not fix this) and not fixable by any combination of `--sysctl` tried at the outer container, the nested dockerd's own netns, or a `--ipv6=false` user-defined network — all confirmed to fail identically. It's rootlesskit's own private netns (`--net=vpnkit`, created inside its own nested user namespace) that the sysctl-disable operation can't complete in; only `--network host` avoids hitting it at all (why the in-sandbox `registry:2` container uses `--network host` instead of a published port — see `entrypoint.sh`). That workaround isn't usable for arbitrary student commands, so on a host with this bug, the rootless-dind image's core exercise is broken; the `mindforge/lab-docker-sysbox:27` image does not hit it (confirmed interactively — plain bridge-networked `docker run` inside it gets a real `eth0` with no IPv6-disable error) because sysbox-runc's real (non-rootlesskit) networking is what fixes it, not just a nicer capability model.
- **Docker Desktop cannot host `sysbox-runc` at all** — its embedded WSL2 VM is a minimal Alpine image with no `/etc/docker/daemon.json` and no supported way to register a custom OCI runtime; that's managed internally, not through a config file an operator can extend. Testing the `sysbox-runc` mechanism locally on Windows requires a real Docker Engine host instead of Docker Desktop — e.g. `docker-ce` installed directly (`apt`) inside a WSL2 distro you control (not the hidden `docker-desktop` one), with the `sysbox-ce` `.deb` from `github.com/nestybox/sysbox/releases` (auto-registers the runtime in `daemon.json` on install). Note WSL2 tears down a distro's VM (and everything running in it) when no `wsl.exe` process is attached to it — a throwaway verification session needs a long-lived background one (e.g. `wsl -d <distro> -- sleep <n>`) to keep dockerd up between separate commands.
- **`sysbox-runc` Pods stuck in ContainerCreating (`write sysctl key net.ipv4.ip_unprivileged_port_start: permission denied`).** Seen once on the dev node (2026-10-22); it did NOT reproduce on 2026-10-24 (k3s v1.36.3, containerd v2.3.2, `enable_unprivileged_ports = true` still set): a `mindforge/lab-docker-sysbox:27` Pod with the backend's hardened security context reaches Running, dockerd comes up and `docker run`/`exec`/`logs` work. If it returns: the cause is containerd's CRI option `enable_unprivileged_ports` (default true on containerd 2.x), which makes containerd ask the OCI runtime to write that sysctl into every Pod netns, and sysbox-fs refuses the write. Set it to `false` in the containerd config (`config.toml.tmpl`), restart k3s, and recheck with `scripts/setup-sysbox-local.sh`'s smoke test.
- **`lab-docker-sysbox:27` sessions failing with "sandbox ... exited before becoming ready" on Kubernetes** (fixed 2026-10-24): the image's default user is root, and the Kubernetes runtime's `ExecStdin` runs as the image's default user, so the backend's ttyd credential file arrived `root:root 0600`; `labuser` could not read it and `ttyd` aborted, ending the pod. `entrypoint-sysbox.sh` now waits for the file as root and `chown`s it to `labuser` before `su-exec`. Check any new root-default-user lab image for the same assumption (credential.go says "the image's default user").
- **`mindforge/lab-docker-sysbox:27` also carries the Docker block's tooling** (`jq`, `python3` + PyYAML, `envsubst`, pinned `hadolint`); the 100 Days of DevOps Docker block (days 21-30) runs on it against the real daemon.
- **No `--privileged` fallback (audit H-11).** The scoped grant always succeeds on a real Linux Docker Engine host. Docker Desktop (Windows/Mac) routes `docker run` through a proxy socket that drops this device/capability combination, so nested-docker labs do not start there — the start fails with the docker error instead of being retried with `--privileged`. Test them on a real Engine host or with sysbox.
- **Kubernetes runtime has no `--cap-add` equivalent** — a nested-image Pod requires `LABS_NESTED_DOCKER_RUNTIME_CLASS` (e.g. `sysbox-runc`, `kata-containers`) to be set, or the session fails immediately rather than approximating elevated capabilities on a shared node pool with no RuntimeClass sandbox.
- **Production node-pool isolation, not just RuntimeClass isolation**: `k8s/base/runtimeclass-sysbox.yaml` declares `scheduling.nodeSelector: mindforge.io/sysbox=true` (so a Pod using it can only land on a node that actually has sysbox-runc registered with containerd — an unlabeled node fails scheduling, never silently drops to an unisolated runtime) and tolerates a `mindforge.io/sysbox-only` taint. Neither the label nor the taint exist on any real node until an operator applies them — provisioning a real cluster for this means: install sysbox-ce + register it in containerd on a dedicated node pool (`docs.k3s.io/blog/2025/09/27/k3s-sysbox` for the containerd config), `kubectl label` those nodes `mindforge.io/sysbox=true`, and `kubectl taint` them `mindforge.io/sysbox-only=true:NoSchedule` so untrusted student `docker build`/`docker run` workloads never share a kernel with anything else in the cluster — sysbox's own isolation is real but not a substitute for this, the same way a chroot isn't a substitute for a VM. `scripts/setup-sysbox-local.sh` only does the label (a single-node cluster has no separate pool to taint) — see `docs/local-k3s-dev.md` "Known local-only limitations".
- **Isolated network**: nested-image containers run on `mindforge-labs-dind`, a bridge separate from the shared `mindforge-labs` every ordinary lab container is on — an elevated container is never L2-adjacent to an unelevated one, and a nested dockerd's own `docker0`/iptables rules can't collide with the platform bridge.
- **Never pre-warmed**: the warm-pool planner (`WarmPoolPlanner.Tick`) skips any image whose `ImageProfile.SkipPreWarm` is set, which is how the nested profile is classified — an idle elevated container with no student waiting on it is pure risk. These sessions always cold-start (the `lab-ready` probe still gates the handover, so readiness is not weaker, only the pooling is declined).
- **Offline**: the lab network has no internet (see Path 1 in the `create-course` skill), so every base image the student's `docker build`/`docker run` needs must be preloaded into `mindforge/lab-docker` at image-build time (`crane pull` + `docker load` in the entrypoint) — registry exercises target an in-sandbox `localhost:5000` registry, never Docker Hub.
- **Residual risk — not eliminated, only bounded**: `SYS_ADMIN` + unconfined seccomp is a real attack surface on a shared kernel. Treat any nested-Docker container as potentially host-root. Consequently: **this feature must only be enabled on a lab host/node pool that does not also run Postgres, Redis, MinIO, or the backend** (which already holds a docker.sock mount to the *host* daemon, not to any lab container). Shipping the feature default-off, and requiring both an operator env var and an org allowlist entry, is meant to make "someone turned this on without thinking about where" hard to do by accident — it does not make the underlying kernel attack surface smaller.

### App-Layer Hardening (Scalability · Maintainability · DB · Leaks)

| Concern | Decision |
|---|---|
| **`docker exec` exhausts API workers** | Verify/validation are synchronous and can block up to 10s. Each runs through a bounded semaphore (worker pool) per node — not unbounded goroutines — so a verify storm can't starve HTTP handlers. Over the limit → 429 with retry-after, never an unbounded queue. |
| **Reset is destructive if provision fails** | Reset is staged: provision the new container and confirm it reaches `running` BEFORE killing the old one and incrementing `reset_count`. If the new container fails, the old one stays and the session is unchanged (error surfaced). No window where a `running` session has no container. |
| **Pre-warm pool & validation container orphans** | Pool containers use the `mindforge-warm-*` prefix and validation containers `mindforge-validate-*`. `lab.cleanup_containers` reconciles all three prefixes (`lab`/`warm`/`validate`) against live state so a crashed node never leaks pooled or validation containers. |
| **Hard-deleting a task referenced by a live session** | `DELETE /tasks/:taskId` is blocked if the task's `id` appears in any pinned `lab_task_versions` belonging to a non-terminal session. Edits go to a new version; the snapshot the session runs is never mutated or removed under it. |
| **Status enums drift between DB and Go** | All status/enum string sets (session status, creation status, message_type, interaction_type) have a single source of truth in Go constants; the CHECK constraints mirror them. A migration test asserts the Go set equals the DB CHECK set so they can't silently diverge. |
| **Advisory-lock hotspot on session start** | The per-`org_id` advisory lock held during the concurrency check is sub-millisecond (one COUNT + one INSERT). It serializes only same-org starts, not the whole platform. If a single mega-org ever contends, shard the lock key by `org_id + (user_id % N)`. |
| **Heartbeat write amplification** | The proxy debounces `last_active_at` to ≤1 write / 5s / session, so 5,000 active terminals don't translate to thousands of row updates per second. Idle detection tolerates the 5s granularity. |
| **`is_test` sessions and caps** | Instructor test sessions are excluded from the org/user concurrency caps (instructors shouldn't be blocked by student load) but are themselves capped at 2 concurrent per instructor and force-cleaned at 2h, so they can't be used to farm containers. |

---

## AI Lab Creation Flow

A complete conversational system for instructors to create labs using AI. The instructor describes what they want — the AI designs, generates, validates, and revises the entire lab through a back-and-forth conversation. The instructor reviews and approves; nothing is auto-committed.

---

### Philosophy

- AI is the author, instructor is the editor. AI writes the first draft; humans approve it.
- Cheap pass before expensive pass. AI generates a task outline (no scripts) first. Instructor corrects intent misalignment before the expensive full generation.
- Nothing auto-saves. Every AI output is a draft until the instructor explicitly approves.
- Self-healing scripts. AI validates its own verification scripts in disposable containers and self-corrects before showing results to the instructor.
- Full history. Every draft version is snapshotted. Instructor can roll back to any prior state.

---

### Creation State Machine

```
intent ──► planning ──► generating ──► reviewing ──► validating ──► completed
                                           │                │
                                           ▼                ▼
                                        revising        self-correct (up to 3x)
                                           │                │
                                           └──► generating  └──► needs_manual_review (flagged, not blocked)

Any state ──► abandoned  (instructor leaves; preserved 7 days for resume)
```

| State | What's happening | Who acts next |
|---|---|---|
| `intent` | AI is gathering topic, type, difficulty, task count, duration | Instructor |
| `planning` | AI shows task outline (titles only, no scripts); instructor reviews | Instructor |
| `generating` | AI is writing full tasks, scripts, hints (streaming) | AI |
| `reviewing` | Full draft shown; instructor accepts, edits, or requests revisions | Instructor |
| `revising` | Instructor sent a change; AI is updating only the affected tasks (delta) | AI |
| `validating` | Verification scripts are being tested in disposable containers | System |
| `completed` | Instructor approved; tasks saved to `lab_tasks`; creation session closed | — |
| `abandoned` | Inactive > 24h or instructor manually abandoned; preserved 7 days for resume | — |

---

### Conversation Model

Every instructor message goes through a single endpoint. The AI responds with a typed response that drives the state machine:

```
POST /api/instructor/labs/creation/:creationId/message
Body: { "content": "Make task 3 harder and add a task about overlay networks" }

AI response types (each maps 1:1 to a tool in the Tool Schema below):
  chat             → plain conversational message (clarifying question, explanation)   [no tool — plain text]
  intent_complete  → AI has gathered all intent fields; ready to plan                  [submit_intent]
  plan             → numbered task outline (titles + 1-line descriptions only)         [submit_plan]
  draft            → full lab spec JSON (all tasks with scripts, hints, explanations)  [submit_draft]
  partial_revision → delta of changed tasks only; merged into current draft            [submit_partial_revision]
  validation_start → AI signals it's ready to trigger script validation                [request_validation]
  ready_to_save    → AI signals draft is complete and validated; prompts approval      [signal_ready_to_save]
  flag_issue       → AI flags an impossible task / bad environment constraint          [flag_issue]
```

System-generated (not AI) message types also stored in the thread: `validation_result` (written by
the validation engine after a run) and `error` (written on an AI/transport failure). These two never
come from a tool — the backend appends them.

Context sent to Claude on every call:
1. System prompt (role, constraints, environment context, current intent)
2. Full message history for this creation session (conversation thread)
3. Current draft JSON (if one exists)
4. Validation results (if validation has run)

---

### Step-by-Step Flow

#### Step 1 — Intent Gathering (`intent`)

Instructor clicks "Create Lab with AI". AI asks for:

| Field | How gathered |
|---|---|
| `topic` | Instructor's opening message |
| `lab_type` | terminal / code / guided / playground |
| `environment` | Inferred from topic (Docker → `lab-docker:27`) or instructor specifies |
| `difficulty` | beginner / intermediate / advanced |
| `task_count` | 3–10 (AI suggests based on topic scope) |
| `duration_minutes` | 15 / 30 / 45 / 60 / 90 |
| `focus_areas` | Specific concepts to cover (e.g., "bridge networks, host mode, not overlay") |
| `custom_setup` | Any pre-configuration needed (packages, files, running services) |

If the instructor's first message contains enough information (e.g., "Create a 5-task intermediate Docker networking lab covering bridge and host networks, 45 minutes"), the AI skips the Q&A and goes straight to planning. No forced wizard steps.

An `IntentFormCard` can appear inline in the chat if the AI needs structured input (e.g., dropdown for `environment`) rather than parsing free text.

#### Step 2 — Planning (`planning`)

AI generates a numbered task outline — **titles and one-line descriptions only, no scripts**. Shown as a scannable list, not a wall of text.

Example:
```
1. Inspect the default Docker networks
   List all networks and identify their drivers.

2. Create a custom bridge network
   Create a bridge network named "app-net" with a custom subnet.

3. Connect two containers on the same bridge
   Launch nginx and curl containers; verify curl can reach nginx by name.

4. Expose a container port to the host
   Publish port 80 to host port 8080; verify from host.

5. Observe host network mode
   Run a container with --network host; compare available ports.
```

Instructor can respond with:
- "Looks good" → move to generating
- "Swap tasks 2 and 3"
- "Remove task 5, add one about none network mode"
- "Make it harder — assume intermediate Docker knowledge"
- "Start over, I want to focus on overlay networks instead"

This step is cheap (no scripts). It catches intent misalignment before the expensive generation.

#### Step 3 — Full Generation (`generating`)

AI generates the complete lab spec JSON. This is the expensive call (4k–10k tokens for a 5–10 task lab). Streamed to the UI so the instructor sees tasks appear one by one.

Output structure:
```json
{
  "title": "Docker Network Fundamentals",
  "description": "...",
  "lab_type": "terminal",
  "environment": "mindforge/lab-docker:27",
  "setup_script": "docker network prune -f || true",
  "max_duration": 45,
  "max_resets": 3,
  "tasks": [
    {
      "position": 1,
      "title": "Inspect the default Docker networks",
      "description": "List all Docker networks on this host...",
      "verification_script": "docker network ls --format '{{.Driver}}' | grep -q bridge && docker network ls --format '{{.Driver}}' | grep -q host",
      "solution_script": "docker network ls",
      "hint_context": "The docker network command has a subcommand for listing resources",
      "explanation_context": "Docker ships with three default networks: bridge, host, and none...",
      "points": 10,
      "is_optional": false,
      "is_stateful": false
    }
  ]
}
```

Note `solution_script` — the AI writes what the student would run to pass the task. Used only for validation, never shown to students.

`is_stateful: true` means this task's verification depends on state set by previous tasks (e.g., a container that was started in task 2). Used to determine whether to validate tasks independently or cumulatively.

#### Step 4 — Review & Revision Loop (`reviewing` ↔ `revising`)

Full draft is shown in `DraftPreviewPanel`. Each task card displays:
- Title + description (rendered markdown)
- Verification script (Monaco, syntax highlighted, editable inline)
- Hint context + explanation context (collapsible)
- Per-task actions: Edit · Regenerate this task · Delete

Instructor can either edit manually (inline Monaco) or send a natural language revision instruction. Natural language revision targets only the mentioned tasks — AI generates a delta, not a full redraft:

```
"Make task 3's verification script more strict — also check the container name, not just that something is running"
→ AI returns partial_revision: { tasks_changed: [3], updated_tasks: [...] }
→ Current draft is updated at position 3 only
→ New draft version snapshot created
```

The revision loop can repeat as many times as needed. Each round trips to Claude once.

#### Step 5 — Script Validation (`validating`)

Triggered automatically before final approval (can also be triggered manually mid-review). Runs task by task:

**For stateless tasks** (`is_stateful: false`) — each task validated independently:
```
1. Spin up test container (same image + setup_script)
2. Run solution_script inside container
3. Run verification_script inside container
4. Exit 0 → PASS; else FAIL
5. Tear down container
```

**For stateful tasks** (`is_stateful: true`) — validated cumulatively in one container:
```
Container starts with setup_script
  → solution_script[1] → verify[1] → PASS/FAIL
  → solution_script[2] → verify[2] → PASS/FAIL
  → solution_script[3] → verify[3] → PASS/FAIL
  → tear down
```

**Self-correction loop on FAIL:**
```
Validate task N → FAIL
  → Send verification_script + solution_script + error to AI
  → AI revises one or both scripts
  → Re-validate (attempt 2)
    → PASS → mark validated ✓
    → FAIL → re-validate (attempt 3)
      → PASS → mark validated ✓
      → FAIL → mark needs_manual_review ⚠ (don't block, flag it)
```

Validation results are shown per task in `ValidationStatusPanel`:
- `validated` ✓ — script tested and confirmed working
- `needs_manual_review` ⚠ — AI couldn't self-correct; instructor should test manually in a test session
- `skipped` — validation not run (instructor chose to skip or validating was not triggered)

#### Step 6 — Approve & Save (`completed`)

Instructor clicks "Save Lab". Triggers `POST /creation/:id/approve`:
1. Full draft JSON is written to `lab_tasks` (bulk insert) — **`solution_script` is dropped here**; it was validation-only and must never reach a student-readable table
2. `lab_definitions` row is created with the draft's metadata
3. `lab_creation_sessions.lab_id` is set
4. Session status → `completed`
5. Lab is saved as `is_published = false` — instructor still needs to publish manually (publish is what cuts the first `lab_task_versions` snapshot)
6. Instructor is redirected to the normal lab builder to make final edits or publish

Steps 1–5 run in a single transaction — a partial approve (tasks written but lab_id unset) must never be possible.

---

### Database Schema (AI Creation)

```sql
-- AI creation conversation session (one per lab being created)
CREATE TABLE lab_creation_sessions (
  id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
  lab_id              UUID    REFERENCES lab_definitions(id),  -- NULL until approved
  org_id              UUID    NOT NULL REFERENCES orgs(id),
  created_by          UUID    NOT NULL REFERENCES users(id),
  status              TEXT    NOT NULL DEFAULT 'intent'
                        CHECK (status IN ('intent','planning','generating','reviewing','revising','validating','completed','abandoned')),
  intent              JSONB,                  -- gathered fields: topic, type, difficulty, task_count, etc.
  current_draft       JSONB,                  -- full live draft (updated on every AI revision)
  draft_version       INT     NOT NULL DEFAULT 0,
  validation_results  JSONB,                  -- { task_position: { status, error, attempts } }
  total_tokens_used   INT     NOT NULL DEFAULT 0,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at        TIMESTAMPTZ
);

-- Full conversation thread for a creation session
CREATE TABLE lab_creation_messages (
  id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
  creation_id     UUID    NOT NULL REFERENCES lab_creation_sessions(id) ON DELETE CASCADE,
  role            TEXT    NOT NULL CHECK (role IN ('user','assistant','system')),
  content         TEXT    NOT NULL,
  message_type    TEXT    NOT NULL DEFAULT 'chat'
                    CHECK (message_type IN (
                      'chat','intent_complete','plan','draft','partial_revision',
                      'validation_start','ready_to_save','flag_issue',  -- AI/tool-driven
                      'validation_result','error'                       -- system-generated
                    )),
  metadata        JSONB,                  -- e.g., { "draft_version": 2, "tasks_changed": [3] }
  tokens_used     INT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Versioned snapshots of the draft at each AI revision (for rollback)
CREATE TABLE lab_draft_versions (
  id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
  creation_id     UUID    NOT NULL REFERENCES lab_creation_sessions(id) ON DELETE CASCADE,
  version         INT     NOT NULL,
  draft           JSONB   NOT NULL,           -- full lab spec snapshot
  change_summary  TEXT,                       -- AI-written diff summary
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (creation_id, version)
);

-- Indexes
CREATE INDEX ON lab_creation_sessions (created_by, status);
CREATE INDEX ON lab_creation_sessions (org_id, status);
CREATE INDEX ON lab_creation_messages (creation_id, created_at);
CREATE INDEX ON lab_draft_versions (creation_id, version);
```

---

### API Endpoints (AI Creation)

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/instructor/labs/creation` | Start a new AI creation session |
| `GET` | `/api/instructor/labs/creation` | List in-progress and recent creation sessions for this instructor |
| `GET` | `/api/instructor/labs/creation/:creationId` | Get session state, current draft, validation results |
| `POST` | `/api/instructor/labs/creation/:creationId/message` | Send a message to the AI (intent answer, revision, approval signal) |
| `GET` | `/api/instructor/labs/creation/:creationId/messages` | Get full conversation thread |
| `GET` | `/api/instructor/labs/creation/:creationId/draft` | Get current draft as typed JSON |
| `PUT` | `/api/instructor/labs/creation/:creationId/draft/task/:position` | Manually edit a task in the draft (bypasses AI) |
| `DELETE` | `/api/instructor/labs/creation/:creationId/draft/task/:position` | Remove a task from the draft |
| `POST` | `/api/instructor/labs/creation/:creationId/validate` | Trigger script validation on the current draft |
| `POST` | `/api/instructor/labs/creation/:creationId/approve` | Save draft → lab_tasks; mark session completed |
| `POST` | `/api/instructor/labs/creation/:creationId/abandon` | Mark as abandoned |
| `GET` | `/api/instructor/labs/creation/:creationId/versions` | List all draft version snapshots |
| `POST` | `/api/instructor/labs/creation/:creationId/versions/:version/restore` | Restore a specific version as the current draft |

---

### AI Prompting Strategy

#### System Prompt (sent on every call)

```
You are a lab designer for MindForge, a technical learning platform.
You help instructors create hands-on, verifiable labs for students.

Current lab context:
  - Environment: {environment} ({lab_type})
  - Target audience: {difficulty}
  - Network: containers are isolated by default (no internet unless egress proxy enabled)

Rules for verification scripts:
  - Must be bash; exit 0 = pass, non-zero = fail
  - Check real system state: file presence, service status, port availability, command output
  - Never check shell history — check state only
  - Always write a meaningful error to stderr on failure
  - Wrap in subshells where the check itself could corrupt state
  - Use: timeout 10 bash -c "..." wrappers for commands that may hang

Rules for descriptions:
  - Markdown; 3–6 sentences max
  - State the goal and expected outcome — not the method
  - Do not give away the answer

Rules for hints:
  - Suggest the concept or command category, not the exact syntax
  - Escalate specificity: level 1 = concept, level 2 = approach, level 3 = near-answer

When returning structured data always use the tool schema provided.
When you cannot complete a task (broken environment constraint, impossible verification),
say so explicitly rather than generating a placeholder.
```

#### Tool Schema (structured output via tool_use)

Claude uses `tool_use` to return structured lab data instead of free-form JSON. This ensures the backend can parse responses reliably without prompt-engineering the output format.

Tools defined (one per AI response type — the backend dispatches on which tool was called):
- `submit_intent` — finalises gathered intent fields → `intent_complete`
- `submit_plan` — returns ordered task outline (title + summary per task) → `plan`
- `submit_draft` — returns full lab spec (all task fields) → `draft`
- `submit_partial_revision` — returns only changed tasks with their new data → `partial_revision`
- `request_validation` — signals validation should run → `validation_start`
- `signal_ready_to_save` — signals the draft is complete and validated → `ready_to_save`
- `flag_issue` — flags a specific problem (impossible task, bad environment, etc.) → `flag_issue`

A turn with no tool call is a plain `chat` message. The backend rejects (and retries once) any
assistant turn that calls an unknown tool or none when one was required by the current state.

---

### Frontend Components (AI Creation)

| Component | File path | Description |
|---|---|---|
| `LabCreationEntry` | `components/instructor/lab-creation-entry.tsx` | Landing — "Create Lab with AI" button + resume in-progress sessions list |
| `LabCreationWizard` | `components/instructor/lab-creation-wizard.tsx` | Root container; owns state machine; renders correct sub-view per status |
| `LabCreationChat` | `components/instructor/lab-creation-chat.tsx` | Chat thread — user bubbles, AI bubbles, typed message cards |
| `IntentFormCard` | `components/instructor/intent-form-card.tsx` | Structured intent form embedded in chat when AI needs specific fields |
| `TaskOutlineReview` | `components/instructor/task-outline-review.tsx` | Numbered list of task titles/summaries for plan-phase review; inline edit per item |
| `DraftPreviewPanel` | `components/instructor/draft-preview-panel.tsx` | Full draft view; expandable task cards; per-task Edit / Regenerate / Delete |
| `TaskDraftCard` | `components/instructor/task-draft-card.tsx` | Single task card: description preview + Monaco script editor + validation badge |
| `RevisionInput` | `components/instructor/revision-input.tsx` | Natural language input at the bottom of the draft: "Make task 3 harder" |
| `ValidationStatusPanel` | `components/instructor/validation-status-panel.tsx` | Per-task validation progress: pending / running / validated / needs_review |
| `DraftVersionSidebar` | `components/instructor/draft-version-sidebar.tsx` | Collapsible history of all versions with change summaries and Restore button |
| `LabCreationSummary` | `components/instructor/lab-creation-summary.tsx` | Final approval screen: task count, duration, type, validation summary, Save button |

All AI streaming responses are consumed via SSE on the message endpoint. The chat UI appends tokens as they arrive.

> **Streaming exception (CLAUDE.md rule 9 — "no streaming unless explicitly needed").** The
> conversational creation flow is an explicit exception: full draft generation is a 4k–10k-token
> call that would otherwise leave the instructor staring at a spinner for 20–40s. Streaming is
> scoped to *this* endpoint only — student-facing hints, explanations, diagnosis, and the one-shot
> generate endpoint all remain non-streaming for predictable cost. Token cost is still bounded by
> the per-session `total_tokens_used` soft/hard caps, so streaming does not weaken cost control.

---

### Edge Cases — AI Creation Flow

#### Intent Gathering

| Case | Handling |
|---|---|
| **Instructor provides all intent upfront** | AI skips Q&A, goes straight to planning. No forced form wizard. |
| **Contradictory intent** (e.g., "beginner" + "Kubernetes RBAC webhook admission") | AI flags the conflict explicitly: "This topic is usually advanced. Should I keep it beginner-friendly by simplifying the scope, or match the topic difficulty?" Instructor resolves before generation. |
| **Topic changes mid-conversation** | AI asks: "Should I start over with this new topic, or incorporate it into the current draft?" — never assumes. |
| **Environment incompatible with topic** (e.g., `code` type requested for network labs) | AI corrects and explains: "Network labs need a terminal environment. I've selected `mindforge/lab-linux:24.04`. Let me know if you prefer a different image." |
| **Instructor asks for unsupported environment** | AI lists available images from the platform config. If the requested image doesn't exist, offers the closest match. |
| **Task count outside 3–10 range** | AI warns: <3 tasks makes a lab feel thin; >10 tasks exceeds typical session length. Suggests an adjusted count. Instructor can override. |

#### Planning Phase

| Case | Handling |
|---|---|
| **Instructor rejects entire plan** | AI asks what was wrong (too easy? wrong focus? bad order?) before generating a new plan. Prevents re-generating the same mistake. |
| **Instructor wants task that the environment can't support** | AI flags which image constraint is violated and either suggests an environment change or an alternative task that achieves the same learning goal. |
| **Instructor's reorder makes tasks logically backward** (task N requires state from task N+3) | AI notes the dependency when generating the full draft. Marks affected tasks `is_stateful: true` and reorders them automatically, explaining the change. |
| **Instructor doesn't respond for 30+ minutes during planning** | Session stays in `planning`. On return, UI shows full conversation history. No timeout during planning — only during validation (which has running containers). |

#### Generation

| Case | Handling |
|---|---|
| **Large lab (10 tasks) exceeds single Claude response** | Generate in two batches (tasks 1–5, then 6–10). Merge results. Shown as a single draft. |
| **AI generates duplicate task titles or overlapping verification logic** | Post-processing dedup check compares titles and verification scripts. Duplicates flagged inline before showing draft to instructor. |
| **Claude API timeout mid-generation** | Partial draft saved to `current_draft`. Remaining tasks stored as `{ "position": N, "status": "pending_generation" }`. Instructor sees a "Generation interrupted — resume?" banner. Resuming triggers a new AI call to complete only the missing tasks. |
| **AI generates a trivially passing verification script** (`exit 0` or always true) | Static analysis on the Go backend detects single-line always-true scripts before saving to the draft. Flagged as `invalid_verification` and sent back to AI for revision automatically. |
| **AI writes a setup_script that requires internet on an isolated image** | System prompt explicitly states the network constraint. If AI still produces it (e.g., `apt install curl`), validation catches it (the test container has no internet). Self-correction loop fires. |
| **AI generates solution_script that fails in validation** | AI sees its own solution didn't work and revises both the solution and the verification script together. |

#### Revision Loop

| Case | Handling |
|---|---|
| **Instructor manually edits a task, then asks AI to modify the same task** | AI receives the manually edited version as ground truth (current_draft is always the source). Manual edits are never overwritten by subsequent AI revisions unless the instructor specifically asks to regenerate that task. |
| **"Start over" requested after many revisions** | Current draft is archived as a version snapshot. A new planning pass begins (preserving the intent). Instructor can still restore the old draft from version history. |
| **Revision loop exceeds 10 rounds without approval** | At round 10, the UI surfaces: "You've revised this lab 10 times. Want to save your current draft and come back to it later?" to prevent unbounded token spend. |
| **Token budget exceeded** | `total_tokens_used` is tracked. At 100k tokens: warning banner shown. At 200k: AI calls blocked for this session; instructor must approve current draft or start a new session. |
| **Instructor asks AI to add a task between two existing stateful tasks** | AI inserts the new task and re-evaluates `is_stateful` for the surrounding tasks. Validation must re-run for all stateful tasks after the insertion point. |

#### Validation

| Case | Handling |
|---|---|
| **Validation container fails to start** | Task marked `needs_manual_review`. Validation continues for other tasks. Error logged. |
| **Solution_script hangs inside validation container** | `timeout 60` wrapper applied to solution execution. On timeout: AI is told "solution timed out" and revises it. |
| **Self-correction fails all 3 attempts** | Task marked `needs_manual_review ⚠`. Instructor is informed: "This task's script couldn't be auto-validated. Test it manually using a test session." Approval is not blocked. |
| **Stateful validation: task N fails but task N-1 passed** | Only task N is sent back to AI for self-correction. The container state up to task N-1's solution is preserved in the cumulative run. |
| **Validation passes but logic is wrong** (script exits 0 for wrong answer) | Validation only confirms scripts aren't broken — not that they test the right thing. This is the instructor's responsibility to verify in a test session before publishing. Analytics (low pass rates) surface logic bugs post-publish. |
| **Instructor triggers validation before generation is complete** | Rejected with 409: "Cannot validate while generation is in progress." |
| **Validation takes too long** (10 tasks × stateful) | Validation runs with a 10-minute hard cap. If not complete by then, remaining tasks are marked `skipped_validation`. Instructor notified. |

#### Approval & Save

| Case | Handling |
|---|---|
| **Instructor approves with `needs_manual_review` tasks present** | Allowed. Warning shown: "N tasks need manual verification. Publish after testing in a test session." Not blocked — instructor may know the scripts are fine. |
| **Instructor approves then immediately wants to edit** | Lab is `is_published=false`. Redirect to normal lab builder. Creation session is `completed` and read-only. All edits go through the standard lab builder UI from this point. |
| **Duplicate lab approved** (instructor runs creation twice for the same module) | Both create separate `lab_definitions` rows. Module can have multiple labs. Instructor manually assigns which one to the module. |
| **Creation session abandoned** | Row preserved for 7 days with full message history and draft. "Resume" option shown when instructor opens lab creation again. Auto-deleted after 7 days via background job. |
| **Resume after days away** | Full conversation history loaded. Current draft loaded into `DraftPreviewPanel`. AI context is reconstructed from message history — no state loss. |

---

### Background Jobs (AI Creation)

| Job | Schedule | Action |
|---|---|---|
| `cleanup_abandoned_creation_sessions` | Daily 03:00 | Delete `lab_creation_sessions` with `status='abandoned'` older than 7 days; cascade deletes messages and version snapshots |
| `auto_abandon_inactive_sessions` | Hourly | Mark sessions with `status NOT IN ('completed','abandoned')` and `updated_at < now() - 24h` as `abandoned` |
| `cleanup_validation_containers` | Every 10 min | Find containers named `mindforge-validate-*` that have been RUNNING longer than 15 min (aged from container start, falling back to creation when the runtime reports no start; a Pod Pending for capacity is not aged) → remove (catches orphans from crashed validation runs). Implemented inside `lab.cleanup_containers` |

---

## Scalability, Optimization & Platform Lessons

Research-backed guidance from production deployments (Katacoda, Instruqt, Killercoda) and academic literature on serverless cold starts, WebSocket scaling, and container orchestration.

---

### Cold Start Latency (Container Pre-warming)

Cold start is the single biggest UX problem for lab platforms. Users clicking "Start Lab" and waiting 15–30s for a container is a drop-off moment.

**Measured reality:** Container cold start latency varies up to 100× across runtime configurations. Unoptimized images with heavy dependencies can take 5–15s just to pull and start. The goal is sub-3s perceived start time for the student.

**Strategy — Layer 1: Image optimization**
- All lab images are multi-stage builds. Final image contains only the runtime, not build tools.
- Images are pre-pulled and cached on every host node (`docker pull` on node join, refreshed nightly).
- Use slim base images. `mindforge/lab-linux:24.04` is based on `ubuntu:24.04-slim`, not full Ubuntu.
- Minimize layers. Each `RUN` instruction is a layer add cost. Combine related commands.

**Strategy — Layer 2+3: Metrics-driven warm pool (IMPLEMENTED)**

The pool is keyed by **image**, not by lab. This is the load-bearing decision, and it is
the same one every serverless platform lands on: what is expensive to create is the
sandbox (image pull, dockerd/control-plane boot, package tree), and that cost is a
property of the image. What is lab-specific — starter files, per-task fixtures — is
cheap and is applied at claim time (late binding). Keying by lab instead multiplies the
pool by the catalog: 23 labs on 4 images meant 23 pools competing for one global cap,
each one retired wholesale on every content republish. Same images, keyed correctly,
is 4 pools that get *more* useful as the catalog grows.

Warm containers are named `mindforge-warm-{uuid}` and tracked in `lab_warm_containers`
(`warming` → `ready` → `claimed`). Every minute `lab.warm_pool_reconcile` computes a
per-image target from a signal matrix:

```
Signal matrix (per image, captured every tick into lab_warm_pool_decisions.inputs):
  platform_active_users   users active anywhere on the platform right now
  enrolled_active         active users enrolled in a course containing a lab on this image
  recent_starts_60m       real session starts in the last 60 minutes
  hist_expected_starts    avg starts for this hour + day-of-week (4-week history)
  scheduled_starts_60m    cohort/schedule entries starting within 60 minutes
  warmup_seconds          EWMA of MEASURED warm-start time for this image; until the
                          pool has warmed one, the 14-day avg cold start of real
                          sessions on the image, then the 20s default (warmup_source)
  ready / warming / claimed  current pool state

Sizing is Little's Law, not a hand-tuned heuristic:

  target = ceil(λ × W × safety),  λ = arrivals/sec, W = measured warm-up seconds

  A pool exists to cover the window in which a request would otherwise wait. Hold
  exactly the number of sandboxes expected to arrive during one warm-up window, times
  a safety factor. This is why W must be measured rather than assumed: at identical
  traffic, a 30s image warrants a pool and a 2s image does not, and no amount of
  traffic-only tuning can express that difference.

  Floors and clamps: a scheduled cohort is a dated spike, not a rate, so it sets the
  target directly. Zero platform activity scales to zero. History-only demand hedges
  with exactly one. Everything is clamped by LABS_WARM_POOL_GLOBAL_MAX.
```

**Readiness is an image contract, not a guess.** Each image may ship an executable at
`/usr/local/bin/lab-ready` that exits 0 once the sandbox is genuinely usable — the same
idiom as a Kubernetes `readinessProbe`. An image without one is ready immediately, so
only images with background services need it. `lab-k8s` and `lab-docker` write their
marker as the last act of their entrypoint, after the control plane / dockerd + image
preload + registry are all up; both the warm path and the cold path block on
`labs.WaitContainerReady` before running any setup. This replaced a blind fixed-attempt
retry loop around `setup_script`, and it is also what makes measured `warmup_seconds`
meaningful — the timer stops at real readiness, not at `docker run` returning.

```
On session start:
  1. Atomically claim a ready warm container for the lab's image
     (FOR UPDATE SKIP LOCKED) → sub-500ms
  2. Miss → cold start (3–8s), then WaitContainerReady; the miss shows up in the
     next tick's matrix
  3. Either way, setup_script then runs against a container already proven ready,
     so pooled and cold sessions hand over identical environments
```

**Sizing is operator config, never tenant config.** A per-image pool is one shared
platform resource — the same `mindforge/lab-k8s` containers back every tenant's k8s
labs — so there is no per-org write that could be correct. `LABS_WARM_POOL_OVERRIDES`
lets the operator pin or disable a specific image; there is no write endpoint.
The admin page (`/admin/labs/warm-pools`) is read-only and renders the same matrix the
planner used, including the human-readable reason for each target, so platform staff can
answer "is the platform holding sandboxes ready, and if not, why" without resizing
infrastructure by hand. The pools are shared by every tenant, so the API
(`GET /api/admin/labs/warm-pools`) is platform-staff only; the page, the Labs "Warm pools"
tab and the usage page's sizing link are shown only to platform staff (QA #794: org owners
were linked to it and landed on "Not available").
`cleanup_dead_containers` reaps any `mindforge-warm-*` container older than 2 minutes
with no `lab_warm_containers` row (see Background Jobs).

#### Where the start time goes (#594)

Measured on the live box in December 2026:

| Part | Time | Evidence |
|---|---|---|
| Pulling the image | 96.8 s of a 97.6 s Pod start for `lab-debug` (608 MB compressed, 1.8 GB unpacked) | kubelet `pod_startup_latency_tracker`, 24 Dec. The next Pod of the same image, two minutes later: 1.3 s, 0.08 s of it pulling |
| Services inside the image | about 6 to 10 s for `lab-debug` (Postgres, Redis), 12 to 15 s for `lab-k8s` (keys, etcd, kube-apiserver) | starts with the image already on the node |
| The lab's own setup | brings debug labs to 18 to 29 s | `.mf/setup.sh` runs after the services are up |
| Scheduling, credentials, polling | under 2 s | `lab-linux`, which has no services: 1.1 to 1.8 s |

The image was pulled again for almost every start because the disk (79% used) sits above the kubelet's 75% image GC
line. GC then runs every five minutes, removes every image no container uses, and still fails to get down to its 60%
target (docs/runbooks/disk-pressure.md). A lab image survived only minutes after its last sandbox ended.

Settings, with what `values-ideapad.yaml` uses:

| Setting | Live value | Effect | Cost |
|---|---|---|---|
| `labs.prepullImages` | `lab-debug`, `lab-k8s`, `lab-linux` | GC cannot remove these images, so their starts skip the pull | 8 MiB reserved memory, about 3.6 GB of disk |
| `LABS_IMAGE_PROFILES` | `cpu-burst` for `lab-debug` and `lab-k8s` | 2 CPUs instead of 1 while the services boot | no memory; a busy lab can use half the node's CPU |
| `LABS_SESSION_CPU_REQUEST_PCT`, `LABS_VALIDATION_CPU_REQUEST_PCT` | `12` | a 2-CPU sandbox still reserves about 250m, so as many fit as before | none; less guaranteed CPU for 1-CPU labs |
| `LABS_WARM_POOL_GLOBAL_MAX` | `2` | at most 2 idle sandboxes | up to 1 GiB, only while the planner sees demand |

- The warm pool is on but has never warmed anything here: with a few starts a day the expected arrivals stay far below
  its threshold. That is right for this box; one permanently warm sandbox would hold 512 MiB per image.
- `debug-ide` (2 CPU, 2048 MB) is the roomier profile for `lab-debug`. It reserves 2 GB per open lab, so about two fit on
  the live node. Use it only on a bigger node.
- Images not in `labs.prepullImages` still pay a pull on their first start. Add one only if the disk stays below the
  85% soft eviction line.
- Freeing disk below 75% stops the GC loop for every image.

**Report.** On the k3s node, run `bash scripts/lab-start-report.sh 30` before a change and again after some starts. It
prints starts, median, p95, maximum and failures per lab type and image. It then prints the median time per step and the slowest
step, read from the backend's `labs: sandbox started` log lines. Loki keeps those for 7 days. Steps: `files` (bundle
download), `warm_claim` or `pod` + `credentials` + `services`, then `setup`. A `pod` step over a few seconds is an image pull.

**Strategy — Layer 4: Checkpoint/restore (Phase 5)**
- Use CRIU (Checkpoint/Restore In Userspace) to snapshot a freshly initialized container to disk
- Restore from checkpoint instead of cold-starting: 300–500ms vs 5–8s for heavy images
- Trade-off: checkpoint size on disk (~500MB–2GB per image). Acceptable at scale.

---

### WebSocket Proxy Scaling

The Lab Proxy Service handles all WS connections. This is the stateful bottleneck.

**Problem:** WebSockets are long-lived, stateful connections. Standard HTTP load balancing (round-robin) will break them. A request that starts on Server A and reconnects to Server B will fail because Server B has no PTY handle for that session.

**Solution: Sticky sessions + connection registry**

```
Architecture (multi-node lab proxy):

Browser ──► Load Balancer (sticky by session_id cookie)
                │
         ┌──────┴──────┐
         ▼             ▼
    Proxy Node A   Proxy Node B
    (holds PTY A)  (holds PTY B)
         │             │
    Container A    Container B
```

Sticky sessions: the load balancer (NGINX/Envoy) pins each `session_id` to the same proxy node using a consistent-hash upstream. If a node dies, the session is re-established on another node (PTY state is lost — container is still running, student reconnects and gets a fresh PTY but session history is gone).

**Capacity:** A single well-tuned Go proxy node on 4 cores handles ~5,000 concurrent WS connections at sub-50ms latency. For 1,000 concurrent lab users: 1 proxy node is sufficient initially. Scale horizontally when node CPU sustains >70%.

**Heartbeat:** Proxy sends a ping frame every 15s. If no pong within 5s, connection is treated as dead. Client-side: `xterm.js` sends a pong and resets the reconnect backoff timer.

**Redis pub/sub for multi-node coordination:**
When a student reconnects and the load balancer routes to a different proxy node, that node needs to know which container to connect to. The container host is stored in `lab_sessions.container_host` (DB). On reconnect, the new proxy node reads the DB and re-establishes the container WS. No cross-node PTY sharing — each proxy connects directly to its container.

---

### Platform Design Lessons (From Katacoda, Instruqt, Killercoda)

**Why Katacoda died (2022–2023):**
- Offered unlimited free lab environments with no cost gate — unsustainable at scale
- Environments were limited to pre-configured VMs and small K8s clusters with no customization
- No instructor tooling — content creators had no visibility into completion rates or broken labs
- O'Reilly acquired it as a content play, not an infrastructure play — maintenance deprioritized
- **MindForge lesson:** Never offer unlimited free sessions. All sessions consume real compute. Enforce org-level caps from day one (`lab_org_config`). Give instructors analytics so they can fix broken labs before students quit.

**What Killercoda gets right:**
- Ephemeral environments with strict TTLs — no persistent state, no cleanup burden
- Browser-based with zero local setup — zero friction to start
- Kubernetes-native — each lab session is a K8s Job, not a raw container — inherits scheduler, eviction, and autoscaling
- **MindForge lesson:** Adopt K8s Jobs in Phase 5. Raw Docker works for single-node but won't scale past ~500 concurrent sessions on one machine.

**What Instruqt gets right:**
- Full VM support (not just containers) for labs that need real OS behavior
- Lab "tracks" — multi-step labs with state passing between steps
- Custom scoring and webhooks for enterprise customers
- **MindForge lesson:** The `is_stateful` task flag and cumulative validation (step 5 above) mirrors Instruqt's track model. Labs where later tasks depend on earlier state must be modeled explicitly — don't assume task isolation.

---

### Container Resource & Scheduling Optimization

**CPU:**
- Default: 1.0 CPU per session
- Burst: allow up to 1.5 CPU for 60s during heavy compile/build operations (Docker `--cpu-shares` + `--cpus`)
- Validation containers: 0.5 CPU (they run scripts briefly)

**Memory:**
- Default: 512 MB per session
- K8s/Docker-in-Docker labs: 1.5 GB (minikube needs headroom)
- OOM behavior: `--oom-kill-disable=false` — let Docker kill the container rather than the host process. Container goes to `failed` state, student sees "Environment crashed — please reset."

**Disk:**
- Default: 3 GB overlay storage per container
- Monitored via `df -h` inside container every 5 min (triggered by verify calls). At 80% full: warn student in UI. At 95%: block verify, show "Disk full" error.

**Image pull policy on hosts:**
- Pull images nightly via cron: `docker pull mindforge/lab-*` on all nodes
- Never pull at session start time. If image is missing at session start, return 503 immediately — do not make students wait for a pull.
- Image updates use rolling tags (`lab-linux:24.04`) not `latest`. Pin to digest in production.

**Garbage collection:**
- Stopped containers: removed after 5 min by `cleanup_dead_containers` job
- Unused images on a node: `docker image prune -a` weekly (2am Sunday) — keep images used in the last 7 days
- Overlay volumes: Docker handles automatically on `docker rm`

---

### Observability (Ops Requirements)

Labs generate a large volume of short-lived containers. Without observability, incidents are invisible.

**Metrics to instrument:**

| Metric | Alert threshold |
|---|---|
| Container provisioning P99 latency | > 10s |
| Pre-warm pool size (per image) | < 2 available |
| Active WS connections per proxy node | > 4,000 |
| Session start failure rate | > 1% in 5 min |
| Verification timeout rate | > 5% in 15 min |
| Claude API error rate (creation/hints) | > 3% in 5 min |
| Validation container orphans | > 0 alive > 15 min |
| CPU sustained >90% (any lab container) | Immediate kill check |

**Structured logs — emit for every session event:**
```json
{
  "event": "session_started|verified|expired|reset|failed",
  "session_id": "...",
  "lab_id": "...",
  "org_id": "...",
  "user_id": "...",
  "container_id": "...",
  "duration_ms": 4200,
  "task_id": "...",
  "outcome": "passed|failed|timeout"
}
```

**Distributed tracing:** Wrap container provisioning and verification in OpenTelemetry spans. Slow provisioning shows up immediately in the trace waterfall.

---

### Multi-Region Considerations (Phase 5+)

Lab containers run code on real infrastructure. Latency between student and container matters for terminal responsiveness.

- WS round-trip > 80ms makes typing feel laggy
- Acceptable range: < 50ms (same region), 50–80ms (cross-region on fast backbone)
- At Phase 5: deploy Lab Proxy + Docker/K8s cluster in 2–3 regions (US, EU, APAC)
- Route students to nearest region based on GeoIP at session start
- Sessions are region-pinned — no cross-region migration mid-session
- DB is the single source of truth (replicated globally); containers are regional

---

## Production Readiness & Operations

The pieces below are not optional polish — without them the platform either races, leaks, or
can't be billed/operated. They are grouped so each can be built and reviewed independently.

---

### Container Provisioning & Readiness Protocol

`POST /sessions` returns immediately with the session row in `status='provisioning'` — the
container may still be 3–30s from ready. The client must NOT try to open the WS until the
container is `running`, or the upgrade fails. Defined handshake:

```
POST /sessions
  → 202 Accepted { session_id, status: "provisioning" }   (NOT a WS token yet)

Client then either:
  (a) polls GET /sessions/:id every 1s until status == "running", or
  (b) subscribes to GET /sessions/:id/events (SSE) for a single "ready" / "failed" event

On "running":
  → client calls POST /sessions/:id/ws-token → opens WS
On "failed" (provision error / 30s timeout):
  → show error + "Retry" (which starts a fresh session)
```

This makes provisioning observable instead of a guess. The WS token is minted only after
`running`, so a token never points at a not-yet-ready container.

**Idempotent session start.** `POST /sessions` accepts an `Idempotency-Key` header. A repeated
request with the same key within 10 min returns the original session instead of provisioning a
second container — this, plus the `lab_sessions_one_active` index, makes double-click and
client-retry storms safe (no orphan containers from rapid re-submits).

**Pool-assignment readiness.** When a session is served from the pre-warm pool, `setup_script`
still runs per-assignment, so the session goes `provisioning → running` only after setup
completes. Pool hits skip the image pull/boot, not the setup — readiness semantics are identical.
A claimed container is re-verified (`IsRunning` + `lab-ready` probe) before it is handed over;
one that has died or regressed since being pooled is killed, its row deleted, and the session
falls through to a cold start rather than being served a broken sandbox.

---

### Egress Control

A lab cannot reach the internet. Everything it needs is baked into its image: packages, provider mirrors, base images for
nested Docker, scanner databases. On Kubernetes `templates/networkpolicy-labs.yaml` allows name lookups and nothing else.

There is one switch for a future lab that does need it: `ImageProfile.K8sInternetEgress` puts the label
`mindforge.io/egress=internet` on the Pod. **No profile sets it today**, so no running lab has internet access. A labelled Pod
may open:

| Destination | Ports | Why |
|---|---|---|
| public addresses | TCP 443 | package indexes, git over https, container registries |
| public addresses | TCP 80 | Ubuntu and Debian mirrors, whose packages are signed |
| private ranges, link-local (cloud metadata), Tailscale | none | the cluster, the host and the home network stay closed |

Mail (25, 465, 587), SSH, outside DNS servers and all UDP are closed, so a lab cannot send spam, log in to other machines or
join a UDP flood. Git over `ssh://` does not work; use `https://`.

**What this does not do.** A labelled lab can still reach any website on 80 and 443. k3s enforces network rules by address and
port; it knows nothing about names, and the addresses of GitHub, PyPI and Docker Hub sit behind shared CDNs that change. Limiting
by name needs a proxy that every lab sends its traffic through. We decided against one: no lab uses the internet, so it would
cost memory on a 12 GB machine and one more thing to keep running, and protect nothing. Build it (a small CONNECT proxy with a
list of names, and no direct 80/443 for labs) together with the first profile that sets the switch. Name lookups can also carry
a little data out; closing that needs the same work.

`lab_org_config.egress_proxy_enabled` and `lab_egress_rules` were designed for such a proxy. Nothing enforces them.

On the Docker runtime use `LABS_NETWORK_INTERNAL` and `scripts/labhost-egress.sh` instead.

### Piston sandbox

Piston runs the code of code labs, lesson snippets and quiz questions. Each run is locked in a jail by
[Isolate](https://www.ucw.cz/moe/isolate.1.html), and Isolate needs rights an ordinary container lacks: mounting, new
namespaces, and writing cgroups. `piston.sandbox` in the chart says where those rights come from.

| `piston.sandbox` | How | If code escapes the jail |
|---|---|---|
| `privileged` (default) | what Piston documents (`docker run --privileged`) | it is root on the server |
| `sysbox` | `runtimeClassName: sysbox-runc` and `hostUsers: false`, as nested-Docker labs already run | it is an unprivileged user on the server, with the Pod's limits |

The privileged mode has a second problem, seen on the live box: Isolate moves itself into the **host's** cgroup tree, so the
Pod's memory and CPU limits do not apply to student code. Piston has no memory limit of its own either, so one snippet could
fill the server's memory. The chart now sets 512 MB per run and 1 GB per compile in both modes. Many runs at once can still add
up to more than the Pod's 2 GB in privileged mode; only `sysbox` closes that.

Other ways looked at, for the pinned image (Piston 3.1.1, Isolate `af6db68`):

- **Single capabilities instead of `privileged`:** Kubernetes mounts the cgroup tree read-only in such a container, and Isolate
  refuses to start. It would also need `SYS_ADMIN`, which is close to host root anyway.
- **A user namespace alone (`hostUsers: false` with the normal runtime):** same read-only cgroup tree. containerd can make it
  writable only by changing its configuration on the server for every Pod.

With `sysbox` the namespace also moves from the `privileged` to the `baseline` Pod Security level, so a privileged Pod there is refused.

The live site runs with `sysbox` (`values-ideapad.yaml`). All 15 checks below passed on 26 December 2026 with the languages
copied from the live volume, before and after a restart. Run them again after a change to the Piston image, sysbox or k3s. The staging copy may
run beside the live Piston because it does not share the host's cgroup tree:

```bash
export KUBECONFIG=$HOME/.kube/config
bash scripts/staging.sh up --set piston.enabled=true --set piston.sandbox=sysbox \
  --set piston.image=localhost:5000/mindforge/piston:2f66b7456189
python3 scripts/piston-check.py mindforge-stage-piston    # first run waits for the language downloads
kubectl -n mindforge-stage-piston rollout restart deploy/piston    # it must also survive a restart
kubectl -n mindforge-stage-piston rollout status deploy/piston --timeout=5m
python3 scripts/piston-check.py mindforge-stage-piston
bash scripts/staging.sh down
```

`piston-check.py` runs every language, then tries an endless loop, a memory hog, a fork bomb, the network, other processes and
writing outside its folder. The language downloads can take over ten minutes when the network is slow. To go back, set
`piston.sandbox: privileged` in `values-ideapad.yaml` and deploy; the installed languages stay.

If it fails, read `kubectl -n mindforge-stage-piston logs deploy/piston -c piston`. `Cannot find /sys/fs/cgroup` or `Read-only
file system` is the cgroup tree; `Cannot mount` or `Cannot re-mount proc` is a sysbox mount rule.

---

### Proxy ↔ Container Channel Security

**Implemented (Phase 0, 2026-09-29).** The lab proxy connects to `ttyd` inside the container.
ttyd must not be reachable by anything else on the host — every lab container shares the
`mindforge-labs` Docker bridge, so without a credential any other student's container could open
a WebSocket straight to `:7681` and get a shell (the pre-existing hole this closes):

- ttyd binds to the container's network namespace only; its port is published **only** to the
  proxy's internal network, never to `0.0.0.0` on the host.
- The credential is `HMAC-SHA256(LAB_TOKEN_SECRET, "mindforge/container-credential/v1:" + session_id)` — `labs.DeriveContainerCredential`
  (`backend/internal/labs/credential.go`). **Nothing new is stored in the database and the browser
  never sees it**: both sides independently recompute it from the session ID and the secret they
  already share (`LAB_TOKEN_SECRET`, which must differ from the platform `JWT_SECRET`; it also
  signs the WS tokens MintWSToken issues). The proxy injects the credential into ttyd's init frame
  as `AuthToken`, so the browser never holds it.
- `labs.writeTTYDCredential` delivers `"mindforge:<hex>"` into the container via the runtime's
  ordinary `ExecStdin` (piped over stdin, never embedded in a command string), writing
  `/home/labuser/.mf-ttyd-cred`. Called from `Service.acquireSandbox` at the one point both
  provisioning paths converge — a cold `Start()` and a warm-pool claim — so a warm container
  (created long before any session/session_id exists) gets its credential the moment it is
  actually claimed, before anything waits on its readiness probe.
- Every lab image's entrypoint (`lab-images/shared/entrypoint.sh`, `lab-images/lab-docker/
  entrypoint.sh`, `entrypoint-sysbox.sh`, `lab-images/lab-k8s/entrypoint.sh`) blocks on that file
  appearing — polling, no timeout — before ever starting ttyd, and then starts it with
  `ttyd -W -p 7681 -c "$cred" bash`. There is no window where ttyd is up without a credential; an
  unclaimed warm container simply has no listener on the port yet.
- `cmd/labproxy/proxy.go`'s `deriveContainerCredential` (a deliberate literal duplicate of the same
  HMAC, kept separate because labproxy is a standalone deploy unit — see `wsTokenType`'s doc
  comment for why) recomputes the credential from `session_id` on every upstream connect and
  presents it as ttyd's HTTP Basic Auth (`Authorization: Basic base64(mindforge:<hex>)`) on the
  WebSocket dial. A co-located container that somehow reaches the port still can't attach without
  the session's own secret-derived credential.
- The IDE port (debug labs) gets its own credential, `DeriveIDECredential`, with a distinct HMAC
  domain so ttyd's and the IDE's never coincide — see "Debug labs / pluggable lab kinds".
- Control frames between browser↔proxy↔ttyd are length-prefixed and validated; a malformed or
  oversized control frame closes the connection rather than being forwarded.

---

### Deployment & Operations

**Graceful proxy drain (every deploy, not just crashes).** On `SIGTERM` the proxy: (1) stops
accepting new WS upgrades (LB health check flips to draining), (2) keeps existing PTYs alive for
up to 90s so in-flight commands finish, (3) sends each client a `reconnect` control frame so the
browser re-establishes against a healthy node. Containers are untouched — they outlive the proxy
process — so a rolling deploy never destroys a student's environment, only briefly reconnects it.

**Migrations.** Lab tables ship as forward-only numbered migrations following the repo convention
(`backend/db/migrations/*.sql`, applied alphabetically, tracked in `schema_migrations`,
`*.down.sql` provided for local rollback but skipped by the runtime runner). Split across phases so
each phase's migration is independently deployable:
`0NN_labs_core.sql` (10 core tables + indexes + the deferred `published_version_id` FK) →
`0NN_labs_creation.sql` (3 AI-creation tables, ships with Phase 4A).
Additive only in production — never rewrite a shipped migration; new changes get a new number.

**Rollout safety.** New lab images are pinned by digest, scanned (`trivy`/`grype`) before being
added to `allowed_images`, and pre-pulled on all nodes before the lab referencing them can publish.
A lab cannot be published against an image that isn't yet present on every node.

**Audit log.** Every instructor/admin mutation (publish, unpublish, task edit, script change,
delete, egress-rule change, org-config change) is written to the platform audit log with
`{actor, org_id, lab_id, action, before, after, ts}`. Verification/setup scripts are
security-sensitive — their change history must be reconstructable.

---

### Scoring Model

- **Total score** = Σ `points` of passed non-optional tasks (+ optional tasks if passed).
- **Hint penalty (optional, per lab).** If `hint_penalty_pct > 0`, each hint used on a task docks
  that percentage of the task's points, floored at 0. `hints_used` already tracks this; the score
  is computed as `points * max(0, 1 - hints_used * hint_penalty_pct/100)`. Default 0 = hints free.
- **No negative scores, no penalty for failed attempts** — only hint usage can reduce points, and
  only when the instructor opts in.
- **Verify-all.** The task panel offers "Check all tasks", which runs each task's verification in
  order (respecting `is_stateful` cumulative semantics) so a student can confirm a finished lab in
  one action instead of clicking each task. Same rate limit applies per task.
- Scoring is computed server-side from `lab_task_completions` at each verify and at session end —
  the client never submits a score.

---

### Accessibility & Device Support

- **Terminal a11y.** xterm.js runs with its screen-reader mode enabled and an accessible live
  region for output; the terminal is fully keyboard-operable, focus order is defined, and the
  HintDrawer / TaskPanel meet the same WCAG AA contrast tokens as the rest of MindForge (per
  `frontend/CLAUDE.md`). All controls (verify, hint, reset, end) have visible focus + labels.
- **Reduced motion.** Timer pulse and drawer slide respect `prefers-reduced-motion`.
- **Mobile / small viewport.** Terminal labs require a keyboard and a viewport ≥ 768px. On
  smaller screens the launcher shows a "Best on a larger screen" notice and offers read-only
  task review rather than a cramped, unusable PTY. `code`-type labs (Monaco) degrade more
  gracefully and remain usable on tablets.

---

### Data Retention & Privacy

- Lab recordings are opt-in per session, kept 30 days, and never contain key presses. Every way a recording goes (the
  learner deletes it, 30 days pass, the lab session is deleted, the account is erased) deletes its `lab_recordings` row;
  a trigger queues the stored object in `lab_recording_tombstones` and `lab.share_sweep` removes it within about a minute,
  retrying until object storage accepts. See "Mentor attach and recording".
- `lab_ai_interactions.prompt`/`response` contain terminal history, which can include
  user-typed secrets — treat as PII. Retain for 90 days, then a `purge_ai_interactions` job
  redacts `prompt`/`response` (keeps `tokens_used`, `cache_key`, timestamps for analytics).
- Completed/expired session rows are retained 1 year for progress/audit; containers are always
  destroyed at session end (no persistent student data on disk).
- On user/org deletion, lab sessions, completions, and AI interactions cascade or are purged in
  the same erasure path as the rest of the platform — labs are not a data-retention island.

---

### Testing Strategy

- **Unit**: verification-script wrapping, score computation (incl. hint penalty), state-machine
  transitions, cache-key generation, snapshot pinning — all pure-Go, no Docker.
- **Integration (Dockerized)**: provision → exec → verify → teardown against a real ephemeral
  container in CI (testcontainers / dind runner). Gated to a `labs-integration` CI job so the
  main suite stays Docker-free and fast.
- **Concurrency**: a test that fires N simultaneous `POST /sessions` for one org and asserts the
  cap holds (no over-provision) — guards the advisory-lock path against regressions.
- **AI**: tool-schema unmarshalling and the self-correction loop are tested against recorded
  Claude fixtures so generation logic is verified without live API spend.
- **Leak checks**: an integration test asserts `cleanup_dead_containers` reaps `lab`/`pool`/
  `validate` orphans, and that no terminal-status session leaves a live container behind.

---

## Build Phases

### Phase 1 — Foundation
- [ ] DB migration `0NN_labs_core.sql`: 10 core tables (`lab_definitions`, `lab_tasks`, `lab_task_versions`, `lab_sessions`, `lab_task_completions`, `lab_ai_interactions`, `lab_org_config`, `lab_analytics`, `lab_egress_rules`, `lab_usage_events`) + `lab_sessions_one_active` index + the circular `published_version_id` FK
- [ ] `cmd/labproxy` — Go WebSocket relay (token validation, per-session container token, unpause-on-connect, debounced heartbeat, graceful SIGTERM drain)
- [ ] Container provisioning service (start, stop, exec, status) — setup as root, verify as `labuser`, ttyd bound to proxy-only network
- [ ] Session lifecycle API: `POST /sessions` (202 + provisioning, `Idempotency-Key`, advisory-locked cap), readiness `GET /sessions/:id/events` (SSE) + poll, `ws-token`, `end` (terminal-status)
- [ ] `expire_lab_sessions` (running+paused), `cleanup_dead_containers` (provisioning-safe, lab/pool/validate prefixes) background jobs
- [ ] xterm.js terminal UI: readiness wait → connect, timer, token-refresh reconnect, a11y (screen-reader mode, keyboard), mobile fallback notice

### Phase 2 — Task Engine
- [ ] `lab_tasks` CRUD API (instructor) + publish snapshot into `lab_task_versions` (sets `published_version_id`)
- [ ] Verify endpoint: runs pinned-version script, atomic attempt/score increments (with `hint_penalty_pct`), completion transition, unpause-on-verify; `verify-all` endpoint
- [ ] TaskChecklist UI (checklist, status icons, verify + verify-all buttons)
- [ ] Reset endpoint (staged provision) + ResetModal UI (stateful-task warning)
- [ ] `idle_pause_sessions` + `resume_on_connect` (cost-only pause; `expires_at` is a fixed wall-clock deadline, `paused_seconds` recorded for accounting)
- [ ] `monitor_container_resources` job (CPU/disk over all session types, incl. playground)
- [ ] `meter_usage` + `purge_ai_interactions` jobs; audit-log writes on all instructor mutations

### Phase 3 — AI Layer
- [ ] Hint endpoint (3 levels, cached, rate-limited)
- [ ] Post-completion explanation (background job, cached)
- [ ] Failure diagnosis (auto-triggered at attempt 3)
- [ ] HintDrawer UI + explanation panel

### Phase 4 — Instructor Tools
- [ ] Lab builder UI (task CRUD, drag-to-reorder, script editor)
- [ ] Instructor test session (is_test flag, 2h cleanup)
- [ ] Lab publish validation (image existence check)
- [ ] Analytics endpoint + instructor analytics view

### Phase 4A — AI Lab Creation Flow
- [ ] DB migration `0NN_labs_creation.sql`: `lab_creation_sessions`, `lab_creation_messages`, `lab_draft_versions`
- [ ] Creation session API (start, message, draft CRUD, approve [strips `solution_script`], abandon)
- [ ] Claude integration: tool_use schema for all 7 tools (`submit_intent`/`plan`/`draft`/`partial_revision`, `request_validation`, `signal_ready_to_save`, `flag_issue`)
- [ ] Intent gathering + planning step (outline-only, cheap pass)
- [ ] Full draft generation with streaming SSE
- [ ] Partial revision (delta, not full redraft)
- [ ] Script validation engine (disposable containers, self-correction loop)
- [ ] Version history API + restore endpoint
- [ ] Token budget tracking + hard cap enforcement
- [ ] Frontend: `LabCreationWizard` + chat + `DraftPreviewPanel` + `ValidationStatusPanel`
- [ ] Background jobs: auto-abandon (24h), cleanup abandoned (7 days), validation container cleanup

### Phase 5 — Scale & Polish
- [ ] K8s Jobs as container backend (replaces raw Docker, multi-host)
- [x] Pre-warmed container pool, keyed per image, auto-sized from measured warm-up time
- [ ] Sticky-session WS load balancer (NGINX consistent-hash upstream)
- [ ] Redis pub/sub for multi-proxy-node session coordination
- [ ] Per-org concurrency enforcement + queue (instead of hard 429)
- [ ] Egress proxy enforcing `lab_egress_rules` allowlist ∩ global SSRF denylist
- [ ] `lab_analytics_rollup` job + analytics dashboard; per-org usage/cost dashboard from `lab_usage_events`
- [x] `lab-docker` nested-Docker gating (operator `LABS_IMAGE_PROFILES` → `nested-docker` profile + org `lab_org_config.allowed_images`, both required, off by default — see "Nested Docker labs" above)
- [ ] OpenTelemetry spans on provisioning + verification
- [ ] Prometheus metrics + alert rules for all key metrics
- [ ] CRIU checkpoint/restore for heavy images (K8s, Terraform)
- [ ] Multi-region deployment (US → EU → APAC rollout)
- [ ] Predictive pre-warming via invocation history RNN model

---

## AI hints: consent, quota and retention

Lab AI hints and feedback send the student's code and terminal context to the AI provider. They count against the per-user LLM cap (`LLM_USER_MAX_PER_HOUR` / `LLM_USER_MAX_PER_DAY`, `429` when exceeded) shared with every other AI feature. Interactions are stored in `lab_ai_interactions` and purged after `RETENTION_LAB_AI_DAYS` (default 180); account erasure deletes them immediately.
