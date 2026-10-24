---
kind: lesson
id_key: 100-days/day-58/lesson
course: 100-days-of-devops
section: day-58-terraform-state
section_title: "Day 58: Terraform state"
section_position: 69
title: "Day 58: The state file is the memory"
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
    W=/home/labuser/work/day-58
    D=$W/infra
    mkdir -p "$D" "$W/.orig"
    cd "$D"
    if [ ! -e "$W/.orig/.seeded" ]; then
      cat > main.tf <<'EOF'
    resource "random_pet" "server" {
      length = 2
    }

    resource "local_file" "cfg" {
      filename = "${path.module}/server.cfg"
      content  = "name=${random_pet.server.id}\n"
    }

    resource "local_file" "scratch" {
      filename = "${path.module}/scratch.txt"
      content  = "temporary\n"
    }
    EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
      stat -c %i server.cfg > "$W/.orig/cfg.inode"
      stat -c %i scratch.txt > "$W/.orig/scratch.inode"
      touch "$W/.orig/.seeded"
    fi
  tasks:
  - id_key: inspect-state
    title: Read the state
    points: 20
    is_stateful: true
    description: |
      In `/home/labuser/work/day-58/infra` a project is already applied. Save the list of resources Terraform tracks into `resources.txt` (one address per line), and write the random server name that Terraform generated, nothing else, into `pet-name.txt`. Get both from Terraform's state commands.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-58/infra
      cd "$D" || exit 1
      [ "$(sort "$D/resources.txt" 2>/dev/null)" = "$(terraform state list | sort)" ] || exit 1
      want=$(jq -r '[.resources[]|select(.type=="random_pet")][0].instances[0].attributes.id' terraform.tfstate)
      [ -n "$want" ] && [ "$(tr -d '[:space:]' < pet-name.txt 2>/dev/null)" = "$want" ]
    hint_context: |
      Hint 1: `terraform state list` prints every address in the state, like `local_file.cfg`.
      Hint 2: `terraform state show ADDRESS` prints one resource's attributes, including its `id`.
      Hint 3: `terraform state list > resources.txt` and `terraform state show random_pet.server` to read the id, then `echo NAME > pet-name.txt`.
    explanation_context: 'The state is Terraform''s record of what it created: addresses, ids and every attribute. `state list` and `state show` read it without touching real infrastructure. The pet name is random per lab, so it cannot be guessed; it has to come from the state. The check compares your files with the live state.'
    solution_script: |
      cd /home/labuser/work/day-58/infra
      terraform state list > resources.txt
      terraform state show -no-color random_pet.server | awk '$1=="id"{gsub(/"/,"",$3); print $3}' > pet-name.txt
  - id_key: state-mv
    title: Rename a resource without recreating it
    points: 25
    is_stateful: true
    description: |
      Rename `local_file.cfg` to `local_file.settings` in the configuration and move it in the state, so that Terraform does not destroy and recreate `server.cfg`. Afterwards `terraform plan` reports no changes and the same file (same inode) is still there.
    verification_script: |
      #!/bin/bash
      W=/home/labuser/work/day-58
      D=$W/infra
      cd "$D" || exit 1
      L=$(terraform state list)
      grep -qx 'local_file.settings' <<<"$L" && ! grep -qx 'local_file.cfg' <<<"$L" || exit 1
      grep -Eq 'resource[[:space:]]+"local_file"[[:space:]]+"settings"' main.tf || exit 1
      ! grep -Eq 'resource[[:space:]]+"local_file"[[:space:]]+"cfg"' main.tf || exit 1
      [ "$(stat -c %i server.cfg)" = "$(cat "$W/.orig/cfg.inode")" ] || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: renaming only in the .tf file makes Terraform plan a destroy of `cfg` and a create of `settings`.
      Hint 2: `terraform state mv FROM TO` changes the address in the state only.
      Hint 3: `terraform state mv local_file.cfg local_file.settings`, then rename the block label in main.tf.
    explanation_context: 'Terraform identifies a resource by its address, not by what it looks like. A renamed block is a different resource to it. `state mv` tells it that the existing object now lives at a new address, so nothing is touched in the real world. The unchanged inode proves the file was never deleted and recreated.'
    solution_script: |
      cd /home/labuser/work/day-58/infra
      if terraform state list | grep -qx 'local_file.cfg'; then
        terraform state mv -no-color local_file.cfg local_file.settings >/dev/null
      fi
      sed -i 's/resource "local_file" "cfg"/resource "local_file" "settings"/' main.tf
  - id_key: state-rm
    title: Stop managing a resource
    points: 25
    is_stateful: true
    description: |
      Stop Terraform from managing `local_file.scratch` without deleting `scratch.txt`: remove it from the state and delete its block from `main.tf`. The file must stay on disk and `terraform plan` must show no changes.
    verification_script: |
      #!/bin/bash
      W=/home/labuser/work/day-58
      D=$W/infra
      cd "$D" || exit 1
      ! terraform state list | grep -qx 'local_file.scratch' || exit 1
      ! grep -Eq '"scratch"' main.tf || exit 1
      [ "$(cat scratch.txt 2>/dev/null)" = temporary ] || exit 1
      [ "$(stat -c %i scratch.txt)" = "$(cat "$W/.orig/scratch.inode")" ] || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: deleting the block alone makes plan destroy the file, because the state still tracks it.
      Hint 2: `terraform state rm ADDRESS` forgets a resource without touching the real object.
      Hint 3: `terraform state rm local_file.scratch`, then remove the `resource "local_file" "scratch"` block from main.tf.
    explanation_context: '`state rm` is how you hand a resource back to someone else or stop managing it, for example before moving it into another project. It edits only the state. If you also leave the block in the configuration, the next apply would create it again, so the block must go too. The inode check proves the file was not deleted and recreated.'
    solution_script: |
      cd /home/labuser/work/day-58/infra
      if terraform state list | grep -qx 'local_file.scratch'; then
        terraform state rm -no-color local_file.scratch >/dev/null
      fi
      awk 'BEGIN{skip=0} /^resource "local_file" "scratch"/{skip=1} skip&&/^}/{skip=0; next} !skip' main.tf | cat -s > main.tf.new
      mv main.tf.new main.tf
  - id_key: move-backend
    title: Move the state into a local backend path
    points: 30
    is_stateful: true
    description: |
      Configure the `local` backend so the state lives in `state/infra.tfstate` inside the project, create that directory, and migrate the existing state with `terraform init`. Afterwards the new file holds the resources and `terraform plan` shows no changes.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-58/infra
      cd "$D" || exit 1
      jq -e '[.resources[]|"\(.type).\(.name)"]|sort==["local_file.settings","random_pet.server"]' state/infra.tfstate >/dev/null || exit 1
      jq -e '.backend.type=="local" and .backend.config.path=="state/infra.tfstate"' .terraform/terraform.tfstate >/dev/null || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: a `terraform { backend "local" { path = "..." } }` block selects where state is stored. Changing it requires re-running init.
      Hint 2: `terraform init -migrate-state` copies the existing state to the new location (add `-force-copy` to skip the question).
      Hint 3: write backend.tf with `path = "state/infra.tfstate"`, `mkdir state`, then `terraform init -migrate-state -force-copy`.
    explanation_context: 'A backend decides where state is read and written. Local backends write a file; remote ones (S3, a database, Terraform Cloud) add locking and sharing. Switching backend is a state copy, not a change to infrastructure, which is why plan stays empty. The check reads `.terraform/terraform.tfstate`, where init records the backend actually in use, so copying the file by hand does not pass.'
    solution_script: |
      cd /home/labuser/work/day-58/infra
      mkdir -p state
      cat > backend.tf <<'EOF'
      terraform {
        backend "local" {
          path = "state/infra.tfstate"
        }
      }
      EOF
      terraform init -migrate-state -force-copy -input=false -no-color >/dev/null
---

Terraform can only update what it remembers creating. That memory is the state. Today you read it, edit it safely and move it.

## What the state holds

The state maps every resource address in your configuration (`local_file.cfg`) to a real object, with all its attributes, plus a `serial` that grows on every write and a `lineage` that identifies the history. It is JSON, but you should treat it as owned by Terraform and read it with commands.

```bash
terraform state list                    # every address
terraform state show local_file.cfg     # attributes of one resource
terraform show -json | jq .values       # everything, machine readable
```

State contains every attribute in plain text, including passwords. Never commit it; use a remote backend with access control for real work.

[[lab-task:1]]

## Renaming with state mv

Terraform matches configuration to state by address. Rename a block and, to Terraform, the old resource vanished and a new one appeared: it plans to destroy and recreate. Tell it the object just moved:

```bash
terraform state mv local_file.cfg local_file.settings
# then rename the block in the .tf file
```

You also use `state mv` to move a resource into or out of a module. Newer Terraform can express this in code with a `moved { from = ... to = ... }` block, which is reviewable and works for every collaborator.

[[lab-task:2]]

## Forgetting with state rm

```bash
terraform state rm local_file.scratch    # forget it; the real object stays
```

Use it to stop managing something, for example before handing it to another project. Remove the block too, or the next apply creates the resource again. The opposite, bringing existing objects under management, is `terraform import` (day 62).

Each state change makes a `.backup` copy next to the state file. Before risky edits, take your own copy with `terraform state pull > backup.tfstate`.

[[lab-task:3]]

## Where the state lives: backends

By default state is `terraform.tfstate` in the working directory (the `local` backend). A `backend` block moves it:

```hcl
terraform {
  backend "local" {
    path = "state/infra.tfstate"
  }
}
```

After changing a backend run `terraform init -migrate-state`. Terraform copies the state and records the chosen backend in `.terraform/terraform.tfstate`. Remote backends add what a local file cannot: shared access and locking so two people cannot apply at once (day 61).

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d58-q1", "type": "mcq",
    "prompt": "You rename resource \"aws_s3_bucket\" \"logs\" to \"audit\" in the .tf file and run apply. What happens to the real bucket?",
    "options": [
      {"id": "a", "text": "It is destroyed and a new one created, unless you moved it in the state first"},
      {"id": "b", "text": "Nothing: Terraform notices the same settings"},
      {"id": "c", "text": "The bucket is renamed in place"},
      {"id": "d", "text": "Apply fails with a naming error"}
    ],
    "correct": "a",
    "explanation": "The address changed, so the old address has no configuration (destroy) and the new one has no state (create). terraform state mv or a moved block avoids that." },
  { "id": "d58-q2", "type": "mcq",
    "prompt": "Which statement about terraform state rm is true?",
    "options": [
      {"id": "a", "text": "It removes the resource from the state and leaves the real object alone"},
      {"id": "b", "text": "It destroys the real object and then forgets it"},
      {"id": "c", "text": "It deletes the resource block from the .tf file"},
      {"id": "d", "text": "It deletes the whole state file"}
    ],
    "correct": "a",
    "explanation": "state rm only edits the state. The configuration still declares the resource, so remove the block or the next apply will create it again." }
] }
```
