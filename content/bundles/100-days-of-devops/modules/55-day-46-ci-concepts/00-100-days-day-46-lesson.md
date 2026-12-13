---
kind: lesson
stable_key: 100-days/day-46/lesson
course: 100-days-of-devops
section: day-46-ci-concepts
section_title: 'Day 46: CI concepts and pipeline stages'
section_position: 55
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 46: Continuous integration, stages and fail-fast pipelines'
estimated_minutes: 45
source:
  - original
---

Software that is only built on one laptop is built differently every time. **Continuous integration** (CI) means every change is merged often and every merge triggers an automatic, identical build and test run on a clean machine. The server, not a person, says whether the change is good. Today you work with a real CI system: a small Gitea with a runner lives in your lab (the same workflow syntax as GitHub Actions). The lab has no internet, so `actions/checkout` and friends are local stand-ins with the same inputs; the commands you type are the real ones.

If a command cannot connect, run `ci-up`. Handy helpers: `ci-status shop-api` (latest runs, jobs and steps), `ci-logs shop-api [job]` (a job's log) and `ci-latest shop-api` (the same data as JSON).

## A pipeline runs on every push

A **workflow** is a YAML file under `.gitea/workflows/` (GitHub uses `.github/workflows/`). It names the **events** that start it (`on:`), and one or more **jobs**; each job runs a list of **steps** on a **runner**. A step is either `run:` (a shell command) or `uses:` (a reusable action, like `actions/checkout@v4`).

```yaml
name: ci
on: [push]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: make test
        run: make test
```

The runner starts every job on a clean workspace, so the first step is nearly always a checkout. The exit status of each command decides the step: non-zero fails the step, which fails the job. Keep the commands in the repository (`make test`), not in the YAML: then a developer runs exactly what the pipeline runs, and the YAML stays small.

[[lab-task:1]]

## Stages and fail-fast

Order the work from cheap to expensive: **lint** (seconds), **test** (minutes), **build** or **package**, then later deploy. Jobs normally run in parallel; `needs:` makes a job wait for others and skip when one of them failed.

```yaml
  test:
    needs: lint
```

A failing stage stops the pipeline early: no point building an artifact from code that does not pass its tests, and no point spending ten minutes on tests when a one-second lint already found a syntax error. This is **fail-fast**. The price is that each job starts from scratch, so every job checks out the code itself.

[[lab-task:2]]

## From red to green

A red pipeline is information, not a failure of the system. Read the log of the failing job, find the first error, and fix the **cause**. Two habits keep the signal trustworthy: never change a test just to make it pass (the tests are the specification), and never merge on red. Keep feedback fast, because a pipeline that takes an hour is a pipeline people stop watching.

```bash
ci-status shop-api        # which job failed?
ci-logs shop-api test     # the log of that job
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d46-q1", "type": "mcq",
    "prompt": "The unit tests take 12 minutes and the linter takes 5 seconds. Where should the linter run, and why?",
    "options": [
      {"id": "a", "text": "Before the tests: a cheap failure should stop the pipeline before the expensive stage starts"},
      {"id": "b", "text": "After the tests: the slowest stage always goes first"},
      {"id": "c", "text": "Order does not matter in a CI pipeline"},
      {"id": "d", "text": "On the developer laptop only, never in CI"}
    ],
    "correct": "a",
    "explanation": "Fail-fast ordering puts cheap, likely-to-fail checks first. The same total work finishes sooner for the common case of a broken change and saves runner time." },
  { "id": "d46-q2", "type": "mcq",
    "prompt": "A test fails because the code is wrong. A colleague suggests editing the expected value in the test so the pipeline turns green. What is wrong with that?",
    "options": [
      {"id": "a", "text": "The test is the specification: changing it to match the bug hides the defect and ships wrong behaviour with a green tick"},
      {"id": "b", "text": "Nothing; green is green"},
      {"id": "c", "text": "Tests cannot be edited once they are committed"},
      {"id": "d", "text": "The runner refuses changed tests"}
    ],
    "correct": "a",
    "explanation": "A green pipeline is only worth something if the tests describe the behaviour you want. Fix the code unless the requirement itself changed." }
] }
```
