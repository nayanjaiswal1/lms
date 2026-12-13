---
kind: lesson
stable_key: 100-days/day-60/lesson
course: 100-days-of-devops
section: day-60-workspaces-environments
section_title: 'Day 60: Workspaces and environments'
section_position: 71
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 60: One configuration, many environments'
estimated_minutes: 45
source:
  - original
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
