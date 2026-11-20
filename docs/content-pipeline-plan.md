# Content pipeline plan (courses + labs)

Goal: one simple path from author → verified bundle → tenant, where a content update never breaks existing sessions or progress.

## Verified facts about today's code

| Question | Finding |
|---|---|
| Module / entity ids | Already UUIDv5 from `id_key` (`backend/internal/contentpipeline/canonical/ids.go`). New pipeline MUST reuse `canonical.ID` so progress survives re-import. |
| Duplicate migration numbers | Safe. Runner (`backend/db/migrate.go`) sorts by full filename and tracks full name in `schema_migrations`. |
| Certificates | Keyed `(user_id, course_id)`, `ON CONFLICT DO NOTHING`. Not tied to a content version. |
| Completion % | `GetCourseProgress` = completed / total over `course_modules` with `deleted_at IS NULL`. Adding modules lowers %, removing shrinks total. Certificate issue needs `completed == total`. A content update that adds a module can therefore make an already-complete learner incomplete. Decision: certificates once issued are never revoked; completion for NEW eligibility is computed against the version the learner enrolled on (pin). |
| `lab_ai_interactions.prompt` | Struct field is JSON-tagged but there is no list/read endpoint; only cache lookup by key + insert + retention purge + hint counts. Not exposed today. Rule: keep it that way; never add an endpoint returning `prompt`. |

## Target flow

1. Author edits a readable folder in the content repo (one folder per course, one per lab; plain files for setup, solution, grader, README; one small `lab.yaml`).
2. `mf build` produces a content-addressed bundle + `manifest.json` (digests of every file).
3. Verify: solve passes, untouched fails, cheat fails, 3 seeds, frozen clock, network off. First-party content verified in CI; tenant zips verified by the platform in a sandbox queue.
4. Publish: bundle stored by digest (immutable). A new `content_releases` row points slug → digest.
5. Org pins `slug → digest` or "track latest". Sessions and enrollments pin the digest they started on.
6. Old digest stays until nothing pins it (mark / grace / sweep GC).

## Identity rules

- `stable_key` per course/module/lab/task = today's `id_key`. IDs derived with `canonical.ID`. Never change a key.
- Rename = new key + `aliases: [old_key]` in the manifest so progress rows follow.
- Delete = soft delete only (`deleted_at`). No cascade deletes from ingest.

## Safety rules

- Ingest is additive: upsert by id, never `DELETE` rows that hold progress/sessions.
- Yank: a release can be marked yanked; new sessions refuse it, running ones finish.
- GC: blob deleted only if unpinned for grace period AND second sweep confirms.
- Graders/solutions never returned by API (allowlist serializer); hint context built from task text only; `lab_ai_interactions.prompt` stays internal.
- Zip upload: size cap, file-count cap, no symlinks, no path traversal, no absolute paths, content-type sniff, scripts piped over stdin and run only in the sandbox runtime.
- Quiz answers never leave the server before submit.
- Digest lookups are tenant-scoped (no probing other tenants' digests).
- Verify queue: per-tenant concurrency cap + timeout so one tenant can't starve it.
- Image digest pinned in manifest (no `:latest`) to avoid drift.

## Invariants

1. A session's content never changes after start.
2. Progress row ids are stable across releases.
3. Ingest never deletes user-owned rows.
4. Published digest bytes are immutable.
5. Every published lab passed verify on its exact digest.
6. Certificates are never revoked by content change.
7. Tenant A cannot read or reference tenant B's private digest.
8. A yanked release never starts a new session.

## Top 10 tests (only logic that can break)

1. Re-import same bundle twice: zero row changes.
2. Re-import with renamed key + alias: progress follows.
3. Re-import with a module removed: soft-deleted, progress kept.
4. Running session keeps old digest after new release.
5. New session after release uses new digest (track-latest org) / old (pinned org).
6. Certificate stays after module added.
7. Yanked release rejected for new session, running session unaffected.
8. GC does not delete a blob pinned by an in-flight session (race test).
9. Zip with `../` / symlink / oversize rejected.
10. API response for lab never contains grader/solution fields.

## Image consolidation

~14 lab images → ~5. Two runtimes only: `container` and `piston`. Image digests recorded in manifest.

## Migration phases

Track with TaskCreate/TaskUpdate when implementation starts.

1. **Foundation**: `content_releases` + digest columns, `courses.source` flag (`legacy|bundle`) so the old pipeline keeps working. Stable ids + aliases from day one.
2. **Build + verify**: `mf build`, manifest, platform/CI verify with solve/untouched/cheat.
3. **Tenant import**: zip/ID import, pins, yank, track-latest.
4. **Move first-party content** to the readable repo, retire `coursegen` markdown + `import-lab-artifacts.sh` path, consolidate images.

## Open questions

- Exact enrollment-version pin for completion % (decision above needs a column on enrollments).
- Where the platform verify sandbox runs (same k3s box vs separate node).

---

# Migration of existing content (end to end)

Scope today: 11 courses under `content/courses/` (863 `.md` files), `content/lab-blocks`, `content/translations`, 14 `lab-images/*`, and `coursegen` + 3 CI scripts.

## Decisions (closing the open questions)

| Question | Decision | Why |
|---|---|---|
| Where do `lab-images/*` live? | Stay in the platform repo. Manifest references image by digest. | Images are runtime infra, released with the platform, not with content. |
| Where do `lab-blocks` live? | Stay in the platform repo (platform-owned recipes/graders). Content references `key@version`. | Block versions are already immutable and linted by `lab-blocks` CI job. |
| `translations`? | Move with the course into `<course>/i18n/<lang>/`. | Same lifecycle as the course. |
| Enrollment pin | Add `enrollments.release_id` (nullable = legacy). Completion % uses the pinned release's module set. | Fixes the "added module un-completes learner" case. |
| Verify sandbox | Same k3s box, separate namespace `mf-verify`, ResourceQuota + per-tenant concurrency 1, 10-min timeout. | No new infra; move to its own node only if queue wait > 5 min. |
| New repo | `mindforge-content` (private), 2 GitHub accounts as per existing rule. CI = GitHub Actions: build, verify, publish. | Keeps content changes out of platform Jenkins. |

## Steps in order (each step is shippable and reversible)

**M0 — Freeze baseline (before touching anything)**
- Run `coursegen generate` on master; save every generated id (course/section/module/lab/task/question/version) to `baseline-ids.json`. This is the parity oracle.
- Snapshot dev DB (`mindforge_dev`, `mf-reset-dev` rules). Never run against prod.

**M1 — DB foundation (migration `037_content_releases.sql`)**
- `content_releases(id, course_id, digest, manifest jsonb, status[draft|verified|yanked], created_at)`, unique `(course_id, digest)`.
- `content_blobs(digest pk, size, storage_key, created_at, last_pinned_at)` — blobs in existing MinIO/S3.
- `org_course_pins(org_id, course_id, release_id | NULL = track latest)`.
- `courses.source text NOT NULL DEFAULT 'legacy'`, `lab_sessions.release_id`, `enrollments.release_id` (all nullable; NULL = legacy path).
- Down migration included. All queries tenant-scoped (rule).
- Test: legacy course still renders/runs with every new column NULL.

**M2 — Converter `mf import-legacy` (one-time, reads `content/courses/**.md`)**
- Output per course: `course.yaml`, `modules/NN-slug/{lesson.md, quiz.yaml}`, `labs/<slug>/{lab.yaml, setup.sh, solution/, grader/, README.md}`, `i18n/`.
- Every entity keeps its original `id_key` as `stable_key` in yaml (never regenerated).
- Frontmatter-only fields move to `lab.yaml`; inline `setup_script`/`files:` become real files.
- Converter is idempotent and lossless-checked: re-render markdown from the new folder and diff against the source.

**M3 — Builder `mf build` + parity gate**
- Produces bundle + `manifest.json` using `canonical.ID` (same function as today).
- Parity test (CI, blocking): for every course, ids from `mf build` == `baseline-ids.json`, and per-row content hash equals what `coursegen generate` seeded. Any diff = migration stops.
- Runs for all 11 courses before any DB write.

**M4 — Verify service**
- Reuse `coursegen blocks verify` logic as a library: solve passes, untouched fails, cheat fails, 3 seeds, frozen clock, network off.
- Cache key = bundle digest + runtime id (same idea as today's `<recipe_hash>-<runtime_id>`).
- First-party: runs in content-repo CI. Tenant zips: queued in `mf-verify` namespace.

**M5 — Ingest + serve (dual path)**
- New endpoint `POST /api/v1/orgs/{org}/content/imports` (zip or release id) → validate → store blobs → verify → create `content_releases` row. Permission code `content.import` (rule 9).
- Ingest is additive upsert by id; nothing is deleted; removed modules get `deleted_at`.
- Read path: `if course.source='bundle'` serve from pinned release; else legacy tables. One switch in one place (rule 1).
- Hint/grader responses go through the allowlist serializer; test that no grader/solution field is ever returned.

**M6 — Pilot one course**
- Migrate `git` (smallest, low risk) with `source='bundle'` on dev. Existing sessions/progress on that course must be untouched: assert row counts and `module_progress` ids before/after.
- Run top-10 tests from the plan against it.

**M7 — Existing DB rows**
- For each migrated course: create release #1 from the converted content, set `courses.source='bundle'`, backfill `enrollments.release_id` = release #1, `lab_sessions.release_id` = release #1 (running sessions keep their existing `task_version_id`; new sessions use the release).
- Backfill is one transaction per course (rule 6), idempotent, with a pre/post count check; abort on any mismatch.
- Order: git → docker → linux → sql-mastery → advanced-python-interview → java-mastery → engineering-playbook → production-debugging → interview-prep-45 → fast-kubernetes → 100-days-of-devops (largest/labs-heaviest last).

**M8 — Parallel run (≥ 1 release cycle)**
- Both pipelines active: legacy courses seed via Jenkins, bundle courses via content repo. Jenkins `Seed content` skips `source='bundle'` courses (so it cannot overwrite them).
- Nightly drift check: for bundle courses, legacy-generated ids must equal bundle ids; alert on mismatch.

**M9 — Cutover + cleanup**
- When all 11 courses are `bundle` and a week is clean: delete `content/courses/**.md`, `coursegen generate`/seed code, `scripts/import-lab-artifacts.sh`, `ci-lab-artifacts.sh`, Jenkins stages `Lab artifacts`/`Check labs`/`Seed content`/`Import labs` (replace with one stage "Platform images"). Remove dead code/imports per global rule.
- Update `docs/README.md`, `create-course` skill, project CLAUDE.md.

**M9 as implemented (slice M9a; deviates from the list above)**
- First-party content reaches a database only as bundles. `mf publish --bootstrap` creates a course that does not exist at all (empty database) as release #1 through the normal additive activation (platform org, platform author from `platform-author.sql`/`dev_seed.sql`, in-place lab versions like a backfilled course), under the same attestation rules and `--yes` guard; a legacy-existing course still needs `mf backfill`.
- `scripts/db-seed-courses.sh` keeps the non-course fixtures (platform author on k8s, `lab-blocks.generated.sql`, roadmaps, learning-plan templates, course-post-seed, path_icons) and replaces the `*.generated.sql` loop by `scripts/content-publish.sh` (`mf publish --all --bootstrap` inside the dev backend container or the backend pod). Jenkins `Seed content` became `Publish content`: it unstashes the `Bundle verify` results (`scripts/ci-bundle-verify.sh`, `mf verify --out` per bundle on the same agent as `Lab artifacts`) and publishes with `--blocks-verified` after `Check labs` passed.
- Deviation: stages `Lab artifacts`, `Lab images`, `Check labs`, `Import labs` and `import-lab-artifacts.sh`/`ci-lab-artifacts.sh` are KEPT. Platform recipes (lab-blocks, debug labs) stay platform-owned (see Decisions), and the bundle verifier skips recipe and code labs, so removing them would drop debug-lab verification. Nothing replaces them with "Platform images" yet.
- Left for M9b: delete `content/courses/**.md`, `coursegen generate`/seed code and the `*.generated.sql` course fixtures (`lab-blocks.generated.sql` stays), update the `create-course` skill, `docs/content-pipeline.md` and project CLAUDE.md.

**M10 — Image consolidation (independent, after M9)**
- 14 → ~5 images; each manifest carries digest. Do per-image with verify rerun; never change an image and content in the same PR.

## Rollback

- M1–M5: additive; rollback = down migration / flag off. No data touched.
- M6–M7: per course, flip `courses.source` back to `legacy`; legacy rows were never deleted so it works immediately. Keep legacy rows for the whole parallel run.
- M9 is the only irreversible step; it needs a clean M8 week and a git tag `pre-content-cutover`.

## Extra breaking cases covered

- Migration number clash: use next free number at merge time; runner is safe either way (verified).
- Converter changes an `id_key` by accident → parity gate fails (M3).
- Jenkins seeding overwrites a bundle course → skip rule in M8.
- Tenant forks (copies) a first-party course: new `stable_key` namespace per tenant copy; ids derived from `(org, key)` so no collision.
- Two imports of same zip racing: unique `(course_id, digest)` + `ON CONFLICT DO NOTHING`.
- Blob GC during pilot: GC disabled until M9 (no unpinned-blob deletion before then).
- Translations missing for a module: fall back to default language, never a 500.

## Per-phase mapping

Plan phases 1–4 = M1 (1), M2–M4 (2), M5 (3), M6–M10 (4).
