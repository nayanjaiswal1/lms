---
kind: lesson
id_key: 100-days/day-46/lesson
course: 100-days-of-devops
section: day-46-ci-concepts
section_title: "Day 46: CI concepts and pipeline stages"
section_position: 55
title: "Day 46: Continuous integration, stages and fail-fast pipelines"
position: 0
estimated_minutes: 45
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
    D=/home/labuser/work/day-46
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo shop-api "$D/shop-api" >/dev/null
      cd "$D/shop-api"
      mkdir -p src tests
      cat > src/price.sh <<'EOF'
    #!/bin/bash
    # price helpers: cents in, cents out
    with_tax() { echo $(( $1 * 108 / 10 )); }
    EOF
      cat > tests/test_price.sh <<'EOF'
    #!/bin/bash
    cd "$(dirname "$0")/.." || exit 1
    # shellcheck source=src/price.sh
    source src/price.sh
    fail=0
    check() {
      got=$(with_tax "$1")
      if [ "$got" = "$2" ]; then echo "PASS with_tax $1"; else echo "FAIL with_tax $1: expected $2, got $got"; fail=1; fi
    }
    check 1000 1080
    check 250 270
    exit $fail
    EOF
      printf '.PHONY: lint test build\nlint:\n\tshellcheck -S warning src/*.sh tests/*.sh\ntest:\n\tbash tests/test_price.sh\nbuild:\n\tmkdir -p dist\n\tcp src/price.sh dist/price.sh\n\techo "built from $$(git rev-parse --short HEAD)" > dist/BUILD\n' > Makefile
      printf 'dist/\n' > .gitignore
      git add -A && git commit -qm "initial: price helper, tests and Makefile" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      cp -a tests "$D/.orig/tests"
      cat > "$D/README.txt" <<'EOF'
    Your repository is in shop-api/ (remote: the lab Gitea, user student). Pipelines are workflow files in .gitea/workflows/.
    Useful: ci-status shop-api   ci-logs shop-api [job]   ci-latest shop-api | jq
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: first-pipeline
    title: Add a pipeline that runs the tests on every push
    points: 25
    is_stateful: true
    description: |
      The repository `shop-api` (in `/home/labuser/work/day-46/shop-api`, remote on the lab Gitea) has a `Makefile` with `lint`, `test` and `build` targets, but no pipeline yet.

      Add the workflow file `.gitea/workflows/ci.yml`: it runs on every push, checks the code out and runs `make test` in a step. Commit and push it to `main`.

      The seeded code contains a bug, so the first pipeline run is expected to be **red**. That is the point: the pipeline has to run the repository's real tests and report their failure. Do not fix the bug yet.
    verification_script: |
      R=shop-api
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      J=$(ci-latest $R)
      [ "$(echo "$J" | jq '.runs|length')" -ge 1 ] || { echo "no workflow run for the latest commit on main: add .gitea/workflows/ci.yml and push"; exit 1; }
      echo "$J" | jq -e 'all(.runs[]; .status=="completed")' >/dev/null || { echo "the run is still in progress: wait a few seconds (ci-status shop-api) and check again"; exit 1; }
      echo "$J" | jq -e '[.runs[].jobs[].steps[]|select((.name|test("make test")) and .conclusion=="failure")]|length>=1' >/dev/null || { echo "expected a step that runs make test and fails (the seed code has a bug): none found"; exit 1; }
      JOB=$(echo "$J" | jq -r '[.runs[].jobs[]|select(any(.steps[]; (.name|test("make test")) and .conclusion=="failure"))][0].name')
      LOG=$(ci-logs $R "$JOB")
      echo "$LOG" | grep -q "FAIL with_tax 1000: expected 1080, got 10800" || { echo "the log does not show the real test failure: the job must run the repository's own tests with make test"; exit 1; }
      echo "$LOG" | grep -q "Makefile:.*test.*Error 1" || { echo "the log does not show make failing: run the tests with make test"; exit 1; }
    hint_context: |
      Hint 1: workflow files live in `.gitea/workflows/` and end in `.yml`. The minimum is `name`, `on: [push]` and one job with `runs-on: ubuntu-latest`.
      Hint 2: the first step is `uses: actions/checkout@v4`, otherwise the job's directory is empty and `make` finds no Makefile. The next step runs `make test`.
      Hint 3: after `git push origin main` watch the result with `ci-status shop-api` (or `ci-logs shop-api`). Wait until the run is `completed`; it shows `failure`, which is correct for now.
    explanation_context: |
      A CI pipeline is a script that a server runs on a clean checkout for every change. The value is not the green tick but the fact that the build and the tests run the same way for everybody, on every push, not only when someone remembers. The check proves the failure came from the repository's own test suite: it looks for the `make test` step and for the real `FAIL with_tax` line and the make error in the job log, so a pipeline that merely prints text cannot fake it. A red first run is normal: the pipeline did its job by catching the bug.
    solution_script: |
      R=shop-api; D=/home/labuser/work/day-46
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/ci.yml <<'EOF'
      name: ci
      on: [push]
      jobs:
        test:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - name: make test
              run: make test
      EOF
      git add -A; git commit -qm "ci: run the tests on every push"
      git push -q -f origin main
      ci-wait $R 40
  - id_key: stages
    title: Split the pipeline into lint, test and build stages
    points: 25
    is_stateful: true
    description: |
      Rebuild `.gitea/workflows/ci.yml` as three jobs that run in order: `lint` runs `make lint`, `test` runs `make test`, `build` runs `make build`. Each job checks the code out itself. `test` must wait for `lint` and `build` must wait for `test`, so a failing stage stops the later ones.

      Push it and wait for the run. The bug is still there, so you should see `lint` pass, `test` fail and `build` **skipped**.
    verification_script: |
      R=shop-api; D=/home/labuser/work/day-46
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      W=$(ls .gitea/workflows/*.yml 2>/dev/null | head -1); [ -n "$W" ] || { echo "no workflow file in .gitea/workflows/"; exit 1; }
      python3 - "$W" <<'PY' || exit 1
      import sys, yaml
      d = yaml.safe_load(open(sys.argv[1]))
      jobs = d.get("jobs", {})
      def needs(j):
          n = jobs.get(j, {}).get("needs", [])
          return [n] if isinstance(n, str) else list(n)
      for j in ("lint", "test", "build"):
          if j not in jobs: print("the workflow needs three jobs named lint, test and build (missing %s)" % j); sys.exit(1)
      if "lint" not in needs("test"): print("job test must declare needs: lint"); sys.exit(1)
      if "test" not in needs("build"): print("job build must declare needs: test"); sys.exit(1)
      PY
      J=$(ci-latest $R)
      echo "$J" | jq -e '(.runs|length)>=1 and all(.runs[]; .status=="completed")' >/dev/null || { echo "no finished run for the latest commit: push and wait (ci-status shop-api)"; exit 1; }
      echo "$J" | jq -e '[.runs[].jobs[]|{(.name):.conclusion}]|add as $c | ($c.lint=="success") and ($c.test!=null) and ($c.build==(if $c.test=="success" then "success" else "skipped" end))' >/dev/null || { echo "expected: lint ran, and build only ran when test passed (build is skipped when test fails). Got: $(echo "$J" | jq -c '[.runs[].jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
      echo "$J" | jq -e '[.runs[].jobs[]|{(.name):.}]|add as $j | ($j.test.started_at >= $j.lint.completed_at)' >/dev/null || { echo "test started before lint finished: the stages must run in order"; exit 1; }
      for s in lint test build; do
        [ "$(echo "$J" | jq -r --arg s $s '[.runs[].jobs[]|select(.name==$s)][0].conclusion')" = skipped ] && continue
        ci-logs $R $s | grep -q "make $s" || { echo "job $s does not run make $s"; exit 1; }
      done
    hint_context: |
      Hint 1: every job is a key under `jobs:`. The names matter here: `lint`, `test`, `build`.
      Hint 2: `needs: lint` on the `test` job (and `needs: test` on `build`) makes jobs wait for each other and skip when a dependency failed.
      Hint 3: jobs run in separate clean workspaces, so every job starts with its own `uses: actions/checkout@v4`. Check the outcome with `ci-status shop-api`.
    explanation_context: |
      Stages order the work from cheap to expensive: lint takes seconds, tests minutes, a build or deploy may be costly. With `needs`, a later job runs only when everything it depends on succeeded, so a failing test saves the build time and, more importantly, never produces an artifact from untested code. Jobs are isolated: separate workspaces, so anything a later job needs must be checked out again or passed explicitly (artifacts, day 49). The check reads the workflow structure and the real run: build must be skipped exactly when test failed, and test must start after lint finished.
    solution_script: |
      R=shop-api; D=/home/labuser/work/day-46
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/ci.yml <<'EOF'
      name: ci
      on: [push]
      jobs:
        lint:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - run: make lint
        test:
          needs: lint
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - run: make test
        build:
          needs: test
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - run: make build
      EOF
      git add -A; git commit -qm "ci: lint, test and build stages"
      git push -q -f origin main
      ci-wait $R 60
  - id_key: red-to-green
    title: Fix the bug the pipeline found
    points: 25
    is_stateful: true
    description: |
      The pipeline has told you what is wrong: `with_tax 1000` returns the wrong amount. Fix the bug in `src/price.sh` (not in the tests), commit and push it to `main`, and wait until all three stages of the pipeline are green.

      The check needs the latest commit on `main` to have a finished, fully green run, with the original tests still in place.
    verification_script: |
      R=shop-api; D=/home/labuser/work/day-46
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      diff -r tests $D/.orig/tests >/dev/null 2>&1 || { echo "tests/ was changed: fix the code, never the tests"; exit 1; }
      [ -z "$(git status --porcelain)" ] || { echo "uncommitted changes: commit and push to main"; exit 1; }
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '(.runs|length)>=1 and all(.runs[]; .status=="completed")' >/dev/null || { echo "the run for the latest commit is not finished: wait and check again (ci-status shop-api)"; exit 1; }
      echo "$J" | jq -e '[.runs[].jobs[]|{(.name):.conclusion}]|add as $c | $c.lint=="success" and $c.test=="success" and $c.build=="success"' >/dev/null || { echo "the pipeline is not green yet. Got: $(echo "$J" | jq -c '[.runs[].jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
      ci-logs $R test | grep -q "PASS with_tax 1000" || { echo "the test job must run the real tests"; exit 1; }
      [ "$(bash -c 'source src/price.sh; with_tax 1000')" = 1080 ] || { echo "with_tax 1000 should be 1080"; exit 1; }
    hint_context: |
      Hint 1: read the failing test output with `ci-logs shop-api test`; it prints the expected and the got values.
      Hint 2: 8 percent tax on cents is `amount * 108 / 100`. Look at the divisor in `src/price.sh`.
      Hint 3: `git add -A && git commit -m "fix: ..." && git push origin main`, then `ci-status shop-api` until the run is completed and every job says success.
    explanation_context: |
      This is the loop CI exists for: change, push, get an objective answer in a minute. The tests are the specification, so the fix goes into the code; editing a failing test to match the bug would turn the pipeline green and the product wrong. The check compares `tests/` with the pristine copy and requires that the latest commit on `main` is exactly the one that was built and found green.
    solution_script: |
      R=shop-api; D=/home/labuser/work/day-46
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      rm -rf tests; cp -a $D/.orig/tests tests
      sed -i 's|\* 108 / 10 ))|* 108 / 100 ))|' src/price.sh
      git add -A; git commit -qm "fix: sales tax is 8 percent (divide by 100)" || git commit -q --allow-empty -m "fix: rerun"
      git push -q -f origin main
      ci-wait $R 60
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
