---
kind: lesson
stable_key: 100-days/day-85/lesson
course: 100-days-of-devops
section: day-85-terraform-mock-cloud
section_title: 'Day 85: Terraform against the mock cloud'
section_position: 101
section_group: 'Block 8: Cloud (days 76 to 85)'
title: 'Day 85: Provision, repair and refactor cloud resources with Terraform'
estimated_minutes: 55
source:
  - original
---

For ten days you drove the cloud API by hand. Terraform turns those calls into a file: you declare what should exist, and it works out the calls, in the right order, and remembers what it made. Today you point it at the moto mock from days 76 to 84, so everything is safe and local. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`.

The `aws` provider is a very large program, so every `terraform` command in this lab takes 15 to 30 seconds. That is normal here; run `plan` before `apply`, and read the output while you wait.

## Pointing the provider at the mock

The provider is configured like any other, with a few settings that matter only because the target is not real AWS. The mock accepts any credentials, so the provider must not try to validate them or look up an account id; and S3 needs path style addressing because there is no DNS name for `bucket.localhost`.

```hcl
provider "aws" {
  region                      = "us-east-1"
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true
  s3_use_path_style           = true
  endpoints {
    s3  = "http://127.0.0.1:5566"
    sqs = "http://127.0.0.1:5566"
  }
}
```

`endpoints` rewrites the address of each service API. Declare it in the configuration instead of an environment variable and the file says where it points. The rest is ordinary: `variable` blocks make a configuration reusable, `resource` blocks declare objects, `output` blocks print results, and a reference such as `aws_s3_bucket.data.id` both fetches a value and tells Terraform to create the bucket first. In recent provider versions the bucket's versioning is a separate resource.

[[lab-task:1]]

## State and drift

Terraform keeps a **state file** (`terraform.tfstate` here) that records the real objects behind each resource block. A plan is computed in three steps: refresh the state from the provider, compare with the configuration, and list the difference. When someone changes an object outside Terraform, the next plan shows it: that is **drift**.

```bash
terraform plan        # refresh, compare, show what would change
terraform apply       # the same, then do it
terraform apply -refresh-only   # only update the state from reality
```

When you find drift you pick a direction. Apply to restore what the configuration says, or edit the configuration to adopt the new reality and apply. `-refresh-only` records reality in the state and changes nothing else, which is a review step, not a repair. Fixing it with the CLI instead hides the cause, because the state and the files were never involved. The habit that avoids most drift is to make every change through the configuration and treat the console as read only.

[[lab-task:2]]

## Modules and moved blocks

As a configuration grows you group resources into **modules**: a directory with its own variables, resources and outputs, called from the root with `module "name" { source = "./modules/name" ... }`. A module is how a team shares a tested building block. Its inputs are variables, and the root reads what it returns as `module.name.output_name`.

Moving existing resources into a module changes their address in the state from `aws_s3_bucket.data` to `module.storage.aws_s3_bucket.data`. To Terraform that looks like one object removed and another added, so unless you say otherwise the plan destroys and recreates, which for a bucket with data is a disaster. A `moved` block records the rename in code:

```hcl
moved {
  from = aws_s3_bucket.data
  to   = module.storage.aws_s3_bucket.data
}
```

The next apply rewrites the state and touches nothing real. Run `terraform init` after adding a `module` block, and read the plan before applying: a refactor should show no changes to infrastructure.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d85-q1", "type": "mcq",
    "prompt": "terraform plan shows that a queue attribute will be changed back, and you find out that a colleague raised it by hand during an incident because it fixed the problem. What is the right move?",
    "options": [
      {"id": "a", "text": "Decide which value is right: if the manual value is correct, put it in the configuration and apply; if not, apply to revert it"},
      {"id": "b", "text": "Always apply, because the configuration is always right"},
      {"id": "c", "text": "Run terraform apply -refresh-only so the plan goes quiet and leave the configuration alone"},
      {"id": "d", "text": "Delete the state file and start again"}
    ],
    "correct": "a",
    "explanation": "Drift is information. Sometimes the manual change was a real fix that belongs in code; sometimes it is a mistake to revert. Either way the end state is the configuration and reality agreeing. Refresh-only hides the difference without resolving it." },
  { "id": "d85-q2", "type": "mcq",
    "prompt": "You move two resources into a new module and run apply with no moved blocks. What does Terraform plan?",
    "options": [
      {"id": "a", "text": "Destroy the objects at the old addresses and create new ones at the module addresses"},
      {"id": "b", "text": "Nothing, because the configuration describes the same infrastructure"},
      {"id": "c", "text": "Only rename the objects in the cloud"},
      {"id": "d", "text": "An error, because modules cannot hold resources that already exist"}
    ],
    "correct": "a",
    "explanation": "Identity is the address, not the contents. Without a moved block (or terraform state mv) the old address has no configuration and the new one has no state, so one is destroyed and the other created." }
] }
```
