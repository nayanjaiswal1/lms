---
kind: lesson
id_key: 100-days/day-47/lesson
course: 100-days-of-devops
section: day-47-workflow-syntax
section_title: "Day 47: Workflow syntax"
section_position: 56
title: "Day 47: Triggers, contexts, conditions and manual runs"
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
    D=/home/labuser/work/day-47
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo site-docs "$D/site-docs" >/dev/null
      cd "$D/site-docs"
      mkdir -p docs src
      printf '# Guide\n\nHow to use the site.\n' > docs/guide.md
      printf '#!/bin/bash\necho "serving the site"\n' > src/app.sh
      printf '# site-docs\n' > README.md
      git add -A && git commit -qm "initial: docs and app" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      echo "Your repository is in site-docs/. Workflows go in .gitea/workflows/. Helpers: ci-status site-docs, ci-logs site-docs [job], ci-latest site-docs" > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: triggers
    title: Run a workflow only when the documentation changes
    points: 25
    is_stateful: true
    description: |
      Add `.gitea/workflows/docs.yml` that runs on pushes to the branch `main`, but **only** when a file under `docs/` changed (use a `paths` filter). It has one job, `check-docs`, with a step that prints `docs changed`.

      Then prove the filter works with two separate pushes after the workflow commit: first a commit that changes only `docs/guide.md`, then a commit that changes only `src/app.sh`. Push each commit on its own. The documentation commit must get a run, the source commit must not.
    verification_script: |
      R=site-docs; D=/home/labuser/work/day-47
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, glob, sys
      fs = [f for f in glob.glob(".gitea/workflows/*.yml")]
      if not fs: print("no workflow file in .gitea/workflows/"); sys.exit(1)
      ok = False
      for f in fs:
          d = yaml.safe_load(open(f)); on = d.get(True, d.get("on", {}))
          push = on.get("push") if isinstance(on, dict) else None
          if isinstance(push, dict) and "check-docs" in (d.get("jobs") or {}):
              br = push.get("branches", []); pa = push.get("paths", [])
              if br == ["main"] or br == "main":
                  if any(p.startswith("docs/") for p in ([pa] if isinstance(pa, str) else pa)): ok = True
      if not ok: print("expected on.push with branches: [main], a paths filter for docs/** and a job named check-docs"); sys.exit(1)
      PY
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
      SEED=$(cat $D/.orig/seed-sha)
      RUNS=$(ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/actions/runs | jq -r '.workflow_runs[]|select(.status=="completed")|.head_sha' | sort -u)
      docs=0; src=0
      for c in $(git rev-list --reverse $SEED..HEAD); do
        files=$(git diff-tree --no-commit-id --name-only -r $c)
        if echo "$files" | grep -q '^docs/' ; then
          echo "$RUNS" | grep -q "^$c$" || { echo "commit ${c:0:7} changed docs/ but has no finished run"; exit 1; }
          docs=1
        elif [ -n "$files" ] && ! echo "$files" | grep -q '^\.gitea/'; then
          echo "$RUNS" | grep -q "^$c$" && { echo "commit ${c:0:7} did not touch docs/ but the workflow ran: the paths filter is missing or too wide"; exit 1; }
          src=1
        fi
      done
      [ $docs = 1 ] || { echo "no commit that changes docs/ after the workflow was added"; exit 1; }
      [ $src = 1 ] || { echo "no commit that changes only source files after the workflow was added"; exit 1; }
    hint_context: |
      Hint 1: a filter is written under the event: `on:` then `push:` then `branches: [main]` and `paths: ['docs/**']`.
      Hint 2: give the job the id `check-docs` (the key under `jobs:`). Commit the workflow first, then change `docs/guide.md`, commit and `git push origin main`; then change `src/app.sh`, commit and push again.
      Hint 3: a push that touches several files runs the workflow if any file matches the filter. Check with `ci-status site-docs`: only the docs commit should show a run.
    explanation_context: |
      Triggers decide when work happens, and a well-chosen trigger saves minutes and money: a typo fix in the docs does not need the full build. `paths` (and `paths-ignore`) compare the changed files of the push with glob patterns, `branches` and `tags` filter by ref. Each push is evaluated on its own head commit, which is why the two changes must be separate pushes. The check walks the commits you made after the starting point and compares them with the runs the server recorded, so it tests the filter's behaviour instead of just reading the YAML.
    solution_script: |
      R=site-docs; D=/home/labuser/work/day-47
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/docs.yml <<'EOF'
      name: docs
      on:
        push:
          branches: [main]
          paths: ['docs/**']
      jobs:
        check-docs:
          runs-on: ubuntu-latest
          steps:
            - run: echo docs changed
      EOF
      git add -A; git commit -qm "ci: docs workflow"; git push -q -f origin main
      echo "More details." >> docs/guide.md; git commit -qam "docs: more details"; git push -q origin main
      ci-wait $R 40
      echo "# tweak" >> src/app.sh; git commit -qam "app: tweak"; git push -q origin main
      sleep 4
  - id_key: contexts
    title: Use contexts, env and conditions
    points: 25
    is_stateful: true
    description: |
      Add `.gitea/workflows/info.yml`, which runs on every push and has one job `info` with an `env:` block at workflow level setting `DEPLOY_ENV: staging`, and these three steps (in this order):

      1. a step named `context` printing exactly `ref=<ref> actor=<actor> env=<DEPLOY_ENV>` where the three values come from the **expressions** `github.ref`, `github.actor` and `env.DEPLOY_ENV` (do not type the values);
      2. a step named `main-only` that prints `on main` and runs only when `github.ref` equals `refs/heads/main`;
      3. a step named `pr-only` that prints `on pull request` and runs only when `github.event_name` equals `pull_request`.

      Push to `main` and wait for the run: `context` and `main-only` succeed, `pr-only` is **skipped**.
    verification_script: |
      R=site-docs; D=/home/labuser/work/day-47
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/info.yml"))
      except Exception as e: print("cannot read .gitea/workflows/info.yml"); sys.exit(1)
      steps = d["jobs"]["info"]["steps"]; by = {s.get("name"): s for s in steps}
      if str((d.get("env") or {}).get("DEPLOY_ENV")) != "staging": print("set env: DEPLOY_ENV: staging at workflow level"); sys.exit(1)
      c = by.get("context", {}).get("run", "")
      for e in ("github.ref", "github.actor", "env.DEPLOY_ENV"):
          if "${{" not in c or e not in c: print("step context must use the expression %s" % e); sys.exit(1)
      import re
      lit = re.sub(r"\$\{\{.*?\}\}", "", c)
      if any(v in lit for v in ("refs/heads", "student", "staging")): print("step context types a value instead of printing the expression: use only the expressions"); sys.exit(1)
      if "refs/heads/main" not in str(by.get("main-only", {}).get("if", "")) or "github.ref" not in str(by["main-only"]["if"]): print("main-only needs an if: comparing github.ref with refs/heads/main"); sys.exit(1)
      if "pull_request" not in str(by.get("pr-only", {}).get("if", "")) or "github.event_name" not in str(by["pr-only"]["if"]): print("pr-only needs an if: comparing github.event_name with pull_request"); sys.exit(1)
      PY
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("info.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished info.yml run for the latest commit: push and wait (ci-status site-docs)"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.path|test("info.yml"))|.jobs[]|select(.name=="info")|.steps[]|{(.name|sub("^Run ";"")):.conclusion}]|add|(.context=="success") and (."main-only"=="success") and (."pr-only"=="skipped")' >/dev/null || { echo "expected context and main-only to succeed and pr-only to be skipped. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("info.yml"))|.jobs[]|select(.name=="info")|.steps[]|{(.name):.conclusion}]')"; exit 1; }
      LOG=$(ci-logs $R info)
      echo "$LOG" | grep -q "^ref=refs/heads/main actor=student env=staging$" || { echo "the context step must print: ref=refs/heads/main actor=student env=staging"; exit 1; }
      echo "$LOG" | grep -q "^on main$" || { echo "main-only did not print 'on main'"; exit 1; }
    hint_context: |
      Hint 1: contexts are read with `${{ ... }}`: `${{ github.ref }}`, `${{ github.actor }}` and `${{ env.DEPLOY_ENV }}`.
      Hint 2: `if:` takes an expression without the braces: `if: github.ref == 'refs/heads/main'`. Steps whose condition is false are skipped, not failed.
      Hint 3: step names are set with `name:`; the check reads them from the run, so write them exactly: `context`, `main-only`, `pr-only`. The `env:` block sits at the top level of the file, next to `on:` and `jobs:`.
    explanation_context: |
      Expressions `${{ }}` are evaluated by the server before a step runs, against contexts: `github` (event, ref, actor, sha), `env`, `vars`, `secrets`, `matrix`, `steps`, `needs`. `if:` is the gate for a step or job; a false condition produces a **skipped** step, which is not a failure. Because the check wants the real values in the log, a hard-coded echo does not pass: it reads your YAML for the expressions, and it reads the run for the result. The `pull_request` step is skipped on a push, which is exactly how one workflow can serve several events.
    solution_script: |
      R=site-docs; D=/home/labuser/work/day-47
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/info.yml <<'EOF'
      name: info
      on: [push]
      env:
        DEPLOY_ENV: staging
      jobs:
        info:
          runs-on: ubuntu-latest
          steps:
            - name: context
              run: echo "ref=${{ github.ref }} actor=${{ github.actor }} env=${{ env.DEPLOY_ENV }}"
            - name: main-only
              if: github.ref == 'refs/heads/main'
              run: echo "on main"
            - name: pr-only
              if: github.event_name == 'pull_request'
              run: echo "on pull request"
      EOF
      git add -A; git commit -qm "ci: info workflow"; git push -q -f origin main
      ci-wait $R 40
  - id_key: dispatch
    title: Add a manual trigger with inputs
    points: 25
    is_stateful: true
    description: |
      Add `.gitea/workflows/deploy.yml` with the trigger `workflow_dispatch` and two inputs: `target` (type `choice`, options `staging` and `prod`, default `staging`) and `dry_run` (type `boolean`, default `false`). One job `deploy` has a step that prints `deploy target=<target> dry_run=<dry_run>` using the `inputs` context.

      Push it, then start a **manual run** on `main` with `target=prod` and `dry_run=true` through the Gitea API (see the hints) and wait for it to finish.
    verification_script: |
      R=site-docs; D=/home/labuser/work/day-47
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/deploy.yml"))
      except Exception: print("cannot read .gitea/workflows/deploy.yml"); sys.exit(1)
      on = d.get(True, d.get("on", {}))
      wd = on.get("workflow_dispatch") if isinstance(on, dict) else None
      if not isinstance(wd, dict) or "inputs" not in wd: print("workflow_dispatch needs an inputs block"); sys.exit(1)
      t = wd["inputs"].get("target", {}); b = wd["inputs"].get("dry_run", {})
      if t.get("type") != "choice" or sorted(t.get("options", [])) != ["prod", "staging"] or t.get("default") != "staging": print("input target must be a choice of staging and prod with default staging"); sys.exit(1)
      if b.get("type") != "boolean" or b.get("default") not in (False, "false"): print("input dry_run must be a boolean with default false"); sys.exit(1)
      if "inputs.target" not in open(".gitea/workflows/deploy.yml").read(): print("use the inputs context in the step"); sys.exit(1)
      PY
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main first"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("deploy.yml")))]|length>=1' >/dev/null || { echo "no manual (workflow_dispatch) run of deploy.yml for the latest commit: start one through the API"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("deploy.yml")))]|all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "the manual run is not finished or failed: wait and check ci-status site-docs"; exit 1; }
      ci-logs $R deploy | grep -q "^deploy target=prod dry_run=true$" || { echo "the log must show: deploy target=prod dry_run=true (start the run with those inputs)"; exit 1; }
    hint_context: |
      Hint 1: `on:` then `workflow_dispatch:` then `inputs:` with one key per input; each has `description`, `type`, `default` and, for a choice, `options`.
      Hint 2: read an input with `${{ inputs.target }}` and `${{ inputs.dry_run }}`.
      Hint 3: start the run with `ci-curl -H 'Content-Type: application/json' -X POST http://127.0.0.1:3300/api/v1/repos/student/site-docs/actions/workflows/deploy.yml/dispatches -d '{"ref":"main","inputs":{"target":"prod","dry_run":"true"}}'` (HTTP 204 means accepted). The web page of a real forge has a Run workflow button that sends the same request.
    explanation_context: |
      `workflow_dispatch` lets a human (or another system) start a workflow on demand and pass typed inputs; it is how deployments, rollbacks and maintenance jobs are usually exposed. The inputs are validated against the declared type and options. The check requires a run whose **event** is `workflow_dispatch` for the current commit and a log with your inputs, so pushing a commit that merely echoes the text does not count: that run's event is `push`.
    solution_script: |
      R=site-docs; D=/home/labuser/work/day-47
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/deploy.yml <<'EOF'
      name: deploy
      on:
        workflow_dispatch:
          inputs:
            target:
              description: where to deploy
              type: choice
              options: [staging, prod]
              default: staging
            dry_run:
              description: only print what would happen
              type: boolean
              default: false
      jobs:
        deploy:
          runs-on: ubuntu-latest
          steps:
            - run: echo "deploy target=${{ inputs.target }} dry_run=${{ inputs.dry_run }}"
      EOF
      git add -A; git commit -qm "ci: manual deploy workflow"; git push -q -f origin main
      sleep 3
      ci-curl -sf -H 'Content-Type: application/json' -X POST http://127.0.0.1:3300/api/v1/repos/student/$R/actions/workflows/deploy.yml/dispatches -d '{"ref":"main","inputs":{"target":"prod","dry_run":"true"}}'
      sleep 3
      ci-wait $R 40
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
