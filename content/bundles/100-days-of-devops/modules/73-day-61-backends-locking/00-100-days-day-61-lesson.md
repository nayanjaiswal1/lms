---
kind: lesson
stable_key: 100-days/day-61/lesson
course: 100-days-of-devops
section: day-61-backends-locking
section_title: 'Day 61: Backends and locking'
section_position: 73
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 61: Where state lives, and who may touch it'
estimated_minutes: 45
source:
  - original
---

Terraform state has to live somewhere, and when several people or pipelines run Terraform, two rules matter: everyone must see the same state, and only one of them may change it at a time. A backend is the place that provides both. Today you work with the local backend, because it exposes the mechanism without any cloud, and learn what carries over to remote ones.

## Backends and partial configuration

A `backend` block inside `terraform {}` says where state is stored. The local backend writes a file; remote backends (S3 with a lock table, an HTTP server, Terraform Cloud) store it elsewhere. Backend blocks cannot use variables, so you leave settings out and give them at `init` time:

```hcl
terraform {
  backend "local" {}
}
```

```bash
echo 'path = "states/dev.tfstate"' > dev.backend.hcl
terraform init -backend-config=dev.backend.hcl      # or -backend-config="path=states/dev.tfstate"
```

This keeps bucket names, account IDs and credentials out of the repository and lets one codebase serve several environments. Terraform remembers the effective settings in `.terraform/terraform.tfstate` (not the same file as your state).

[[lab-task:1]]

## Changing the backend: migrate, do not recreate

If the backend settings change, `init` refuses to continue: it cannot know whether you want the old state copied or a fresh empty one. Choose explicitly.

```bash
terraform init -migrate-state -backend-config=archive.backend.hcl   # copy the state to the new place
terraform init -reconfigure -backend-config=other.backend.hcl       # ignore the old state, start empty
```

`-migrate-state` is the safe one; `-reconfigure` is for pointing at an existing state elsewhere. After either, run `terraform plan`: a clean plan means Terraform still recognises everything. The old state file stays where it was until you remove it.

[[lab-task:2]]

## State locking

While a command that can write state runs (`plan`, `apply`, `destroy`, `state` subcommands), Terraform takes a lock. A second writer fails immediately with `Error acquiring the state lock` and the lock details: ID, operation, who, when. `-lock-timeout=60s` makes it wait instead of failing.

With the local backend the lock is an operating system file lock on the state file plus a hidden JSON file `.<name>.lock.info` that describes the holder. Because the OS releases the lock when a process dies, a crashed local run does not block you. Remote backends keep an explicit record, so a killed CI job can leave a stale lock. Then, and only then, after you have checked that the holder is really gone:

```bash
terraform force-unlock LOCK_ID
```

Forcing a lock that is still held lets two applies write the same state, and the later write wins silently. Read the `Who` and `Created` fields first and ask the person if needed.

[[lab-task:3]]

## Looking without locking

Commands that only read can skip the lock with `-lock=false`. A plan saved with `-out=FILE` can be inspected later with `terraform show FILE` or `terraform show -json FILE`. Use this to read state during an incident while a long apply holds the lock, never to apply.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d61-q1", "type": "mcq",
    "prompt": "A CI job was killed during apply on a remote backend and the next run reports an existing lock. What is the right first step?",
    "options": [
      {"id": "a", "text": "Check from the lock details that the holder is really gone, then run terraform force-unlock with its ID"},
      {"id": "b", "text": "Run apply with -lock=false so it ignores the lock"},
      {"id": "c", "text": "Delete the state file and re-import everything"},
      {"id": "d", "text": "Wait for the lock to expire after 24 hours"}
    ],
    "correct": "a",
    "explanation": "A stale lock is released with force-unlock once you have confirmed that nobody is still writing. Skipping the lock for an apply or deleting state risks corrupting or losing it." },
  { "id": "d61-q2", "type": "mcq",
    "prompt": "Why are backend settings often passed with -backend-config instead of written into the backend block?",
    "options": [
      {"id": "a", "text": "Backend blocks cannot use variables, and the values differ per environment or are secret"},
      {"id": "b", "text": "Terraform ignores a backend block that has arguments"},
      {"id": "c", "text": "It makes the state smaller"},
      {"id": "d", "text": "It is faster to initialise"}
    ],
    "correct": "a",
    "explanation": "Backend blocks are read before variables exist. Passing settings at init keeps one codebase for many environments and keeps credentials out of version control." }
] }
```
