---
kind: lesson
id_key: 100-days/day-48/lesson
course: 100-days-of-devops
section: day-48-matrix-caching
section_title: "Day 48: Matrix builds and caching"
section_position: 57
title: "Day 48: Run one job many ways and stop repeating slow work"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-ci:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-48
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo matrix-lab "$D/matrix-lab" >/dev/null
      cd "$D/matrix-lab"
      cat > check.sh <<'EOF'
    #!/bin/bash
    # Prints the combination it runs under. Known bug: strict mode breaks under the Kolkata time zone.
    echo "check tz=${TZ:-unset} mode=${MODE:-unset}"
    if [ "${TZ:-}" = "Asia/Kolkata" ] && [ "${MODE:-}" = "strict" ]; then
      echo "ERROR: strict mode cannot handle a half-hour offset" >&2
      exit 1
    fi
    echo ok
    EOF
      chmod +x check.sh
      cat > install.sh <<'EOF'
    #!/bin/bash
    # Pretends to download dependencies (the lab has no internet).
    echo "downloading dependencies"
    mkdir -p .cache/deps
    while read -r name ver; do echo "$name $ver" > ".cache/deps/$name"; done < deps.lock
    echo "installed $(ls .cache/deps | wc -l) packages"
    EOF
      chmod +x install.sh
      printf 'alpha 1.0\nbeta 2.1\ngamma 0.9\n' > deps.lock
      printf '# matrix-lab\n' > README.md
      printf '.cache/\n' > .gitignore
      git add -A && git commit -qm "initial: check script, dependency list" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      echo "Your repository is in matrix-lab/. Helpers: ci-status matrix-lab, ci-logs matrix-lab '<job name>', ci-latest matrix-lab" > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: matrix
    title: Run the check across a matrix
    points: 25
    is_stateful: true
    description: |
      Add `.gitea/workflows/matrix.yml` (on every push) with one job `test` that checks the code out and runs `./check.sh` with the environment variables `TZ` and `MODE` taken from a **matrix**:

      - `tz`: `UTC`, `Asia/Kolkata`, `America/New_York`
      - `mode`: `fast`, `strict`
      - **exclude** the combination `America/New_York` + `strict`
      - **include** one extra combination: `Pacific/Auckland` + `fast`

      That makes six jobs. Name the matrix keys `tz` and `mode`. Push and wait for the run to finish; `check.sh` has a bug that fails one combination, so the run is red. Do not fix it.
    verification_script: |
      R=matrix-lab; D=/home/labuser/work/day-48
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/matrix.yml"))
      except Exception: print("cannot read .gitea/workflows/matrix.yml"); sys.exit(1)
      m = ((d.get("jobs") or {}).get("test") or {}).get("strategy", {}).get("matrix")
      if not m: print("job test needs strategy: matrix:"); sys.exit(1)
      if not {"tz", "mode"} <= set(m.keys()): print("name the matrix keys tz and mode"); sys.exit(1)
      if sorted(m["tz"]) != sorted(["UTC", "Asia/Kolkata", "America/New_York"]) or sorted(m["mode"]) != ["fast", "strict"]: print("tz and mode need exactly the listed values"); sys.exit(1)
      if not any(e.get("tz") == "America/New_York" and e.get("mode") == "strict" for e in m.get("exclude", [])): print("exclude America/New_York + strict"); sys.exit(1)
      if not any(e.get("tz") == "Pacific/Auckland" and e.get("mode") == "fast" for e in m.get("include", [])): print("include Pacific/Auckland + fast"); sys.exit(1)
      PY
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("matrix.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished matrix.yml run for the latest commit: push and wait (ci-status matrix-lab)"; exit 1; }
      GOT=$(echo "$J" | jq -r '[.runs[]|select(.path|test("matrix.yml"))|.jobs[].name]|map(gsub(" ";""))|unique|join(",")')
      WANT="test(fast,America/New_York),test(fast,Asia/Kolkata),test(fast,Pacific/Auckland),test(fast,UTC),test(strict,Asia/Kolkata),test(strict,UTC)"
      [ "$GOT" = "$WANT" ] || { echo "the six jobs are wrong. Got: $GOT"; exit 1; }
      for tz in UTC Asia/Kolkata; do
        ci-logs $R "test (fast, $tz)" | grep -q "check tz=$tz mode=fast" || { echo "job test (fast, $tz) does not run ./check.sh with TZ and MODE from the matrix"; exit 1; }
      done
    hint_context: |
      Hint 1: `strategy:` then `matrix:` under the job. Lists of values give the cross product; `exclude:` and `include:` are lists of maps next to them.
      Hint 2: read the values with `${{ matrix.tz }}` and `${{ matrix.mode }}` and pass them as environment: `env:` on the step with `TZ: ${{ matrix.tz }}` and `MODE: ${{ matrix.mode }}`.
      Hint 3: the job names become `test (fast, UTC)` and so on (keys are sorted by name), one per combination. `ci-status matrix-lab` lists them with their results.
    explanation_context: |
      A matrix runs the same job once per combination of values, so one definition covers several runtimes, operating systems or settings. `exclude` removes combinations that make no sense, `include` adds special ones (or extra variables to a combination). The cost is multiplicative: 3 by 2 values already means six jobs, so keep matrices small and meaningful. The check reads the job list that the server created from your matrix, so a hand-written list of six jobs would not have the matrix job names.
    solution_script: |
      R=matrix-lab; D=/home/labuser/work/day-48
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/matrix.yml <<'EOF'
      name: matrix
      on: [push]
      jobs:
        test:
          runs-on: ubuntu-latest
          strategy:
            matrix:
              tz: [UTC, Asia/Kolkata, America/New_York]
              mode: [fast, strict]
              exclude:
                - tz: America/New_York
                  mode: strict
              include:
                - tz: Pacific/Auckland
                  mode: fast
          steps:
            - uses: actions/checkout@v4
            - name: check
              env:
                TZ: ${{ matrix.tz }}
                MODE: ${{ matrix.mode }}
              run: ./check.sh
      EOF
      git add -A; git commit -qm "ci: matrix of time zones and modes"; git push -q -f origin main
      ci-wait $R 60
  - id_key: failfast
    title: See every failure, not only the first
    points: 20
    is_stateful: true
    description: |
      With the default behaviour the first failing job cancels the jobs that have not finished. Change `matrix.yml` so that **all six combinations always run to completion**, push it, and wait for the run.

      The outcome must be: exactly one job failed (`test (strict, Asia/Kolkata)`), the other five succeeded, and none was cancelled or skipped.
    verification_script: |
      R=matrix-lab; D=/home/labuser/work/day-48
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      d = yaml.safe_load(open(".gitea/workflows/matrix.yml"))
      if (d["jobs"]["test"].get("strategy") or {}).get("fail-fast") is not False: print("set strategy.fail-fast: false"); sys.exit(1)
      PY
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] && git diff --quiet HEAD -- .gitea/workflows/matrix.yml || { echo "commit and push the change to origin main: the check reads the run of the pushed commit"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("matrix.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished matrix.yml run for the latest commit: push and wait (ci-status matrix-lab)"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.path|test("matrix.yml"))|.jobs[]|{(.name):.conclusion}]|add as $c | ($c|length)==6 and ($c["test (strict, Asia/Kolkata)"]=="failure") and ([$c[]|select(.=="success")]|length)==5' >/dev/null || { echo "expected 5 successes and only test (strict, Asia/Kolkata) failed. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("matrix.yml"))|.jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
    hint_context: |
      Hint 1: the setting belongs to the `strategy:` block, next to `matrix:`.
      Hint 2: the key is `fail-fast` and the value is `false`.
      Hint 3: after pushing, `ci-status matrix-lab` should show five jobs `success` and `test (strict, Asia/Kolkata)` as `failure`; nothing `cancelled` or `skipped`.
    explanation_context: |
      `fail-fast` defaults to true: as soon as one matrix job fails, the others are cancelled. That saves minutes when you only want a verdict, but it hides information: a failure in one environment and a pass in the others is a very different bug from a failure everywhere. Set `fail-fast: false` when you need the full picture; `max-parallel` limits how many run at the same time. The matrix bug here only shows with strict mode in one time zone, which is exactly what a matrix exists to find.
    solution_script: |
      R=matrix-lab; D=/home/labuser/work/day-48
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      grep -q 'fail-fast' .gitea/workflows/matrix.yml || sed -i '/^    strategy:/a\      fail-fast: false' .gitea/workflows/matrix.yml
      git add -A; git commit -qm "ci: let every matrix job finish" || git commit -q --allow-empty -m "ci: rerun"
      git push -q -f origin main
      ci-wait $R 60
  - id_key: cache
    title: Cache dependencies by the hash of their lock file
    points: 30
    is_stateful: true
    description: |
      Add `.gitea/workflows/cache.yml` (on every push) with one job `deps` that:

      1. checks the code out;
      2. restores a cache (`actions/cache/restore@v4`) for the path `.cache/deps` with the key `deps-` followed by `hashFiles('deps.lock')`, and the fallback prefix `deps-` in `restore-keys`;
      3. runs `./install.sh` in a step named `install` **only when the exact key was not found** (`steps.<id>.outputs.cache-hit`);
      4. saves the cache (`actions/cache/save@v4`) with the same key.

      Then push three separate commits after the workflow itself: one that changes only `README.md` (the cache hits and `install` is skipped), then one that changes `deps.lock` (an exact miss that still restores the older cache through the prefix, then installs again).
    verification_script: |
      R=matrix-lab; D=/home/labuser/work/day-48
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      sed -E 's/(^|[[:space:]])#.*//' .gitea/workflows/cache.yml 2>/dev/null | grep -q "hashFiles('deps.lock')" || { echo "the cache key must use hashFiles('deps.lock') in .gitea/workflows/cache.yml"; exit 1; }
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
      U=http://127.0.0.1:3300/api/v1/repos/student/$R
      miss=0; hit=0; part=0
      for id in $(ci-curl -sf $U/actions/runs | jq -r '.workflow_runs[]|select((.path|test("cache.yml")) and .status=="completed" and .conclusion=="success")|.id'); do
        jid=$(ci-curl -sf $U/actions/runs/$id/jobs | jq -r '[.jobs[]|select(.name=="deps")][0].id // empty'); [ -n "$jid" ] || continue
        L=$(ci-curl -sf $U/actions/jobs/$jid/logs)
        if echo "$L" | grep -q "Cache not found" && echo "$L" | grep -q "^[0-9TZ:.-]* downloading dependencies" && echo "$L" | grep -q "Cache saved with key"; then miss=1; fi
        if echo "$L" | grep -q "Cache hit occurred on the primary key" && ! echo "$L" | grep -q "downloading dependencies"; then hit=1; fi
        if echo "$L" | grep -q "Cache restored from key: deps-" && echo "$L" | grep -q "downloading dependencies" && echo "$L" | grep -q "Cache saved with key"; then part=1; fi
      done
      [ $miss = 1 ] || { echo "no run with a cache miss that installs and saves (the first run of the workflow)"; exit 1; }
      [ $hit = 1 ] || { echo "no run where the exact key hit and install was skipped: push a commit that only changes README.md"; exit 1; }
      [ $part = 1 ] || { echo "no run that restored an older cache through restore-keys and then installed: push a commit that changes deps.lock"; exit 1; }
    hint_context: |
      Hint 1: `uses: actions/cache/restore@v4` with `id: c` and a `with:` block containing `path`, `key` and `restore-keys`; the key is `deps-${{ hashFiles('deps.lock') }}`.
      Hint 2: the install step has `if: steps.c.outputs.cache-hit != 'true'`. After it, `uses: actions/cache/save@v4` with the same `path` and `key`.
      Hint 3: the cache is keyed by the hash of `deps.lock`: changing `README.md` keeps the key (hit), changing `deps.lock` changes it (miss, but the prefix `deps-` still finds the previous cache). Watch the logs with `ci-logs matrix-lab deps`.
    explanation_context: |
      A cache stores the result of slow, repeatable work between runs. The key decides when it is valid: derive it from the inputs of that work (the lock file), so that unchanged inputs hit and changed inputs miss. `restore-keys` are prefixes tried in order when the exact key is missing; they give a starting point (an almost-right cache) at the cost of possibly stale files, so the install step still runs and the new result is saved under the new key. Keys are immutable: saving to an existing key does nothing, which is why a cache key must change when the content should. The check classifies the real runs of your workflow by their logs: a miss that installs, an exact hit that skips the install, and a partial hit that installs again.
    solution_script: |
      R=matrix-lab; D=/home/labuser/work/day-48
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/cache.yml <<'EOF'
      name: cache
      on: [push]
      jobs:
        deps:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - id: c
              uses: actions/cache/restore@v4
              with:
                path: .cache/deps
                key: deps-${{ hashFiles('deps.lock') }}
                restore-keys: |
                  deps-
            - name: install
              if: steps.c.outputs.cache-hit != 'true'
              run: ./install.sh
            - uses: actions/cache/save@v4
              with:
                path: .cache/deps
                key: deps-${{ hashFiles('deps.lock') }}
      EOF
      git add -A; git commit -qm "ci: cache dependencies"; git push -q origin main
      ci-wait $R 60
      echo "more words" >> README.md; git commit -qam "docs: readme"; git push -q origin main
      ci-wait $R 60
      echo "delta 3.0" >> deps.lock; git commit -qam "deps: add delta"; git push -q origin main
      ci-wait $R 60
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
