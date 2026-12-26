# Versioning, releases and deployment

How a change goes from a PR to sadhaklab.in, how it is versioned, and how to undo it. The first half is the standard practice we follow; the second half is how this repo implements it.

## Beta policy (current)

The project is in **beta**. That means: versions stay `0.x` (no `1.0.0` until beta ends and people depend on the API), breaking changes are allowed with a `feat!:` title and a changelog line, and the heavy practices are deliberately skipped until there is real traffic: no staging environment, no canary/blue-green, no SBOM or image signing. What stays, because it is cheap and protects data: pinned app and third-party images (lab sandbox images are the exception: they are addressed by tag, and `push-lab-images.sh` instead pushes exactly the image ids the labs were verified on, see `docs/content-pipeline.md`), automatic rollback, backups before each deploy, and backward-compatible migrations.

Exit criteria for beta (then cut `1.0.0` with `release-as` in `release-please-config.json`): stable API, a staging environment, and an agreed backup-restore drill.

## 1. Standard practices (what and why)

| Area | Practice |
|---|---|
| Version scheme | SemVer `MAJOR.MINOR.PATCH`. The "API" is the HTTP API and DB schema. MAJOR = breaking, MINOR = feature, PATCH = fix. Pre-1.0 (`0.x`): `feat` bumps MINOR, `fix` bumps PATCH, breaking changes also bump MINOR. Go to `1.0.0` when real users depend on it. |
| One version | Backend, frontend and chart ship together, so the whole repo has one version and one tag `vX.Y.Z`. |
| Commit format | Conventional Commits (`feat:`, `fix:`, `feat!:` / `BREAKING CHANGE:`). The tool derives the version bump and changelog from them. |
| Branching | Trunk-based: short-lived branches, PR into `master`, squash-merge. No `develop`/`release` branches. Branch protection on `master`. |
| Build once, promote | The image built and tested for a commit is the image that ships. A release only adds a tag to it. Config differs per environment, code does not. |
| Pinned images | Never deploy `latest`. Deploy a `vX.Y.Z` tag (or a commit sha). Third-party images are pinned by version or digest. |
| Migrations | Run before the new pods take traffic, serialised by a lock, and written expand-then-contract (see 4). |
| Safe rollout | Readiness/liveness probes, rolling update, automatic rollback when an upgrade fails, post-deploy smoke tests. |
| Rollback | Code rolls back with `helm rollback`; data does not. Roll forward with a fix migration, or restore the pre-deploy backup. |
| Secrets/config | 12-factor: config from env, secrets never in git, rotated on a schedule. |
| Supply chain | Dependabot for dependencies, `govulncheck` and gitleaks in CI. SBOM and image signing only when there is real traffic. |
| Operations | Runbook, backups with a tested restore, alerts on error rate and latency, DORA metrics (deploy frequency, lead time, change-failure rate, time to restore). |

## 2. How it works in this repo

```
feature branch ──PR──▶ CI (ci.yml, pr-title.yml) ──squash-merge──▶ master
                                                                     │
                      ┌──────────────────────────────────────────────┤
                      ▼                                              ▼
        release.yml (release-please)                 you, on the ideapad:
        keeps a "release PR" open:                   bash scripts/deploy-by-hand.sh
        bumps version, writes CHANGELOG.md           backup DB, build images :<sha>, migrate Job,
                      │                              helm upgrade --atomic, public smoke test
        you merge the release PR
                      ▼
        tag vX.Y.Z + GitHub Release on that commit
                      ▼
        deploy.yml builds and pushes the images to ghcr
```

- **Nothing deploys a merge by itself.** Production changes when somebody runs the hand deploy below. There is no build server.
- **The release images** in ghcr are what `scripts/deploy-ideapad.sh <tag>` deploys. `deploy/host/mindforge-deploy-poll.timer` can run it for every new release, but `deploy/host/install.sh` installs that timer without enabling it. Do not enable it while deploying by hand: it compares `/api/version` with the latest release tag, a hand deploy never reports that tag, so the timer would replace the hand deploy with the latest release.
- **Version** lives in `.release-please-manifest.json` and is mirrored into `frontend/package.json` and `k8s/chart/mindforge/Chart.yaml` (`version`, `appVersion`). `CHANGELOG.md` is generated, never hand-edited.

### Deploy by hand

On the ideapad, in a clean checkout of the commit to ship, with CI green for it:

```bash
git fetch origin && git checkout origin/master
bash scripts/content-sync.sh          # the backend image embeds the lab blocks
bash scripts/deploy-by-hand.sh        # optional argument: the public host (default sadhaklab.in)
```

`k8s/secrets.ideapad.env` must be in the checkout (git-ignored). The script refuses a dirty checkout, because images are tagged with the commit, then runs in order:

1. `scripts/disk-guard.sh`: above 85% disk it trims unused Docker volumes and build cache, or stops.
2. `scripts/backup-db.sh`: dump to `~/mindforge-db-backups`, newest 7 kept.
3. `scripts/ensure-infra-images.sh`: object storage and Piston images in the local registry.
4. `scripts/build-k3s-local-images.sh all`: build on the box with the domain baked in, import into k3s.
5. `scripts/staging.sh check`: the same images on a throwaway copy ([staging.md](staging.md)). If it fails, the live site is not touched. `SKIP_STAGING=1` skips it for an urgent fix.
6. `scripts/deploy-k8s.sh ideapad`: Secret, then `helm upgrade --atomic`.
7. `scripts/verify-public.sh sadhaklab.in`: what a visitor and a student hit. A failure here does not roll back; the script prints the `helm rollback` command.

### Checks no automation runs

A build server used to run these around every deploy. Now they run only when somebody runs them:

| Check | By hand | Without it |
|---|---|---|
| Lab verification (platform recipes, course bundles) before a deploy | "Labs and course content" below | a broken lab or a grader/renderer mismatch is found by students |
| Publishing content, lab images and platform labs | same | the deployed app keeps serving the old courses and labs |
| Content drift | `kubectl -n mindforge exec deploy/backend -- /app/mf drift --db` | hand edits of course rows go unnoticed |
| Cluster check | `bash scripts/verify-k3s-local.sh` | a dead API server address or a broken nested-docker lab goes unnoticed |
| Migration lint of commits pushed straight to master | `bash scripts/lint-migrations.sh <last deployed commit>` | CI lints migrations on pull requests only |
| Cluster and monitoring setup | `bash scripts/setup-k3s-local.sh`, `bash scripts/setup-sysbox-local.sh`, `bash scripts/setup-monitoring.sh` | changes to those files never reach the box |
| Failure alert | none; `scripts/ci-notify.sh` is sent only by `deploy-ideapad.sh` | you see a failed hand deploy only in the terminal |

Backend and frontend tests are not in this list: `ci.yml` runs them on every pull request.

### Labs and course content

Needed when `lms-content`, the lab images or the verifier changed. Run on the ideapad (nested-docker labs need sysbox) in the checkout being deployed. The first run after an image or verifier change verifies every lab and can take hours; later runs use the caches.

```bash
export KUBECONFIG=$HOME/.kube/config
export VERIFIED_IMAGES_FILE=$HOME/.cache/mindforge-verified-lab-images
export LAB_VERIFY_CACHE=$HOME/.cache/mindforge-lab-verify LAB_CACHE_DIR=$HOME/.cache/mindforge-lab-verify
bash scripts/content-sync.sh
# image builds only get CPU the live site does not want
sudo systemctl set-property --runtime mindforgebuild.slice CPUWeight=idle && sudo systemctl start mindforgebuild.slice
export LAB_BUILD_CGROUP=mindforgebuild.slice

# 1. Verify, before the deploy
bash scripts/ci-lab-runtime.sh                                   # prints layers=, bundles_stale=, labs_missing=
LAB_DEBUG_LAYERS=<layers> bash scripts/ci-lab-artifacts.sh       # platform recipes; needed when labs_missing=true
bash scripts/ci-bundle-verify.sh bundle-verify                   # course bundles; records the verified image ids
rm -rf labset
LAB_IMAGE="$(bash scripts/ci-lab-runtime.sh recorded)" bash scripts/import-lab-artifacts.sh \
  --target k8s --from-cache "$LAB_VERIFY_CACHE" --assemble-only labset   # every platform lab has an artifact

# 2. Deploy
bash scripts/deploy-by-hand.sh

# 3. Publish, after the deploy
export SEED_TARGET=k8s VERIFY_DIR=bundle-verify SERVED_IMAGES="$VERIFIED_IMAGES_FILE" MF_BLOCKS_VERIFIED=1
DRY_RUN=1 bash scripts/db-seed-courses.sh                        # rehearsal, rolled back
bash scripts/push-lab-images.sh                                  # pushes exactly the recorded ids
bash scripts/db-seed-courses.sh
rm -rf labset
bash scripts/import-lab-artifacts.sh --target k8s --from-cache "$LAB_VERIFY_CACHE" labset
kubectl -n mindforge exec deploy/backend -- /app/mf drift --db
rm -rf labset lab-cache-new bundle-verify
```

Stop at the first command that fails. Set `MF_BLOCKS_VERIFIED=1` only after the `--assemble-only` step passed. `labset`, `lab-cache-new` and the verify cache hold graders: never share them.

**What makes a lab run again.** A pass is stored under the lab's own content, the id of its image, the runtime class and the id
of the checker. An image is built only when its inputs change: its Dockerfile and the files it copies in
(`scripts/lib-lab-images.sh`). So an untouched image is neither rebuilt nor verified again, as long as the two folders that
remember it survive: `~/.cache/mindforge-lab-image-state` and `~/.cache/mindforge-bundle-verify`. They belong to the user who runs
the commands. If they are missing, all images are built and all labs verified once.

**What is pinned in `lms-content`.** Base images by digest, every downloaded file by sha256, Python packages by a
`constraints.txt` per image, the React scaffold by its lockfile. To bump a tool, change its version and checksum together. Not pinned:

- `apt` and `apk` packages. The distribution signs them, and an image is kept once built. Alpine deletes old versions, so an
  exact pin would break later builds. Ubuntu's snapshot service could pin them if two builds ever have to match exactly.
- The Trivy vulnerability database in `lab-sec`: only the newest one can be downloaded.
- The two editor extensions in `lab-debug`: fixed versions, but no checksum.

Dependabot opens one pull request a month there with new base digests. Merging it changes the images, so the next publish
verifies every lab again. Merge it when the server can spare a night.

`scripts/content-release.sh` publishes content on its own only when it is enabled (`docs/content-repo.md`) and the running version equals the checkout's tag, so it skips after a hand deploy.

### How a build is named (so testers can say which one they are on)

| Commit | Build name | Parts |
|---|---|---|
| A tagged release | `v0.2.0` | the release |
| A hand deploy | `75cebb14` | the commit sha (the image tag) |

Testers quote it; developers use the sha to find the PR and diff.

Where it shows:
- `GET /api/version` returns `{"version":"75cebb14","commit":"75cebb14","build":"","built_at":"2026-10-29T09:13:42Z"}` after a hand deploy. The chart sets them from `build.version` (default: the image tag), `build.commit`, `build.number`, which `deploy-k8s.sh` fills from the optional env `APP_VERSION`, `GIT_COMMIT`, `BUILD_NUMBER`.
- Settings (bottom of every settings page) shows `Build v0.2.0` on a release image, selectable so testers can copy it into a bug report. It is baked in as `NEXT_PUBLIC_APP_VERSION` and hidden when that is empty: local dev and hand deploys, where `GET /api/version` is the way to tell.
- Every image carries it as OCI labels (`org.opencontainers.image.version` / `.revision`, so `docker inspect` shows it) and every pod has `app.kubernetes.io/version` (with `+` written as `_`, which label values require).
- Image tags are the sha (and `vX.Y.Z` for releases); they are immutable and never reused. Docker tags cannot contain `+`, which is why the full name lives in `APP_VERSION`, not in the tag.

## 3. Day-to-day

1. Work on a branch; open a PR titled like a Conventional Commit, e.g. `feat(labs): add retry button`. `pr-title.yml` rejects other titles.
2. Squash-merge. release-please updates (or opens) the release PR, listing what will ship.
3. Deploy by hand when you want it live (section 2).
4. To cut a named release: review the release PR (version and changelog) and merge it. `deploy.yml` builds and pushes its images.
5. Check `https://sadhaklab.in/api/version` and the smoke test output of the deploy.

Version bump cheat sheet: `fix:` → patch, `feat:` → minor, `feat!:` or a `BREAKING CHANGE:` footer → major (minor while pre-1.0). `docs:`, `chore:`, `test:`, `ci:`, `refactor:` do not trigger a release by themselves.

## 4. Database migrations

- `backend/db/migrations/*.sql` are applied in name order by `db.RunMigrations`, each in a transaction.
- **Migration step** (`migrate` init container in `k8s/chart/mindforge/templates/backend.yaml`): runs `server migrate` with the new image, as the schema owner, before the new backend starts. If it fails, the new pod never becomes ready, `helm --atomic` rolls back and the old version keeps serving.
- **Advisory lock** (`pg_advisory_lock`) serialises concurrent runners (several replicas starting at once).
- **Expand then contract.** A release must work against the schema of the release before it, so a rollback is safe:
  1. Release N: add the new column/table (nullable or defaulted); code writes both old and new.
  2. Release N+1: switch reads to the new shape, backfill.
  3. Release N+2: drop the old column/table.
  Never rename or drop a column in the same release that stops using it.
- Dev (Neon, `backend/.env`) and the deployed database (in-cluster Postgres) are different databases. A migration tested against a throwaway copy first is the only safe way to rehearse a risky change.

## 5. Rollback and hotfix

| Situation | Action |
|---|---|
| Upgrade fails (migration, pods not ready) | Nothing: `helm upgrade --atomic` rolls back to the previous revision by itself. Old version keeps serving. |
| Bug found in a deployed build | Fastest: `helm rollback mindforge -n mindforge` (previous revision, previous image tag). Then fix forward with a `fix:` PR and a new release. A rolled-back build's migrations stay applied, which is why they must be backward compatible (section 4). |
| Bad data or destructive migration | Restore the backup taken at the start of the deploy: `scripts/restore-prod.sh` (backups from `scripts/backup-db.sh`, run by every deploy script). |
| Urgent fix | Same path: `fix:` PR, merge, deploy by hand. There is no separate hotfix branch because `master` always builds and tests. |
| Release PR merged but no tag | No release images are built. Re-run the release workflow or tag the commit by hand. |

## 6. One-time setup (needs you, cannot be done from the repo)

- [x] Actions may create pull requests (done 2026-10-29). Still open: add secret `RELEASE_PLEASE_TOKEN` (a PAT with `contents` + `pull_requests` write) so CI also runs on the release PR; with the default token it does not.
- [x] Squash-merge only, branches auto-deleted after merge (done 2026-10-29).
- [ ] Branch protection on `master` (require a PR and the checks `backend`, `frontend`, `deploy-config`, `secrets`, `conventional-title`): GitHub refuses it on a private repo on the free plan (HTTP 403). Needs GitHub Pro or a public repo; until then the discipline is PR-only by habit.
- [x] Deployed DB is separate from dev: checked 2026-10-29, the live `DATABASE_URL` is the in-cluster `postgres:5432` (a direct connection, so the advisory lock works), while `backend/.env` points at Neon. Re-check if `k8s/secrets.ideapad.env` is ever changed.
- [x] Staging: a throwaway copy beside the live site, started by every hand deploy ([staging.md](staging.md)).

## 7. Known trade-offs

- **Staging is a throwaway copy with demo data**, not a permanent site ([staging.md](staging.md)). Risky migrations should still be tried on a restored backup first.
- **Frontend bakes `NEXT_PUBLIC_*` at build time** (domain, Turnstile key), so the frontend image is tied to one environment. Fine with a single deployed environment; a second one needs its own frontend build.
- **Advisory locks** need a direct Postgres connection; a transaction-pooling endpoint (pgbouncer / Neon pooled URL) does not hold session locks. The deployed database is a direct in-cluster connection, so this holds.

## 8. Files

| File | Role |
|---|---|
| `.github/workflows/release.yml`, `release-please-config.json`, `.release-please-manifest.json` | Version bump, changelog, tag, GitHub Release |
| `.github/workflows/pr-title.yml` | Enforces Conventional Commit PR titles |
| `.github/dependabot.yml` | Weekly dependency PRs |
| `scripts/deploy-by-hand.sh` | The hand deploy: build the checked-out commit on the ideapad and deploy it |
| `.github/workflows/deploy.yml`, `scripts/deploy-ideapad.sh` | Build and push release images; deploy a release from those images |
| `scripts/promote-release-images.sh` | `:<sha>` → `:vX.Y.Z` without rebuilding |
| `scripts/deploy-k8s.sh` | Refuses unpinned tags; `--atomic` on upgrades |
| `backend/db/migrate.go` | Migrations with an advisory lock |
| `backend/cmd/server/main.go` | `server migrate` subcommand |
| `GET /api/version` | Running version, commit and build number |
