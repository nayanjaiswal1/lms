---
kind: lesson
id_key: 100-days/day-55/lesson
course: 100-days-of-devops
section: day-55-debugging-pipelines
section_title: "Day 55: Pipeline as code review and debugging failed runs"
section_position: 65
title: "Day 55: Read a broken pipeline, find the real defect, fix it"
position: 0
estimated_minutes: 60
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
    D=/home/labuser/work/day-55
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo broken-pipe "$D/broken-pipe" >/dev/null
      cd "$D/broken-pipe"
      mkdir -p .gitea/workflows
      printf '1.2.3\n' > VERSION
      cat > lib.sh <<'EOF'
    #!/bin/bash
    # tiny library under test
    add() { echo $(( $1 + $2 )); }
    double() { echo $(( $1 * 2 + 1 )); }
    EOF
      cat > run-tests.sh <<'EOF'
    #!/bin/bash
    cd "$(dirname "$0")" || exit 1
    # shellcheck source=lib.sh
    source ./lib.sh
    fail=0
    t() { if [ "$1" = "$2" ]; then echo "PASS $3"; else echo "FAIL $3: expected $1, got $2"; fail=$((fail + 1)); fi; }
    t 3 "$(add 1 2)" add
    t 8 "$(double 4)" double
    echo "$fail failed"
    [ "$fail" = 0 ]
    EOF
      chmod +x lib.sh run-tests.sh
      cat > .gitea/workflows/build.yml <<'EOF'
    name: build
    on: [push]
    jobs:
      lint:
        runs-on: ubuntu-latest
        steps:
          - uses: actions/checkout@v4
          - run: shellcheck -S warning ./*.sh
      test:
        needs: [lnt]
        runs-on: ubuntu-lastest
        strategy:
          matrix:
            mode: [fast, slow]
        steps:
          - uses: actions/checkout@v4
          - run: echo "mode=${{ matrix.mod }}"
      package:
        needs: test
        runs-on: ubuntu-latest
        steps:
          - run: echo packaging
    EOF
      cat > .gitea/workflows/tests.yml <<'EOF'
    name: tests
    on: [push]
    jobs:
      unit:
        runs-on: ubuntu-latest
        steps:
          - uses: actions/checkout@v4
          - name: run tests
            run: ./run-tests.sh | tee test.log
          - name: summary
            run: tail -n 2 test.log
    EOF
      cat > .gitea/workflows/deploy.yml <<'EOF'
    name: deploy
    on: [push]
    jobs:
      version:
        runs-on: ubuntu-latest
        steps:
          - uses: actions/checkout@v4
          - id: v
            run: echo "version=$(cat VERSION)"
      deploy:
        needs: version
        runs-on: ubuntu-latest
        steps:
          - run: echo "deploying release-${{ needs.version.outputs.version }}"
    EOF
      printf '# broken-pipe\n\nThree workflows, three different defects.\n' > README.md
      git add -A && git commit -qm "initial: three workflows that do not do what they should" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      cp run-tests.sh "$D/.orig/run-tests.sh"
      cat > "$D/README.txt" <<'EOF'
    Repository: broken-pipe/ with three workflows (build.yml, tests.yml, deploy.yml), each with its own defect.
    Tools: ci-status, ci-logs, actionlint .gitea/workflows/FILE, shellcheck, yamllint.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: lint-workflow
    title: Find the typos with a workflow linter
    points: 25
    is_stateful: true
    description: |
      `build.yml` does not run properly: look at `ci-status broken-pipe` (a job may never start, or the whole workflow may be ignored) and run `actionlint .gitea/workflows/build.yml`.

      Fix **every** problem the linter reports, without removing a job: the jobs must still be `lint`, `test` (a matrix over `fast` and `slow`) and `package`, in that order of dependency (`test` needs `lint`, `package` needs `test`). The `test` job must print `mode=<fast or slow>`. Push, wait, and get a green run; `actionlint` must report nothing.
    verification_script: |
      R=broken-pipe; D=/home/labuser/work/day-55
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      OUT=$(actionlint -no-color .gitea/workflows/build.yml 2>&1) || { echo "actionlint still reports problems:"; echo "$OUT" | head -8; exit 1; }
      python3 - <<'PY' || exit 1
      import yaml, sys
      d = yaml.safe_load(open(".gitea/workflows/build.yml")); j = d["jobs"]
      for n in ("lint", "test", "package"):
          if n not in j: print("job %s is missing: do not remove jobs" % n); sys.exit(1)
      def needs(n):
          x = j[n].get("needs", []); return [x] if isinstance(x, str) else x
      if needs("test") != ["lint"] or needs("package") != ["test"]: print("test must need lint and package must need test"); sys.exit(1)
      m = j["test"].get("strategy", {}).get("matrix", {}).get("mode")
      if sorted(m or []) != ["fast", "slow"]: print("test needs the matrix mode: [fast, slow]"); sys.exit(1)
      import re
      if "shellcheck" not in re.sub(r"(^|\s)#.*", "", " ".join(str(s.get("run", "")) for s in j["lint"].get("steps", []))): print("job lint must still run shellcheck"); sys.exit(1)
      PY
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("build.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green build.yml run for the latest commit: push and wait (ci-status broken-pipe)"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.path|test("build.yml"))|.jobs[].name]|(index("lint")!=null) and (index("test (fast)")!=null) and (index("test (slow)")!=null) and (index("package")!=null)' >/dev/null || { echo "the run must contain the jobs lint, test (fast), test (slow) and package"; exit 1; }
      for m in fast slow; do ci-logs $R "test ($m)" | grep -q "^mode=$m$" || { echo "job test ($m) must print mode=$m"; exit 1; }; done
    hint_context: |
      Hint 1: `actionlint` prints file, line, column and the rule for each finding. Fix one at a time and run it again.
      Hint 2: three of the findings are spelling mistakes: a job name in `needs`, the runner label (the platform only knows `ubuntu-latest`; an unknown label means no runner ever picks the job up) and a context property (`matrix.mode`, not `matrix.mod`).
      Hint 3: if `actionlint` is clean but the run is still stuck or red, read `ci-status broken-pipe` and `ci-logs broken-pipe lint`; the lint job also runs `shellcheck`.
    explanation_context: |
      Most pipeline bugs are not logic bugs but typos in names that the platform cannot check for you at push time: a misspelled `needs` target makes the workflow invalid (silently ignored by some servers), a runner label that no runner offers leaves a job queued forever, and an undefined context property is replaced by an empty string. A linter such as actionlint knows the schema and the available contexts and finds all of these in seconds, without running anything: add it to the pipeline itself (a job that fails on findings) and to the local pre-commit hooks. The check requires the linter to be clean and the real run to prove each job ran.
    solution_script: |
      R=broken-pipe; D=/home/labuser/work/day-55
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      cat > .gitea/workflows/build.yml <<'EOF'
      name: build
      on: [push]
      jobs:
        lint:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - run: shellcheck -S warning ./*.sh
        test:
          needs: [lint]
          runs-on: ubuntu-latest
          strategy:
            matrix:
              mode: [fast, slow]
          steps:
            - uses: actions/checkout@v4
            - run: echo "mode=${{ matrix.mode }}"
        package:
          needs: test
          runs-on: ubuntu-latest
          steps:
            - run: echo packaging
      EOF
      git add -A; git commit -qm "ci: fix the typos in build.yml"; git push -q -f origin main
      ci-wait $R 80
  - id_key: hidden-failure
    title: Make a failing test visible, then fix the code
    points: 30
    is_stateful: true
    description: |
      `tests.yml` is **green**, but the tests fail: look at `ci-logs broken-pipe unit`. The step pipes the test output through `tee`, and a shell pipeline reports the status of its *last* command, so the failure is lost.

      1. Make the job honour failures: use `set -o pipefail` for the shell of that step (or `defaults.run.shell: bash -eo pipefail {0}` for the workflow). The run turns red.
      2. Fix the bug in `lib.sh` that the tests found. Do not change `run-tests.sh`.

      Push and wait: the run is green, the log shows `PASS double` and `0 failed`.
    verification_script: |
      R=broken-pipe; D=/home/labuser/work/day-55
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, re, sys
      d = yaml.safe_load(open(".gitea/workflows/tests.yml"))
      txt = [str((((d.get("defaults") or {}).get("run")) or {}).get("shell", ""))]
      for j in (d.get("jobs") or {}).values():
          txt.append(str((((j.get("defaults") or {}).get("run")) or {}).get("shell", "")))
          for s in j.get("steps") or []: txt += [str(s.get("shell", "")), re.sub(r"(^|\s)#.*", "", str(s.get("run", "")))]
      if not any("pipefail" in t for t in txt): print("tests.yml does not enable pipefail (a shell: setting or set -o pipefail in the step script): a failing test must fail the step"); sys.exit(1)
      PY
      grep -q 'tee' .gitea/workflows/tests.yml && grep -q 'run-tests.sh' .gitea/workflows/tests.yml || { echo "keep running ./run-tests.sh | tee test.log in tests.yml (fix the shell options, do not remove the pipe)"; exit 1; }
      grep -qE '\|\|[[:space:]]*(true|:)' .gitea/workflows/tests.yml && { echo "do not hide the exit status with || true"; exit 1; }
      cmp -s run-tests.sh $D/.orig/run-tests.sh || { echo "run-tests.sh was changed: fix the library, not the tests"; exit 1; }
      [ "$(bash -c 'source ./lib.sh; double 4')" = 8 ] || { echo "double 4 must give 8"; exit 1; }
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("tests.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green tests.yml run for the latest commit: push and wait"; exit 1; }
      LOG=$(ci-logs $R unit)
      echo "$LOG" | grep -q "^PASS double$" && echo "$LOG" | grep -q "^0 failed$" || { echo "the log must show PASS double and 0 failed"; exit 1; }
    hint_context: |
      Hint 1: in a `run:` block write `set -o pipefail` before the pipeline; or give the step `shell: bash -eo pipefail {0}`. The default shell of a run step is `bash -e {0}` without pipefail.
      Hint 2: with pipefail the run turns red and the log of `unit` shows `FAIL double: expected 8, got 9`.
      Hint 3: `double` in `lib.sh` multiplies by two and then adds one; remove the extra term.
    explanation_context: |
      In a pipeline `a | b` the exit status is that of `b`, unless `set -o pipefail` is on, so `./run-tests.sh | tee test.log` is green even when the tests fail. Hidden failures like this one are worse than red builds because everybody believes the green tick. Typical fixes: enable pipefail for CI shells, avoid needless pipes (`./run-tests.sh > test.log` then show the file), and read the logs of green builds from time to time. After the failure is visible, the cure is in the code and the tests stay as they are: the check compares `run-tests.sh` with the original and looks for the real passing lines in the log.
    solution_script: |
      R=broken-pipe; D=/home/labuser/work/day-55
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      cat > .gitea/workflows/tests.yml <<'EOF'
      name: tests
      on: [push]
      defaults:
        run:
          shell: bash -eo pipefail {0}
      jobs:
        unit:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - name: run tests
              run: ./run-tests.sh | tee test.log
            - name: summary
              run: tail -n 2 test.log
      EOF
      cat > lib.sh <<'EOF'
      #!/bin/bash
      # tiny library under test
      add() { echo $(( $1 + $2 )); }
      double() { echo $(( $1 * 2 )); }
      EOF
      cp $D/.orig/run-tests.sh run-tests.sh
      git add -A; git commit -qm "ci: fail on pipeline errors and fix double()"; git push -q -f origin main
      ci-wait $R 80
  - id_key: outputs
    title: Pass a value between jobs with outputs
    points: 30
    is_stateful: true
    description: |
      `deploy.yml` prints `deploying release-` with nothing after it: the second job never receives the version. The first job computes it with `echo "version=..."`, which only writes to the log.

      Fix it the supported way: the step writes `version=<content of VERSION>` to the file named by `$GITHUB_OUTPUT`, the job `version` declares `outputs: version: ${{ steps.v.outputs.version }}`, and `deploy` reads `${{ needs.version.outputs.version }}`. Do not type the version into the workflow. Push, wait, and see `deploying release-1.2.3`.
    verification_script: |
      R=broken-pipe; D=/home/labuser/work/day-55
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      grep -q '1\.2\.3' .gitea/workflows/deploy.yml && { echo "do not type the version in the workflow: read it from the VERSION file"; exit 1; }
      python3 - <<'PY' || exit 1
      import yaml, sys
      d = yaml.safe_load(open(".gitea/workflows/deploy.yml")); j = d["jobs"]
      o = (j.get("version") or {}).get("outputs") or {}
      if "steps.v.outputs.version" not in str(o.get("version", "")): print("job version needs outputs: version: ${{ steps.v.outputs.version }}"); sys.exit(1)
      st = [s for s in j["version"]["steps"] if s.get("id") == "v"]
      if not st or "GITHUB_OUTPUT" not in st[0].get("run", ""): print("step v must write to $GITHUB_OUTPUT"); sys.exit(1)
      if "needs.version.outputs.version" not in str(j["deploy"]["steps"]): print("deploy must read needs.version.outputs.version"); sys.exit(1)
      import re
      ok = False
      for s in j["deploy"]["steps"]:
          names = [k for k, v in (s.get("env") or {}).items() if "needs.version.outputs.version" in str(v)]
          for line in str(s.get("run", "")).splitlines():
              line = re.sub(r"(^|\s)#.*", "", line)
              if "deploying" in line and ("needs.version.outputs.version" in line or any(re.search(r"\$\{?%s\b" % n, line) for n in names)): ok = True
      if not ok: print("the deploying line must print the version it got from needs.version.outputs.version"); sys.exit(1)
      PY
      [ "$(cat VERSION)" = 1.2.3 ] || { echo "VERSION must stay 1.2.3"; exit 1; }
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("deploy.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green deploy.yml run for the latest commit: push and wait"; exit 1; }
      ci-logs $R deploy | grep -q "^deploying release-1.2.3$" || { echo "the deploy job must print: deploying release-1.2.3"; exit 1; }
    hint_context: |
      Hint 1: the step: `run: echo "version=$(cat VERSION)" >> "$GITHUB_OUTPUT"` (keep `id: v`).
      Hint 2: under the job `version:` add `outputs:` then `version: ${{ steps.v.outputs.version }}`.
      Hint 3: the second job already uses `needs: version`; its step reads `${{ needs.version.outputs.version }}`. Check the result with `ci-logs broken-pipe deploy`.
    explanation_context: |
      Jobs are isolated, so a value computed in one job reaches another only through declared **outputs**. A step publishes values by appending `name=value` lines to the file whose path is in `$GITHUB_OUTPUT`; the job maps them under `outputs:`; dependent jobs read `needs.<job>.outputs.<name>`. Printing `name=value` to the log (the old `::set-output` habit) does nothing. The dangerous part is that the broken pipeline stayed green and deployed `release-` with an empty version: always assert that a value is non-empty before using it, for example with `: "${VERSION:?}"`. The check requires the three parts of the wiring and the real value in the deploy log.
    solution_script: |
      R=broken-pipe; D=/home/labuser/work/day-55
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      cat > .gitea/workflows/deploy.yml <<'EOF'
      name: deploy
      on: [push]
      jobs:
        version:
          runs-on: ubuntu-latest
          outputs:
            version: ${{ steps.v.outputs.version }}
          steps:
            - uses: actions/checkout@v4
            - id: v
              run: echo "version=$(cat VERSION)" >> "$GITHUB_OUTPUT"
        deploy:
          needs: version
          runs-on: ubuntu-latest
          steps:
            - run: echo "deploying release-${{ needs.version.outputs.version }}"
      EOF
      git add -A; git commit -qm "ci: pass the version through job outputs"; git push -q -f origin main
      ci-wait $R 80
---

Writing a pipeline is half of the work; the other half is reading one that does not work. Most defects are small: a misspelled name, a missing flag, a value that never arrives. They stay in place because the pipeline is red, or worse, green. Today you review three broken workflows in `broken-pipe` and fix them. Your tools are `ci-status broken-pipe`, `ci-logs broken-pipe <job>`, `actionlint`, `shellcheck` and `yamllint`.

## A method for a failed or stuck run

1. **State** the symptom exactly: no run, a run stuck in waiting, a red job, a green job with wrong output.
2. **Locate** it: which workflow, which job, which step (`ci-status`).
3. **Read** the log from the first error, not the last line (`ci-logs`).
4. **Reproduce** locally: the commands in `run:` are plain shell. If the logic lives in scripts, run them in a clean clone.
5. **Change one thing**, push, observe. Keep the fix in the repository, not in the settings of the server.

Four families explain most cases: **syntax** (YAML errors, unknown keys, unknown job names), **environment** (wrong runner label, missing tool, missing checkout, different working directory), **data flow** (a value that is not passed on, a secret that is empty in a fork), and **timing** (a dependency on another job or a service that is not ready yet).

## Static checks before you push

`actionlint` knows the workflow schema, the contexts that exist at each place and it runs `shellcheck` on your `run:` scripts. It finds in seconds what costs a push, a wait and a log read per typo: misspelled `needs` targets, unknown runner labels, undefined `matrix` and `steps` properties, wrong expression syntax, unquoted shell variables.

```bash
actionlint .gitea/workflows/build.yml
yamllint .gitea/workflows/
```

Run it as the first job of the pipeline itself and as a git hook, so a broken workflow never reaches the server.

[[lab-task:1]]

## The green pipeline that lies

The worst failure is the one nobody sees. In a shell `a | b` returns the status of `b`, so `./tests | tee log` succeeds even when the tests fail. Set `pipefail` for CI shells, avoid pipes that you do not need, and when you review a pipeline ask of every step: if this command failed, would the job notice? Other quiet defects: `|| true` appended to a command, `continue-on-error: true` left in from a debugging session, tests that run zero cases and "pass", and steps that print a message instead of exiting non-zero.

```yaml
defaults:
  run:
    shell: bash -eo pipefail {0}
```

[[lab-task:2]]

## Values between jobs

A job is a separate machine, so nothing flows between jobs by itself. A step writes `name=value` to the file `$GITHUB_OUTPUT`, the job exposes it under `outputs:`, and the consumer reads `needs.<job>.outputs.<name>`. If you only `echo name=value`, the value exists only as text in the log, and the consumer silently gets an empty string. Guard important values: fail early when they are empty, for example `: "${VERSION:?no version}"` in the consuming step.

```yaml
  version:
    outputs:
      version: ${{ steps.v.outputs.version }}
    steps:
      - id: v
        run: echo "version=$(cat VERSION)" >> "$GITHUB_OUTPUT"
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d55-q1", "type": "mcq",
    "prompt": "A job step runs 'pytest | tee report.txt' with the default shell (bash -e). Two tests fail. What does the job report and why?",
    "options": [
      {"id": "a", "text": "Success: the pipeline's exit status is the one of tee, which succeeded; pipefail is needed to see the failure"},
      {"id": "b", "text": "Failure: bash -e stops at the first failing command anywhere in a pipeline"},
      {"id": "c", "text": "Failure: tee copies the exit status of the command it reads from"},
      {"id": "d", "text": "Skipped, because the output was redirected"}
    ],
    "correct": "a",
    "explanation": "Without pipefail only the last command of a pipeline counts. This is why hidden failures happen in otherwise careful pipelines." },
  { "id": "d55-q2", "type": "mcq",
    "prompt": "Job B uses needs.A.outputs.version and prints an empty value. Job A has a step with 'echo version=1.2.3'. What is missing?",
    "options": [
      {"id": "a", "text": "The step must append the line to $GITHUB_OUTPUT and job A must map it under outputs:"},
      {"id": "b", "text": "Job B must run first"},
      {"id": "c", "text": "The version must be stored in a secret"},
      {"id": "d", "text": "Nothing: outputs are read from the log automatically"}
    ],
    "correct": "a",
    "explanation": "Only values written to the output file and exposed in outputs: travel to other jobs. Printing is just logging." }
] }
```
