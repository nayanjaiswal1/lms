---
kind: lesson
id_key: 100-days/day-62/lesson
course: 100-days-of-devops
section: day-62-import-drift
section_title: "Day 62: Import and drift"
section_position: 74
title: "Day 62: Adopting existing things and catching drift"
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
    D=/home/labuser/work/day-62
    mkdir -p "$D/import/legacy" "$D/drift/live"
    if [ ! -e "$D/.seeded" ]; then
      n=$(( (RANDOM * 32768 + RANDOM) % 900000 + 1000 ))
      printf 'ticket=%s range=1000-999999\n' "$n" > "$D/import/legacy/ticket.txt"
      printf '# Resources are added by the student.\n' > "$D/import/main.tf"
      cat > "$D/drift/main.tf" <<'EOF'
    resource "local_file" "config" {
      filename = "${path.module}/live/app.conf"
      content  = "mode=prod\nworkers=2\n"
    }
    EOF
      (cd "$D/drift" && terraform init -input=false -no-color >/dev/null && terraform apply -auto-approve -input=false -no-color >/dev/null)
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: import-existing
    title: Import a value that already exists
    points: 25
    is_stateful: true
    description: |
      An old system already picked a random ticket number, recorded in `/home/labuser/work/day-62/import/legacy/ticket.txt` (`ticket=N range=1000-999999`). In `import/main.tf` declare a `random_integer` resource named `ticket` with `min = 1000` and `max = 999999`, and bring the existing number under Terraform control with an import. Do not apply a new random one. The import ID for `random_integer` is `result,min,max`. Afterwards `terraform plan` must show no changes.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-62/import || exit 1
      want=$(sed -n 's/^ticket=\([0-9]*\) .*/\1/p' legacy/ticket.txt)
      [ -n "$want" ] || exit 1
      grep -q 'random_integer' ./*.tf || exit 1
      jq -e --argjson w "$want" '[.resources[]|select(.type=="random_integer" and .name=="ticket")][0].instances[0].attributes | (.result==$w and .min==1000 and .max==999999)' terraform.tfstate >/dev/null || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: the provider is new in this directory, so run `terraform init` after adding the resource. Then look at `terraform import -help`; the command takes an address and an ID.
      Hint 2: the address is `random_integer.ticket`. The ID joins the existing result with the settings, for example `4711,1000,999999`.
      Hint 3: `terraform init && terraform import random_integer.ticket "$(sed -n 's/^ticket=\([0-9]*\) .*/\1/p' legacy/ticket.txt),1000,999999"`.
    explanation_context: 'Import writes an existing object into the state under the address you chose; it never changes configuration and creates nothing. The check compares the number in the state with the legacy file, so only a real import passes (an apply would draw a different random number), and a clean plan shows the configuration matches what was imported. For resources with many arguments, a Terraform 1.5+ `import` block with `terraform plan -generate-config-out=generated.tf` writes a starting configuration for you.'
    solution_script: |
      cd /home/labuser/work/day-62/import
      rm -f terraform.tfstate terraform.tfstate.backup
      cat > main.tf <<'EOF'
      resource "random_integer" "ticket" {
        min = 1000
        max = 999999
      }
      EOF
      terraform init -input=false -no-color >/dev/null
      n=$(sed -n 's/^ticket=\([0-9]*\) .*/\1/p' legacy/ticket.txt)
      terraform import -input=false -no-color random_integer.ticket "$n,1000,999999" >/dev/null
  - id_key: detect-drift
    title: Cause drift and capture the plan
    points: 25
    is_stateful: true
    description: |
      `drift/` manages `live/app.conf` with a `local_file`. Someone edits the file by hand: change `workers=2` to `workers=5` directly in `live/app.conf` (with `sed` or an editor, not through Terraform). Then run a plan and save it as `drift/drift.tfplan` (`-out`). Leave `main.tf` alone. The saved plan must show that Terraform noticed the change outside of Terraform.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-62/drift || exit 1
      grep -q '^workers=5$' live/app.conf || exit 1
      grep -q 'workers=2' main.tf || exit 1
      [ -s drift.tfplan ] && [ drift.tfplan -nt live/app.conf ] || exit 1
      terraform show -json drift.tfplan 2>/dev/null | jq -e '(.resource_drift|length>=1) and ([.resource_changes[]|select(.address=="local_file.config")|.change.actions[]]|index("create")!=null)' >/dev/null
    hint_context: |
      Hint 1: Terraform compares the real file with the state during every plan (the refresh step). You only need to change the file and plan afterwards.
      Hint 2: `sed -i 's/workers=2/workers=5/' live/app.conf`, then `terraform plan -out=drift.tfplan`. A plan that finds changes exits with code 2 when you add `-detailed-exitcode`; that is not an error.
      Hint 3: `sed -i 's/workers=2/workers=5/' live/app.conf && terraform plan -out=drift.tfplan`. Check it with `terraform show drift.tfplan`.
    explanation_context: 'Drift is any difference between the real world and the state that Terraform did not cause. The provider reads the file during refresh, sees that its content no longer matches what it wrote, and so wants to create it again from the configuration. `resource_drift` in the plan JSON records what changed outside, and the check requires your plan file to be newer than your edit, so a plan made before the change does not count. `plan -detailed-exitcode` (exit 2 on changes) is how pipelines detect drift on a schedule.'
    solution_script: |
      cd /home/labuser/work/day-62/drift
      cat > main.tf <<'EOF'
      resource "local_file" "config" {
        filename = "${path.module}/live/app.conf"
        content  = "mode=prod\nworkers=2\n"
      }
      EOF
      terraform apply -auto-approve -input=false -no-color >/dev/null
      sed -i 's/workers=2/workers=5/' live/app.conf
      terraform plan -input=false -no-color -out=drift.tfplan >/dev/null || true
  - id_key: revert-drift
    title: Revert the drift with apply
    points: 25
    is_stateful: true
    description: |
      The manual edit was a mistake. Make the file match the configuration again by applying through Terraform (you can apply the saved `drift.tfplan` or run a new apply). `live/app.conf` must contain `workers=2` again, `main.tf` must still say `workers=2`, and a plan must show no changes.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-62/drift || exit 1
      [ "$(cat live/app.conf 2>/dev/null)" = "$(printf 'mode=prod\nworkers=2')" ] || exit 1
      grep -q 'workers=2' main.tf || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: the configuration is the desired state. Applying makes the real world match it.
      Hint 2: `terraform apply` shows the plan and asks for confirmation; `-auto-approve` skips the question.
      Hint 3: `terraform apply -auto-approve`, then `terraform plan -detailed-exitcode; echo $?` should print 0.
    explanation_context: 'Reverting is the default answer to drift: Terraform rewrites the file from the configuration. This is right when the manual change was unauthorised, and wrong when it was a deliberate hotfix, which is the next task. Either way a clean plan with exit code 0 afterwards is the proof.'
    solution_script: |
      cd /home/labuser/work/day-62/drift
      cat > main.tf <<'EOF'
      resource "local_file" "config" {
        filename = "${path.module}/live/app.conf"
        content  = "mode=prod\nworkers=2\n"
      }
      EOF
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: accept-drift
    title: Accept the change in code instead
    points: 25
    is_stateful: true
    description: |
      After all, the team decides that five workers is right. Make the code the source of truth: change `main.tf` so the content is `mode=prod` and `workers=5`, apply, and end with `live/app.conf` containing `workers=5` and a plan with no changes. Editing only the file by hand does not count.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-62/drift || exit 1
      grep -q 'workers=5' main.tf || exit 1
      [ "$(cat live/app.conf 2>/dev/null)" = "$(printf 'mode=prod\nworkers=5')" ] || exit 1
      terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: the `content` argument is the desired file. Change the number there, not in `live/app.conf`.
      Hint 2: after editing `main.tf`, `terraform plan` shows a change and `terraform apply` writes it.
      Hint 3: `sed -i 's/workers=2/workers=5/' main.tf && terraform apply -auto-approve`.
    explanation_context: 'When the real change is right, update the code (through review in a real team) and apply so that code, state and reality agree again. Doing it the other way round, editing the live object first and the code later, is exactly how drift appears, so the order matters: code first. A plan with exit code 0 confirms all three agree.'
    solution_script: |
      cd /home/labuser/work/day-62/drift
      cat > main.tf <<'EOF'
      resource "local_file" "config" {
        filename = "${path.module}/live/app.conf"
        content  = "mode=prod\nworkers=5\n"
      }
      EOF
      terraform apply -auto-approve -input=false -no-color >/dev/null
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
