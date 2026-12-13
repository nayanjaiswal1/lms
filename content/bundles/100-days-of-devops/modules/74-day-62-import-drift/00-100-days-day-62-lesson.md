---
kind: lesson
stable_key: 100-days/day-62/lesson
course: 100-days-of-devops
section: day-62-import-drift
section_title: 'Day 62: Import and drift'
section_position: 74
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 62: Adopting existing things and catching drift'
estimated_minutes: 45
source:
  - original
---

Real environments are never only what Terraform created. Someone built a resource by hand before the team adopted Terraform, someone else fixes a setting in an emergency, and Terraform's picture of the world goes stale. Today you adopt something that exists, detect a hand edit, and settle it both ways.

## Import: bring an existing object under management

`terraform import ADDRESS ID` records an existing object in the state under the address you wrote in the configuration. It does not create or change the real object and it does not write configuration, so you write the `resource` block first.

```hcl
resource "random_integer" "ticket" {
  min = 1000
  max = 999999
}
```

```bash
terraform init                                            # a new provider needs init
terraform import random_integer.ticket 4711,1000,999999   # ID format is defined by each resource type
terraform plan                                            # empty plan = configuration matches what you imported
```

The ID format comes from the provider documentation of each resource; here it is `result,min,max`. If the plan after import still shows changes, your arguments differ from the real object, so fix the code until the plan is empty. Since Terraform 1.5 an `import { to = ADDRESS  id = "..." }` block does the same inside a normal plan and apply, and `terraform plan -generate-config-out=generated.tf` can draft the resource block. Not every resource supports import (the `local_file` resource does not, because its files are fully defined by the configuration).

[[lab-task:1]]

## Drift: the world changed behind your back

Every `plan` first refreshes: it asks the provider for the current state of each resource and compares it to the state file. A difference that Terraform did not cause is drift. In the plan output it appears as "Objects have changed outside of Terraform", and in saved-plan JSON as `resource_drift`.

```bash
terraform plan -detailed-exitcode     # 0 clean, 1 error, 2 changes (also drift)
terraform plan -out=drift.tfplan
terraform show drift.tfplan           # read a saved plan
terraform plan -refresh-only          # show only drift, propose to update the state, change nothing real
```

A scheduled pipeline that runs `plan -detailed-exitcode` and alerts on exit code 2 is the cheapest drift detector there is.

[[lab-task:2]]

## Settling drift, option 1: revert

You must decide whether the real change or the code is right. If the manual change was wrong, `terraform apply` rewrites the real object from the configuration. To force a rebuild of one object without any drift, use `terraform apply -replace=ADDRESS`.

[[lab-task:3]]

## Settling drift, option 2: accept

If the manual change was right, edit the configuration to match, then apply (or, for settings you do not want to manage, add `ignore_changes` in a `lifecycle` block). `terraform apply -refresh-only` copies the new real values into the state, but that alone leaves the code out of date, so the next ordinary apply would undo the change. Code first, then apply, is the order that keeps all three in agreement.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d62-q1", "type": "mcq",
    "prompt": "After terraform import the next plan still wants to change the imported resource. What does that mean?",
    "options": [
      {"id": "a", "text": "Your configuration differs from the real object, so adjust the code until the plan is empty"},
      {"id": "b", "text": "The import failed and must be repeated"},
      {"id": "c", "text": "Import always needs a following apply to finish"},
      {"id": "d", "text": "The state is corrupt"}
    ],
    "correct": "a",
    "explanation": "Import only fills the state. Whatever the plan still shows is the gap between your code and reality, which you close by editing the code (or deciding to change the real object)." },
  { "id": "d62-q2", "type": "mcq",
    "prompt": "A scheduled job must fail when the real infrastructure no longer matches the code. Which command and result do you test?",
    "options": [
      {"id": "a", "text": "terraform plan -detailed-exitcode returning 2"},
      {"id": "b", "text": "terraform validate returning 0"},
      {"id": "c", "text": "terraform fmt -check returning 1"},
      {"id": "d", "text": "terraform output returning an empty string"}
    ],
    "correct": "a",
    "explanation": "validate and fmt only look at the code. A plan compares code, state and the refreshed real world, and -detailed-exitcode turns any difference, including drift, into exit code 2." }
] }
```
