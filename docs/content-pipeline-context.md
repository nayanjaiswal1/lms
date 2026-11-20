# Content pipeline — session context (read this, then start Phase 1)

When the user says "start": read this file and `docs/content-pipeline-plan.md`, then begin Phase 1. Follow project rules (CLAUDE.md), invoke `ai-bug-guard` before coding, track phases with TaskCreate/TaskUpdate, user prefers short simple Hinglish explanations and free-text over AskUserQuestion.

## Why this exists

User (Nayan) finds the current course/lab authoring + CI flow too complicated. Wants a from-scratch design: readable content repo, verified immutable bundles, tenants import by ID or zip, content updates never break existing sessions/progress. Plan: `docs/content-pipeline-plan.md` (target flow, identity rules, safety rules, invariants, top 10 tests, 4 phases).

## How it works today (summary)

- Content: readable bundle folders `content/bundles/<slug>` (legacy markdown pipeline deleted; tag `pre-content-cutover`) → `mf build` → `mf verify` → `mf publish --all --bootstrap` (`scripts/content-publish.sh`, called by `scripts/db-seed-courses.sh`): the only way first-party content reaches a database. Ids = UUIDv5 from `id_key` (`backend/internal/contentpipeline/canonical/ids.go`, suffixes `course|section|module|lab|task:|version|assessment|question:|qversion:|aq:`, `LabRecipeID`).
- Labs: 6 types (terminal, code, playground, guided, sandbox, debug). One Docker container / k8s Pod per session, ttyd terminal, `labproxy` WS relay (5-min JWT in `Sec-WebSocket-Protocol`), warm pool, idle/expiry reapers, limits 1 CPU/512MB/pids 512/cap-drop ALL, Piston for code labs. Sessions pinned via `lab_sessions.task_version_id` → `lab_task_versions`/`lab_task_version_items`.
- Debug labs: platform recipes + graders + fix/cheat overlays; CI verifies (`coursegen blocks verify`: fix passes, cheat fails), cache key `<recipe_hash>-<runtime_id>`, runtime id at `/opt/mindforge/RUNTIME_ID` in `mindforge/lab-debug:1`.
- CI (Jenkinsfile): stages `Lab artifacts` / `Bundle verify` / `Lab images` → `Check labs` (gate before Deploy) → `Publish content` → `Import labs`. Scripts: `scripts/ci-bundle-verify.sh`, `content-publish.sh`, `ci-lab-artifacts.sh`, `import-lab-artifacts.sh` (streams labset tar via `kubectl exec` into backend pod, `coursegen blocks import --expect-runtime-id`, `publish-labset`), `push-lab-images.sh`, `lib-lab-images.sh`, `lab-verify-local.sh`. GitHub Actions only has `lab-blocks` (block versions immutable).
- Migrations: `backend/db/migrate.go`, sorted filenames, tracked by full name, duplicate numeric prefixes OK.

## Verified findings (done)

- Module ids already stable (UUIDv5 from `id_key`) → reuse `canonical.ID` in new pipeline.
- Certificates keyed `(user_id, course_id)`; `ON CONFLICT DO NOTHING`; threshold in `courses.certificate_threshold_percent`.
- Completion % = completed/total over `course_modules WHERE deleted_at IS NULL` (`courses/repo.go` `GetCourseProgress`, ~line 1296); certificate needs `completed == total` (`certificates/service.go` ~line 110). Adding a module can un-complete a learner → decision: never revoke issued certs; completion uses the enrolled (pinned) version.
- `lab_ai_interactions.prompt`: not returned by any endpoint (no list function; only cache lookup/insert/purge/counts). Keep internal.

## Decisions already made

- Private content repo, readable folders (one folder per course/lab; plain setup/solution/grader files + small `lab.yaml`), not frontmatter markdown.
- `mf build` → content-addressed bundle + `manifest.json` (digests). Immutable by digest.
- Verify: solve passes, untouched + cheat fail, 3 seeds, frozen clock, network off. First-party in CI; tenant zips in platform sandbox queue (per-tenant caps).
- Org pins `slug → digest` or "track latest"; sessions/enrollments pin digest. Yank mechanism. GC only with mark/grace/sweep.
- `stable_key` = today's `id_key`; renames via `aliases`; soft-delete only; ingest additive (never cascade-delete progress).
- `courses.source` flag (`legacy|bundle`) so old pipeline coexists.
- Two runtimes (`container`, `piston`); images ~14 → ~5, digests in manifest.
- Grader/solution never in API (allowlist serializer); scripts piped over stdin; zip limits (size, count, no symlink/traversal).

## Phases

1. Foundation: `content_releases` + digest columns, `courses.source`, stable ids + aliases (START HERE).
2. Build + verify (`mf build`, manifest, solve/untouched/cheat verify).
3. Tenant import (zip/ID), pins, yank, track-latest.
4. Move first-party content to bundles (done); retire coursegen markdown (done); `import-lab-artifacts.sh` stays for platform recipe labs; consolidate images (M10, pending).

## Repo/process reminders

- After a confirmed fix/refactor append entry to `C:\Users\jaisw\bugfix-log.md`.

## Update: full migration plan added

`docs/content-pipeline-plan.md` now has "Migration of existing content (end to end)": M0–M10, rollback, decisions (lab-images + lab-blocks stay in platform repo; translations move with course; `enrollments.release_id`; verify in `mf-verify` namespace on same k3s box; new private repo `mindforge-content`). Open questions are closed; M0-M9 are done (see checklist).

## Execution mode (what is still true)

Work on a feature branch off `master`; push often, never `git stash`, no Claude attribution, merge only when CI is green, never merge the release PR. Dev DB only; never touch prod; never source `backend/.env`. Slice work small (one milestone step per change), run `ai-bug-guard`, and verify (`go vet`, `go test`, `mf build`/`mf drift`) before committing. For M10: per image, rerun verify, and never change an image and content in the same PR.

## Progress checklist (tick as done, commit the file)

- [x] M0 baseline ids + dev DB snapshot
- [x] M1 migration 037 + down + tests
- [x] M2 converter `mf import-legacy`
- [x] M3 `mf build` + parity gate
- [x] M4 verify service
- [x] M5 ingest endpoint + dual read path + allowlist serializer
- [x] M6 pilot `git` course
- [x] M7 backfill all 11 courses (order in plan)
- [x] M8 parallel run + drift check
- [x] M9 cutover + cleanup (done on `feat/content-cutover`: markdown/fixture pipeline retired, docs and skills re-pointed; see plan "M9 as implemented")
- [ ] M10 image consolidation (pending)

Stop and ask the user only at any prod-touching step or a plan decision that turns out wrong.
