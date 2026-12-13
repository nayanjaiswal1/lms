---
kind: lesson
stable_key: 100-days/revision-10/lesson
course: 100-days-of-devops
section: revision-10
section_title: 'Revision & Test 10: days 46 to 50'
section_position: 60
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Revision 10: CI foundations, workflow syntax, matrices, artifacts and secrets (days 46 to 50)'
estimated_minutes: 15
source:
  - original
---

The first half of the CI/CD block: what a pipeline is, how a workflow file is built, how to run work in many configurations, how to keep what a run makes, and how to handle credentials. Skim the recap, redo any lab you found slow, then take the test.

## Day 46: CI concepts

- CI means every change triggers an identical build and test run on a clean machine. A workflow has events (`on:`), jobs, and steps that either `run:` a command or `uses:` an action.
- Order stages from cheap to expensive and use `needs:` so a failing stage skips the later ones (fail-fast). Jobs do not share a workspace, so each checks out the code itself.
- A red pipeline is information: read the first error, fix the cause, never edit a test to match a bug.

## Day 47: Workflow syntax

- Triggers: `push` and `pull_request` with `branches`, `tags`, `paths` filters, `workflow_dispatch` with typed inputs, `schedule` with cron. Filters are evaluated per push on the head commit.
- Contexts in `${{ }}`: `github`, `env`, `vars`, `secrets`, `matrix`, `needs`, `steps`, `inputs`. `if:` skips a step when false; skipped is not failed.

## Day 48: Matrix and cache

- `strategy.matrix` builds the cross product of its lists, with `exclude` and `include`; `fail-fast: false` lets every cell finish. Job names carry the cell values.
- A cache key must be derived from the inputs (`hashFiles('lock')`); `restore-keys` prefixes give a partial start. Keys are immutable and a pipeline must work without the cache.

## Day 49: Artifacts

- Upload with `if: always()` to keep reports of failed runs. Jobs pass files to each other only through artifacts: build once, verify and deploy the same bytes, with a checksum.
- Artifact names are unique per run, so matrix legs put their identity in the name; a collector job needs `if: always()` and `needs`.

## Day 50: Secrets and variables

- Secrets are write-only, masked by exact value, and read with `secrets.NAME`, preferably in the `env:` of the single step that needs them. Variables (`vars.NAME`) are plain, visible configuration.
- Derived copies (base64, substrings) are not masked; do not print them or register them with `::add-mask::`. A committed secret is compromised even after the file is deleted.
