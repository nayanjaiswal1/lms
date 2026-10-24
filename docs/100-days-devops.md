# 100 Days of DevOps

A hands-on course of 100 daily lab challenges covering DevOps end to end: Linux, Git, Docker, Kubernetes, CI/CD, IaC, observability, cloud, security, reliability, and a capstone. Format inspired by KodeKloud's "100 Days of DevOps". All tasks are original; no third-party task text is copied.

**Status (2026-10-23): all 100 days and 20 revision tests are authored** (`content/courses/100-days-of-devops`, 120 sections), each day passes `scripts/test-k8s-labs.py` with cheat probes and a per-verifier time under the 10 s runtime limit, and the fixture is seeded. Images: `lab-linux`, `lab-docker-static` (daemonless Docker block; ceiling: real `docker run` needs the nested-docker host fix), `lab-k8s` (kwok), `lab-ci`, `lab-iac`, `lab-obs`, `lab-cloud`, `lab-sec`, `lab-sre`. Still open: a human browser run-through of each block, the schedule gate (WP3), the pilot cohort, multi-host (WP9) and the launch checklist. "Review corrections" below overrides the text after it where they conflict; cut items are marked CUT in place.

Reading order: Locked decisions → Work packages (in order) → Gates → Curriculum → Day authoring spec → Appendices (verification results, environment-reuse design and risk handling).

---

## Review corrections (2026-10-21)

Opus review against the code. These override the sections below.

- **Cut WP6 (environment reuse, Appendix B) and WP9 (multi-container).** `files:` + `setup_script` seeding gives day-to-day continuity; warm hits are under 500 ms. D6 loopback SSH covers Ansible. With WP6 gone, drop `--chain`, `DAY_START_EPOCH` and the `continues` lint from WP4; D8/D9 are void.
- **Defer WP3 (schedule gate)** until a cohort is booked. Spikes S1-S4 run just before their block.
- **Day shape:** labs now nest in a notes lesson (`course_modules.lab_id`, migration 016). A day = one notes module with its lab nested, no per-day quiz; a Revision & Test section follows every 5 days.
- **Migration number** is 017+ (not 011). Files: `NNN_name.sql` + `NNN_name.down.sql`.
- **Image registration** lists are `scripts/push-lab-images.sh` and `scripts/deploy-remote-k3s.sh` (not the two k3s build scripts). `shared/entrypoint.sh` already creates `work` and loosens the home dir.
- **WP2 gate scope (done):** `checkEnrolled` -> `checkUnlocked` covers content, notes, reflections; `UpdateProgress` goes through the service and refuses client completion of a notes module with a required lab; the course tree redacts locked modules; `labs.requireLabAccess` applies the gate to lab start/get, resolving the lab's own placement when no `module_id` is sent. Still to audit: assessment-start and lesson-AI routes that take a `moduleID`.
- **Pipeline:** `course.yaml` accepts `enforce_sequential`; unknown keys now fail (strict decode).

---

## Locked decisions

| # | Decision | Why |
|---|---|---|
| D1 | One course `100-days-of-devops`, 10 blocks, 100 days. Each day is a section with 2 modules: a `notes` lesson with its lab nested (`course_modules.lab_id`, migration 016, `[[lab]]` marker) and no per-day quiz. A "Revision & Test" section (recap + one combined quiz) follows every 5 days. | Matches existing course/section/module schema; no schema change for structure. |
| D2 | **Self-paced with sequential unlock** is the default. Daily drip is an opt-in per course (`enforce_schedule`), used for cohort runs. | Sequential unlock is the "100 days" feel; drip only matters for cohorts. |
| D3 | Days 1–20 run on a **new slim `mindforge/lab-linux:24.04`** image, not `lab-debug:1`. | Existing Linux/Git labs use the heaviest image (about 22–25 sessions per box vs about 100). |
| D4 | CI/CD days use **Gitea + `act_runner` in host mode** (`lab-ci`): GitHub-Actions syntax, no nested Docker, small footprint. Docker-build-in-CI days run on a `lab-ci-docker` variant. | Transferable syntax; avoids writing a custom CI tool. Proven by spike S1 before authoring. |
| D5 | Cloud days use **moto server**, not LocalStack. | LocalStack is about 1 GB+ idle; moto is about 100 MB and covers IAM/S3/EC2/SQS/SNS/Lambda-style APIs used here. Proven by spike S3. |
| D6 | Ansible and SSH days start on one container (`ansible_connection=local` and loopback SSH to 127.0.0.1 with several users). Real multi-host arrives with WP9. | Unblocks days 63–65 without waiting for multi-container runtime. |
| D7 | Capstone (days 98–100) = three linked `fresh` labs, each on the image it needs. Artifacts pass between them by `files:` seeding from the previous day's reference output until WP6's snapshot export exists. | No hard dependency on the artifact-chain feature; still works if WP6 slips. |
| D8 | **VOID (WP6 cut).** Environment reuse (WP6) ships for **days 1–30 only**, after the day 1–20 pilot passes gate G2. Kubernetes reuse is out of scope for the first release. | Reuse pays off most for state continuity on light images; Kubernetes cleanup is the riskiest part. |
| D9 | **VOID (WP6 cut).** Reuse flag is per lab placement: `continues` (default false). Capstone and all graded labs are `fresh`. | Existing labs behave exactly as today. |
| D10 | `schedule.ends_at` never blocks access (review after the window is allowed); only `starts_at` gates. | Avoids locking students out of finished content. |
| D11 | Day content is **original**. Reuse of existing repo courses is for mapping only (Linux/Git/Docker/K8s), re-pointed to the new image after passing the lab test harness. | Copyright and consistency. |

## Success metrics (decided up front)

- Start-lab latency p95 under 3 s on warm hit, under 12 s on miss (light images).
- Day completion rate: at least 70% for days 1–10, at least 50% for days 1–50 in pilot.
- Median time per day within ±50% of `estimated_minutes`.
- Concurrent sessions per 64 GB box: at least 90 on `lab-linux`.
- Zero cross-user environment leakage incidents; zero verification scripts readable by students after a run.

---

## Work packages

Sizes: S = under a day, M = 2–4 days, L = about a week. Model tier per `CLAUDE.md`. "Done when" is the acceptance test; do not mark a WP finished until it passes.

### Phase A: foundation (WP1–WP4 and spikes S1–S4 can run in parallel)

#### WP1: `lab-linux` image — DONE 2026-10-21 (`lab-images/lab-linux/Dockerfile`, registered in `push-lab-images.sh` and `deploy-remote-k3s.sh`; 249 MB, 2.5 MB idle). Remaining: run a real lab through the full flow and confirm warm pool
- Create `lab-images/lab-linux/Dockerfile`. Model on `lab-images/lab-node-web/Dockerfile`: `ubuntu:24.04` slim base, ttyd (same pinned version), user `labuser` uid 1001, `/var/log/mindforge-lab`, `COPY shared/entrypoint.sh` and `shared/app-runner.sh`.
- Install: `bash coreutils findutils grep sed gawk less nano vim-tiny jq curl wget ca-certificates git procps psmisc iproute2 iputils-ping dnsutils netcat-openbsd openssh-client openssh-server cron sudo tree tmux man-db acl attr strace lsof` and whatever days 1–20 need. No build tools. Pre-create `/home/labuser/work` (chmod 777) and `chmod 755 /home/labuser` (see the permission gotcha in `docs/labs.md`).
- Ship `/usr/local/bin/lab-ready` (exit 0 when ttyd is up). Constraints to write into the image README: no systemd (days 6 uses `systemd-analyze verify`, unit-file authoring and a foreground supervisor script), cron daemon is not running by default (day 7 verifies crontab content and runs the command).
- Register the image in all three places that list images: `scripts/push-lab-images.sh` (the explicit map at lines ~82–87), `scripts/build-k3s-local-images.sh`, `scripts/build-push-k8s-images.sh`. Check `docs/local-k3s-dev.md` for any other list.
- Done when: image builds; a throwaway lab starts through the real flow (`scripts/e2e-dev-lab.sh` pattern), warm pool creates `mindforge-warm-*` for it on its own (pool is keyed by image), and idle RAM per container is under 60 MB.

#### WP2: Sequential unlock, server-side — DONE 2026-10-21 (uncommitted; see `docs/courses.md` "Sequential unlock"). Remaining: audit assessment-start and lesson-AI routes that take a `moduleID`; lock-aware error page on the lesson route
- Migration (next free number in `backend/db/migrations/`, currently 011; additive, with `.down.sql`): `ALTER TABLE courses ADD COLUMN enforce_sequential BOOLEAN NOT NULL DEFAULT false`.
- One shared helper in `backend/internal/courses/` (for example `access.go`): `CheckModuleAccess(ctx, orgID, userID, moduleID) error`. Rule: when `enforce_sequential` is true, module M is open only if every earlier module in course order (section position, then module position) that is required is complete. Required = non-optional modules; a lab module counts as complete only through its placement's `lab_is_required` rule (same completion the lab service already records). Returns `ErrModuleLocked` carrying the blocking module id.
- Call the helper from: `courses/handler_student.go` `GetModuleContent` (via the service), `courses/handler_student.go` `UpdateProgress`, and `labs/handler_session.go` start-session when `module_id` is set (line ~231). One implementation, three callers. Do not re-implement.
- Typed error to API: 403 with `code: "module_locked"` and `unlocks_after_module_id`; follow the machine-readable error envelope already used by labs (`labs/codes.go`).
- Course create/update endpoints accept `enforce_sequential` (instructor permission code only, per `docs/rbac.md`; no role-string checks). Per-course, default false.
- Frontend: lock icon and "Complete Day N to unlock" on the course page and module page; follow `frontend/CLAUDE.md` (design tokens, `lib/server/api.ts` helpers).
- Tests: DB integration tests with `internal/testdb`: locked, unlocked after completion, optional module skipped, lab placement required vs optional, free preview unaffected, other-org isolation, course with flag off unchanged.
- Done when: a student on an enrolled `enforce_sequential` course gets 403 on day 2's module, lab start and progress update until day 1 is complete, then 200; all existing courses behave unchanged.

#### WP3: Schedule gate for cohort drip — DEFERRED until a cohort is booked (S, `sonnet`)
- Migration (additive): `ALTER TABLE courses ADD COLUMN enforce_schedule BOOLEAN NOT NULL DEFAULT false`.
- Extend the WP2 helper: when `enforce_schedule` is true and the module's `starts_at` is in the future, return `ErrModuleNotOpen` with `opens_at`; same three callers; 403 `code: "module_not_open"`. `ends_at` never blocks (D10).
- `coursegen schedule --course 100-days-of-devops --start YYYY-MM-DD` sets module `starts_at` = start + (day − 1) days for each day's modules, and `--clear` removes them. Lives in `backend/cmd/coursegen/`, SQL-generating like the other subcommands.
- Frontend: countdown ("Opens in 3h") on locked module.
- Tests: future start blocked, past start open, flag off ignores dates, ends_at does not block.
- Done when: setting the schedule on a test course opens exactly one new day per calendar day and the calendar sync still shows the same dates.

#### WP4: Lab test harness (M, `sonnet`) — NEXT. Scope trimmed: no `--chain`, no `DAY_START_EPOCH`, no `continues` lint (WP6 cut). Keep `--image`, idempotency, cheat probes, script-leak grep, CI job
- Generalise `scripts/test-k8s-labs.py` into `scripts/test-labs.py`: `--image` (any lab image), `--chain` (run an ordered list of lab files in one container), keeps the existing fail-before / pass-after / always-true-check detection.
- Add checks: (a) idempotent re-run of `setup_script` and the solution; (b) cheat probes: `touch`/`echo` shortcuts must not pass (each verification lists the paths it reads; a generic probe creates the obvious files and expects failure); (c) after every day, grep the container for any `verification_script`/`solution_script` text and fail if found; (d) in `--chain` mode, every later day's verification must still fail before its own solution with all earlier solutions applied.
- Verification gets `DAY_START_EPOCH` in its environment (the harness sets it; the real value is injected by the backend, see WP6). Lint in `backend/internal/contentpipeline/canonical/validate.go`: a lab marked `continues` whose verification references none of its day directory, its namespace, or `DAY_START_EPOCH` fails validation (so `coursegen generate` refuses it).
- Add the harness to CI as a required job on content changes (`content/courses/100-days-of-devops/**`, `lab-images/**`).
- Done when: the harness runs the existing `fast-kubernetes` labs unchanged (regression) and the new `lab-linux` smoke lab; a deliberately always-true check and a deliberately cheatable check both fail it.

#### Spikes (S, `sonnet`, one day each, run in parallel with WP1–WP4). Write findings to `docs/100-days-devops-spikes.md`.
- **S1 `lab-ci`:** Gitea + `act_runner` host mode in one container. Pass: push a workflow to a local repo, runner executes it, status readable by `curl` to the Gitea API; idle RAM under 500 MB; startup under 15 s with `lab-ready`. Fallback if it fails: a minimal bare-repo + `make` pipeline for days 46–50 and a CI-syntax-only lesson.
- **S2 `lab-obs`:** Prometheus + Grafana + node-exporter + Alertmanager in one container. Pass: under 1 GB RAM, all four up under 20 s, a PromQL query via `curl`, a provisioned dashboard file loads. Fallback: Prometheus + Alertmanager only; Grafana becomes dashboards-as-code validation (JSON lint), no UI.
- **S3 `lab-cloud`:** moto server + awscli v2 + Terraform pointed at moto. Pass: S3, IAM, EC2, SQS, SNS, Lambda-style calls used by days 76–85 work offline; idle RAM under 300 MB. Fallback: trim days 79 and 83 to API-shape exercises.
- **S4 `lab-iac`:** Terraform with a **baked provider mirror** (`local`, `null`, `random`, `aws` for moto) and Ansible with collections baked in, no network. Pass: `terraform init` succeeds offline from the mirror; `ansible-playbook` against `localhost` works; image under 1.2 GB.

### Phase B: pilot content (days 1–20) and gate G1

#### WP5: Day authoring pipeline and first 20 days (L, `sonnet`)
- Read `.claude/skills/create-course/SKILL.md` and copy the file shape of an existing lab and lesson (for example `content/courses/git/01-first-commits/01-lesson.md` and a lab file next to it). Do not invent frontmatter fields; follow `docs/content-pipeline.md` and `backend/internal/contentpipeline/canonical/types.go`.
- Create `content/courses/100-days-of-devops/` with `course.yaml` (`enforce_sequential: true`) and `day-01/` … `day-20/`, each following the "Day authoring spec" below.
- Days 1–20 are original, using the existing `linux` and `git` courses only as a topic map. Where an existing lab already fits, copy its task into the new day, change `environment` to `mindforge/lab-linux:24.04`, and require it to pass WP4 on the new image.
- Run for each batch of 10: `go run ./cmd/coursegen generate` → `go run ./cmd/coursegen audit` (exit 0) → `python scripts/test-labs.py --image mindforge/lab-linux:24.04 <files>` → `bash scripts/db-seed-courses.sh` → start the lab in the real app and complete it.
- Done when: days 1–20 pass the harness (including `--chain`), seed cleanly, and a tester finishes each day in the browser within ±50% of `estimated_minutes`.

#### Gate G1: pilot launch (days 1–20)
Entry: WP1–WP5 done. Run a pilot batch of about 10 learners for two weeks with `enforce_sequential`. Collect: start latency, completion rate per day, hint usage per task, cheat/false-pass reports, concurrent sessions at peak, RAM per container. Exit: success metrics for days 1–20 met, or a written list of fixes done and re-measured.

### Phase C: scale content and reuse

#### WP6: CUT. Environment reuse (was L). Continuity comes from `files:` + `setup_script` seeding; warm hits are under 500 ms. Original text kept below for reference only
Full design, safety rules and risk handling are in Appendix B; do not deviate from them. Steps:
1. Schema review (`opus`): `lab_environments` table, `lab_sessions.environment_id` nullable, `course_modules.lab_continues BOOLEAN NOT NULL DEFAULT false`. Additive migration with `.down.sql`.
2. `labs.Service.StartSession`: attach path (live environment for same user, image digest and profile → unpause, overlay `setup_script`, create session) and restore path (snapshot into a warm container); advisory lock on the environment; one active session per environment; fall through to today's path when `continues` is false.
3. Snapshot to object storage using `backend/internal/storage` (`minio.go`, `bundle.go`): workspace only, zstd, 200 MB cap, `lossy` flag and visible notice when over cap.
4. Idle jobs in `backend/internal/jobs/handlers/labs.go`: replace "kill after paused 120 min" with "snapshot then kill" for environments; new job `lab.purge_snapshots` (daily, 30 days after last use); metering through the existing `meter_usage` events.
5. Verify path: inject `DAY_START_EPOCH` from `lab_sessions.started_at` (server-side, never stored in the container); copy script in, run, remove in the same exec; fail verify if removal fails.
6. Canonical Markdown: add `continues` to the lab frontmatter; generator writes `lab_continues`; WP4 lint enforces the day-directory rule.
7. Tests: DB tests for attach/restore/dirty/concurrent-start/cross-user lookup/image-digest drift; harness `--chain` run for days 1–30.
- Done when: finishing day N and starting day N+1 in the browser attaches to the same container (confirmed by `container_id`), no visible reset, and a killed idle environment resumes with files restored; all risks in Appendix B have a passing test.

#### WP7: Docker block prerequisites (S, `haiku`)
- Days 21–30 and 86–92 need `lab-docker` (rootless DinD, elevated). Set `LABS_IMAGE_PROFILES` for `mindforge/lab-docker:27` → `nested-docker` on every environment that runs this course, add the image to the org allowlist (`RequiresOrgAllowlist`), and confirm sysbox vs rootless per `docs/labs.md` "Nested Docker labs".
- Capacity: nested sessions are about 30 per dedicated box. Set the org concurrent cap for these days accordingly and record it in `docs/100-days-devops-spikes.md`.
- Done when: day 21's lab starts on the target environment and `docker run` works inside it.

#### WP5b: Days 21–55 (L, `sonnet`, one block per session)
- Blocks: Docker (21–30, `lab-docker`), Kubernetes (31–45, `lab-k8s`, reuse `fast-kubernetes` as topic map and follow "Known Constraints When Authoring Lab Tasks" in `docs/content-pipeline.md`: control-plane state only, no exec/logs), CI/CD (46–55, `lab-ci` from S1, `lab-ci-docker` for days 51–52).
- Build `lab-ci` (and `lab-ci-docker`) images from S1 first, same registration steps as WP1.
- Every lab marks cluster-scoped work in `files:` and `solution_script` so the WP4 lint can see it; those labs are `fresh` automatically.
- Done when: each batch passes the same five commands as WP5; Kubernetes labs also pass `scripts/test-k8s-labs.py` semantics inside the generalised harness.

#### Gate G2: CUT with WP6 (days 1–30 ship `fresh`, which is today's behaviour)
Entry: G1 passed and WP6 steps 1–7 complete on a staging environment. Exit: days 1–30 chain test green, start latency and concurrency metrics at or better than G1, one week with zero leakage or leftover-script findings. Fail: ship days 1–30 with `continues: false` (everything still works, just without reuse).

### Phase D: advanced blocks and runtime

#### WP5c: Days 56–97 (L, `sonnet`, one block per session)
- Blocks: IaC (56–65, `lab-iac` from S4), Observability (66–75, `lab-obs` from S2), Cloud (76–85, `lab-cloud` from S3), DevSecOps (86–92, `lab-docker` plus baked scanners: trivy with offline DB, conftest/OPA, cosign local), Reliability (93–97, `lab-debug` style incident labs; reuse `production-debugging` mechanics).
- Same five-command loop per batch. Each new image goes through the WP1 registration steps.
- Done when: all batches pass; spikes' fallbacks documented in the affected days if used.

#### WP9: CUT. Multi-container labs (was L). D6 loopback SSH covers the Ansible days. Original text kept below for reference only
- Design: `lab_definitions.companions JSONB` (list of `{name, image, env, ports}`); companions start on the session's own network with DNS alias `name`, die with the session, count toward the org cap and metering; Docker runtime first, `docker-compose`-free (reuse `buildRunArgs`, `networkFor` in `backend/internal/labs/container.go`). Agent API (`labs/agent_proto.go`) gets a typed `StartCompanion` call; labs allowlist applies to every companion image.
- Use after delivery: rewrite days 63–65 and 9 to use real hosts as an optional "multi-host" variant; originals remain valid.
- Done when: an Ansible lab reaches two companion hosts by name and a session kill removes all containers and the network.

#### WP10: Capstone (M, `sonnet`, days 98–100)
- Three `fresh` labs per D7, each seeded by `files:` from the previous day's reference output. If WP6 snapshot export is complete, switch seeding to export/import of the student's own output (optional upgrade, not a blocker).
- Certificate: reuse `backend/internal/certificates`; issue when all required labs are complete (`certificate_threshold_percent` on the course).
- Done when: a tester completes days 98–100 end to end and receives the certificate.

### Phase E: launch (S, `haiku`/`sonnet`)

#### WP11: Launch readiness
- Ops: lab concurrency and cost alerts per `docs/ops-alerts.md`; dashboards for start latency, warm hits, active environments, snapshot bytes. Capacity numbers from `docs/labs-audit.md`; confirm the production host and runtime (the audit flags that `render.yaml` has no Docker daemon; labs only work on the lab host setup in `docker-compose.labhost.yml`).
- Docs: update `docs/labs.md`, `docs/courses.md` (enforce flags, `continues`), `docs/learning.md` (course and certificate behavior), `docs/content-pipeline.md` (new images and `continues`), `docs/infrastructure.md` (new env vars if any).
- Rollout: public beta with days 1–55, then release blocks as authored (D2 drip optional for a cohort start).
- Done when: the launch checklist below is all green.

## Launch checklist

- All 100 days pass `test-labs.py`.
- `coursegen generate` and `coursegen audit` exit 0; seed runs clean on a fresh database.
- Sequential unlock and schedule gate tests green; existing courses unchanged.
- Each new image: builds, registered in all three scripts, warm pool works, idle RAM within budget, egress rules (`scripts/labhost-egress.sh`) applied.
- Success metrics met in pilot (see above).
- No `TODO`/`FIXME` in new code; no stubs (project rule).
- Docs updated; CLAUDE.md docs table row kept.

---

## Curriculum (the 100 days)

Each day: concept primer, one lab of 3–5 chained tasks. Quiz only in Revision & Test sections. Image in brackets.

**Block 1: Linux (1–10) [`lab-linux`]**
1 Filesystem hierarchy and navigation · 2 Text tools: grep, sed, awk, sort, cut · 3 Users, groups, sudo · 4 Permissions, umask, setuid/setgid/sticky, ACLs · 5 Processes, signals, job control · 6 Services: unit files, `systemd-analyze verify`, supervision scripts · 7 Scheduling: cron and at · 8 Networking tools: `ip`, `ss`, `dig`, `curl`, `nc` · 9 SSH keys, config, agent, loopback sshd · 10 Bash scripting: variables, loops, exit codes, `set -euo pipefail`

**Block 2: Git (11–20) [`lab-linux`]**
11 Init, stage, commit, log · 12 Branches · 13 Merge vs rebase · 14 Conflict resolution · 15 Stash, reset, reflog recovery · 16 Tags, releases, semantic versioning · 17 Hooks (pre-commit, commit-msg) · 18 Branching strategies on a local bare remote · 19 Pull-request flow with patches and a bare remote · 20 Bisect and history surgery

**Block 3: Docker (21–30) [`lab-docker`]**
21 Run, exec, logs, inspect · 22 Dockerfile basics · 23 Multi-stage builds and layer cache · 24 Volumes and bind mounts · 25 Networks and DNS · 26 Compose · 27 Healthchecks and restart policies · 28 Local registry push/pull · 29 Hardening: non-root, capabilities, read-only root · 30 Troubleshooting broken containers

**Block 4: Kubernetes (31–45) [`lab-k8s`]**
31 Pods · 32 Deployments, rollouts, rollbacks · 33 Services · 34 ConfigMaps and Secrets · 35 Namespaces, quotas, limit ranges · 36 Jobs and CronJobs · 37 DaemonSets and StatefulSets · 38 PV and PVC · 39 RBAC objects · 40 Probes, requests/limits (object state only) · 41 Taints, tolerations, affinity · 42 Helm (local charts) · 43 Kustomize (`kubectl kustomize`) · 44 NetworkPolicy objects · 45 Troubleshooting broken manifests

**Block 5: CI/CD (46–55) [`lab-ci`, `lab-ci-docker` for 51–52]**
46 Pipeline anatomy · 47 Build and test stages · 48 Artifacts and caching · 49 Variables and secrets · 50 Matrix and parallel jobs · 51 Building images in CI · 52 Deploying to Kubernetes from a pipeline · 53 Blue/green · 54 Canary and rollback · 55 Debugging failing pipelines

**Block 6: IaC (56–65) [`lab-iac`]**
56 Terraform basics · 57 Variables, outputs, locals · 58 State · 59 Modules · 60 Workspaces and environments · 61 Backends and locking (local) · 62 Import and drift · 63 Ansible inventory and ad hoc · 64 Playbooks and handlers · 65 Roles and Vault

**Block 7: Observability (66–75) [`lab-obs`]**
66 Metrics concepts · 67 Prometheus scraping · 68 PromQL · 69 Alert rules · 70 Alertmanager routing · 71 Grafana dashboards as code · 72 Logs: grep, `journalctl`-style analysis, `jq` · 73 Structured logging · 74 Tracing basics with an OpenTelemetry collector · 75 SLI, SLO, error budgets

**Block 8: Cloud (76–85) [`lab-cloud`]**
76 IAM policies · 77 Object storage · 78 VPC, subnets, security groups · 79 Compute · 80 Load balancers · 81 DNS · 82 Queues and topics · 83 Serverless functions · 84 Cost and tagging · 85 Terraform against the mock cloud

**Block 9: DevSecOps (86–92) [`lab-docker` + baked tools]**
86 Image scanning · 87 Secrets management · 88 Dependency and SAST scanning · 89 Policy as code (OPA/conftest) · 90 Pod security contexts and admission (`lab-k8s`) · 91 Supply chain: signing with cosign locally · 92 Linux hardening and audit

**Block 10: Reliability and capstone (93–100)**
93 Incident triage · 94 Chaos: killing workloads · 95 Backup and restore (Postgres) · 96 Rollback and DR runbooks · 97 Capacity and load testing · 98 Capstone: build the pipeline · 99 Capstone: deploy and observe · 100 Capstone: incident and postmortem

Existing-content mapping (topic map only, per D11): days 1–10 ← `content/courses/linux`, 11–20 ← `content/courses/git`, 21–30 ← `content/courses/docker`, 31–45 ← `content/courses/fast-kubernetes`, 93–97 ← `content/courses/production-debugging`.

---

## Day authoring spec

Every day directory contains: one lesson (`notes`) with its nested lab and inline knowledge-check (no per-day quiz), in Canonical Markdown per `docs/content-pipeline.md`.

**Knowledge-check limit:** one `knowledge-check` block per day, at most 3 questions.

**Task placement rule:** one task sits directly after the concept it practices, via a `[[lab-task:N]]` marker under that `##` heading in the lesson. Never batch tasks in a "Hands-on practice" block at the end. A day with 3 concepts has its tasks spread across those 3 sections; a concept with no hands-on check gets no marker. Task order in `tasks:` follows lesson order, so chained state still flows.

**Lab rules**
- 3–5 tasks, each with a hidden `verification_script` that checks the state the student must create, never output the student can fake. Each task has `hint` levels 1–3, `hint_context`, and an `explanation`.
- Work happens in `/home/labuser/work/day-NN/`; Kubernetes uses `namespace day-NN`; Docker names are prefixed `dNN-`. Verification reads only its own day's paths/namespace/names plus `DAY_START_EPOCH` checks (newer than the day start).
- No verification may need internet. No verification relies on timing under 2 s.
- `setup_script` is idempotent and safe to run twice (reuse overlay).
- A lab that uses cluster-scoped Kubernetes objects, global Docker state, or node/system configuration is marked `fresh`.
- `estimated_minutes` is measured, not guessed: set from the pilot tester's time, then updated from analytics.

**Quiz rules (Revision & Test sections only, never per day):** 5–8 MCQ with one-sentence explanations, plus one scenario question graded by the existing assessment AI path (call once, cache; project AI rule). No question repeats a lab task.

**Definition of done for one day:** files parse (`coursegen generate`), audit exits 0, harness passes (fail-before, pass-after, idempotent, cheat probes, no script leak, chain), seeded, completed once by a human in the browser, and `estimated_minutes` set.

---

## Model tiering summary (per `CLAUDE.md`)

| Work | Model |
|---|---|
| WP2 access review | `opus` |
| WP1–WP5, WP5b, WP5c, WP10, spikes, new images | `sonnet` |
| WP7, WP11 env/config/docs, image registration edits | `haiku` |

## First actions (start here)

1. Create branch `100-days-devops`.
2. WP1 and WP2 are done. Next: WP4 (trimmed harness), then WP5 days 1–10, then 11–20, then gate G1. Spikes S1–S4 run just before their block.

---

# Appendices

## Appendix A: Verification results (2026-10-17)

Checked against the code on branch `ui-redesign-topbar`. Searches were `grep` over `backend/internal`, `frontend/app`, `frontend/lib`, `lab-images/` and `content/courses/`; absence results mean "not found by those searches", not a proof.

| Question | Result | Evidence |
|---|---|---|
| Does module `starts_at` gate access? | **No.** Stored, returned by the API, and read by calendar sync only. | `courses/repo.go` only inserts/selects it; `calendar/repo.go` reads it for the agenda; no handler or frontend page compares it with `now()` to block a lesson. |
| Is there a server-side "next section unlocks after the required lab" gate? | **Not found.** The doc describes it, but a lab completion only credits the module (`labs/service.go` `finalizeTaskPass`, "progress and unlocks"). The course page only locks by enrollment/free-preview (`courses/[slug]/page.tsx:235`). | No `prerequisite`/`sequential`/`previous section` logic in `courses/` or the frontend. |
| Do labs support more than one container per session? | **No.** `buildRunArgs` runs one `docker run` for one image; Kubernetes creates one Pod. There is a per-session network (`networkFor`) that a multi-container design can build on. | `labs/container.go:108-184`, `labs/runtime_kubernetes.go`; no compose/sidecar code. |
| Does `lab-linux` / `lab-terraform` exist? | **No.** Not in `lab-images/` (only `lab-debug`, `lab-docker`, `lab-k8s`, `lab-node-web`, `lab-python-web`, `shared`) and not referenced by any Dockerfile or script. `docs/labs.md` lists them as planned. | `ls lab-images`; `grep lab-linux`. |
| What image do the existing Linux/Git labs use? | `mindforge/lab-debug:1`, the heaviest image (openvscode, Postgres, Redis, Node, Python). | `environment:` in `content/courses/linux/*` and `content/courses/git/*` lab files. Whether it runs under the 2 CPU / 2 GB `debug-ide` profile depends on the deployment's `LABS_IMAGE_PROFILES`, which I did not check. |


## Appendix B: Environment reuse design (WITHDRAWN with WP6, reference only)

Goal: a student who finishes day N and opens day N+1 lands in the same running machine, with no wait and no visible reset. One environment per student per image, reused across days.

### What exists today (`docs/labs.md`, `docs/labs-audit.md`)

- One `lab_sessions` row per (user, lab), with its own container. The unique index `lab_sessions_one_active` is on `(user_id, lab_id)`.
- Warm pool keyed by **image**, claimed in under 500 ms. Lab-specific `setup_script` runs at claim time (late binding), so one container shape already serves many labs.
- Idle pause after 15 min (Docker only). Kubernetes runtime has no pause: idle sessions are killed.
- Paused 120 min means a `git diff` snapshot of student work, then kill. Only the diff survives, not the whole machine.
- Per-user distinct-lab cap and org concurrent cap are checked at session start.

### Honest gain

The warm pool already hides most cold-start time for light images. Reuse mostly pays off for:
1. Heavy images (`lab-k8s` ~20 s boot, `lab-docker`, `lab-debug`) when the pool is empty.
2. **State continuity**: DevOps days build on each other (day 4's repo, image or cluster is day 5's input). Fresh machines per day make this impossible.
3. Capacity: two live containers per student during a day-to-day switch go away.

### Design

Add a `lab_environments` concept above sessions:

```
lab_environments(id, user_id, org_id, image, profile, container_id, container_host,
                 status, last_used_at, workspace_snapshot_key, created_at)
UNIQUE active per (user_id, image, profile)
lab_sessions.environment_id → lab_environments.id
```

Session start, in order:
1. Student has a live (`running` or `paused`) environment for this lab's image and profile: **attach**. Unpause if needed, run this lab's `setup_script` as an overlay, create the session row. No container start.
2. No live environment but a stored workspace snapshot: claim a warm container, restore the snapshot into it, then overlay setup. Works across hosts and after a kill.
3. Neither: claim a warm container as today.
4. Pool empty: cold start as today.

The existing org concurrent cap and per-user caps are unchanged: they count environments, so the day-to-day switch never double-counts.

### Making reuse safe

- **Per-lab continuity flag** on the lab placement: `continues` (reuse, default for days within a block) or `fresh` (new environment, for capstone checkpoints and anything graded as clean-room).
- **Day-scoped workspace.** Each day's overlay writes under `/home/labuser/day-NN/` and its verification checks only its own paths. Leftovers from earlier days cannot make a later check pass or fail by accident. Cross-day dependencies are explicit: a day lists the earlier days it reads from.
- **Kubernetes:** one cluster per student; each day works in `namespace day-NN` (created by the overlay). Reuse saves the ~20 s control-plane boot. Cluster-scoped objects (CRDs, ClusterRoles, taints, extra kwok nodes) need a cleanup step in the overlay for `fresh` days.
- **Docker:** reuse the rootless daemon. Overlay prunes containers and networks it did not create for the day. Images stay cached (a real speedup on day 23+).
- **Reset button:** unchanged semantics, but it now resets the environment and rebuilds from the lab's overlay chain. `reset_count` applies per environment.
- **Isolation:** an environment is bound to one user. Never shared across users, orgs or profiles. Elevated profiles (`nested-docker`, `debug-ide`) follow the existing org allowlist rules.
- **Hidden scripts:** verification and solution scripts stay out of the container until verify time, as today. Reuse must not leave them behind. Verify copies in, runs, removes.

### Keeping it invisible

- **Idle policy:** pause after 15 min (Docker). Replace "kill after 120 min paused" with "snapshot workspace to object storage, then kill". Resume restores the snapshot into a warm container. The student sees a normal "resume".
- **Kubernetes idle:** no pause primitive. Snapshot the student's applied manifests and workspace directory, kill, and replay on resume. State that is lost (objects created by controllers, runtime-only state) must not be required by a later day, or the day marks itself `fresh`. Etcd snapshot/restore is an upgrade path if replay is not enough.
- **Predictive handoff:** when the student passes the last required task of day N, ask the warm pool for the next day's image if it differs (the planner already has a `scheduled_starts` signal). Same image: nothing to do, the environment is already live.
- **Heartbeat to Redis** instead of Postgres (already recommended in `labs-audit.md` §5), since long-lived environments raise heartbeat volume.

### Risk handling (all mandatory for WP6)

Each risk has a mechanism, not a note. Anything that cannot be enforced in code is dropped from the design.

**1. Earlier-day state pre-satisfies a later check (cheating or false pass)**
- The backend records `started_at` for the day's session and injects it into the verify run as `DAY_START_EPOCH`. The value never lives in the container, so the student cannot edit it (setup runs as `labuser`, so any in-container marker is writable).
- Verification scripts must prove the work happened after the day started: files newer than `DAY_START_EPOCH` (`find -newermt @$DAY_START_EPOCH`), git commits after it, Kubernetes objects with `creationTimestamp` after it, containers with `.Created` after it.
- Day-scoped paths (`/home/labuser/day-NN/`) and `namespace day-NN` stay as the first line of defence.
- `coursegen audit` gets a lint: a `continues` lab whose verification references neither its day directory, its namespace, nor `DAY_START_EPOCH` fails the audit.
- The chain test in this phase is a hard CI gate for every `continues` lab.
- Graded days (capstone, any assessed lab) are `fresh`: new environment, no reuse.

**2. Snapshot size, cost and retention**
- Snapshot is the workspace only (`/home/labuser`), `tar | zstd`, never the container filesystem.
- Default exclude list: `node_modules`, `.cache`, `.terraform/providers`, `__pycache__`, `.git/lfs`, `*.iso`, `*.tar`. A lab may extend it in its definition.
- Hard cap 200 MB compressed. Over the cap: skip the snapshot, set the environment to `lossy`, and show the student a visible notice on resume ("Your files from this machine were too large to keep; day-NN files are restored from the lab starter"). Never drop data silently.
- One snapshot per environment, overwritten in place (no history).
- New job `lab.purge_snapshots` (daily): delete snapshots 30 days after `last_used_at`, and the environment row with them. Metered through the existing `meter_usage` events so cost is visible per org.

**3. Image drift (stored environment on `1.31`, lab now requires `1.32`)**
- `lab_environments` stores the image digest. Attach compares it with the digest the lab resolves to now.
- Mismatch: claim a warm container on the new digest, restore the workspace snapshot, run the overlay. The old container is killed. Student files survive, tool versions update, and the day's `setup_script` runs against the image it was written for.

**4. Kubernetes cleanup for `fresh` days**
- Reuse only the cluster for namespaced work. Labs that touch cluster-scoped objects (CRDs, ClusterRole/Binding, PV, StorageClass, node taints/labels, extra kwok nodes, PSA on `kube-system`) are marked `fresh` automatically.
- Detection is an audit lint over `solution_script`, `files:` and `setup_script`, matching those kinds against `kubectl api-resources --namespaced=false`. Authors cannot forget the flag; a missing `fresh` fails the audit.
- Kubernetes pool boots are the cost being avoided, but the warm pool already hides most of that. So Kubernetes reuse is limited to days inside one block that share a cluster; every other Kubernetes lab claims a warm cluster as today.
- First release covers days 1–30 (Linux, Git, Docker). Kubernetes reuse ships only after measuring the pool-miss rate on `lab-k8s`.

**5. Session-model change breaks existing labs**
- Additive migration: `lab_sessions.environment_id` nullable, new `lab_environments` table. No existing row changes.
- `continues` defaults to false at placement level, so every existing lab behaves exactly as before. New 100-days labs opt in through data, not a code flag.
- Resume, expire, cleanup and reset jobs get the environment-aware path and the old path tested side by side. Schema review by `opus` before the migration lands.

**6. Failure in the middle of an attach**
- The overlay is idempotent and runs under a timeout. A failed overlay marks the session `failed` and the environment `dirty`.
- A `dirty` environment is never attached again. The next start restores the snapshot into a fresh warm container.

**7. Concurrent starts and cross-user leakage**
- One active session per environment. Starting another lab in the same environment ends the previous session (completed tasks keep their score), under `pg_advisory_xact_lock(environment_id)`, so two tabs cannot both attach.
- Environment lookup is always by authenticated `user_id`, with `UNIQUE (user_id, image_digest, profile)` over live rows. There is no code path that selects an environment by id from client input.
- Elevated profiles (`nested-docker`, `debug-ide`) are keyed by profile, so a standard lab can never land in an elevated environment or the reverse.

**8. Hidden scripts left in a reused container**
- Verify copies the script in, runs it, removes it in the same exec, and fails the verify (not the student) if removal fails.
- Chain test greps the environment for `verification_script`/`solution_script` content after each day.

### Extra test required: chain test

`test-labs.py` gains a chain mode: run days in order inside one container (each day's setup, solution, verify), then confirm that every later day's verification still **fails before its own solution** even with all earlier solutions applied. This catches cross-day pre-satisfaction.

---

