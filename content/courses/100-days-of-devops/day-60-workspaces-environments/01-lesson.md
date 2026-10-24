---
kind: lesson
id_key: 100-days/day-60/lesson
course: 100-days-of-devops
section: day-60-workspaces-environments
section_title: "Day 60: Workspaces and environments"
section_position: 71
title: "Day 60: One configuration, many environments"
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
    D=/home/labuser/work/day-60/envs
    mkdir -p "$D"
    cd "$D"
    if [ ! -e .seeded ]; then
      cat > main.tf <<'EOF'
    resource "local_file" "env" {
      filename = "${path.module}/out/env-${terraform.workspace}.txt"
      content  = "environment=${terraform.workspace}\n"
    }
    EOF
      terraform init -input=false -no-color >/dev/null
      touch .seeded
    fi
  tasks:
  - id_key: two-workspaces
    title: Create and apply two workspaces
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-60/envs/main.tf` names its output file after `terraform.workspace`. Create the workspaces `dev` and `staging` and run `terraform apply` once in each. Do not apply in the `default` workspace. You should end with `out/env-dev.txt` containing `environment=dev` and `out/env-staging.txt` containing `environment=staging`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-60/envs
      for ws in dev staging; do
        jq -e --arg f "out/env-$ws.txt" '[.resources[]|select(.type=="local_file" and .name=="env")][0].instances[0].attributes.filename|endswith($f)' "$D/terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
        [ "$(cat "$D/out/env-$ws.txt" 2>/dev/null)" = "environment=$ws" ] || exit 1
      done
      [ ! -e "$D/out/env-default.txt" ]
    hint_context: |
      Hint 1: `terraform workspace new NAME` creates a workspace and switches to it. Each workspace has its own state.
      Hint 2: `terraform workspace list` shows them and `*` marks the current one. Apply once per workspace.
      Hint 3: `terraform workspace new dev && terraform apply -auto-approve && terraform workspace new staging && terraform apply -auto-approve`.
    explanation_context: 'A workspace is a named state. The same configuration applied in `dev` and `staging` creates two sets of resources that Terraform tracks separately, here in `terraform.tfstate.d/<name>/terraform.tfstate`. `terraform.workspace` lets the configuration name things after the workspace. The check reads each workspace''s state file, so files created by hand do not pass.'
    solution_script: |
      cd /home/labuser/work/day-60/envs
      for ws in dev staging; do
        terraform workspace select "$ws" >/dev/null 2>&1 || terraform workspace new "$ws" >/dev/null
        terraform apply -auto-approve -input=false -no-color >/dev/null
      done
  - id_key: size-per-env
    title: Size each environment differently
    points: 25
    is_stateful: true
    description: |
      Add to `main.tf` a `local_file` named `replica` with `count` taken from a map by workspace: `dev` 1, `staging` 2, `prod` 3 (use `lookup` with a default of 1). Each replica writes `${path.module}/out/replica-<workspace>-<index>.txt`. Create the `prod` workspace and apply in `dev`, `staging` and `prod`. Plan must be empty in all three.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-60/envs
      cd "$D" || exit 1
      for pair in dev:1 staging:2 prod:3; do
        ws=${pair%%:*}; n=${pair##*:}
        jq -e --argjson n "$n" '[.resources[]|select(.name=="replica")][0].instances|length==$n' "terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
        c=$(ls out/replica-$ws-*.txt 2>/dev/null | wc -l); [ "$c" -eq "$n" ] || exit 1
        TF_WORKSPACE=$ws terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1 || exit 1
      done
    hint_context: |
      Hint 1: `count = lookup(local.replicas, terraform.workspace, 1)` with `locals { replicas = { dev = 1, staging = 2, prod = 3 } }`. Instances are `local_file.replica[0]`, `[1]`, ...
      Hint 2: use `count.index` in the filename: `out/replica-${terraform.workspace}-${count.index}.txt`.
      Hint 3: `terraform workspace new prod`, then for each workspace `terraform workspace select NAME && terraform apply -auto-approve`.
    explanation_context: 'The workspace name is an ordinary string in the configuration, so a map lookup turns it into per-environment settings. Each environment''s state is checked separately: dev has one replica, staging two, prod three. Selecting workspaces with `TF_WORKSPACE` in the check shows that a plan in every workspace is clean, so none was left half applied.'
    solution_script: |
      cd /home/labuser/work/day-60/envs
      cat > main.tf <<'EOF'
      locals {
        replicas = { dev = 1, staging = 2, prod = 3 }
      }

      resource "local_file" "env" {
        filename = "${path.module}/out/env-${terraform.workspace}.txt"
        content  = "environment=${terraform.workspace}\n"
      }

      resource "local_file" "replica" {
        count    = lookup(local.replicas, terraform.workspace, 1)
        filename = "${path.module}/out/replica-${terraform.workspace}-${count.index}.txt"
        content  = "replica ${count.index} of ${terraform.workspace}\n"
      }
      EOF
      for ws in dev staging prod; do
        terraform workspace select "$ws" >/dev/null 2>&1 || terraform workspace new "$ws" >/dev/null
        terraform apply -auto-approve -input=false -no-color >/dev/null
      done
  - id_key: env-tfvars
    title: Add per-environment variable files
    points: 25
    is_stateful: true
    description: |
      Add a string variable `banner` and a `local_file` named `banner` that writes `${path.module}/out/banner-<workspace>.txt` with the content `banner=<value>`. Create `envs/dev.tfvars` (`banner = "DEV"`) and `envs/prod.tfvars` (`banner = "PROD"`), and apply `dev` and `prod` each with its own `-var-file`. Plan in both must then be empty when run with the same var file.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-60/envs
      cd "$D" || exit 1
      [ "$(cat out/banner-dev.txt 2>/dev/null)" = "banner=DEV" ] || exit 1
      [ "$(cat out/banner-prod.txt 2>/dev/null)" = "banner=PROD" ] || exit 1
      for ws in dev prod; do
        jq -e '[.resources[]|select(.name=="banner")]|length==1' "terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
        TF_WORKSPACE=$ws terraform plan -var-file="envs/$ws.tfvars" -detailed-exitcode -input=false -lock=false >/dev/null 2>&1 || exit 1
      done
    hint_context: |
      Hint 1: `variable "banner" { type = string }` has no default, so each apply must be given a value, here from a tfvars file.
      Hint 2: `terraform apply -var-file=envs/dev.tfvars` in the `dev` workspace and `envs/prod.tfvars` in `prod`.
      Hint 3: select the workspace first (`terraform workspace select prod`), then apply with the matching var file. The wrong pair would write the wrong banner.
    explanation_context: 'Workspaces separate state, not settings. Real teams pair a workspace (or directory) with a variable file per environment, and CI chooses both from the environment name. The danger is a mismatch, such as applying prod.tfvars in the dev workspace, which Terraform cannot detect for you. That is why many teams prefer separate directories or accounts for production and use workspaces for look-alike environments.'
    solution_script: |
      cd /home/labuser/work/day-60/envs
      mkdir -p envs
      printf 'banner = "DEV"\n' > envs/dev.tfvars
      printf 'banner = "PROD"\n' > envs/prod.tfvars
      grep -q 'variable "banner"' main.tf || cat >> main.tf <<'EOF'

      variable "banner" {
        type = string
      }

      resource "local_file" "banner" {
        filename = "${path.module}/out/banner-${terraform.workspace}.txt"
        content  = "banner=${var.banner}\n"
      }
      EOF
      for ws in dev prod; do
        terraform workspace select "$ws" >/dev/null
        terraform apply -auto-approve -input=false -no-color -var-file="envs/$ws.tfvars" >/dev/null
      done
  - id_key: retire-staging
    title: Retire the staging environment
    points: 25
    is_stateful: true
    description: |
      Staging is no longer needed. Destroy everything in the `staging` workspace, switch to another workspace, and delete the `staging` workspace itself. `dev` and `prod` must be untouched, and you must not be left in `staging`.
      (The `banner` resource exists only in `dev` and `prod`; give `-var-file` or a `-var banner=x` flag if Terraform asks for it while destroying `staging`.)
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-60/envs
      cd "$D" || exit 1
      ! terraform workspace list | tr -d '* ' | grep -qx staging || exit 1
      [ ! -e terraform.tfstate.d/staging ] || exit 1
      ls out/*staging* >/dev/null 2>&1 && exit 1
      cur=$(terraform workspace show); [ "$cur" != staging ] || exit 1
      for ws in dev prod; do
        jq -e '[.resources[]|select(.name=="replica" or .name=="banner")]|length==2' "terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
        [ -e "out/banner-$ws.txt" ] || exit 1
      done
      exit 0
    hint_context: |
      Hint 1: you cannot delete the workspace you are in, and Terraform refuses to delete one that still has resources in its state.
      Hint 2: `terraform workspace select staging`, `terraform destroy`, then select another workspace, then `terraform workspace delete staging`.
      Hint 3: `terraform workspace select staging && terraform destroy -auto-approve -var banner=x && terraform workspace select default && terraform workspace delete staging`.
    explanation_context: 'Deleting a workspace only deletes its state. If resources are still in that state, deleting it would orphan them, so Terraform refuses unless you force it: destroy first, delete second. The `default` workspace cannot be deleted. The check requires that staging is gone from the list and the filesystem, that its files are gone, and that dev and prod still hold their resources.'
    solution_script: |
      cd /home/labuser/work/day-60/envs
      if terraform workspace list | tr -d '* ' | grep -qx staging; then
        terraform workspace select staging >/dev/null
        terraform destroy -auto-approve -input=false -no-color -var banner=x >/dev/null
      fi
      terraform workspace select default >/dev/null
      terraform workspace delete staging >/dev/null 2>&1 || true
---

One configuration often has to exist several times: dev, staging, prod. Terraform has a built-in answer, workspaces, and a common alternative, one directory or variable file per environment. Today you use both and learn where each breaks down.

## Workspaces: one config, many states

Every directory starts with a workspace called `default`. More workspaces share the same configuration but keep separate state.

```bash
terraform workspace list          # * marks the current one
terraform workspace new dev       # create and switch
terraform workspace select dev    # switch
terraform workspace show          # current name
```

```hcl
resource "local_file" "env" {
  filename = "${path.module}/out/env-${terraform.workspace}.txt"
  content  = "environment=${terraform.workspace}\n"
}
```

`terraform.workspace` is the current name, so you can put it in resource names. With the local backend each workspace's state is `terraform.tfstate.d/<name>/terraform.tfstate`. Remote backends keep the same idea under a prefix. For scripts, `TF_WORKSPACE=dev terraform plan` selects without switching.

[[lab-task:1]]

## Different settings per workspace

Turn the name into settings with a map. `lookup` gives a default for names not in the map.

```hcl
locals {
  replicas = { dev = 1, staging = 2, prod = 3 }
}

resource "local_file" "replica" {
  count    = lookup(local.replicas, terraform.workspace, 1)
  filename = "${path.module}/out/replica-${terraform.workspace}-${count.index}.txt"
  content  = "replica ${count.index}\n"
}
```

`count` creates numbered instances (`local_file.replica[0]`, `[1]`). Each workspace needs its own `apply`: switching workspace changes which state Terraform compares against, nothing more.

[[lab-task:2]]

## Variable files per environment

A map in the code is fine for one setting, but real environments differ in many values, and secrets must not live in the code. Keep one file per environment and pass it explicitly:

```bash
terraform workspace select prod
terraform apply -var-file=envs/prod.tfvars
```

The pairing workspace plus var file is a convention, not enforced: applying `prod.tfvars` in the dev workspace works and is a classic outage. Pipelines should derive both from one environment name.

[[lab-task:3]]

## When not to use workspaces, and removing one

Workspaces share code, backend and provider credentials. That is convenient for look-alike environments and risky for production, where you want different credentials, different access and a code change that reaches prod only when you choose. Many teams use a directory per environment (`envs/dev`, `envs/prod`) calling shared modules, or separate accounts.

To remove a workspace, destroy its resources first, switch away, then delete it:

```bash
terraform workspace select staging && terraform destroy
terraform workspace select default
terraform workspace delete staging       # refuses if the state still has resources
```

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d60-q1", "type": "mcq",
    "prompt": "What do Terraform workspaces isolate between environments?",
    "options": [
      {"id": "a", "text": "The state, but not the code, backend settings or provider credentials"},
      {"id": "b", "text": "The code, state and credentials"},
      {"id": "c", "text": "Only the variable values"},
      {"id": "d", "text": "Nothing, they are only labels"}
    ],
    "correct": "a",
    "explanation": "A workspace is a separate state in the same backend with the same configuration. Isolation of credentials and of when a code change reaches production needs separate directories, accounts or pipelines." },
  { "id": "d60-q2", "type": "mcq",
    "prompt": "You cannot run terraform workspace delete dev while it is selected. What is the right way?",
    "options": [
      {"id": "a", "text": "Destroy its resources, select another workspace, then delete it"},
      {"id": "b", "text": "Delete the terraform.tfstate.d directory by hand"},
      {"id": "c", "text": "Rename it to default"},
      {"id": "d", "text": "Run terraform init again"}
    ],
    "correct": "a",
    "explanation": "Deleting a workspace removes its state, so the real resources must be destroyed first or they would be orphaned. You must also be in a different workspace." }
] }
```
