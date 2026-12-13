---
kind: lesson
stable_key: 100-days/day-58/lesson
course: 100-days-of-devops
section: day-58-terraform-state
section_title: 'Day 58: Terraform state'
section_position: 69
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 58: The state file is the memory'
estimated_minutes: 45
source:
  - original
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
