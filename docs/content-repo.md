# Private content repo

The valuable product parts live in the private repo [`nayanjaiswal1/lms-content`](https://github.com/nayanjaiswal1/lms-content), not here. This repo is public so CI runs on free runners.

| Path (same in both repos) | What |
| --- | --- |
| `content/` | course bundles, lab blocks, `baseline-ids.json` |
| `lab-images/` | lab sandbox images |
| `backend/db/fixtures/lab-blocks.generated.sql` | generated from the blocks; carries every fix and cheat overlay |
| `scripts/cheats/` | cheat data for the 100-days labs |

They are git-ignored here. `bash scripts/content-sync.sh` copies them in (replacing what is there, so never edit them in this checkout).
Content already in this repo's git history before the split stays there; the split protects later changes and stops serving the content from master.

## Using it

| Where | How |
| --- | --- |
| GitHub Actions | `./.github/actions/content-sync` after checkout, with secret `LMS_CONTENT_DEPLOY_KEY` (also a Dependabot secret). Wired into ci `backend`, e2e `stack`, nightly `env-gated-tests`. Jobs that already skip fork PRs need nothing more |
| Laptop / ideapad | `bash scripts/content-sync.sh` (your own GitHub login), or `LMS_CONTENT_LOCAL=<lms-content checkout>` to copy a working tree |
| Another content branch | `LMS_CONTENT_REF=<branch>` (action input `ref`): a PR here that needs a content change in a PR there |

Run it before anything that reads those paths: backend tests, `mf`, `coursegen`, `ci-bundle-verify.sh`, `push-lab-images.sh`, `db-seed-courses.sh`.
The Jenkinsfile (stopped) does not sync; add the step if it is revived.
The backend image embeds `lab-blocks.generated.sql` (`go:embed` in `db/seed.go`), so every image build (ci image-scan, nightly scan, deploy.yml, `build-k3s-local-images.sh`) needs the sync first; nothing else of the content is in an image.

## Changing content

PR in lms-content (run `bash ci/lint-lab-blocks.sh <base>` in lms-content by hand (LMS_DIR=lms checkout) for the version lint; the drift and bundle tests run in lms CI). After a block change regenerate the fixture
(`bash scripts/content-sync.sh`, `cd backend && go run ./cmd/coursegen blocks sync --no-upload`, copy the fixture to lms-content). If a change needs code here too, merge lms-content first.

## Publishing to the ideapad

`scripts/content-release.sh` is a separate step after a healthy rollout: the deploy poller runs it after a deploy and `mindforge-content-release.timer` retries it hourly.
It does nothing until `~/mindforge-state/content-publish.enabled` exists and `~/mindforge-secrets/lms-content.key` (read-only deploy key) is present, and only when the running version is the checked-out release.
It records `<version> <lms-content head>` in `~/mindforge-state/content-published`, so it publishes once per release and content change: sync, a `DRY_RUN=1` rehearsal, the real `content-publish.sh` (fails closed without a passing bundle verify), then `mf drift --db`.
