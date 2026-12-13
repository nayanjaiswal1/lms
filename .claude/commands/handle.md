---
description: Ship work end to end: open the PR if none exists, fix CI, merge, confirm deploy, fixing root causes in a loop
argument-hint: "[PR number | branch] (default: PR of the current branch)"
---

Handle pull request: $ARGUMENTS

Goal: the change is merged to `master` and the merge commit is live on https://sadhaklab.in. Do not stop at "merged". Do not stop while anything is red.

## 1. Find or create the PR
- With an argument, use it. Otherwise `gh pr view --json number,headRefName,baseRefName,state,mergeable,statusCheckRollup,url` for the current branch.
- No PR for the branch (or uncommitted work, or you are on `master`): check `git status` and `git log master..HEAD`. If there is uncommitted work, review it (`git diff`), branch off `master` if needed (`feat/`, `fix/`, `chore/` + short slug), commit with a conventional message (no Claude attribution), push, and `gh pr create` with a conventional title and a short body. If there is nothing to ship (clean tree, no commits ahead), say so and stop.
- Never touch the release-please version PR (merging it is manual only). If it is the target, stop and say so.
- Work on the PR's branch. Resolve conflicts with `master` by merging/rebasing; never discard the other side.

## 2. Fix CI until green (loop)
1. `gh pr checks <n>`; for each failure `gh run view <run> --log-failed` and read the real error.
2. Find the root cause and fix it in code. Banned: skipping/deleting a test, loosening an assertion, `--no-verify`, `continue-on-error`, `SKIP_*` flags, retry-until-lucky. A flaky test is a bug: find why. Reruns are only for infra failures (runner offline, network), and say so.
3. Follow `CLAUDE.md` rules (no comments, tests only for real logic, reuse helpers). Run the relevant local check first (`go vet`, `go test` on touched packages, `bun x tsc --noEmit`, eslint, `scripts/ci-*.sh`).
4. Commit with a conventional message (the `conventional-title` check applies to the PR title too), no Claude attribution, push, wait for checks (`gh pr checks <n> --watch`), repeat.
5. Also resolve unaddressed review comments.

## 3. Merge
Only when every check is green and the PR is mergeable: `gh pr merge <n> --squash --delete-branch`. Never merge on red or pending. Record the merge commit sha (`gh pr view <n> --json mergeCommit`).

## 4. Confirm the deploy (every master merge deploys via Jenkins, see docs/release.md)
- Docs-only/.github/.claude changes deploy nothing by design: say so and finish.
- Otherwise poll `curl -s https://sadhaklab.in/api/version`; deployed when `commit` starts with the merge sha's first 8 chars (or a later master commit that contains it: `git merge-base --is-ancestor`). Allow for ~2 min polling plus build time. Use a Monitor/until-loop, not repeated sleeps.
- Check Jenkins status/logs via the ideapad (`ssh`, see docs/dev-box-runbook and `scripts/deploy-k8s.sh`) when it is slow.

## 5. If the deploy did not happen or failed (loop)
- Find the failing stage (tests, lab verify, migration, helm rollout, smoke). Read logs, do not guess.
- Fix forward properly in a new `fix:` PR from fresh `master`, root cause only, then repeat steps 2-4 for that PR. Migrations must stay backward compatible; if the deploy auto-rolled back, say so and fix the cause before retrying.
- Never "fix" by disabling a stage, editing prod by hand, or `kubectl delete` in `mindforge`/`mindforge-labs`. Never run generated SQL fixtures against a non-dev DB. If a fix needs something outside the rules or a human secret/approval, stop and report exactly what is blocked.

## 6. Report
PR link, what was broken and the root cause of each fix, merge sha, deployed `/api/version` output. If anything is unresolved, say so plainly.
