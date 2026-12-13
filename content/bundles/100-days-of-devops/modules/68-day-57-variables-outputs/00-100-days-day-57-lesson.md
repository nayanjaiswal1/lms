---
kind: lesson
stable_key: 100-days/day-57/lesson
course: 100-days-of-devops
section: day-57-variables-outputs
section_title: 'Day 57: Variables, outputs, locals'
section_position: 68
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 57: Stop hard-coding values'
estimated_minutes: 45
source:
  - original
---

Yesterday every value sat inside the resource. Real configurations are reused for dev, staging and prod, so the values that change must be inputs, and the values other tools need must be outputs.

## Input variables

```hcl
variable "port" {
  type        = number
  default     = 8080
  description = "Port the app listens on"

  validation {
    condition     = var.port >= 1024 && var.port <= 65535
    error_message = "port must be between 1024 and 65535."
  }
}
```

Reference it as `var.port`, inside strings as `"port=${var.port}"`. A variable without a default must be supplied or `plan` asks for it. Types are `string`, `number`, `bool`, `list(...)`, `map(...)` and `object({...})`. Validation runs before anything is planned, so bad input fails fast.

[[lab-task:1]]

## Setting values: tfvars and precedence

```bash
terraform plan -var port=9000          # one value on the command line
terraform plan -var-file=prod.tfvars   # a file you name
export TF_VAR_port=9000                # environment variable
```

`terraform.tfvars` and `*.auto.tfvars` load on their own. Later sources win: defaults, then environment, then `terraform.tfvars`, then `*.auto.tfvars`, then `-var-file` and `-var` as written. Keep one tfvars file per environment and never put secrets in files you commit.

[[lab-task:2]]

## Local values

```hcl
locals {
  name_prefix = "${var.app_name}-${var.env}"
  common_tags = { app = var.app_name, env = var.env }
}
```

A local is a named expression, read as `local.name_prefix`. It cannot be set from outside, which is the point: it keeps one derived value in one place. Changing a resource argument that cannot be updated in place makes Terraform replace the resource (`-/+` in the plan).

[[lab-task:3]]

## Outputs

```hcl
output "app_url" {
  value = "http://localhost:${var.port}"
}

output "admin_password" {
  value     = random_password.admin.result
  sensitive = true
}
```

```bash
terraform output                      # all outputs, sensitive ones shown as <sensitive>
terraform output -raw app_url         # one value, no quotes: good for scripts
terraform output -json                # machine readable, includes sensitive values
```

`sensitive = true` only keeps the value out of terminal output. It is stored in plain text in the state, so protect the state like a secret.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d57-q1", "type": "mcq",
    "prompt": "terraform.tfvars sets port = 9090, the variable default is 8080, and you run terraform plan -var port=7000. Which value does Terraform use?",
    "options": [
      {"id": "a", "text": "7000"},
      {"id": "b", "text": "9090"},
      {"id": "c", "text": "8080"},
      {"id": "d", "text": "It reports a conflict and stops"}
    ],
    "correct": "a",
    "explanation": "Command line -var has the highest precedence. Then -var-file, then *.auto.tfvars, then terraform.tfvars, then the environment, then the default." },
  { "id": "d57-q2", "type": "mcq",
    "prompt": "An output is marked sensitive = true. Where is its value still stored in readable form?",
    "options": [
      {"id": "a", "text": "In the state file"},
      {"id": "b", "text": "Nowhere, Terraform encrypts it"},
      {"id": "c", "text": "Only in the plan file"},
      {"id": "d", "text": "In the .terraform.lock.hcl file"}
    ],
    "correct": "a",
    "explanation": "Sensitive only redacts console output. The value is plain text in terraform.tfstate, so the state needs access control and encryption at rest." }
] }
```
