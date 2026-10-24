---
kind: lesson
id_key: 100-days/day-61/lesson
course: 100-days-of-devops
section: day-61-backends-locking
section_title: "Day 61: Backends and locking"
section_position: 73
title: "Day 61: Where state lives, and who may touch it"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-iac:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-61
    mkdir -p "$D/app" "$D/lockdemo"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/app/main.tf" <<'EOF'
    terraform {
      backend "local" {}
    }

    resource "local_file" "motd" {
      filename = "${path.module}/out/motd.txt"
      content  = "state lives in a backend\n"
    }
    EOF
      cat > "$D/lockdemo/main.tf" <<'EOF'
    terraform {
      backend "local" {
        path = "states/lock.tfstate"
      }
    }

    variable "hold" {
      type    = number
      default = 0
    }

    resource "null_resource" "slow" {
      provisioner "local-exec" {
        command = "sleep ${var.hold}"
      }
    }
    EOF
      cat > "$D/hold.sh" <<'EOF'
    #!/bin/bash
    # Replaces the slow resource; the apply holds the state lock for about 8 seconds.
    cd /home/labuser/work/day-61/lockdemo
    exec terraform apply -auto-approve -input=false -no-color -var hold=8 -replace=null_resource.slow
    EOF
      chmod +x "$D/hold.sh"
      (cd "$D/lockdemo" && terraform init -input=false -no-color >/dev/null && terraform apply -auto-approve -input=false -no-color >/dev/null)
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: partial-backend
    title: Configure the backend from a file
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-61/app/main.tf` declares an empty `backend "local" {}` block, so the state path must come from outside. Create `dev.backend.hcl` in `app/` containing `path = "states/dev.tfstate"`, run `terraform init` with `-backend-config` pointing at that file, then `terraform apply`. Do not put the path in `main.tf`. You should end with the state at `app/states/dev.tfstate`, no `terraform.tfstate` in `app/`, and `out/motd.txt` written.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-61/app || exit 1
      [ "$(sed -n 's/^path *= *"\(.*\)"/\1/p' dev.backend.hcl 2>/dev/null)" = "states/dev.tfstate" ] || exit 1
      ! grep -Eq '^ *path *=' main.tf || exit 1
      jq -e '.backend.type=="local" and .backend.config.path=="states/dev.tfstate"' .terraform/terraform.tfstate >/dev/null || exit 1
      [ ! -e terraform.tfstate ] || exit 1
      jq -e '[.resources[]|select(.type=="local_file" and .name=="motd")]|length==1' states/dev.tfstate >/dev/null || exit 1
      [ "$(cat out/motd.txt 2>/dev/null)" = "state lives in a backend" ] || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: a partial backend configuration leaves arguments out of the `backend` block and supplies them at `init` time with `-backend-config`.
      Hint 2: the file holds plain HCL arguments, one per line: `path = "states/dev.tfstate"`. Pass it as `terraform init -backend-config=dev.backend.hcl`.
      Hint 3: `echo 'path = "states/dev.tfstate"' > dev.backend.hcl && terraform init -backend-config=dev.backend.hcl && terraform apply -auto-approve`.
    explanation_context: 'The same code can now point at different state locations by changing only the file given to `init`, for example one file per environment. The chosen settings are remembered in `.terraform/terraform.tfstate`, which the check reads. Real remote backends use the same mechanism to keep credentials and bucket names out of the repository. The check also requires a clean plan, which proves Terraform really finds the resource in the state you configured.'
    solution_script: |
      cd /home/labuser/work/day-61/app
      rm -rf .terraform states terraform.tfstate terraform.tfstate.backup out
      cat > main.tf <<'EOF'
      terraform {
        backend "local" {}
      }

      resource "local_file" "motd" {
        filename = "${path.module}/out/motd.txt"
        content  = "state lives in a backend\n"
      }
      EOF
      echo 'path = "states/dev.tfstate"' > dev.backend.hcl
      terraform init -input=false -no-color -backend-config=dev.backend.hcl >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: migrate-state
    title: Move the state to a new location
    points: 25
    is_stateful: true
    description: |
      The team wants the state under an archive folder. Create `archive.backend.hcl` in `app/` with `path = "states/archive/app.tfstate"` and re-run `terraform init` with that file so that Terraform copies the existing state there (no prompt, no new empty state). Afterwards `terraform plan` must report no changes, which proves the resource came along.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-61/app || exit 1
      [ "$(sed -n 's/^path *= *"\(.*\)"/\1/p' archive.backend.hcl 2>/dev/null)" = "states/archive/app.tfstate" ] || exit 1
      ! grep -Eq '^ *path *=' main.tf || exit 1
      jq -e '.backend.config.path=="states/archive/app.tfstate"' .terraform/terraform.tfstate >/dev/null || exit 1
      jq -e '[.resources[]|select(.type=="local_file" and .name=="motd")]|length==1' states/archive/app.tfstate >/dev/null || exit 1
      [ ! -e terraform.tfstate ] || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: when the backend settings change, `terraform init` stops and asks what to do with the existing state. Read the error text.
      Hint 2: `-migrate-state` copies the state to the new location; add `-force-copy` to answer the yes/no question automatically.
      Hint 3: `terraform init -migrate-state -force-copy -backend-config=archive.backend.hcl`.
    explanation_context: 'Changing a backend without migrating would leave you with an empty state at the new place and the real file untracked, so the next apply would try to create everything again. `-migrate-state` copies the state; a clean plan afterwards is the proof that nothing was lost. Terraform leaves the old file behind, which is your rollback copy until you delete it deliberately.'
    solution_script: |
      cd /home/labuser/work/day-61/app
      echo 'path = "states/archive/app.tfstate"' > archive.backend.hcl
      terraform init -input=false -no-color -migrate-state -force-copy -backend-config=archive.backend.hcl >/dev/null
  - id_key: who-holds-lock
    title: Find out who holds the lock
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-61/hold.sh` runs a slow apply in `lockdemo/` that holds the state lock for about 8 seconds. Start it in the background (`./hold.sh &`), look at the hidden files next to `lockdemo/states/lock.tfstate`, and try `terraform plan` in `lockdemo/` to see the lock error.
      Then write `/home/labuser/work/day-61/whoholds.sh`: it prints the lock ID, a space, and the operation of the current lock holder, read from the lock info file, for example `5fa3b018-2eb9-79b8-fd8e-7a0cfc05aee4 OperationTypeApply`. When nobody holds the lock it must print nothing and exit non-zero.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-61
      INFO=$D/lockdemo/states/.lock.tfstate.lock.info
      [ -f "$D/whoholds.sh" ] || exit 1
      [ -e "$INFO" ] && { echo "a lock info file already exists: wait for hold.sh to finish and run the check again"; exit 1; }
      # Write a lock record in the format the local backend uses, with a random id and operation, so the answer cannot be typed in advance.
      ops=(OperationTypeApply OperationTypePlan OperationTypeRefresh OperationTypeDestroy)
      ID=$(cat /proc/sys/kernel/random/uuid); OP=${ops[RANDOM % 4]}
      mkdir -p "$D/lockdemo/states"
      printf '{"ID":"%s","Operation":"%s","Info":"","Who":"check@lab","Version":"1.9.8","Created":"2026-01-01T00:00:00Z","Path":"states/lock.tfstate"}\n' "$ID" "$OP" > "$INFO"
      out=$(bash "$D/whoholds.sh" 2>/dev/null)
      rm -f "$INFO"
      [ "$out" = "$ID $OP" ] || exit 1
      idle=$(bash "$D/whoholds.sh" 2>/dev/null); rc=$?
      [ -z "$idle" ] && [ "$rc" -ne 0 ]
    hint_context: |
      Hint 1: the local backend writes a hidden JSON file named `.<state file name>.lock.info` next to the state file while the lock is held, and removes it afterwards. Use `ls -a`.
      Hint 2: the JSON has the keys `ID`, `Operation`, `Who` and `Created`. `jq -r '.ID + " " + .Operation' FILE` prints two of them.
      Hint 3: the script can be a single `jq` line on `/home/labuser/work/day-61/lockdemo/states/.lock.tfstate.lock.info`; `jq` exits non-zero and prints nothing when the file is missing.
    explanation_context: 'The check writes a lock record of its own into the place the local backend uses, with a random id and operation, runs your script against it, then removes the record and runs your script again to see that it prints nothing and fails when nobody holds the lock. The id is random for every run, so it cannot be typed in advance. Terraform for the local backend uses an operating system file lock plus this info file; remote backends keep a similar record (a table row, an object) that other machines can read. `terraform force-unlock ID` removes such a record, which is only safe when you are sure the holder is dead.'
    solution_script: |
      cd /home/labuser/work/day-61
      cat > whoholds.sh <<'EOF'
      #!/bin/bash
      jq -r '.ID + " " + .Operation' /home/labuser/work/day-61/lockdemo/states/.lock.tfstate.lock.info
      EOF
  - id_key: peek-without-lock
    title: Read-only plan while the state is locked
    points: 25
    is_stateful: true
    description: |
      Sometimes you only want to look. Write `/home/labuser/work/day-61/peek.sh` that runs a plan in `lockdemo/` without taking the lock and saves it to `lockdemo/peek.tfplan`. It must succeed (exit 0) even while `hold.sh` holds the lock, whereas a normal `terraform plan` at that moment fails. Never use this to apply.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-61
      L=$D/lockdemo
      [ -f "$D/peek.sh" ] || exit 1
      rm -f "$L/peek.tfplan"
      # Hold the state lock the way terraform does (an fcntl lock on the state file), without paying for a slow apply.
      R=$(mktemp -u /tmp/d61.XXXXXX)
      python3 -c '
      import fcntl, sys, time
      f = open(sys.argv[1], "r+"); fcntl.lockf(f, fcntl.LOCK_EX)
      open(sys.argv[2], "w").close(); time.sleep(30)' "$L/states/lock.tfstate" "$R" &
      H=$!
      trap 'kill $H 2>/dev/null; rm -f "$R"' EXIT
      for i in $(seq 1 30); do [ -e "$R" ] && break; sleep 0.1; done
      [ -e "$R" ] || exit 1
      (cd "$L" && terraform plan -input=false -no-color 2>&1) | grep -q 'Error acquiring the state lock' || exit 1
      bash "$D/peek.sh" >/dev/null 2>&1; rc=$?
      kill -0 $H 2>/dev/null || exit 1
      [ "$rc" -eq 0 ] || exit 1
      cd "$L" && terraform show -json peek.tfplan 2>/dev/null | jq -e '.format_version != null and (.configuration.root_module.resources|map(.address)|index("null_resource.slow")) != null' >/dev/null
    hint_context: |
      Hint 1: most state commands take a lock. Look at `terraform plan -help` for the flag that disables it.
      Hint 2: `-lock=false` skips the lock and `-out=FILE` saves the plan. The script must run in `lockdemo/` (use `cd` or `-chdir=`).
      Hint 3: `terraform -chdir=/home/labuser/work/day-61/lockdemo plan -lock=false -input=false -out=peek.tfplan`. With `-chdir` the `-out` path is relative to that directory.
    explanation_context: 'The check holds the state lock itself (the same operating system lock Terraform takes), first proves that a normal plan is refused, then runs your script and requires that it succeeds while the lock is still held and leaves a real, parseable plan file. Using `-lock=false` for `apply` would allow two writers to corrupt the state, which is exactly what the lock prevents.'
    solution_script: |
      cd /home/labuser/work/day-61
      cat > peek.sh <<'EOF'
      #!/bin/bash
      terraform -chdir=/home/labuser/work/day-61/lockdemo plan -lock=false -input=false -no-color -out=peek.tfplan
      EOF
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
