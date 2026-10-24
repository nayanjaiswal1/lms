---
kind: lesson
id_key: 100-days/day-87/lesson
course: 100-days-of-devops
section: day-87-secrets
section_title: "Day 87: Secrets management"
section_position: 104
title: "Day 87: Find leaked secrets, move them out and purge the history"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sec:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-87
    mkdir -p "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      export GIT_AUTHOR_NAME=Dev GIT_AUTHOR_EMAIL=dev@example.test GIT_COMMITTER_NAME=Dev GIT_COMMITTER_EMAIL=dev@example.test
      mkdir -p "$D/shop"; cd "$D/shop"
      git init -q -b main
      git config user.name Dev; git config user.email dev@example.test
      c() { GIT_AUTHOR_DATE="2026-01-0$1T10:00:00Z" GIT_COMMITTER_DATE="2026-01-0$1T10:00:00Z" git commit -qm "$2"; }
      printf 'def total(items):\n    return sum(items)\n' > shop.py
      git add .; c 1 "initial shop"
      # planted fake secrets are assembled at run time so no scanner flags this source file
      DBP=hunter2-Prod-pw; K1=AKIA; K2=J4Q7XN2PLB5RTM3K; S1=wJk8Zq3Lp0xVn5; S2=TbR9sYc2HdFg7MeUa1WoIu4PyK; T1=ghp_; T2=1a2B3c4D5e6F7g8H9i0JkLmNoPqRsTuVwXyZ
      cat > config.py <<EOT
    AWS_ACCESS_KEY_ID = "${K1}${K2}"
    AWS_SECRET_ACCESS_KEY = "${S1}${S2}"
    DB_URL = "postgres://shop:${DBP}@db.internal:5432/shop"
    EOT
      git add .; c 2 "add config"
      cat > deploy.sh <<EOT
    #!/bin/sh
    git clone https://x-access-token:${T1}${T2}@github.com/acme/shop.git
    EOT
      git add .; c 3 "add deploy script"
      printf 'def total(items):\n    return round(sum(items), 2)\n' > shop.py
      git add .; c 4 "round totals"
      # blobs that carry secrets in history, so a check can prove they are really gone
      { git rev-parse HEAD~2:config.py; git rev-parse HEAD~1:deploy.sh; } > "$D/.orig/blobs.txt"
      cd "$D"; cp -a shop .orig/shop
      cat > README.txt <<'EOT'
    Day 87: shop/ is a git repository with a history problem. Work inside it with
    git and gitleaks. A pristine copy lives in .orig/ for the checks; leave it alone.
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: detect
    title: Scan the whole history for secrets
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-87/shop` is a git repository. Scan it with `gitleaks` and save the JSON report to `/home/labuser/work/day-87/leaks.json`.

      The report must cover the full history, not only the files you can see today. Pass `--source` the repository and ask for `--report-format json --report-path leaks.json`.
    verification_script: |
      D=/home/labuser/work/day-87
      [ -s "$D/leaks.json" ] || { echo "leaks.json not found or empty"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      gitleaks detect --source "$D/.orig/shop" --no-banner --report-format json --report-path "$T/ref.json" >/dev/null 2>&1 || true
      python3 - "$D/leaks.json" "$T/ref.json" <<'PY'
      import json, sys
      def keys(p):
          return {(f["RuleID"], f["File"], f["Commit"]) for f in json.load(open(p))}
      try:
          mine = keys(sys.argv[1])
      except Exception:
          print("leaks.json is not a gitleaks JSON report"); sys.exit(1)
      ref = keys(sys.argv[2])
      if mine != ref:
          print("leaks.json does not match a scan of the whole git history (%d findings, expected %d, with commit ids): scan the history, not just the files" % (len(mine), len(ref))); sys.exit(1)
      PY
    hint_context: |
      Hint 1: `gitleaks detect --help` lists the flags. By default `detect` walks the git log, which is what you want here.
      Hint 2: `gitleaks detect --source shop --report-format json --report-path leaks.json`. It exits 1 when it finds something; that is normal.
      Hint 3: Look at the report with `jq -r '.[] | [.RuleID, .File, .Commit[0:7]] | @tsv' leaks.json`. The same file may appear in different commits.
    explanation_context: |
      Secrets rarely leak in today's files; they leak in a commit someone later "fixed". Git keeps every version, so deleting a line removes it from the tip but not from history, and anyone who ever cloned the repository still has it. A history scan reads every commit's diff. The check compares your report with its own scan of the untouched repository, so scanning only the working tree (`--no-git`) gives too few findings.
    solution_script: |
      D=/home/labuser/work/day-87
      gitleaks detect --source "$D/.orig/shop" --no-banner --report-format json --report-path "$D/leaks.json" >/dev/null 2>&1 || true
  - id_key: externalise
    title: Read the secrets from the environment
    points: 25
    is_stateful: true
    description: |
      The tip of `shop` still contains the secrets. Change the code so they are no longer in any file, and commit the change:

      - `config.py` reads `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `DB_URL` from environment variables
      - `deploy.sh` takes the token from `$GIT_TOKEN`
      - `.env.example` lists the four variable names with empty values, and `.gitignore` ignores `.env`

      `git status` must be clean afterwards and a working-tree scan (`gitleaks detect --no-git`) must find nothing.
    verification_script: |
      D=/home/labuser/work/day-87
      cd "$D/shop" || exit 1
      [ -z "$(git status --porcelain)" ] || { echo "commit your changes (git status is not clean)"; exit 1; }
      [ "$(git rev-list --count HEAD)" -ge 5 ] || { echo "make a new commit with the change"; exit 1; }
      gitleaks detect --source . --no-git --no-banner >/dev/null 2>&1 || { echo "gitleaks still finds a secret in the working tree:"; gitleaks detect --source . --no-git --no-banner --report-format json --report-path /dev/stdout 2>/dev/null | python3 -c "import sys,json;[print(' ',f['File'],f['RuleID']) for f in json.load(sys.stdin)]"; exit 1; }
      git grep -qE 'hunter2|wJk8Zq3Lp0' HEAD && { echo "a database password or key is still in the files"; exit 1; }
      for v in AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY DB_URL GIT_TOKEN; do
        grep -q "$v" .env.example 2>/dev/null || { echo ".env.example must list $v"; exit 1; }
      done
      grep -qxE '\.env' .gitignore 2>/dev/null || { echo ".gitignore must ignore .env"; exit 1; }
      grep -qE '^(AWS_SECRET_ACCESS_KEY|DB_URL|GIT_TOKEN)=.{12,}' .env.example && { echo ".env.example must hold placeholders, not values"; exit 1; }
      out=$(AWS_ACCESS_KEY_ID=idX AWS_SECRET_ACCESS_KEY=secY DB_URL=dbZ python3 -c 'import config; print(config.AWS_ACCESS_KEY_ID, config.AWS_SECRET_ACCESS_KEY, config.DB_URL)' 2>&1)
      [ "$out" = "idX secY dbZ" ] || { echo "config.py must read the three values from environment variables (got: $out)"; exit 1; }
      grep -q 'GIT_TOKEN' deploy.sh || { echo "deploy.sh must take the token from \$GIT_TOKEN"; exit 1; }
    hint_context: |
      Hint 1: In Python, `os.environ["NAME"]` reads an environment variable. In shell, `${NAME}`.
      Hint 2: `.env.example` documents the variables a developer must provide, with no real values. The real `.env` stays on the machine and is listed in `.gitignore`.
      Hint 3: Put `import os` at the top of `config.py` and use `os.environ["DB_URL"]` and so on. Then `git add -A && git commit -m "read secrets from the environment"`.
    explanation_context: |
      Code is shared and copied; credentials must not travel with it. Configuration that differs per environment (and every secret) is injected at runtime: environment variables for a small app, or a secrets manager that your platform mounts for you (Kubernetes secrets, Vault, a cloud secret store). A `.env.example` file documents what is needed without exposing values. The tip being clean does not undo the leak: the old values are still in history, which is the next task, and they must be rotated either way.
    solution_script: |
      D=/home/labuser/work/day-87
      cd "$D/shop"
      # rebuild from the pristine history so reruns are deterministic
      rm -rf .git && cp -a "$D/.orig/shop/.git" .git && git checkout -q -f main
      cat > config.py <<'EOT'
      import os

      AWS_ACCESS_KEY_ID = os.environ["AWS_ACCESS_KEY_ID"]
      AWS_SECRET_ACCESS_KEY = os.environ["AWS_SECRET_ACCESS_KEY"]
      DB_URL = os.environ["DB_URL"]
      EOT
      cat > deploy.sh <<'EOT'
      #!/bin/sh
      git clone "https://x-access-token:${GIT_TOKEN}@github.com/acme/shop.git"
      EOT
      printf 'AWS_ACCESS_KEY_ID=\nAWS_SECRET_ACCESS_KEY=\nDB_URL=\nGIT_TOKEN=\n' > .env.example
      printf '.env\n' > .gitignore
      git add -A && git commit -qm "read secrets from the environment"
  - id_key: purge
    title: Rewrite the history and list what to rotate
    points: 30
    is_stateful: true
    description: |
      Remove the secrets from every commit while keeping the four original commits (same messages, same order): use `git filter-branch` to rewrite files, then delete the backup ref and the old objects so nothing recoverable remains. `gitleaks detect` over the whole history must be clean, and none of the old secret blobs may still exist in the repository.

      Finally write `/home/labuser/work/day-87/rotate.txt`: one line per credential that was exposed and must be rotated. Think about what was in those files, not only what the scanner reported.
    verification_script: |
      D=/home/labuser/work/day-87
      cd "$D/shop" || exit 1
      git for-each-ref --format='%(refname)' | grep -q '^refs/original/' && { echo "refs/original still holds the old history (filter-branch backup): delete it"; exit 1; }
      for b in $(cat "$D/.orig/blobs.txt"); do
        git cat-file -e "$b" 2>/dev/null && { echo "an old blob with a secret still exists in the repository (expire the reflog and prune)"; exit 1; }
      done
      gitleaks detect --source . --no-banner >/dev/null 2>&1 || { echo "gitleaks still finds a secret somewhere in the history:"; gitleaks detect --source . --no-banner --report-format json --report-path /dev/stdout 2>/dev/null | python3 -c "import sys,json;[print(' ',f['File'],f['RuleID'],f['Commit'][:7]) for f in json.load(sys.stdin)]"; exit 1; }
      git log --reverse --format=%s | head -4 | tr '\n' '|' | grep -qx 'initial shop|add config|add deploy script|round totals|' || { echo "the original commits (messages and order) must be kept: rewrite them, do not recreate the repository"; exit 1; }
      [ -s "$D/rotate.txt" ] || { echo "write rotate.txt: the credentials that must be rotated"; exit 1; }
      r=$(tr 'A-Z' 'a-z' < "$D/rotate.txt")
      echo "$r" | grep -q 'aws' || { echo "rotate.txt must name the AWS credentials"; exit 1; }
      echo "$r" | grep -qE 'github|token' || { echo "rotate.txt must name the GitHub token"; exit 1; }
      echo "$r" | grep -qE 'db|database|postgres' || { echo "rotate.txt is missing a leaked credential the scanner did not report"; exit 1; }
    hint_context: |
      Hint 1: `git filter-branch --tree-filter 'COMMAND' -- --all` runs COMMAND in a checkout of every commit and records the result. Use `sed -i` to replace the secret values. Set `FILTER_BRANCH_SQUELCH_WARNING=1` to silence the warning.
      Hint 2: filter-branch keeps a backup in `refs/original/`. Remove it with `rm -rf .git/refs/original`, then `git reflog expire --expire=now --all` and `git gc --prune=now`.
      Hint 3: Replace the AKIA key, the 40-character secret, the password in the database URL and the `ghp_` token with `REDACTED`. Also look at `git show` for a credential the scanner did not flag (the database password) and name it in `rotate.txt`.
    explanation_context: |
      Rewriting history changes every commit hash after the first change, so everyone must re-clone, and it never helps against copies that already exist (forks, CI caches, laptops). That is why the first response to a leaked secret is rotation: revoke the key, issue a new one, check the access logs for misuse. Purging history is hygiene after that. Scanners use patterns and miss ordinary-looking secrets such as a password inside a URL, so a human reviews the files that held a leak. `filter-branch` is the built-in tool; `git filter-repo` is faster but is a separate install.
    solution_script: |
      D=/home/labuser/work/day-87
      D=/home/labuser/work/day-87
      cd "$D/shop"
      # rebuild from the pristine history so reruns are deterministic
      rm -rf .git && cp -a "$D/.orig/shop/.git" .git && git checkout -q -f main
      cat > config.py <<'EOT'
      import os

      AWS_ACCESS_KEY_ID = os.environ["AWS_ACCESS_KEY_ID"]
      AWS_SECRET_ACCESS_KEY = os.environ["AWS_SECRET_ACCESS_KEY"]
      DB_URL = os.environ["DB_URL"]
      EOT
      cat > deploy.sh <<'EOT'
      #!/bin/sh
      git clone "https://x-access-token:${GIT_TOKEN}@github.com/acme/shop.git"
      EOT
      printf 'AWS_ACCESS_KEY_ID=\nAWS_SECRET_ACCESS_KEY=\nDB_URL=\nGIT_TOKEN=\n' > .env.example
      printf '.env\n' > .gitignore
      git add -A && git commit -qm "read secrets from the environment"
      cd "$D/shop"
      export FILTER_BRANCH_SQUELCH_WARNING=1
      git filter-branch -f --tree-filter "for f in config.py deploy.sh; do [ -f \$f ] && sed -i -E 's/AKIA[A-Z0-9]{16}/REDACTED/; s/\"[A-Za-z0-9+\\/]{40}\"/\"REDACTED\"/; s#//shop:[^@]*@#//shop:REDACTED@#; s/ghp_[A-Za-z0-9]{36}/REDACTED/' \$f; done; true" -- --all >/dev/null 2>&1
      rm -rf .git/refs/original
      git reflog expire --expire=now --all
      git gc -q --prune=now
      printf 'AWS access key id and secret access key\nDatabase password in DB_URL (postgres user shop)\nGitHub token used for deploy\n' > "$D/rotate.txt"
---

A leaked credential is usually found by someone else first. This lab walks the whole life of a leak: detect it, stop committing secrets, and clean up. The repository is small but realistic: an AWS key pair, a database URL with a password and a GitHub token went in during early commits.

## Finding secrets with gitleaks

`gitleaks` matches known token formats (AWS, GitHub, Slack, private keys) and high-entropy strings against rules. `gitleaks detect` scans the git history of a repository; `--no-git` scans the plain files instead. It reports the rule, file, line and commit of each finding. Run it in CI on every push and as a pre-commit hook, so a secret is caught before it is shared.

```bash
gitleaks detect --source shop --report-format json --report-path leaks.json
gitleaks detect --source shop --no-git         # working tree only
```

Findings are not the whole truth. Rules recognise formats, so a password inside a connection string may pass unnoticed. Treat the files a leak was found in as fully exposed.

[[lab-task:1]]

## Keep secrets out of the code

The rule is simple: code and config that live in git contain no secrets. The program receives them when it starts. For a service that is environment variables set by the platform; for more control, a secrets manager gives each workload only the secrets it needs, logs who read them and rotates them. In the repository you keep a template (`.env.example`) with names and no values, and you add the real `.env` to `.gitignore` so it cannot be committed by accident.

```python
import os
DB_URL = os.environ["DB_URL"]       # fails loudly at start if it is missing
```

[[lab-task:2]]

## When it already leaked

Order matters. First **rotate**: assume the value is public the moment it was pushed, revoke it and create a new one. Then limit damage (check logs, least-privilege the new credential). Only then clean the history, so that new clones and scanners stop flagging it. Rewriting history with `git filter-branch` or `git filter-repo` produces new commits; collaborators must re-clone, and the old objects survive in `refs/original`, the reflog and unpruned objects until you remove them.

```bash
git filter-branch --tree-filter "sed -i 's/OLD/REDACTED/' config.py" -- --all
rm -rf .git/refs/original
git reflog expire --expire=now --all && git gc --prune=now
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d87-q1", "type": "mcq",
    "prompt": "A developer pushed an API key by mistake and removed it in the next commit. What must happen first?",
    "options": [
      {"id": "a", "text": "Revoke and rotate the key, because it is still readable in history and may already be copied"},
      {"id": "b", "text": "Nothing, the latest commit no longer contains it"},
      {"id": "c", "text": "Wait for the next release"},
      {"id": "d", "text": "Rewrite the history and keep using the key"}
    ],
    "correct": "a",
    "explanation": "Deleting a line does not remove it from earlier commits, and a published secret cannot be unpublished. Rotation makes the leaked value useless; history cleanup comes after." },
  { "id": "d87-q2", "type": "mcq",
    "prompt": "Why is an environment variable better than a constant in the source for a database password?",
    "options": [
      {"id": "a", "text": "The value is supplied per environment at runtime and never enters version control, so it can differ and be rotated without a code change"},
      {"id": "b", "text": "Environment variables are encrypted automatically"},
      {"id": "c", "text": "Constants cannot hold strings"},
      {"id": "d", "text": "It makes the program faster"}
    ],
    "correct": "a",
    "explanation": "Environment variables are not encrypted by themselves. The gain is separation: the secret lives with the deployment, not with the code and its history." }
] }
```
