---
kind: lesson
id_key: 100-days/day-50/lesson
course: 100-days-of-devops
section: day-50-secrets-variables
section_title: "Day 50: Secrets and variables in CI"
section_position: 59
title: "Day 50: Keep credentials out of the repository and out of the logs"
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
    D=/home/labuser/work/day-50
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      T="lab_$(head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \n')"
      printf '%s' "$T" > "$D/.orig/token"
      printf '%s\n' "$T" > "$D/token.txt"
      ci-repo secrets-lab "$D/secrets-lab" >/dev/null
      cd "$D/secrets-lab"
      H=$(printf '%s' "$T" | sha256sum | cut -d' ' -f1)
      cat > call-api.sh <<EOF
    #!/bin/bash
    # Pretends to call an API: succeeds only for the right token (compares a SHA-256).
    [ -n "\${API_TOKEN:-}" ] || { echo "API_TOKEN is not set" >&2; exit 2; }
    want=$H
    got=\$(printf '%s' "\$API_TOKEN" | sha256sum | cut -d' ' -f1)
    if [ "\$got" = "\$want" ]; then echo "token ok (\${#API_TOKEN} characters)"; else echo "token rejected" >&2; exit 1; fi
    EOF
      chmod +x call-api.sh
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/leaky.yml <<'EOF'
    name: leaky
    on: workflow_dispatch
    jobs:
      leak:
        runs-on: ubuntu-latest
        steps:
          - name: encode
            env:
              API_TOKEN: ${{ secrets.API_TOKEN }}
            run: |
              ENC=$(printf '%s' "$API_TOKEN" | base64 -w0)
              echo "encoded token: $ENC"
              echo "encoded length ${#ENC}"
    EOF
      printf '# secrets-lab\n' > README.md
      git add -A && git commit -qm "initial: api caller and a leaky workflow" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      cat > "$D/README.txt" <<'EOF'
    Repository: secrets-lab/. The value to store as the secret API_TOKEN is in token.txt (it is a stand-in for a real credential).
    Secrets API:   PUT  /api/v1/repos/student/secrets-lab/actions/secrets/NAME    {"data":"value"}
    Variables API: POST /api/v1/repos/student/secrets-lab/actions/variables/NAME  {"value":"value"}
    (use ci-curl -H 'Content-Type: application/json' http://127.0.0.1:3300...)
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: secret
    title: Store a secret and use it in a workflow
    points: 25
    is_stateful: true
    description: |
      `call-api.sh` in the repository needs the environment variable `API_TOKEN` and only succeeds with the right token. The right value is in `/home/labuser/work/day-50/token.txt`.

      1. Store the value as the repository **secret** `API_TOKEN` through the Gitea API (see `README.txt`).
      2. Add `.gitea/workflows/use-secret.yml` (on every push) with one job `call` that checks out the code and runs `./call-api.sh` with `API_TOKEN` set from the secret **in the `env:` of that step**.

      Push and wait for a green run. The token itself must never appear in a repository file or in a log.
    verification_script: |
      R=secrets-lab; D=/home/labuser/work/day-50
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      T=$(cat $D/.orig/token)
      ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/actions/secrets | jq -e 'any(.[]; .name=="API_TOKEN")' >/dev/null || { echo "the secret API_TOKEN does not exist in the repository settings"; exit 1; }
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/use-secret.yml"))
      except Exception: print("cannot read .gitea/workflows/use-secret.yml"); sys.exit(1)
      steps = ((d.get("jobs") or {}).get("call") or {}).get("steps") or []
      ok = any("secrets.API_TOKEN" in str((s.get("env") or {}).get("API_TOKEN", "")) and "call-api.sh" in s.get("run", "") for s in steps)
      if not ok: print("job call needs a step that runs ./call-api.sh with env API_TOKEN: ${{ secrets.API_TOKEN }}"); sys.exit(1)
      PY
      ENC=$(printf '%s' "$T" | base64 -w0); HEX=$(printf '%s' "$T" | od -An -tx1 | tr -d ' \n'); REV=$(printf '%s' "$T" | rev)
      if grep -qE 'API_TOKEN=' .gitea/workflows/use-secret.yml; then echo "set API_TOKEN only through the env: block of the step, never inside the script"; exit 1; fi
      if git grep -qF -e "$T" -e "$ENC" -e "$HEX" -e "$REV" -- . || git log -p --all | grep -qF -e "$T" -e "$ENC" -e "$HEX" -e "$REV"; then echo "the token value is stored in the repository (a file or a commit): secrets belong in the secret store"; exit 1; fi
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("use-secret.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green use-secret.yml run for the latest commit: push and wait (ci-status secrets-lab)"; exit 1; }
      LOG=$(ci-logs $R call)
      echo "$LOG" | grep -q "^token ok (36 characters)$" || { echo "the job must run ./call-api.sh with the real token (expected 'token ok (36 characters)')"; exit 1; }
      echo "$LOG" | grep -q "$T" && { echo "the token appears in the log"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: `ci-curl -H 'Content-Type: application/json' -X PUT http://127.0.0.1:3300/api/v1/repos/student/secrets-lab/actions/secrets/API_TOKEN -d "{\"data\":\"$(cat /home/labuser/work/day-50/token.txt)\"}"` (204 or 201 means stored). The secret value can never be read back, only replaced.
      Hint 2: in the workflow, `env:` of the step: `API_TOKEN: ${{ secrets.API_TOKEN }}`; the step's `run:` is `./call-api.sh`.
      Hint 3: do not commit `token.txt` or paste the value into the YAML; the check searches the files and the whole history for it.
    explanation_context: |
      Secrets are values the server keeps encrypted and hands to a job only when a workflow asks for them with `${{ secrets.NAME }}`. They are write-only: nobody, including you, can read one back through the interface. The runner masks the exact value in logs (it prints `***`). Passing a secret through the `env:` of the one step that needs it keeps its reach small; a secret in a file, a commit or a workflow is public the moment the repository is, and git history keeps it even after the file is deleted. The check searches the files and the whole history for the value and requires the real call to have succeeded.
    solution_script: |
      R=secrets-lab; D=/home/labuser/work/day-50
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
      ci-curl -sf -H 'Content-Type: application/json' -X PUT http://127.0.0.1:3300/api/v1/repos/student/$R/actions/secrets/API_TOKEN -d "{\"data\":\"$(cat $D/.orig/token)\"}" >/dev/null
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/use-secret.yml <<'EOF'
      name: use-secret
      on: [push]
      jobs:
        call:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - name: call the api
              env:
                API_TOKEN: ${{ secrets.API_TOKEN }}
              run: ./call-api.sh
      EOF
      git add -A; git commit -qm "ci: call the api with the stored secret"; git push -q -f origin main
      ci-wait $R 60
  - id_key: variable
    title: Use a variable for non-secret configuration
    points: 20
    is_stateful: true
    description: |
      Not everything is a secret. Create the repository **variable** `REGION` with the value `eu-west-1` through the API, and add `.gitea/workflows/show-vars.yml` (on every push) with a job `show` that prints `region=<value>` using the `vars` context (do not type the value in the YAML).

      Push and wait for a green run. Unlike a secret, a variable's value is shown in the log.
    verification_script: |
      R=secrets-lab; D=/home/labuser/work/day-50
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/actions/variables | jq -e 'any(.[]; .name=="REGION" and (.data // .value)=="eu-west-1")' >/dev/null || { echo "the variable REGION with the value eu-west-1 does not exist"; exit 1; }
      F=.gitea/workflows/show-vars.yml
      [ -f $F ] || { echo "cannot read $F"; exit 1; }
      grep -q 'vars.REGION' $F || { echo "use the vars context: \${{ vars.REGION }}"; exit 1; }
      grep -q 'eu-west-1' $F && { echo "do not type the value in the workflow: read it from vars"; exit 1; }
      python3 - <<'PY' || exit 1
      import yaml, re, sys
      d = yaml.safe_load(open(".gitea/workflows/show-vars.yml")); ok = False
      def vmap(e): return {k for k, v in (e or {}).items() if "vars.REGION" in str(v)}
      for s in d["jobs"]["show"]["steps"]:
          names = vmap(d.get("env")) | vmap(d["jobs"]["show"].get("env")) | vmap(s.get("env"))
          for line in str(s.get("run", "")).splitlines():
              line = re.sub(r"(^|\s)#.*", "", line)
              if "region=" in line and (re.search(r"\$\{\{\s*vars\.REGION\s*\}\}", line) or any(re.search(r"\$\{?%s\b" % n, line) for n in names)): ok = True
      if not ok: print("the line that prints region= must take the value from vars.REGION (directly or through an env variable)"); sys.exit(1)
      PY
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("show-vars.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green show-vars.yml run for the latest commit: push and wait"; exit 1; }
      ci-logs $R show | grep -q "^region=eu-west-1$" || { echo "the log must show: region=eu-west-1"; exit 1; }
    hint_context: |
      Hint 1: `ci-curl -H 'Content-Type: application/json' -X POST http://127.0.0.1:3300/api/v1/repos/student/secrets-lab/actions/variables/REGION -d '{"value":"eu-west-1"}'`.
      Hint 2: in the workflow `run: echo "region=${{ vars.REGION }}"`.
      Hint 3: if the variable already exists, use `-X PUT` to update it instead of `POST`.
    explanation_context: |
      Variables hold plain configuration (a region, a feature flag, a registry name) that should be changeable without editing code and is not sensitive. Unlike secrets they are readable in the settings and printed unmasked in logs. Choosing correctly matters: putting configuration in secrets makes logs unreadable (`***` everywhere), putting a credential in a variable publishes it. The check reads the variable through the API and demands that the workflow reads it from the `vars` context instead of repeating the value.
    solution_script: |
      R=secrets-lab; D=/home/labuser/work/day-50
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      U=http://127.0.0.1:3300/api/v1/repos/student/$R/actions/variables/REGION
      ci-curl -sf -H 'Content-Type: application/json' -X PUT $U -d '{"value":"eu-west-1"}' >/dev/null 2>&1 || ci-curl -sf -H 'Content-Type: application/json' -X POST $U -d '{"value":"eu-west-1"}' >/dev/null
      cat > .gitea/workflows/show-vars.yml <<'EOF'
      name: show-vars
      on: [push]
      jobs:
        show:
          runs-on: ubuntu-latest
          steps:
            - run: echo "region=${{ vars.REGION }}"
      EOF
      git add -A; git commit -qm "ci: print the region variable"; git push -q -f origin main
      ci-wait $R 60
  - id_key: masking
    title: Stop a derived secret from leaking into the log
    points: 30
    is_stateful: true
    description: |
      The workflow `.gitea/workflows/leaky.yml` (started by hand) turns the secret into base64 and prints it. The runner only masks the **exact** secret value, so the derived value is printed in clear text.

      Run it once to see the leak (start it with the `workflow_dispatch` API call, see the hints). Then fix the workflow so the encoded value is **masked or no longer printed**, but the step still computes it and prints `encoded length 48`. Commit, push and start the fixed workflow by hand again. The latest manual run on the new commit must not contain the token or its base64 form anywhere in its log.
    verification_script: |
      R=secrets-lab; D=/home/labuser/work/day-50
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      T=$(cat $D/.orig/token); ENC=$(printf '%s' "$T" | base64 -w0)
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your fix to origin main"; exit 1; }
      grep -q 'secrets.API_TOKEN' .gitea/workflows/leaky.yml && grep -q 'base64' .gitea/workflows/leaky.yml && grep -q '\${#' .gitea/workflows/leaky.yml || { echo "keep computing the value from the secret and printing its length with \${#...}"; exit 1; }
      grep -q 'encoded length 48' .gitea/workflows/leaky.yml && { echo "do not type the length: compute it"; exit 1; }
      python3 - <<'PY' || exit 1
      import re, sys
      ln = [re.sub(r"(^|\s)#.*", "", l) for l in open(".gitea/workflows/leaky.yml") if "encoded length" in l]
      if not ln or not all("${#" in l for l in ln): print("the encoded length line must compute the length with ${#...}"); sys.exit(1)
      PY
      [ "$(git rev-parse HEAD)" != "$(cat $D/.orig/seed-sha)" ] || { echo "fix leaky.yml, commit and push it"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("leaky.yml")))]|length>=1' >/dev/null || { echo "start leaky.yml by hand on the new commit (workflow_dispatch API call)"; exit 1; }
      echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("leaky.yml")))]|all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "the manual run is not finished or failed: check ci-status secrets-lab"; exit 1; }
      LOG=$(ci-logs $R leak)
      echo "$LOG" | grep -q "^encoded length 48$" || { echo "the step must still compute the value and print: encoded length 48"; exit 1; }
      echo "$LOG" | grep -qF "$ENC" && { echo "the base64 form of the token is still visible in the log"; exit 1; }
      echo "$LOG" | grep -qF "$T" && { echo "the token is visible in the log"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: start it with `ci-curl -H 'Content-Type: application/json' -X POST http://127.0.0.1:3300/api/v1/repos/student/secrets-lab/actions/workflows/leaky.yml/dispatches -d '{"ref":"main"}'`, then read it with `ci-logs secrets-lab leak`.
      Hint 2: a workflow command registers extra values to hide: `echo "::add-mask::$ENC"`, printed before the value is shown anywhere. The simplest fix is not to print the value at all.
      Hint 3: keep `echo "encoded length ${#ENC}"` in the step; after your fix commit and push, then dispatch `leaky.yml` again so there is a manual run on the new commit.
    explanation_context: |
      Masking works by comparing log output with the registered secret values, so a base64, URL-encoded, reversed or sliced version of a secret is just text to the runner and appears in clear. The defence is to not print derived values, and when you must handle them, to register them with `::add-mask::` before first use. Better still, avoid creating derived copies at all. Logs are read by many people and kept for a long time; a leaked credential has to be treated as compromised and rotated, deleting the log does not help. The check searches the whole log for both the token and its base64 form.
    solution_script: |
      R=secrets-lab; D=/home/labuser/work/day-50
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      cat > .gitea/workflows/leaky.yml <<'EOF'
      name: leaky
      on: workflow_dispatch
      jobs:
        leak:
          runs-on: ubuntu-latest
          steps:
            - name: encode
              env:
                API_TOKEN: ${{ secrets.API_TOKEN }}
              run: |
                ENC=$(printf '%s' "$API_TOKEN" | base64 -w0)
                echo "::add-mask::$ENC"
                echo "encoded token: $ENC"
                echo "encoded length ${#ENC}"
      EOF
      git add -A; git commit -qm "ci: mask the derived secret" || git commit -q --allow-empty -m "ci: rerun"
      git push -q -f origin main
      sleep 2
      ci-curl -sf -H 'Content-Type: application/json' -X POST http://127.0.0.1:3300/api/v1/repos/student/$R/actions/workflows/leaky.yml/dispatches -d '{"ref":"main"}'
      sleep 3
      ci-wait $R 60
---

A pipeline needs credentials: a token to publish a package, a key to deploy, a password for a test database. Handling them wrongly is one of the most common ways teams leak access. Today you use the two stores a CI server gives you, **secrets** (confidential) and **variables** (plain configuration), and you learn where secrets leak anyway. The repository is `secrets-lab`; the API examples are in `README.txt`.

## Secrets: write-only, scoped, masked

A secret is created in the repository (or organisation) settings, or through the API, and is read in a workflow as `${{ secrets.NAME }}`. Three properties matter: it cannot be read back (only replaced), it exists in the job only when the workflow references it, and the runner replaces its exact value in logs with `***`.

```yaml
- name: call the api
  env:
    API_TOKEN: ${{ secrets.API_TOKEN }}
  run: ./call-api.sh
```

Set it in the `env:` of the single step that needs it, not for the whole workflow. Never write the value into a file, a commit, an image or a command-line argument (arguments show up in process lists and error messages). A secret that was ever committed must be treated as leaked even after deleting the file: rotate it.

[[lab-task:1]]

## Variables: configuration you can read

Variables use `${{ vars.NAME }}` and are intended for non-sensitive settings: regions, endpoints, feature switches, names of registries. They show up unmasked in the settings and in logs, which is what you want for something you have to debug. A useful rule: if leaking it would hurt, it is a secret; otherwise it is a variable, and it stays out of the code so one workflow can run with different settings per repository or environment.

[[lab-task:2]]

## Where secrets leak anyway

Masking is a string comparison, nothing smarter. These leak although the secret is "protected": a base64 or hex or URL-encoded copy, a substring, a value split over several lines, `set -x` (shell tracing prints the expanded command), an error message that echoes a request header, and a debug step that dumps the environment (`env`, `printenv`). Defences: do not print derived values, turn off tracing around secret use, register derived values with the workflow command `::add-mask::VALUE`, and prefer short-lived credentials issued per run over long-lived ones. Also remember that a workflow can be changed by anyone who can push a branch, so secrets must not be exposed to code from untrusted forks (day 52).

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d50-q1", "type": "mcq",
    "prompt": "A job prints the output of 'echo $TOKEN | base64'. The log shows the full base64 text although TOKEN is a secret. Why was it not masked?",
    "options": [
      {"id": "a", "text": "Masking compares output with the exact secret value; an encoded copy is a different string"},
      {"id": "b", "text": "Base64 output is never logged"},
      {"id": "c", "text": "Secrets are only masked on weekdays"},
      {"id": "d", "text": "The runner masks only values shorter than 8 characters"}
    ],
    "correct": "a",
    "explanation": "The runner has no idea that the text is derived from a secret. Do not print derived values, or register them with ::add-mask::." },
  { "id": "d50-q2", "type": "mcq",
    "prompt": "Which of these belongs in a variable rather than a secret?",
    "options": [
      {"id": "a", "text": "The name of the cloud region the app is deployed to"},
      {"id": "b", "text": "A database password"},
      {"id": "c", "text": "A private signing key"},
      {"id": "d", "text": "An API token for the registry"}
    ],
    "correct": "a",
    "explanation": "A region is configuration: harmless to show, and easier to debug when visible. The others would give access if leaked." }
] }
```
