# Versioning, releases and deployment

How a change goes from a PR to sadhaklab.in, how it is versioned, and how to undo it. The first half is the standard practice we follow; the second half is how this repo implements it.

## Beta policy (current)

The project is in **beta**. That means: versions stay `0.x` (no `1.0.0` until beta ends and people depend on the API), breaking changes are allowed with a `feat!:` title and a changelog line, and the heavy practices are deliberately skipped until there is real traffic: no staging environment, no canary/blue-green, no SBOM or image signing. What stays, because it is cheap and protects data: pinned app and third-party images (lab sandbox images are the exception: they are addressed by tag, and CI instead pushes exactly the image ids the labs were verified on, see `docs/content-pipeline.md`), automatic rollback, backups before each deploy, and backward-compatible migrations.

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
        release.yml (release-please)                 Jenkins (polls master every 2 min)
        keeps a "release PR" open:                   every commit: name the build, test, build images :<sha>,
        bumps version, writes CHANGELOG.md           verify labs, backup DB, migrate Job, helm upgrade --atomic,
                      │                              smoke tests  → deployed as v0.2.0-dev.57+75cebb14
        you merge the release PR
                      ▼
        tag vX.Y.Z + GitHub Release on that commit
                      ▼
        Jenkins deploys it as exactly "v0.2.0" (the images built for that commit are retagged :v0.2.0, not rebuilt)
```

- **Unneeded work is skipped** (`scripts/ci-changed.sh`, base = the last green commit): a polled commit that only touches `docs/`, `.github/`, `.claude/` or root `*.md` builds and deploys nothing; backend tests run only when `backend/`, `content/` or the `Jenkinsfile` changed, the frontend check only when `frontend/` or its script changed. Jenkins also skips both when GitHub Actions proved every commit since the last green build (`scripts/ci-gh-handshake.sh`: each commit that changed their inputs needs a successful `backend` / `frontend` job; a skipped or missing one means Jenkins tests itself). Manual builds always run in full. A release commit is never skipped as docs-only, but its tests and lab verification still follow what changed.
- **Every master merge is deployed** (beta policy). A release is a named checkpoint: the point you can roll back to and talk about. When a staging environment exists, switch to deploying only tagged releases to production (section 7).
- **Version** lives in `.release-please-manifest.json` and is mirrored into `frontend/package.json` and `k8s/chart/mindforge/Chart.yaml` (`version`, `appVersion`). `CHANGELOG.md` is generated, never hand-edited.

### Skipping stages on a manual build

"Build with Parameters" on the `mindforge` job has four switches, all off by default (polled builds never skip):

| Parameter | Skips | Use when |
|---|---|---|
| `SKIP_TESTS` | Backend test, Frontend check | GitHub Actions CI is already green for the commit |
| `SKIP_LABS` | Lab runtime, Lab artifacts, Bundle verify, Check labs, Lab images, Publish content, Import labs, Content drift | shipping app code only; served labs and courses stay as they are |
| `SKIP_MONITORING` | Monitoring | the monitoring stack is unchanged |
| `SKIP_POST_CHECKS` | Public smoke, Verify, Content drift | you will check the deploy by hand |

DB backup, migrations and the deploy itself always run. A build with `SKIP_TESTS` or `SKIP_LABS` does not become the "last green" base, so the next polled build still runs what it skipped.

### How a build is named (so testers can say which one they are on)

| Commit | Build name | Parts |
|---|---|---|
| A tagged release | `v0.2.0` | the release |
| Any other master commit | `v0.2.0-dev.57+75cebb14` | last release, `-dev.`, Jenkins build number, `+`, commit sha |

This is SemVer 2.0: `-dev.57` is a pre-release (sorts after `v0.2.0-dev.56`, before `v0.2.0`'s next release) and `+sha` is build metadata (identifies the code, ignored when ordering). Testers quote the **build number** (`#57`); developers use the **sha** to find the PR and diff.

Where it shows:
- `GET /api/version` returns `{"version":"v0.2.0-dev.57+75cebb14","commit":"75cebb14","build":"57","built_at":"2026-10-29T09:13:42Z"}`. The chart sets them from `build.version`, `build.commit`, `build.number`, which `deploy-k8s.sh` fills from Jenkins' `APP_VERSION`, `GIT_COMMIT`, `BUILD_NUMBER`.
- Settings (bottom of every settings page) shows `Build v0.2.0-dev.57+75cebb14`, selectable so testers can copy it into a bug report. It is baked into the frontend image as `NEXT_PUBLIC_APP_VERSION` and hidden in local dev.
- Every image carries it as OCI labels (`org.opencontainers.image.version` / `.revision`, so `docker inspect` shows it) and every pod has `app.kubernetes.io/version` (with `+` written as `_`, which label values require).
- The Jenkins build list shows `#57 v0.2.0-dev.57+75cebb14`.
- Image tags are the sha (and `vX.Y.Z` for releases); they are immutable and never reused. Docker tags cannot contain `+`, which is why the full name lives in `APP_VERSION`, not in the tag.

## 3. Day-to-day

1. Work on a branch; open a PR titled like a Conventional Commit, e.g. `feat(labs): add retry button`. `pr-title.yml` rejects other titles.
2. Squash-merge. release-please updates (or opens) the release PR, listing what will ship.
3. Jenkins deploys the merge within about 2 minutes plus build time, as `vX.Y.Z-dev.<build>+<sha>`.
4. To cut a named release: review the release PR (version and changelog) and merge it. The same pipeline deploys it as plain `vX.Y.Z`.
5. Check `https://sadhaklab.in/api/version` and the Jenkins "Public smoke"/"Verify" stages.

Version bump cheat sheet: `fix:` → patch, `feat:` → minor, `feat!:` or a `BREAKING CHANGE:` footer → major (minor while pre-1.0). `docs:`, `chore:`, `test:`, `ci:`, `refactor:` do not trigger a release by themselves.

## 4. Database migrations

- `backend/db/migrations/*.sql` are applied in name order by `db.RunMigrations`, each in a transaction.
- **Pre-upgrade Job** (`k8s/chart/mindforge/templates/migrate-job.yaml`): runs `server migrate` with the new image before the new backend pods roll out. If it fails, the upgrade aborts and the old version keeps serving. First install has no database yet, so the backend migrates on boot (idempotent).
- **Advisory lock** (`pg_advisory_lock`) serialises concurrent runners (the Job and booting replicas).
- **Expand then contract.** A release must work against the schema of the release before it, so a rollback is safe:
  1. Release N: add the new column/table (nullable or defaulted); code writes both old and new.
  2. Release N+1: switch reads to the new shape, backfill.
  3. Release N+2: drop the old column/table.
  Never rename or drop a column in the same release that stops using it.
- Dev (Neon, `backend/.env`) and the deployed database (in-cluster Postgres) are different databases. A migration tested against a throwaway copy first is the only safe way to rehearse a risky change.

## 5. Rollback and hotfix

| Situation | Action |
|---|---|
| Upgrade fails (migration Job, pods not ready) | Nothing: `helm upgrade --atomic` rolls back to the previous revision by itself. Old version keeps serving. |
| Bug found in a deployed build | Fastest: `helm rollback mindforge -n mindforge` (previous revision, previous image tag). Then fix forward with a `fix:` PR and a new release. A rolled-back build's migrations stay applied, which is why they must be backward compatible (section 4). |
| Bad data or destructive migration | Restore the backup taken at the start of the deploy: `scripts/restore-prod.sh` (backups from `scripts/backup-db.sh`, run by the Jenkins Deploy stage). |
| Urgent fix | Same path: `fix:` PR, merge, merge the release PR. There is no separate hotfix branch because `master` always builds and tests. |
| Release PR merged but no tag | The "Resolve version" stage waits about 2 minutes for the tag, then fails the build loudly. Re-run the release workflow or tag the commit by hand. |

## 6. One-time setup (needs you, cannot be done from the repo)

- [x] Actions may create pull requests (done 2026-10-29). Still open: add secret `RELEASE_PLEASE_TOKEN` (a PAT with `contents` + `pull_requests` write) so CI also runs on the release PR; with the default token it does not.
- [x] Squash-merge only, branches auto-deleted after merge (done 2026-10-29).
- [ ] Branch protection on `master` (require a PR and the checks `backend`, `frontend`, `deploy-config`, `secrets`, `conventional-title`): GitHub refuses it on a private repo on the free plan (HTTP 403). Needs GitHub Pro or a public repo; until then the discipline is PR-only by habit.
- [x] Deployed DB is separate from dev: checked 2026-10-29, the live `DATABASE_URL` is the in-cluster `postgres:5432` (a direct connection, so the advisory lock works), while `backend/.env` points at Neon. Re-check if the Jenkins credential `mindforge-secrets-env` is ever changed.
- [ ] Confirm the Jenkins job checks out `master` (tags are fetched explicitly by the pipeline); it first runs these changes after PR #153 merges.
- [ ] Optional later: a real staging environment (own namespace/cluster, own database, own domain) that auto-deploys every `master` commit before the release PR is merged; the `values-stage.yaml` file is the starting point. `scripts/deploy-k8s.sh stage` installs into its own namespaces (`mindforge-stage*`), so it can share a cluster with production without touching it. Still to decide and build:
  - where it runs: beside production on the ideapad (4 cores shared) or on a paid host;
  - its secrets file, database, DNS name and Turnstile key;
  - a second frontend image, because the domain is baked in at build time (section 7), so "the same image in both" holds only for the backend and labproxy;
  - the gate: staging deploy and smoke test before production, and who approves. `scripts/verify-public.sh` and `scripts/backup-db.sh` read the `mindforge` namespace today.

## 7. Known trade-offs

- **No staging yet.** CI plus the release PR is the gate. Risky changes should be tried on a throwaway database first.
- **Frontend bakes `NEXT_PUBLIC_*` at build time** (domain, Turnstile key), so the frontend image is tied to one environment. Fine with a single deployed environment; a second one needs its own frontend build.
- **Production gets every merge.** There is no test environment between a merged PR and sadhaklab.in, so rely on CI, migrations that are backward compatible, and `helm rollback`. Once a staging environment exists, change the Jenkinsfile to deploy only commits with a `v*` tag to production (the `RELEASE_VERSION` variable already marks them) and let staging take every merge.
- **Advisory locks** need a direct Postgres connection; a transaction-pooling endpoint (pgbouncer / Neon pooled URL) does not hold session locks. The deployed database is a direct in-cluster connection, so this holds.

## 8. Files

| File | Role |
|---|---|
| `.github/workflows/release.yml`, `release-please-config.json`, `.release-please-manifest.json` | Version bump, changelog, tag, GitHub Release |
| `.github/workflows/pr-title.yml` | Enforces Conventional Commit PR titles |
| `.github/dependabot.yml` | Weekly dependency PRs |
| `Jenkinsfile` | Name, build, test and deploy every commit; retag images on a release |
| `scripts/promote-release-images.sh` | `:<sha>` → `:vX.Y.Z` without rebuilding |
| `scripts/deploy-k8s.sh` | Refuses unpinned tags; `--atomic` on upgrades |
| `k8s/chart/mindforge/templates/migrate-job.yaml` | Pre-upgrade migration Job |
| `backend/db/migrate.go` | Migrations with an advisory lock |
| `backend/cmd/server/main.go` | `server migrate` subcommand |
| `GET /api/version` | Running version, commit and build number |
