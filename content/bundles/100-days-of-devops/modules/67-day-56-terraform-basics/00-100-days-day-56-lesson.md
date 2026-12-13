---
kind: lesson
stable_key: 100-days/day-56/lesson
course: 100-days-of-devops
section: day-56-terraform-basics
section_title: 'Day 56: Terraform basics'
section_position: 67
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 56: Describe it, plan it, apply it'
estimated_minutes: 40
source:
  - original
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
