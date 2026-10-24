# 100 Days of DevOps: spike findings

One section per spike (S1 to S4 in `docs/100-days-devops.md`). Append only; each fork writes its own section.

## S1 `lab-ci` (CI/CD block, days 46-55): PASS, no fallback needed

Image `mindforge/lab-ci:1` (`lab-images/lab-ci/`): Gitea 1.27.3 (sqlite, no SSH) + gitea-runner 4.1.0 in **host mode** (label `ubuntu-latest:host`, capacity 3), actionlint 1.7.12, yamllint, shellcheck, git, make, jq, curl, nodejs, ttyd. Binaries are pinned and sha256-checked at build time; 470 MB image.

- Pass criteria met: a workflow pushed to a local repo is executed by the runner and its state is readable with `curl` against the Gitea API (`/actions/runs`, `/actions/runs/{id}/jobs`, `/actions/jobs/{id}/logs`). Push to finished run takes about 2 to 6 s.
- Start: `ci-up` takes 1.4 s warm (about 5 s on a fresh container). Gitea and the runner are **frozen in the image** (`~/.ci-seed`: user `student`/`lab-student-pw`, org `actions`, registered runner) and copied to `~/.ci` on first use, so no migration or registration happens at lab start. Idle RSS about 212 MB (`docker stats` 103 MiB) against the 500 MB budget.
- No internet in labs: `uses:` resolves with `DEFAULT_ACTIONS_URL = self`, i.e. against the lab's own `actions` org. It holds composite **stand-ins** for `actions/checkout`, `upload-artifact`, `download-artifact` and `cache/restore` + `cache/save` (tag `v4`, `v4.2.0`). Artifacts live under `~/.ci/artifacts/<run id>/<name>/` and caches under `~/.ci/cache/`, which verifiers read directly. nodejs is installed only because `hashFiles()` is evaluated by a node script inside act.
- Helpers on PATH: `ci-up`, `ci-repo`, `ci-status`, `ci-logs`, `ci-latest` (JSON: every run of the branch head with jobs and steps), `ci-wait`.

Gotchas (also in the author-100-days Lessons log):
- The push that first adds a workflow file creates **two runs** for the same sha. Verifiers must use `any`/`all` over `.runs[]`, never `length==1`.
- Matrix job names list the keys in **alphabetical** order: `test (fast, UTC)`.
- A plain YAML scalar containing `: ` (`run: echo "commit message: ..."`) is invalid and Gitea silently ignores the whole workflow (`DetectWorkflows ... ignore invalid workflow` in `gitea/log`). Use `run: |`.
- `GITHUB_TOKEN` is accepted by the **releases API** (with `permissions: contents: write`; 403 with `contents: read`) but **not** by the packages registry (401), so "publish" means a release with attached assets.
- `workflow_dispatch` works through `POST /repos/{o}/{r}/actions/workflows/{file}/dispatches` (204). A force push of a tag that already points at the same commit triggers nothing: delete the remote tag first.
- Verifiers finish in under 3.5 s (the lab limit is 10 s, `labs/service.go:1203`).

