---
kind: lesson
id_key: 100-days/day-49/lesson
course: 100-days-of-devops
section: day-49-artifacts-reports
section_title: "Day 49: Artifacts and test reports"
section_position: 58
title: "Day 49: Keep what a run produces and pass it between jobs"
position: 0
estimated_minutes: 50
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
    D=/home/labuser/work/day-49
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo report-lab "$D/report-lab" >/dev/null
      cd "$D/report-lab"
      mkdir -p src tests
      printf '#!/bin/bash\necho "report-lab app"\n' > src/app.sh
      printf 'readme\n' > src/README.txt
      cat > tests/run.sh <<'EOF'
    #!/bin/bash
    # ./tests/run.sh SUITE  -> writes report/SUITE.xml (JUnit style), exits 1 when a test failed.
    suite=${1:?usage: run.sh SUITE}
    cd "$(dirname "$0")/.." || exit 1
    mkdir -p report
    case "$suite" in unit) fails=1;; *) fails=0;; esac
    {
      echo '<?xml version="1.0"?>'
      echo "<testsuite name=\"$suite\" tests=\"3\" failures=\"$fails\">"
      echo "  <testcase name=\"adds\"/>"
      echo "  <testcase name=\"subtracts\"/>"
      if [ "$fails" = 1 ]; then echo "  <testcase name=\"divides\"><failure message=\"division by zero\"/></testcase>"; else echo "  <testcase name=\"divides\"/>"; fi
      echo "</testsuite>"
    } > "report/$suite.xml"
    echo "$suite: 3 tests, $fails failed"
    [ "$fails" = 0 ]
    EOF
      chmod +x tests/run.sh
      printf 'report/\ndist/\n' > .gitignore
      git add -A && git commit -qm "initial: app and report-writing test runner" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      echo "Your repository is in report-lab/. The 'unit' suite always fails (on purpose); 'integration' passes. Artifacts of a run are kept under ~/.ci/artifacts/<run id>/<name>/ in this lab." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: upload
    title: Keep the test report even when the tests fail
    points: 25
    is_stateful: true
    description: |
      Add `.gitea/workflows/ci.yml` (on every push) with one job `test` that checks out the code, runs `./tests/run.sh unit` and then uploads the directory `report/` as an artifact named `test-report`.

      The unit suite fails on purpose. The report is most needed exactly then, so the upload must still happen when the test step failed. Push and wait for the run: the job is red, but the artifact must exist.
    verification_script: |
      R=report-lab
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("ci.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished ci.yml run for the latest commit: push and wait (ci-status report-lab)"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.path|test("ci.yml"))|.jobs[]|select(.name=="test")]|length>=1 and all(.[]; .conclusion=="failure")' >/dev/null || { echo "job test should run the failing unit suite and end red"; exit 1; }
      RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("ci.yml"))][0].id')
      F=$HOME/.ci/artifacts/$RID/test-report/unit.xml
      [ -f "$F" ] || { echo "artifact test-report with unit.xml was not uploaded for this run (it must also upload after a failing step)"; exit 1; }
      grep -q '<failure message="division by zero"' "$F" || { echo "the uploaded unit.xml is not the real report"; exit 1; }
      ci-logs $R test | grep -q "^unit: 3 tests, 1 failed$" || { echo "the test step must really run ./tests/run.sh unit in the job (its output is missing from the log)"; exit 1; }
    hint_context: |
      Hint 1: the upload step is `uses: actions/upload-artifact@v4` with `with:` `name: test-report` and `path: report/`.
      Hint 2: by default a step is skipped after an earlier step failed. A condition that always runs is `if: always()`.
      Hint 3: the order is checkout, `run: ./tests/run.sh unit`, then the upload step with `if: always()`.
    explanation_context: |
      Artifacts are the files a run leaves behind: reports, logs, binaries, screenshots. Without them a failed job is a red dot and a log to scroll; with them you can open the test report, the core dump or the screenshot of the failing page. Steps after a failure are skipped unless they say otherwise, so anything that is only useful when things went wrong (reports, diagnostics) needs `if: always()` (or `if: failure()`). The check reads the stored artifact and finds the real failure element, so an empty or invented file does not pass.
    solution_script: |
      R=report-lab; D=/home/labuser/work/day-49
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
            - run: ./tests/run.sh unit
            - if: always()
              uses: actions/upload-artifact@v4
              with:
                name: test-report
                path: report/
      EOF
      git add -A; git commit -qm "ci: run unit tests and keep the report"; git push -q -f origin main
      ci-wait $R 60
  - id_key: handoff
    title: Build once, pass the package to the next job
    points: 25
    is_stateful: true
    description: |
      Add `.gitea/workflows/package.yml` (on every push) with two jobs:

      - `build`: checks out, creates `dist/app.tar.gz` from the `src/` directory with `tar czf`, writes its checksum with `(cd dist && sha256sum app.tar.gz > app.sha256)`, and uploads the directory `dist/` as the artifact `dist`.
      - `verify-package` (needs `build`): downloads the artifact `dist` into the directory `got/` (it does **not** check out or rebuild), runs `(cd got && sha256sum -c app.sha256)` and finally prints `package verified`.

      Push and wait: both jobs must be green.
    verification_script: |
      R=report-lab; D=/home/labuser/work/day-49
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/package.yml"))
      except Exception: print("cannot read .gitea/workflows/package.yml"); sys.exit(1)
      j = d.get("jobs", {})
      if "build" not in j or "verify-package" not in j: print("jobs build and verify-package are required"); sys.exit(1)
      n = j["verify-package"].get("needs", []); n = [n] if isinstance(n, str) else n
      if "build" not in n: print("verify-package must declare needs: build"); sys.exit(1)
      uses = [s.get("uses", "") for s in j["verify-package"]["steps"]]
      if not any(u.startswith("actions/download-artifact") for u in uses): print("verify-package must download the artifact with actions/download-artifact"); sys.exit(1)
      if any(u.startswith("actions/checkout") for u in uses): print("verify-package must use the downloaded package, not a fresh checkout"); sys.exit(1)
      import re
      if "sha256sum -c" not in re.sub(r"(^|\s)#.*", "", " ".join(str(s.get("run", "")) for s in j["verify-package"]["steps"])): print("verify-package must run sha256sum -c itself"); sys.exit(1)
      PY
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("package.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished package.yml run for the latest commit: push and wait"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.path|test("package.yml"))|.jobs[]|{(.name):.conclusion}]|add|(.build=="success") and (."verify-package"=="success")' >/dev/null || { echo "both jobs must succeed. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("package.yml"))|.jobs[]|{(.name):.conclusion}]')"; exit 1; }
      RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("package.yml"))][0].id')
      A=$HOME/.ci/artifacts/$RID/dist
      [ -f $A/app.tar.gz ] && [ -f $A/app.sha256 ] || { echo "artifact dist must contain app.tar.gz and app.sha256"; exit 1; }
      (cd $A && sha256sum -c app.sha256 >/dev/null 2>&1) || { echo "the checksum file does not match the uploaded package"; exit 1; }
      tar tzf $A/app.tar.gz | grep -q 'src/app.sh$' || { echo "app.tar.gz must contain the src/ files"; exit 1; }
      LOG=$(ci-logs $R verify-package)
      echo "$LOG" | grep -q "Downloaded artifact dist" || { echo "verify-package did not download the artifact dist"; exit 1; }
      echo "$LOG" | grep -q "app.tar.gz: OK" || { echo "sha256sum -c did not report app.tar.gz: OK in verify-package"; exit 1; }
      echo "$LOG" | grep -q "^package verified$" || { echo "verify-package must print: package verified"; exit 1; }
    hint_context: |
      Hint 1: `uses: actions/download-artifact@v4` with `name: dist` and `path: got` puts the files in `got/`.
      Hint 2: `needs: build` makes the second job wait; it starts on a clean workspace, so nothing from the first job is there except the artifact.
      Hint 3: `sha256sum -c app.sha256` must run in the directory that holds both files: `(cd got && sha256sum -c app.sha256)`.
    explanation_context: |
      Jobs run on separate clean workspaces, so the only way to hand a result from one job to the next is an artifact (or a registry). That is also a quality rule: the package that was built and tested is the package that is verified and later deployed, byte for byte. The checksum proves it. The check opens the stored artifact, recomputes the checksum and requires that the second job downloaded it rather than rebuilding or checking out the sources again.
    solution_script: |
      R=report-lab; D=/home/labuser/work/day-49
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/package.yml <<'EOF'
      name: package
      on: [push]
      jobs:
        build:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - run: |
                mkdir -p dist
                tar czf dist/app.tar.gz src
                (cd dist && sha256sum app.tar.gz > app.sha256)
            - uses: actions/upload-artifact@v4
              with:
                name: dist
                path: dist/
        verify-package:
          needs: build
          runs-on: ubuntu-latest
          steps:
            - uses: actions/download-artifact@v4
              with:
                name: dist
                path: got
            - run: |
                (cd got && sha256sum -c app.sha256)
                echo "package verified"
      EOF
      git add -A; git commit -qm "ci: build a package and verify it in a second job"; git push -q -f origin main
      ci-wait $R 60
  - id_key: unique-names
    title: Collect one report per suite
    points: 25
    is_stateful: true
    description: |
      Add `.gitea/workflows/suites.yml` (on every push) with a matrix job `suite` over `suite: [unit, integration]` and a final job `summary`.

      - Each matrix leg runs `./tests/run.sh <suite>` and uploads the directory `report/` as an artifact whose name includes the suite: `report-unit` and `report-integration`. (Uploading both under one fixed name fails, because artifact names must be unique per run.)
      - The `unit` suite fails on purpose. Make sure the `integration` leg still runs to completion.
      - `summary` waits for all legs even if one failed, downloads **all** artifacts of the run into `all/` (leave `name` out) and prints one line `reports: ` followed by the names of the directories in `all/`.
    verification_script: |
      R=report-lab; D=/home/labuser/work/day-49
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/suites.yml"))
      except Exception: print("cannot read .gitea/workflows/suites.yml"); sys.exit(1)
      j = d.get("jobs", {}); s = j.get("suite") or {}
      if sorted((s.get("strategy") or {}).get("matrix", {}).get("suite", [])) != ["integration", "unit"]: print("job suite needs a matrix suite: [unit, integration]"); sys.exit(1)
      if (s.get("strategy") or {}).get("fail-fast") is not False: print("set fail-fast: false so the integration leg is not cancelled"); sys.exit(1)
      if "summary" not in j: print("job summary is required"); sys.exit(1)
      if "always()" not in str(j["summary"].get("if", "")): print("summary needs if: always() so it also runs after a failed leg"); sys.exit(1)
      if not any(str(x.get("uses", "")).startswith("actions/download-artifact") and not (x.get("with") or {}).get("name") for x in j["summary"].get("steps", [])): print("summary must download all artifacts with actions/download-artifact (leave name out)"); sys.exit(1)
      PY
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("suites.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished suites.yml run for the latest commit: push and wait"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.path|test("suites.yml"))|.jobs[]|{(.name):.conclusion}]|add|(."suite (unit)"=="failure") and (."suite (integration)"=="success") and (.summary=="success")' >/dev/null || { echo "expected suite (unit) failure, suite (integration) success, summary success. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("suites.yml"))|.jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
      RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("suites.yml"))][0].id')
      for n in report-unit report-integration; do [ -f $HOME/.ci/artifacts/$RID/$n/integration.xml ] || [ -f $HOME/.ci/artifacts/$RID/$n/unit.xml ] || { echo "artifact $n is missing for this run"; exit 1; }; done
      grep -q 'failures="1"' $HOME/.ci/artifacts/$RID/report-unit/unit.xml || { echo "report-unit must hold the real unit report"; exit 1; }
      ci-logs $R summary | grep -q "^reports: .*report-integration" && ci-logs $R summary | grep -q "^reports: .*report-unit" || { echo "summary must print: reports: <names of the downloaded artifact directories>"; exit 1; }
    hint_context: |
      Hint 1: artifact names can contain expressions: `name: report-${{ matrix.suite }}`.
      Hint 2: `fail-fast: false` under `strategy:` keeps the other leg running; on the summary job use `needs: suite` and `if: always()`.
      Hint 3: `uses: actions/download-artifact@v4` with only `path: all` fetches every artifact of the run, one directory per artifact name; then `echo "reports: $(ls all | tr '\n' ' ')"` (put it in a `run: |` block, a plain YAML value cannot contain `: `).
    explanation_context: |
      In version 4 of the artifact actions each artifact name is immutable and unique within a run, so matrix legs must put their identity in the name (`report-unit`, `report-integration`). A final job that collects everything has to run even when a leg failed, otherwise the failing run is exactly the one without a summary: `if: always()`. Combined with `fail-fast: false` this gives the complete picture of a red build. The check inspects both stored reports and the summary log line, so the names must really come from the matrix.
    solution_script: |
      R=report-lab; D=/home/labuser/work/day-49
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/suites.yml <<'EOF'
      name: suites
      on: [push]
      jobs:
        suite:
          runs-on: ubuntu-latest
          strategy:
            fail-fast: false
            matrix:
              suite: [unit, integration]
          steps:
            - uses: actions/checkout@v4
            - run: ./tests/run.sh ${{ matrix.suite }}
            - if: always()
              uses: actions/upload-artifact@v4
              with:
                name: report-${{ matrix.suite }}
                path: report/
        summary:
          needs: suite
          if: always()
          runs-on: ubuntu-latest
          steps:
            - uses: actions/download-artifact@v4
              with:
                path: all
            - run: |
                echo "reports: $(ls all | tr '\n' ' ')"
      EOF
      git add -A; git commit -qm "ci: one report per suite"; git push -q -f origin main
      ci-wait $R 60
---

A job leaves behind more than a log line. Test reports, packages, coverage files and screenshots are **artifacts**: files that a run stores so that people and later jobs can use them. The repository for today is `report-lab`. In your lab, `actions/upload-artifact` and `actions/download-artifact` are local stand-ins with the same inputs as the real actions, and stored artifacts live under `~/.ci/artifacts/<run id>/<name>/`.

## Uploading, also after a failure

```yaml
- run: ./tests/run.sh unit
- if: always()
  uses: actions/upload-artifact@v4
  with:
    name: test-report
    path: report/
```

`path` takes a file, a directory or glob patterns (one per line); `if-no-files-found: error` makes an empty upload fail instead of warn; `retention-days` limits how long the server keeps it. Remember how steps behave: after a failed step the remaining steps are skipped unless they have a status function in their `if:` (`always()`, `failure()`, `success()`, `cancelled()`). Reports and diagnostics belong behind `always()`.

[[lab-task:1]]

## Passing a build between jobs

Each job starts on its own clean workspace, so jobs share nothing except what you upload and download. Build once, test and deploy that same package.

```yaml
  verify-package:
    needs: build
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: dist
          path: got
      - run: (cd got && sha256sum -c app.sha256)
```

A **checksum** ships with the package so the next stage can prove it received exactly what was built. This is the beginning of a supply chain: the thing that is deployed is the thing that was tested.

[[lab-task:2]]

## Unique names for matrix legs

Artifact names are unique within a run. A matrix whose legs all upload `report` fails on the second one ("already exists"), so the name must carry the matrix value. To gather everything, a last job downloads without a name, which creates one directory per artifact. Give it `needs: <matrix job>` and `if: always()` so it also runs when a leg is red, and set `fail-fast: false` so the other legs are not cancelled before they produce their report.

```yaml
name: report-${{ matrix.suite }}
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d49-q1", "type": "mcq",
    "prompt": "A job runs tests, then builds a screenshot of the failing page and uploads it. The screenshot is never in the run's artifacts. Why?",
    "options": [
      {"id": "a", "text": "The tests failed, so the later upload step was skipped; it needs if: always() (or failure())"},
      {"id": "b", "text": "Artifacts can only hold text files"},
      {"id": "c", "text": "The artifact must be uploaded before the tests run"},
      {"id": "d", "text": "Failed jobs cannot upload anything, ever"}
    ],
    "correct": "a",
    "explanation": "Steps after a failure are skipped by default. A status function in the condition makes the upload run anyway, which is when you need it most." },
  { "id": "d49-q2", "type": "mcq",
    "prompt": "Why does the deploy job download the package built earlier instead of building it again from the same commit?",
    "options": [
      {"id": "a", "text": "So that exactly the tested bytes are deployed; a second build could differ (timestamps, dependency drift)"},
      {"id": "b", "text": "Because building twice is forbidden"},
      {"id": "c", "text": "To make the pipeline slower on purpose"},
      {"id": "d", "text": "Jobs cannot read the source code"}
    ],
    "correct": "a",
    "explanation": "Build once, promote the same artifact. A rebuild can produce something nobody tested." }
] }
```
