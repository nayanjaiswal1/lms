---
kind: lesson
stable_key: 100-days/day-87/lesson
course: 100-days-of-devops
section: day-87-secrets
section_title: 'Day 87: Secrets management'
section_position: 104
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Day 87: Find leaked secrets, move them out and purge the history'
estimated_minutes: 50
source:
  - original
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
