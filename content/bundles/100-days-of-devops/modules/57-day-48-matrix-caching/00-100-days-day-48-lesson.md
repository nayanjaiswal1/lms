---
kind: lesson
stable_key: 100-days/day-48/lesson
course: 100-days-of-devops
section: day-48-matrix-caching
section_title: 'Day 48: Matrix builds and caching'
section_position: 57
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 48: Run one job many ways and stop repeating slow work'
estimated_minutes: 55
source:
  - original
---

A pipeline earns its keep by being fast and by covering more than your own laptop. Two tools do that: a **matrix** runs one job in many configurations at once, and a **cache** stops you repeating slow work that did not change. The repository is `matrix-lab`; helpers are `ci-status matrix-lab` and `ci-logs matrix-lab '<job name>'` (job names with spaces need quotes).

## A matrix of jobs

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        tz: [UTC, Asia/Kolkata]
        mode: [fast, strict]
        exclude:
          - tz: Asia/Kolkata
            mode: strict
        include:
          - tz: Pacific/Auckland
            mode: fast
    steps:
      - uses: actions/checkout@v4
      - env:
          TZ: ${{ matrix.tz }}
        run: ./check.sh
```

The server creates one job per combination (the cross product of the lists), named `test (fast, UTC)`. `exclude` removes combinations, `include` adds new ones or extra variables. The matrix context (`matrix.tz`) holds the values of the current job. Typical uses: language versions, operating systems, database versions, feature flags. Remember the multiplication: every extra value multiplies the number of jobs.

[[lab-task:1]]

## Failing fast, or not

By default a matrix is **fail-fast**: the first failed job cancels the others. That is a good default when you only need a verdict, and a poor one when you want to know where it breaks. `strategy.fail-fast: false` lets everything finish; `max-parallel: 2` limits concurrency. A failure only in some cells of the matrix is a precise clue: here, only strict mode under one time zone.

[[lab-task:2]]

## Caching dependencies

Jobs start from a clean machine, so each run downloads and installs the same dependencies again. A **cache** saves a directory under a **key** and restores it in the next run.

```yaml
- id: c
  uses: actions/cache/restore@v4
  with:
    path: .cache/deps
    key: deps-${{ hashFiles('deps.lock') }}
    restore-keys: |
      deps-
- run: ./install.sh
  if: steps.c.outputs.cache-hit != 'true'
- uses: actions/cache/save@v4
  with:
    path: .cache/deps
    key: deps-${{ hashFiles('deps.lock') }}
```

`hashFiles()` hashes the lock file, so the key changes exactly when the dependencies change. `cache-hit` is `true` only for an exact key match. `restore-keys` are prefixes: if the exact key is missing, the newest cache whose key starts with the prefix is restored, which gives a head start. Rules of thumb: keys are immutable, caches are an optimization (the pipeline must work without them), and never cache secrets or build outputs you would publish.

In real GitHub Actions the combined `actions/cache` action restores at the start of a job and saves at the end by itself; the split `restore` and `save` forms used here do the same work explicitly.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d48-q1", "type": "mcq",
    "prompt": "A matrix has os: [linux, mac, windows] and node: [18, 20, 22]. How many jobs does it create, before any exclude or include?",
    "options": [
      {"id": "a", "text": "9: the cross product of the two lists"},
      {"id": "b", "text": "6: the lists are added together"},
      {"id": "c", "text": "3: the length of the longest list"},
      {"id": "d", "text": "1: matrices run sequentially in a single job"}
    ],
    "correct": "a",
    "explanation": "Every value of one key is combined with every value of the others. This is why matrices grow quickly." },
  { "id": "d48-q2", "type": "mcq",
    "prompt": "Your cache key is the fixed text 'deps-v1'. You add a new dependency to the lock file. What happens in the next run?",
    "options": [
      {"id": "a", "text": "The old cache is restored by the exact key and the new dependency is missing, because the key did not change with the content"},
      {"id": "b", "text": "The cache is rebuilt automatically because the lock file changed"},
      {"id": "c", "text": "The run fails because the key is invalid"},
      {"id": "d", "text": "The cache key is regenerated from the commit hash"}
    ],
    "correct": "a",
    "explanation": "A key must be derived from the inputs of the cached work, for example hashFiles of the lock file. A constant key produces a stale cache forever." }
] }
```
