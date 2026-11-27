# Content Pipeline

Single current-state doc. First-party and tenant course content is authored as readable **bundle folders**, built into immutable digest-addressed bundles by `mf`, and served as **releases**. Planning history: issue #431. The legacy markdown pipeline (`coursegen generate`, `content/courses/**.md`, `*.generated.sql` course fixtures) is deleted; git tag `pre-content-cutover` has it.

## Architecture

```
content/bundles/<slug>/            readable folder (authoring source of truth)
   │  mf build            validate, render through the generator, write <slug>.bundle.tgz + manifest.json (digest)
   ▼
bundle (immutable, by digest)
   │  mf verify           run labs in sandboxes -> result JSON for that exact digest
   ▼
mf publish                first party: next release, activated in one transaction (needs passing verify result)
POST /api/orgs/{id}/content/imports   tenants: upload the .tgz -> draft release -> verify -> verified (pinned or track-latest)
   ▼
PostgreSQL rows (ids = UUIDv5 of stable_key) + blob storage
```

| Package | Owns |
|---|---|
| `backend/internal/contentpipeline/bundle` | Folder format and lossless folder <-> canonical conversion (format doc: `bundle.go` package comment) |
| `.../canonical` | Canonical model, validation, deterministic ids (`canonical.ID`) |
| `.../generator` | Renders canonical docs to idempotent SQL (schema-specific, content-agnostic) |
| `.../release`, `.../verify`, `.../drift`, `.../baseline` | Release build, lab verification, drift checks, baseline ids |
| `backend/internal/contentrelease` | Release lifecycle, publish/activate, tenant import API, verify jobs, pins, yank |
| `backend/cmd/mf` | The CLI below |
| `backend/cmd/coursegen` | Platform lab-block tooling only (`blocks sync|verify|import|publish-labset`) |

## Folders

```
content/bundles/<slug>/    course.yaml, modules/, labs/, i18n/   (format: create-course skill / bundle.go)
content/lab-blocks/        platform-owned lab blocks (versions immutable); recipes in bundles reference key@version
lab-images/                lab runtime images, released with the platform, not with content
content/baseline-ids.json  row-id baseline for the offline drift check
```

Authoring details: `.claude/skills/create-course/SKILL.md`.

## Identity

Every entity has a `stable_key` (formerly `id_key`); ids derive from it (`canonical/ids.go`, suffixes `course|section|module|lab|task:|version|assessment|question:|qversion:|aq:`). Never change a published key; rename via `aliases` in `course.yaml`. Removals soft-delete; ingest is additive and never deletes rows holding progress.

## `mf` commands

Run from `backend/` (`go run ./cmd/mf ...`, or `/app/mf` in the backend image). `mf` with no args prints usage.

| Command | Purpose |
|---|---|
| `mf build --in COURSE_DIR --out DIR` | Validate, write `<course>.bundle.tgz` + `<course>.manifest.json`, print digest |
| `mf verify --in BUNDLE.tgz\|COURSE_DIR [--runtime docker] [--out RESULT.json] [--cache DIR --checker-id ID] [--image-ids FILE]` | Container labs, 3 seeds: solution passes, untouched starter and empty sandbox fail. Recipe and code labs skipped. Needs Docker + lab images |
| `mf images --bundles DIR` | List the lab images the bundles name (what CI builds) |
| `mf publish --bundles DIR (--course SLUG\|--all) [--verify-result FILE\|DIR] [--blocks-verified] [--served-images FILE] [--bootstrap] [--dry-run] --yes` | Release edited bundles of backfilled first-party courses; same digest as active = no-op; `--bootstrap` also creates a course absent from the DB (release #1) |
| `mf backfill --bundles DIR (--course SLUG\|--all) [--dry-run]` / `mf backfill --unbackfill SLUG` | Move a legacy first-party course onto release #1 of its bundle (or undo); needs `DATABASE_URL`, `MINIO_*` |
| `mf drift --bundles DIR --baseline FILE` | Offline: bundles vs baseline row ids and hashes |
| `mf drift --db` | Read-only: live rows of every `source='bundle'` course vs its active release |

## Release lifecycle

`draft -> verified`, or `draft|verified -> yanked`.

- **draft**: imported/built, not served.
- **verified**: a passing verify result exists for the release's exact digest; it can be served. First party: result from `mf verify --out` (for `--all`, a dir of `<slug>.json`). Tenant: result from the platform verifier (`POST /api/orgs/{id}/content/releases/{releaseID}/verify`, then poll) under tenant rules: no skipped labs, no recipe labs, every lab gradable.
- **yanked**: never served or activated again; new sessions and enrollments refuse it, running sessions and existing enrollments keep their rows. Yanking the active release re-activates the latest other verified one, or unpublishes the course if none.

Tenant API (`/api/orgs/{id}/content`, permissions `content.import` / `content.read`): `POST /imports` (multipart `.tgz`, 16 MiB cap, rate and concurrency limited; re-uploading a held bundle returns the existing release), `POST /releases/{releaseID}/verify`, `POST /releases/{releaseID}/yank`, `PUT /courses/{courseID}/pin` (a verified release, or null = track latest), release list.

## Pins

An org serves one release per course: pinned digest or track-latest. Enrollments and lab sessions pin the release/task version they started on (`enrollments.release_id`, `lab_sessions.task_version_id`); a session's content never changes after start, completion % uses the enrolled release, certificates are never revoked by content changes.

## Backfill and rollback

Legacy-seeded first-party courses are moved onto release #1 by `mf backfill` (one transaction per course, post-check that DB equals bundle; `--unbackfill` reverses). A course absent from the DB is created by `mf publish --bootstrap`. Rollback of a bad release: publish the previous bundle (or yank the release). The deleted markdown pipeline is only recoverable from git tag `pre-content-cutover`.

## Safety rules

- Fail closed: `mf publish` refuses a bundle without a passing verify result for its exact digest (unless that digest is already active); recipe/code labs need `--blocks-verified`, set only after `coursegen blocks verify` passed. `--yes` is required to write.
- Published digest bytes are immutable; tenant digest lookups are tenant-scoped.
- Graders and solutions never reach any API or student payload; quiz answers never leave the server before submit.
- Zip/tgz import: size cap, file-count cap, no symlinks, no traversal or absolute paths, unknown files rejected; scripts run only in sandboxes.
- Lab images are referenced by tag: the manifest pins no digest (`unpinned_images`). Instead `mf verify` starts sandboxes by image id and records the ids, and `mf publish --served-images` (CI always passes it) refuses a result that ran on another image than the one the lab registry serves. Never change an image and content in the same PR.

## Local and CI

- Local: `make seed-courses` -> `scripts/db-seed-courses.sh` seeds non-course fixtures (platform author, `lab-blocks.generated.sql`, roadmaps, plan templates, icons) then `scripts/content-publish.sh` (`mf publish --all --bootstrap` in the dev backend after `scripts/ci-bundle-verify.sh`).
- Jenkins (`Jenkinsfile`): `Lab artifacts` and `Bundle verify` (parallel) -> `Lab images` -> `Check labs` (gate before Deploy) -> `Deploy` -> `Publish content` (`mf publish --all --bootstrap --blocks-verified --served-images`) -> `Import labs` (platform recipe labsets, `scripts/import-lab-artifacts.sh`) -> post-deploy `Content drift` (`mf drift --db`). A polled build runs `Lab artifacts` when `scripts/ci-changed.sh` reports `labs=true` and `Bundle verify` when it reports `bundles=true` (narrower: content, lab images, the verifier's code, `go.mod`/`go.sum`, its scripts; also whenever the verified-images record is missing or not for the current `lab-images/` tree); a manual build runs both. Otherwise `Check labs` assembles from the verify cache and `Publish content` accepts only bundles the database already serves. The offline bundle-vs-baseline drift check runs inside `go test ./...`. GitHub Actions runs those Go tests (for `backend/` and `content/` changes), the `lab-blocks` check and the CI-script tests; it never runs labs.
- **Verified images are the pushed images.** `scripts/ci-bundle-verify.sh` builds every image `mf images --bundles content/bundles` lists, verifies on those ids and, only if every bundle passed, writes them to `VERIFIED_IMAGES_FILE` (Jenkins: `$JENKINS_HOME/mindforge-verified-lab-images`, headed by the `lab-images/` git tree). `Lab images` (`scripts/push-lab-images.sh`) pushes those ids, never rebuilds a listed image, and fails unless the registry then serves exactly them. If it reports a missing id (local Docker was pruned and the registry lost the image), run a manual build.
- **Lab verify cache** (`mf verify --cache`, default `~/.cache/mindforge-bundle-verify`): one entry per passed lab, keyed by lab spec + seeds, runtime class (`runc`, `sysbox-runc`, `rootless-dind`), that lab's own image id and the checker id, so rebuilding one image re-runs only its labs. The checker id (`scripts/checker-id.sh`) hashes the verifier's source closure and `go.sum`: no version to bump, and any change there (including a dependency bump) re-verifies every lab and recipe once. Progress lines show `PASS HIT` or `PASS RUN <duration> (<what changed>)`. `backend/cmd/mf/migrate.go` carried the passes recorded under the old keys over to the first checker id (it is a no-op for every other id); delete it once the CI host has run it.
- Platform recipe/debug labs: `docs/debug-labs.md` (blocks, `coursegen blocks ...`, labset import).

## Known Constraints When Authoring Lab Tasks

**Read this before writing a new `verification_script`.** The `mindforge/lab-k8s:1.31` sandbox (`lab-images/lab-k8s/`) runs a real control plane (etcd, kube-apiserver, kube-controller-manager, kube-scheduler) with `kwok` standing in for the kubelet — real object reconciliation, fake container processes. Consequences:

1. **No real container process exists.** `kubectl exec`, `kubectl logs` and `kubectl port-forward` fail (`no preferred addresses found`), probes never run, and image names are never pulled (a typo'd image still goes `Running`). Verification scripts check control-plane state (`kubectl get ... -o jsonpath=...` + `test`/`grep`), never runtime output. Lesson text tells students to try exec/logs on minikube/kind instead.

2. **`kube-controller-manager` runs an explicit `--controllers` allowlist** (`lab-images/lab-k8s/entrypoint.sh`). It now includes every controller the course teaches: `deployment, replicaset, daemonset, statefulset, job, cronjob, ttl-after-finished, persistentvolume-binder, pvc-protection, pv-protection, namespace, endpoint(slice), resourcequota, garbagecollector, node-lifecycle-controller, taint-eviction-controller, podgc, disruption, horizontalpodautoscaling`. So DaemonSets/StatefulSets create pods, Jobs run to `Complete` (kwok's pod-complete stage), CronJobs fire, static PVs bind to PVCs, drains respect PodDisruptionBudgets, and `NoExecute` taints evict pods. Missing pieces that bite if forgotten: `taint-eviction-controller` needs `node-lifecycle-controller` (it registers the `spec.nodeName` pod index); PVC deletion hangs forever without `pvc-protection` (the admission plugin adds its finalizer); drains are refused without `disruption` (PDB status is never computed).

   Still absent by design: a storage provisioner (no StorageClass — labs create PVs up front), metrics-server (HPA `TARGETS` shows `<unknown>`), an ingress controller (Ingress objects are stored and validated but route nothing), and authorization (`--authorization-mode=AlwaysAllow`, so `kubectl auth can-i` always says yes — RBAC labs verify the Role/RoleBinding objects instead). Pod Security Admission *is* active, so `pod-security.kubernetes.io/enforce` labels really reject pods. `helm` (v3) is installed for the Helm section; charts must be local (`helm create`), since the lab network has no internet.

   Extra nodes can be registered from a manifest with the annotation `kwok.x-k8s.io/node: fake` (see the DaemonSet lab's `node2.yaml` under `content/bundles/fast-kubernetes/labs/`) — useful for DaemonSet, drain and spreading exercises.

3. **Test every lab against the real image before publishing.** `mf verify` starts a fresh sandbox per lab, runs `setup.sh`, and checks that each `grader/<task>.sh` fails on the untouched starter and on an empty sandbox and passes after `solution/<task>.sh`, over three seeds. `python scripts/test-k8s-labs.py content/bundles/<course>/labs/<key>` does the same for one lab (env: `LAB_IMAGE`). Rebuild the image first if `lab-images/lab-k8s/` changed (`scripts/push-lab-images.sh`).
