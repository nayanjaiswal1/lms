---
kind: lesson
id_key: 100-days/day-56/lesson
course: 100-days-of-devops
section: day-56-terraform-basics
section_title: "Day 56: Terraform basics"
section_position: 67
title: "Day 56: Describe it, plan it, apply it"
position: 0
estimated_minutes: 40
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-iac:1
  max_duration: 45
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    mkdir -p /home/labuser/work/day-56/site
  tasks:
  - id_key: init-project
    title: Initialise a Terraform project
    points: 20
    is_stateful: true
    description: |
      In `/home/labuser/work/day-56/site`, create `main.tf` with one resource: a `local_file` named `motd` whose `filename` is `${path.module}/motd.txt` and whose `content` is `Hello from Terraform` followed by a newline. Then run `terraform init` in that directory. Do not apply yet.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-56/site
      grep -Eq 'resource[[:space:]]+"local_file"[[:space:]]+"motd"' "$D/main.tf" || exit 1
      ls "$D"/.terraform/providers/registry.terraform.io/hashicorp/local/*/linux_amd64/terraform-provider-local* >/dev/null 2>&1 || exit 1
      grep -q 'registry.terraform.io/hashicorp/local' "$D/.terraform.lock.hcl"
    hint_context: |
      Hint 1: a resource block has two labels: the type (`local_file`) and your own name (`motd`). The provider is picked from the type prefix.
      Hint 2: `init` downloads (here: copies from a local mirror) the provider into `.terraform/` and records its version in `.terraform.lock.hcl`.
      Hint 3: write `resource "local_file" "motd" { filename = "${path.module}/motd.txt"  content = "Hello from Terraform\n" }` into main.tf, then run `terraform init`.
    explanation_context: 'Terraform core knows nothing about files or clouds; providers are plugins. `terraform init` reads your configuration, works out which providers it needs (the `local_` prefix means hashicorp/local), installs them into `.terraform/` and pins the exact version and checksums in `.terraform.lock.hcl`. The check looks for the installed provider binary and the lock entry, which only a real init creates.'
    solution_script: |
      D=/home/labuser/work/day-56/site
      mkdir -p "$D" && cd "$D"
      rm -rf .terraform .terraform.lock.hcl
      cat > main.tf <<'EOF'
      resource "local_file" "motd" {
        filename = "${path.module}/motd.txt"
        content  = "Hello from Terraform\n"
      }
      EOF
      terraform init -input=false -no-color >/dev/null
  - id_key: plan-apply
    title: Plan, then apply the saved plan
    points: 25
    is_stateful: true
    description: |
      Save a plan to a file called `tfplan` with `terraform plan -out=tfplan`, read it, then apply exactly that plan with `terraform apply tfplan`. Afterwards `motd.txt` must exist next to `main.tf`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-56/site
      S=$D/terraform.tfstate
      jq -e '[.resources[]|select(.type=="local_file" and .name=="motd")][0].instances[0].attributes
             | (.content|rtrimstr("\n"))=="Hello from Terraform" and (.filename|endswith("motd.txt"))' "$S" >/dev/null || exit 1
      want=$(jq -r '[.resources[]|select(.name=="motd")][0].instances[0].attributes.content_sha1' "$S")
      [ "$(sha1sum < "$D/motd.txt" | cut -d' ' -f1)" = "$want" ] || exit 1
      terraform -chdir="$D" show -json tfplan 2>/dev/null | jq -e '.resource_changes|length>0' >/dev/null
    hint_context: |
      Hint 1: `plan` only computes the diff between your files and the state; `apply` makes the change.
      Hint 2: `terraform plan -out=tfplan` writes a binary plan; `terraform apply tfplan` runs it without asking again.
      Hint 3: `cd /home/labuser/work/day-56/site && terraform plan -out=tfplan && terraform apply tfplan`.
    explanation_context: 'A saved plan freezes the exact changes you reviewed, so what you approve is what runs; this is how pipelines separate review from apply. The proof is in two places: `terraform.tfstate` now records the resource with the same content hash as the real `motd.txt`, and `tfplan` is a valid plan file. Writing motd.txt by hand creates neither the state entry nor the plan.'
    solution_script: |
      cd /home/labuser/work/day-56/site
      terraform plan -out=tfplan -input=false -no-color >/dev/null
      terraform apply -input=false -no-color tfplan >/dev/null
  - id_key: change-resources
    title: Change a resource and add another
    points: 25
    is_stateful: true
    description: |
      Edit `main.tf`: change the content of `local_file.motd` to `Hello again` plus a newline, and add a `null_resource` named `stamp` with `triggers = { version = "1" }`. Run `terraform init` again (a new provider needs installing), then `terraform apply`. When you are done `terraform plan` must report no changes.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-56/site
      S=$D/terraform.tfstate
      jq -e '[.resources[]|select(.type=="null_resource" and .name=="stamp")]|length==1' "$S" >/dev/null || exit 1
      jq -e '[.resources[]|select(.name=="motd")][0].instances[0].attributes.content|rtrimstr("\n")=="Hello again"' "$S" >/dev/null || exit 1
      [ "$(cat "$D/motd.txt")" = "Hello again" ] || exit 1
      terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: changing `content` is an in-place replace of the file; adding a resource adds it. Plan shows `~` (change), `+` (create), `-` (destroy), `-/+` (replace).
      Hint 2: a resource from a new provider fails with "provider requires installing"; run `terraform init` again.
      Hint 3: add `resource "null_resource" "stamp" { triggers = { version = "1" } }`, set the new content, `terraform init`, `terraform apply -auto-approve`.
    explanation_context: 'Terraform compares three things: your configuration, the state, and the real world. Editing motd.txt by hand would make the real file differ from the state and plan would want to put it back. This check re-runs `terraform plan -detailed-exitcode`, which exits 0 only when configuration, state and the file on disk all agree, so the change has to go through apply.'
    solution_script: |
      cd /home/labuser/work/day-56/site
      cat > main.tf <<'EOF'
      resource "local_file" "motd" {
        filename = "${path.module}/motd.txt"
        content  = "Hello again\n"
      }

      resource "null_resource" "stamp" {
        triggers = { version = "1" }
      }
      EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: destroy-all
    title: Destroy what you built
    points: 30
    is_stateful: true
    description: |
      Tear the project down with Terraform, keeping the configuration. Afterwards `motd.txt` is gone, `main.tf` still declares both resources and the state file lists no resources.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-56/site
      S=$D/terraform.tfstate
      grep -q '"motd"' "$D/main.tf" && grep -q '"stamp"' "$D/main.tf" || exit 1
      [ ! -e "$D/motd.txt" ] || exit 1
      jq -e '.resources==[] and (.lineage|length>0) and (.serial>=3) and (.terraform_version|length>0)' "$S" >/dev/null || exit 1
      B=$D/terraform.tfstate.backup
      [ "$(jq -r .lineage "$S")" = "$(jq -r .lineage "$B" 2>/dev/null)" ] && jq -e '.resources|length>0' "$B" >/dev/null
    hint_context: |
      Hint 1: Terraform has a command that is the opposite of apply and only touches what the state tracks.
      Hint 2: `terraform destroy` shows a plan with every resource marked `-`; add `-auto-approve` to skip the question.
      Hint 3: `cd /home/labuser/work/day-56/site && terraform destroy -auto-approve`.
    explanation_context: 'Destroy plans the removal of everything in the state and then deletes it, leaving the configuration untouched. The state does not vanish: it stays as a file with an empty resource list, a higher serial number and a `.backup` of the previous version. Deleting motd.txt or the state file by hand would leave one side inconsistent, which this check catches via the serial, lineage and backup.'
    solution_script: |
      cd /home/labuser/work/day-56/site
      terraform destroy -auto-approve -input=false -no-color >/dev/null
---

Terraform lets you write down the infrastructure you want and works out the steps to get there. Today you drive the whole loop on the simplest provider there is: files on disk. The ideas are identical for servers and databases; only the resource types change.

## Configuration, providers and init

A Terraform project is a directory of `.tf` files written in HCL. A `resource` block names a thing you want to exist:

```hcl
resource "local_file" "motd" {      # type "local_file", your name "motd"
  filename = "${path.module}/motd.txt"
  content  = "Hello from Terraform\n"
}
```

The type prefix selects the provider (`local_` means `hashicorp/local`). Providers are plugins that know how to create, read and delete one kind of thing. `terraform init` installs them into `.terraform/` and writes `.terraform.lock.hcl`, which pins the exact version and checksums. Commit the lock file; never commit `.terraform/`.

In this lab there is no internet, so `init` copies providers from a local mirror. On your own machine it would download them from the registry.

[[lab-task:1]]

## Plan and apply

`terraform plan` compares your configuration with the **state** and prints what it would change. `terraform apply` runs those changes and records the result in `terraform.tfstate`.

```bash
terraform plan                 # preview only
terraform plan -out=tfplan     # freeze the preview into a file
terraform apply tfplan         # run exactly that plan, no prompt
terraform apply -auto-approve  # plan + apply without asking (CI, scripts)
```

Symbols in the plan: `+` create, `-` destroy, `~` change in place, `-/+` replace. Read the summary line (`Plan: 1 to add, 0 to change, 0 to destroy`) before you approve anything.

[[lab-task:2]]

## Changing infrastructure

Edit the configuration and apply again. Terraform diffs the new configuration against the state and does only the difference. If you add a resource from a provider you have not used yet, run `terraform init` again first.

```bash
terraform plan -detailed-exitcode   # exit 0 = nothing to do, 2 = changes pending, 1 = error
```

Never edit managed things by hand. If the real world drifts from the state, the next plan wants to undo your edit.

[[lab-task:3]]

## Destroy

```bash
terraform destroy                   # plan and delete everything in the state
terraform destroy -target=null_resource.stamp   # only one resource (use rarely)
```

Destroy removes the real resources but keeps your `.tf` files, so you can recreate everything with one `apply`. The state file stays, now with an empty resource list.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d56-q1", "type": "mcq",
    "prompt": "A teammate clones your repo and runs terraform plan, which fails with a message about missing provider plugins. What should they run first?",
    "options": [
      {"id": "a", "text": "terraform init"},
      {"id": "b", "text": "terraform apply"},
      {"id": "c", "text": "terraform destroy"},
      {"id": "d", "text": "terraform refresh"}
    ],
    "correct": "a",
    "explanation": "The .terraform directory is not committed, so every fresh checkout needs init to install the providers listed in the configuration and lock file." },
  { "id": "d56-q2", "type": "mcq",
    "prompt": "Which files belong in version control?",
    "options": [
      {"id": "a", "text": "*.tf and .terraform.lock.hcl"},
      {"id": "b", "text": "The .terraform directory and the *.tf files"},
      {"id": "c", "text": "Only terraform.tfstate"},
      {"id": "d", "text": "tfplan files"}
    ],
    "correct": "a",
    "explanation": "Configuration and the lock file are source. .terraform is a downloadable cache, and state and plan files can hold secrets and belong in a remote backend, not git." }
] }
```
