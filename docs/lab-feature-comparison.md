# Lab Feature: Mindforge vs Phoenix

Date: 2026-10-31. Source: read-only trace of both repos by subagents (code and docs read, nothing run). Not independently verified line by line. Decision: **mindforge is the lab platform.**

- Mindforge: `C:\dev\dream\mindforge` (Go API, Next.js, Postgres, Redis)
- Phoenix: `C:\Users\jaisw\OneDrive\Documents\temp\eigen\eigenlearn\phoenix` (Django, Celery, Channels, Kubernetes; backend only)

---

## 1. Comparison

| | Phoenix | Mindforge |
|---|---|---|
| Lab types | One (Linux terminal in a pod) | terminal, guided, playground, sandbox, code, debug |
| Authoring | API upsert, then a hand-written bash validator and redeploy | Blocks, recipes, builds, versioned publish |
| Grading | Bash script greps shell history (spoofable) | Pinned task versions, clean-room grader, Piston runner |
| Session pinning | None | Task version pinned to the session |
| Runtime | Kubernetes only | Kubernetes, remote labagent (mTLS), or local Docker |
| Warm pool | None | Yes (Little's Law planner, global cap 20) |
| Limits | None | Org, user, plan quota, free pool, cooldowns |
| Terminal auth | None on the WebSocket | 5-minute JWT plus HMAC ttyd password |
| Session ownership | Checked on 2 of 8 session actions | Checked on every call |
| Tests | None for the feature | ~22 Go test files plus others |

**Scalability:** mindforge, by a wide margin (capacity control, warm pool, runtime flexibility, abuse monitor, dedicated labproxy, advisory-locked limit checks). Phoenix has no session caps, cold-starts every pod inside the request, and runs a single uvicorn worker for terminals.

---

## 2. Mindforge

### What a lab is
A sandboxed, graded environment attached to a module, path, assignment, or standalone.
- `terminal` / `guided` / `playground`: one container, ttyd browser terminal (`playground` has no tasks).
- `sandbox`: IDE-style workspace (file tree, up to 4 terminals, ports bar, preview, Run/Submit).
- `code`: no container; code runs through Piston.
- `debug`: fix a broken Django/FastAPI/React/fullstack app in openvscode; graded in a separate clean-room container (`service_grade.go`).
- Authoring: blocks -> recipes -> builds -> publish.

### Data model (`backend/db/migrations/001_baseline.sql`)
- `lab_definitions`, `lab_tasks` (live), `lab_task_versions` + `lab_task_version_items` (immutable snapshot per publish).
- `lab_sessions`: statuses provisioning, running, paused, completed, expired, failed, terminated_abuse; pinned `task_version_id`; `module_id`; `expires_at`; partial unique index `lab_sessions_one_active` on (user, lab).
- `lab_task_completions`: per session and task item, with attempts and hints.
- Authoring: `lab_recipes`, `lab_builds`, `lab_blocks`, `lab_block_versions`, `lab_block_usages`, `lab_build_variants`, `lab_catalog_meta`.
- Operations: `lab_warm_containers`, `lab_warm_pool_decisions`, `lab_image_warmup_stats`, `lab_usage_events`, `lab_abuse_flags`, `lab_capacity_rejections`, `lab_activity_events`, `lab_ai_interactions`, `lab_ai_drafts`.
- `docs/labs.md` still describes an older schema; trust the code.

### API
- Student (`internal/labs/routes.go`): get lab, start session, per-session `ws-token`, `events` (SSE), `reset`, `end`, `tasks/{id}/verify`, `tasks/{id}/hint`, files, ports, run, submit.
- Admin: `/api/admin/labs/usage`, `/settings`, warm-pools (platform staff), `/api/admin/platform/lab-economics`.
- Authoring: `internal/labauthor` (blocks, recipes, ticket-draft), `internal/labbuild` (build, preview, publish needs `courses.publish`), `internal/library`.
- No direct "create lab with tasks" endpoint; labs come from coursegen fixtures and recipe builds.

### Lifecycle
1. **Start** (`service.go:135`): published version required, Redis idempotency key (10 min), org image allowlist, circuit breaker (3 provision failures / 10 min), advisory-locked limit checks (org cap 20, user cap, `lab_hours` quota), insert session with hard `expires_at`.
2. **Provision** (`service.go:424-566`): goroutine in the API process, 180s budget; warm pool first, else cold start; seed workspace; run `setup_script` (120s); mark running; notify browser via Redis + SSE.
3. **Terminal**: 5-min JWT -> WebSocket to labproxy -> ttyd.
4. **Verify** (`service.go:1087`): 3s cooldown; kind (clean-room), code (Piston) or container exec; on pass apply hint penalty, complete session when all required tasks pass, call `CompleteModule`.
5. **Reset** swaps in a new container before killing the old one. **End** kills the container in a detached goroutine.
6. **Cron** (in-process, `cmd/server/main.go:399-419`): expire sessions (idle pause 15 min, reap 30 min), monitor resources (5 CPU strikes at 90% -> terminate), cleanup orphans (10 min), warm pool, daily bundle GC, hourly build GC.

### Frontend
`components/courses/module-lab*.tsx`, `app/(app)/labs/**`, `lab-environment.tsx` (picks workspace by type), hooks (`use-lab-terminal`, `-files`, `-ports`, `-verify`, `-hint`, `-run-submit`, `-ide`), author screens `teach/labs`, admin screens `admin/labs/*`, `platform/lab-economics`.

### Infra
- Runtime chosen in `cmd/server/main.go:135-165` (`LABS_RUNTIME=kubernetes`, else `LABS_AGENT_URL`, else Docker).
- Docker: cap-drop ALL, no-new-privileges, pids 512, 1 CPU / 512 MB default. Kubernetes: non-root, seccomp, default-deny NetworkPolicy.
- Prod: labs run on a dedicated host (`docker-compose.labhost.yml`) with labagent (allowlisted images only) and labproxy; no Docker socket on the main app.
- Egress blocked to private ranges and metadata (`scripts/labhost-egress.sh`).

### Limits
Org 20 concurrent; user 1 distinct lab or plan quota; `lab_hours` quota; free pool 30; snippet runs 200/day; cooldowns verify/run 3s, submit 10s; writeup reviews 3/session; authoring builds 10/user/day.

### Gaps and bugs
- Probable: cross-org platform-lab breakage (see TODO).
- `EndSession` race and missing `end_reason`.
- Idle behaviour differs by runtime (Docker pause 30 min vs Kubernetes kill at 15).
- Provisioning goroutine lost on API restart (~4 min to clean up).
- Crons may double-fire across replicas (leader gating unknown).
- `render.yaml` cannot run labs; Render free sleeps and stops the cron.
- Disk quota off by default; port polling forks `docker exec` every 5s per page.
- Test sessions (library try, build preview) skip caps (audit H5, unchecked).
- Image supply chain: no checksums, tag-pinned base images (audit M2).
- Tests: none for `labkinds`; one file for `labblock`; two frontend lab test files; DB tests need Docker; ~40 debug labs never clicked through.
- Stale docs: `docs/labs.md` schema, `IdleReapMinutes`, Docker socket proxy; "fail open" comments beside fail-closed code.

---

## 3. Phoenix

### What a lab is
A per-user, per-module Linux terminal in an ephemeral Kubernetes pod. A bash validator in the pod pass/fails each Task. One lab type; labs differ by `base_image`, `category`, `difficulty`. A module needs `lab_required=YES` and a `ModuleLabRelationship`; passing all lab tasks counts toward module completion (`enroll_service.py:853`).

### Data model (`gurukul/migrations/0007_auto_20251230_1330.py`)
- `Lab` (`lab_models.py:7`): image, command, environment, memory/cpu requests, instructions, `resources` (Dockerfile RUN lines), `duration` (also the pod deadline).
- `LabTaskRelationship`, `Task` (name is the validator function name), `ModuleLabRelationship`.
- `LabSession` (UUID pk, unique on (user, lab, source_module)); `UserLabResult`; `TaskQuestionResult` (`overall_status` sticky once PASSED, `current_status` reset on session end).

### API (`gurukul/routers.py`)
- Labs: `POST /labs/`, `POST /labs/{id}/sessions`, `POST /labs/{id}/add-task`, `GET /labs/{id}/tasks`.
- Sessions (`/lab-sessions/`): list, retrieve, destroy, `logs`, `execute`, `available_tasks`, `run_task`.
- WebSocket `ws/terminal/<pod_name>/`; Excel exports `/lab-scores/`, `/lab-scores-v2/`.

### Lifecycle
1. Start (`lab_views.py:144`): enrollment check, one session per (lab, user, module), create pod, wait up to 30s for ready.
2. Provision (`kubernetes_service.py:264`): ConfigMap of validator scripts mounted at `/opt/`; image from registry (`{prefix}/{lab.id}:latest`) or built locally when `ENV=local`. No code builds or pushes registry images.
3. Terminal: exec stream to `/bin/bash -i` over the WebSocket.
4. Validate: `bash /opt/<lab>_validator.sh validate_task_<name>`; pass when output is "pass"; validator mostly greps shell history.
5. Stop: delete pod and session; `current_status` reset, `overall_status` kept.
6. Cleanup: hourly Celery beat job per tenant; pod killed by `active_deadline_seconds`; no idle timeout.

### Frontend
None in this repo (frontend lives elsewhere).

### Infra
RBAC in `deployment/handson-labs-rbac-permissions.yaml` is not applied by `deployment.sh` and is bound to the `default` ServiceAccount. WebSocket server runs `uvicorn --workers 1 --log-level debug`. Pods drop all caps and block privilege escalation; no `run_as_non_root`, read-only rootfs, seccomp or NetworkPolicy. No billing and no session caps.

### Security issues
1. WebSocket has no authorization (`terminal_consumer_service.py`); anyone who knows or guesses a `pod_name` can attach.
2. `logs`, `execute`, `available_tasks`, `run_task` never check `session.user` (IDOR); `execute` and `logs` have no permission decorator.
3. Inherited `LabViewSet` update/delete/list appear to have no permission checks.
4. Lab `resources`/`command` go unescaped into the Dockerfile; `Task.name` becomes a bash function name (admin-controlled).
5. Validator can be spoofed (`/var/log/bash_history_global` is chmod 666).
6. Weak pod hardening (see Infra).

### Bugs
- Pod status `'NotFound'` vs views checking `'Not Found'`: missing pods never cleaned up.
- Stuck session blocks restart (unique constraint plus "already exists" check).
- Orphan pods on failed create; `STOPPED`/`ERROR` never set; `attempt_count` never incremented.
- `LabSession.__str__` crashes on null `source_module`.
- API-created labs get an empty validator file and cannot pass until hand-edited and redeployed; only `linux-commands_validator.sh` exists.
- Dead validators in `CreateSessionSerializer`; terminal reader thread busy-loops.
- Tests: none for the lab views, services, consumer or cleanup task.

---

## 4. Good ideas from phoenix worth adopting in mindforge
1. Kubernetes `ActiveDeadlineSeconds` on pods as an expiry backstop (confirmed absent in mindforge).
2. Per-learner lab score export (Excel/CSV).
3. Not adopted: sticky "ever passed" status (probably covered by per-session completions); shell-history validation (spoofable).

## 5. Action items
Tracked in `TODO.md` at the repo root: "Labs: confirm and fix", "Labs: scalability fixes", "Labs: ideas from the phoenix lab implementation".
