---
kind: lesson
stable_key: 100-days/day-47/lesson
course: 100-days-of-devops
section: day-47-workflow-syntax
section_title: 'Day 47: Workflow syntax'
section_position: 56
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 47: Triggers, contexts, conditions and manual runs'
estimated_minutes: 50
source:
  - original
---

A workflow file is small, but it has a precise grammar. Today you learn the parts you will use every day: **triggers** (when), **contexts and conditions** (what is true right now) and **manual runs with inputs**. The lab is the same as yesterday: a Gitea with a runner, repository `site-docs`. Use `ci-status site-docs` and `ci-logs site-docs <job>` to read results.

## Triggers: when does it run?

The `on:` key lists the events. The common ones are `push`, `pull_request`, `workflow_dispatch` (manual), `schedule` (cron) and `release`. Each event can be narrowed:

```yaml
on:
  push:
    branches: [main]
    paths: ['docs/**']
  pull_request:
    branches: [main]
  schedule:
    - cron: '0 3 * * 1'
```

`branches`, `tags` and `paths` take glob patterns (`**` crosses directories). `paths-ignore` is the opposite. Filters are evaluated per push, on the pushed head commit. A trigger that is too wide wastes minutes; one that is too narrow silently skips checks, so test your filters like code.

[[lab-task:1]]

## Contexts, env and conditions

`${{ expression }}` is evaluated by the server before the step runs. Contexts hold the data: `github.ref`, `github.actor`, `github.sha`, `github.event_name`, `env.NAME`, `vars.NAME`, `secrets.NAME`, `matrix.key`, `needs.job.outputs.x`, `steps.id.outputs.x`.

```yaml
env:
  DEPLOY_ENV: staging          # visible to every job; can also be set per job or per step
jobs:
  info:
    runs-on: ubuntu-latest
    steps:
      - name: main-only
        if: github.ref == 'refs/heads/main'
        run: echo "on main"
```

`if:` accepts an expression without the braces, with `==`, `!=`, `&&`, `||`, `!` and functions such as `startsWith()`, `contains()`, `success()`, `failure()` and `always()`. A step whose condition is false is **skipped**, which is not a failure. Do not type values the server already knows: `${{ github.ref }}` is right on every branch, a typed `main` is wrong on the next one.

[[lab-task:2]]

## Manual runs and inputs

`workflow_dispatch` adds a Run workflow action to a workflow. Inputs have a type (`string`, `boolean`, `choice`, `number`, `environment`), a default and, for choices, a list of options. They are read with `${{ inputs.name }}`. Manual triggers are how deployments, rollbacks and one-off maintenance are exposed to people who should not need a laptop setup.

```bash
ci-curl -H 'Content-Type: application/json' -X POST \
  http://127.0.0.1:3300/api/v1/repos/student/site-docs/actions/workflows/deploy.yml/dispatches \
  -d '{"ref":"main","inputs":{"target":"prod","dry_run":"true"}}'
```

Note that input values travel as strings; compare booleans carefully (`inputs.dry_run == 'true'` is the safe form in conditions that must also work with older runners).

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d47-q1", "type": "mcq",
    "prompt": "A workflow has on.push.paths set to ['docs/**']. You push one commit that changes docs/a.md and src/app.sh together. What happens?",
    "options": [
      {"id": "a", "text": "It runs: a push triggers the workflow when at least one changed file matches the filter"},
      {"id": "b", "text": "It does not run, because not all files match"},
      {"id": "c", "text": "It runs twice, once per file"},
      {"id": "d", "text": "paths only applies to pull requests"}
    ],
    "correct": "a",
    "explanation": "One matching file is enough. Use paths-ignore, or check changed files inside the job, when a mixed commit should be treated differently." },
  { "id": "d47-q2", "type": "mcq",
    "prompt": "A step has 'if: github.event_name == pull_request' and the workflow runs for a push. How is the step reported?",
    "options": [
      {"id": "a", "text": "Skipped: the condition is false, so the step does not run and the job is not failed by it"},
      {"id": "b", "text": "Failed, because the condition is not met"},
      {"id": "c", "text": "It runs anyway, conditions are hints"},
      {"id": "d", "text": "The whole workflow is cancelled"}
    ],
    "correct": "a",
    "explanation": "A false condition skips the step. Skipped is neutral; only a non-zero exit of a step that ran fails the job." }
] }
```
