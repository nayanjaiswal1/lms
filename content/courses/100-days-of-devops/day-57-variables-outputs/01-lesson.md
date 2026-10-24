---
kind: lesson
id_key: 100-days/day-57/lesson
course: 100-days-of-devops
section: day-57-variables-outputs
section_title: "Day 57: Variables, outputs, locals"
section_position: 68
title: "Day 57: Stop hard-coding values"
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
    D=/home/labuser/work/day-57/app
    mkdir -p "$D"
    cd "$D"
    if [ ! -e .seeded ]; then
      cat > main.tf <<'EOF'
    resource "local_file" "conf" {
      filename = "${path.module}/app.conf"
      content  = "env=dev\nport=8080\n"
    }
    EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
      touch .seeded
    fi
  tasks:
  - id_key: declare-variables
    title: Turn constants into variables
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-57/app/main.tf` hard-codes `env=dev` and `port=8080` in the content of `local_file.conf`. Create `variables.tf` with a string variable `env` (default `dev`) and a number variable `port` (default `8080`). Add a validation to `port` so only 1024 to 65535 is accepted. Make `main.tf` use both variables in the file content (same text as before: `env=...` and `port=...`, one per line).
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-57/app
      T() { terraform -chdir="$D" plan -input=false -lock=false -no-color "$@" 2>&1; }
      out=$(T -var port=80); [ $? -ne 0 ] && grep -q 'Invalid value for variable' <<<"$out" || exit 1
      T -var port=9000 -detailed-exitcode >/dev/null; [ $? -eq 2 ] || exit 1
      T -var env=prod -detailed-exitcode >/dev/null; [ $? -eq 2 ] || exit 1
      T -detailed-exitcode >/dev/null
    hint_context: |
      Hint 1: `variable "port" { type = number default = 8080 }` declares an input; use it as `var.port` inside strings with `${var.port}`.
      Hint 2: a `validation` block goes inside the variable: `condition = var.port >= 1024 && var.port <= 65535` and an `error_message`.
      Hint 3: content = "env=${var.env}\nport=${var.port}\n". With the defaults, `terraform plan` must show no changes.
    explanation_context: 'The check does not read your text, it runs Terraform. A port of 80 must be rejected with the validation error, and overriding `port` or `env` on the command line must change the plan, which proves the values really flow into the resource. With the defaults the plan must stay empty, so you refactored without changing the result.'
    solution_script: |
      cd /home/labuser/work/day-57/app
      cat > variables.tf <<'EOF'
      variable "env" {
        type    = string
        default = "dev"
      }

      variable "port" {
        type    = number
        default = 8080

        validation {
          condition     = var.port >= 1024 && var.port <= 65535
          error_message = "port must be between 1024 and 65535."
        }
      }
      EOF
      cat > main.tf <<'EOF'
      resource "local_file" "conf" {
        filename = "${path.module}/app.conf"
        content  = "env=${var.env}\nport=${var.port}\n"
      }
      EOF
      rm -f terraform.tfvars
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: tfvars-file
    title: Set values in a tfvars file
    points: 25
    is_stateful: true
    description: |
      Create `terraform.tfvars` in the project with `env = "staging"` and `port = 9090`, then apply, without passing any `-var` flags. `app.conf` must now say `env=staging` and `port=9090`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-57/app
      grep -Eq '^[[:space:]]*env[[:space:]]*=[[:space:]]*"staging"' "$D/terraform.tfvars" || exit 1
      grep -Eq '^[[:space:]]*port[[:space:]]*=[[:space:]]*9090' "$D/terraform.tfvars" || exit 1
      jq -e '[.resources[]|select(.name=="conf")][0].instances[0].attributes.content=="env=staging\nport=9090\n"' "$D/terraform.tfstate" >/dev/null || exit 1
      terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1 || exit 1
      terraform -chdir="$D" plan -var port=7000 -detailed-exitcode -input=false -lock=false >/dev/null 2>&1; [ $? -eq 2 ]
    hint_context: |
      Hint 1: Terraform loads `terraform.tfvars` and any `*.auto.tfvars` automatically. The syntax is plain `name = value` lines, no `variable` keyword.
      Hint 2: strings need quotes, numbers do not: `env = "staging"` and `port = 9090`.
      Hint 3: write the two lines, then `terraform apply -auto-approve`.
    explanation_context: 'Values come from many places; later ones win: defaults, then terraform.tfvars, then *.auto.tfvars, then -var-file and -var on the command line, with TF_VAR_name environment variables just above the defaults. The check applies exactly that rule: the tfvars file feeds a plain plan, and a -var on the command line still overrides it.'
    solution_script: |
      cd /home/labuser/work/day-57/app
      printf 'env  = "staging"\nport = 9090\n' > terraform.tfvars
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: locals-prefix
    title: Name things with a local value
    points: 25
    is_stateful: true
    description: |
      Add a string variable `app_name` (default `shop`) and a `locals` block with `name_prefix = "${var.app_name}-${var.env}"`. Change `local_file.conf` so its file is `${path.module}/${local.name_prefix}.conf` (so `shop-staging.conf`). Apply. The old `app.conf` must be gone, replaced by Terraform.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-57/app
      cat "$D"/*.tf | grep -Eq 'locals[[:space:]]*\{' || exit 1
      cat "$D"/*.tf | grep -q 'local\.name_prefix' || exit 1
      cat "$D"/*.tf | grep -Eq 'variable[[:space:]]+"app_name"' || exit 1
      jq -e '[.resources[]|select(.name=="conf")][0].instances[0].attributes.filename|endswith("/shop-staging.conf")' "$D/terraform.tfstate" >/dev/null || exit 1
      [ -f "$D/shop-staging.conf" ] && [ ! -e "$D/app.conf" ] || exit 1
      terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: `locals { name = expression }` defines a value you reuse as `local.name`; unlike a variable it cannot be set from outside.
      Hint 2: a changed `filename` forces a replace (`-/+`): Terraform deletes the old file and creates the new one.
      Hint 3: `locals { name_prefix = "${var.app_name}-${var.env}" }` and `filename = "${path.module}/${local.name_prefix}.conf"`, then apply.
    explanation_context: 'Variables are inputs, locals are named expressions computed inside the module. Use a local when the same derived value appears in several places so a naming rule lives in one line. Changing an argument that cannot be updated in place makes Terraform replace the resource, which is why app.conf disappears; copying the file by hand would leave the state pointing at the wrong place.'
    solution_script: |
      cd /home/labuser/work/day-57/app
      grep -q app_name variables.tf || cat >> variables.tf <<'EOF'

      variable "app_name" {
        type    = string
        default = "shop"
      }
      EOF
      cat > main.tf <<'EOF'
      locals {
        name_prefix = "${var.app_name}-${var.env}"
      }

      resource "local_file" "conf" {
        filename = "${path.module}/${local.name_prefix}.conf"
        content  = "env=${var.env}\nport=${var.port}\n"
      }
      EOF
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: outputs
    title: Publish outputs, one of them secret
    points: 25
    is_stateful: true
    description: |
      Add a `random_password` resource named `admin` (length 16, no special characters) and an `outputs.tf` with three outputs: `app_url` = `http://localhost:` plus the port, `config_file` = the path of the config file resource, and `admin_password` = the generated password marked `sensitive = true`. Run `terraform init` (new provider) and apply, then try `terraform output`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-57/app
      jq -e '[.resources[]|select(.type=="random_password" and .name=="admin")]|length==1' "$D/terraform.tfstate" >/dev/null || exit 1
      terraform -chdir="$D" output -json 2>/dev/null | jq -e '
        .app_url.value=="http://localhost:9090"
        and (.config_file.value|endswith("/shop-staging.conf"))
        and .admin_password.sensitive==true
        and (.admin_password.value|length==16)' >/dev/null
    hint_context: |
      Hint 1: `output "name" { value = ... }` exposes a value after apply; `sensitive = true` hides it in `terraform output` and the apply log.
      Hint 2: `resource "random_password" "admin" { length = 16  special = false }`; reference attributes as `random_password.admin.result` and `local_file.conf.filename`.
      Hint 3: you need `terraform init` after adding the random provider, then `terraform apply`. `terraform output -raw admin_password` prints the secret on demand.
    explanation_context: 'Outputs are the return values of a configuration, read by people, scripts (`terraform output -json`) and other modules. `sensitive = true` only hides a value from the console; it is still stored in plain text in the state file, which is why state must be protected. The check reads `terraform output -json`, so the outputs must really exist in the applied state, with the secret flagged.'
    solution_script: |
      cd /home/labuser/work/day-57/app
      cat > secrets.tf <<'EOF'
      resource "random_password" "admin" {
        length  = 16
        special = false
      }
      EOF
      cat > outputs.tf <<'EOF'
      output "app_url" {
        value = "http://localhost:${var.port}"
      }

      output "config_file" {
        value = local_file.conf.filename
      }

      output "admin_password" {
        value     = random_password.admin.result
        sensitive = true
      }
      EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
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
