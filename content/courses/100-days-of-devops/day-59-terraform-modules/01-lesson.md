---
kind: lesson
id_key: 100-days/day-59/lesson
course: 100-days-of-devops
section: day-59-terraform-modules
section_title: "Day 59: Terraform modules"
section_position: 70
title: "Day 59: Package it once, reuse it everywhere"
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
    mkdir -p /home/labuser/work/day-59/stack
  tasks:
  - id_key: write-module
    title: Write and call a module
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-59/stack` create a module in `modules/note/` with `main.tf`, `variables.tf` and `outputs.tf`. It takes string inputs `name`, `title` and `body`, creates one `local_file` named `note` at `${path.root}/notes/<name>.txt` containing `# <title>`, a newline, `<body>` and a newline, and outputs `path` (the file path). In the root `main.tf` call it as `module "welcome"` with name `welcome`, title `Welcome` and body `Hello team`. Run `terraform init` and `terraform apply`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-59/stack
      for f in main variables outputs; do [ -s "$D/modules/note/$f.tf" ] || exit 1; done
      jq -e '[.resources[]|select(.module=="module.welcome" and .type=="local_file" and .name=="note")]|length==1' "$D/terraform.tfstate" >/dev/null || exit 1
      [ "$(cat "$D/notes/welcome.txt" 2>/dev/null)" = "$(printf '# Welcome\nHello team')" ] || exit 1
      terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: a module is just a directory of .tf files. The root calls it with `module "NAME" { source = "./modules/note"  ...inputs... }`.
      Hint 2: inside the module, `variable` blocks are the inputs and an `output` block is the return value. The root reads it as `module.welcome.path`.
      Hint 3: content = "# ${var.title}\n${var.body}\n"; filename = "${path.root}/notes/${var.name}.txt". After adding a module, run `terraform init` so it is registered.
    explanation_context: 'A module is a reusable group of resources with inputs (variables) and outputs. The resource lives in state under the module path, `module.welcome.local_file.note`, which is what the check looks for, so writing notes/welcome.txt by hand cannot pass. `init` must be re-run because it records the modules a configuration uses.'
    solution_script: |
      cd /home/labuser/work/day-59/stack
      mkdir -p modules/note
      cat > modules/note/variables.tf <<'EOF'
      variable "name" {
        type = string
      }

      variable "title" {
        type = string
      }

      variable "body" {
        type = string
      }
      EOF
      cat > modules/note/main.tf <<'EOF'
      resource "local_file" "note" {
        filename = "${path.root}/notes/${var.name}.txt"
        content  = "# ${var.title}\n${var.body}\n"
      }
      EOF
      cat > modules/note/outputs.tf <<'EOF'
      output "path" {
        value = local_file.note.filename
      }
      EOF
      cat > main.tf <<'EOF'
      module "welcome" {
        source = "./modules/note"
        name   = "welcome"
        title  = "Welcome"
        body   = "Hello team"
      }
      EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: reuse-module
    title: Reuse the module and expose its outputs
    points: 25
    is_stateful: true
    description: |
      Call the same module a second time as `module "goodbye"` (name `goodbye`, title `Goodbye`, body `See you soon`). In a root `outputs.tf` add an output `note_paths`: a map with keys `welcome` and `goodbye` whose values are each module's `path` output. Run `terraform init` and apply.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-59/stack
      [ "$(cat "$D/notes/goodbye.txt" 2>/dev/null)" = "$(printf '# Goodbye\nSee you soon')" ] || exit 1
      jq -e '[.resources[].module]|unique|sort==["module.goodbye","module.welcome"]' "$D/terraform.tfstate" >/dev/null || exit 1
      terraform -chdir="$D" output -json note_paths 2>/dev/null | jq -e '
        (keys|sort)==["goodbye","welcome"]
        and (.goodbye|endswith("/notes/goodbye.txt")) and (.welcome|endswith("/notes/welcome.txt"))' >/dev/null || exit 1
      terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: one module, two calls with different inputs gives two independent instances, each with its own state entries.
      Hint 2: read a module output as `module.NAME.path`. A map is written `{ welcome = module.welcome.path, goodbye = ... }`.
      Hint 3: add a second `module "goodbye" { source = "./modules/note" ... }`, then `output "note_paths" { value = { welcome = module.welcome.path  goodbye = module.goodbye.path } }` and apply. Every new `module` block needs `terraform init` first, even with a source you already use.
    explanation_context: 'The point of a module is that the same code makes different instances from different inputs. Everything a module exposes must go through an output; the root cannot reach into `module.welcome.local_file.note` directly. The check reads `terraform output -json`, so the output must be defined and applied, not just written.'
    solution_script: |
      cd /home/labuser/work/day-59/stack
      cat > main.tf <<'EOF'
      module "welcome" {
        source = "./modules/note"
        name   = "welcome"
        title  = "Welcome"
        body   = "Hello team"
      }

      module "goodbye" {
        source = "./modules/note"
        name   = "goodbye"
        title  = "Goodbye"
        body   = "See you soon"
      }
      EOF
      cat > outputs.tf <<'EOF'
      output "note_paths" {
        value = {
          welcome = module.welcome.path
          goodbye = module.goodbye.path
        }
      }
      EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
  - id_key: module-for-each
    title: Scale with for_each
    points: 30
    is_stateful: true
    description: |
      Replace the two module calls with one `module "note"` that uses `for_each` over a local map of three notes: `welcome` (`Welcome`, `Hello team`), `goodbye` (`Goodbye`, `See you soon`) and a new `faq` (`FAQ`, `Ask in the channel`). Keep the `note_paths` output working (a map of key to path). Use `moved` blocks so the two existing notes are moved to their new addresses, not recreated. Apply. Run `terraform init`, apply, and afterwards plan must be empty.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-59/stack
      jq -e '[.resources[].module]|unique|sort==["module.note[\"faq\"]","module.note[\"goodbye\"]","module.note[\"welcome\"]"]' "$D/terraform.tfstate" >/dev/null || exit 1
      [ "$(cat "$D/notes/faq.txt" 2>/dev/null)" = "$(printf '# FAQ\nAsk in the channel')" ] || exit 1
      [ "$(cat "$D/notes/welcome.txt" 2>/dev/null)" = "$(printf '# Welcome\nHello team')" ] || exit 1
      terraform -chdir="$D" output -json note_paths 2>/dev/null | jq -e '(keys|sort)==["faq","goodbye","welcome"] and (.faq|endswith("/notes/faq.txt"))' >/dev/null || exit 1
      grep -Eq 'moved[[:space:]]*\{' "$D"/*.tf || exit 1
      terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
    hint_context: |
      Hint 1: `for_each = local.notes` on a module call creates one instance per map key; inside use `each.key` and `each.value`. Instances are addressed `module.note["faq"]`.
      Hint 2: the old addresses `module.welcome` and `module.goodbye` no longer exist, so tell Terraform where they went: `moved { from = module.welcome  to = module.note["welcome"] }`.
      Hint 3: the output becomes `{ for k, m in module.note : k => m.path }`. Define `locals { notes = { welcome = { title = "Welcome" body = "Hello team" } ... } }`.
    explanation_context: 'for_each turns a data structure into infrastructure: adding a key to the map adds an instance, removing one destroys it, and each is addressed by its key so reordering never shuffles anything. `moved` blocks record a refactor in code: Terraform updates the state during the next apply instead of destroying and recreating, and the block can stay as documentation for teammates who apply later.'
    solution_script: |
      cd /home/labuser/work/day-59/stack
      cat > main.tf <<'EOF'
      locals {
        notes = {
          welcome = { title = "Welcome", body = "Hello team" }
          goodbye = { title = "Goodbye", body = "See you soon" }
          faq     = { title = "FAQ", body = "Ask in the channel" }
        }
      }

      module "note" {
        source   = "./modules/note"
        for_each = local.notes
        name     = each.key
        title    = each.value.title
        body     = each.value.body
      }

      moved {
        from = module.welcome
        to   = module.note["welcome"]
      }

      moved {
        from = module.goodbye
        to   = module.note["goodbye"]
      }
      EOF
      cat > outputs.tf <<'EOF'
      output "note_paths" {
        value = { for k, m in module.note : k => m.path }
      }
      EOF
      terraform init -input=false -no-color >/dev/null
      terraform apply -auto-approve -input=false -no-color >/dev/null
---

A configuration that repeats the same five resources for every team does not scale. A module packages resources behind inputs and outputs, so you write the pattern once and call it many times.

## A module is a directory

Any directory of `.tf` files is a module. The one you run `terraform` in is the **root module**; it calls **child modules**:

```
stack/
  main.tf             # root: calls the module
  outputs.tf
  modules/note/
    main.tf           # resources
    variables.tf      # inputs
    outputs.tf        # return values
```

```hcl
module "welcome" {
  source = "./modules/note"
  name   = "welcome"
  title  = "Welcome"
  body   = "Hello team"
}
```

Inputs are the child's `variable` blocks. The child can only be seen through its `output` blocks, read as `module.welcome.path`. Resources inside appear in state under the module path, for example `module.welcome.local_file.note`. Run `terraform init` after adding or changing any `module` block, because it registers modules (a registry or git `source` would be downloaded then).

[[lab-task:1]]

## Reusing and chaining

Call the same source twice with different inputs and you get two independent instances. Pass one module's output into another's input to wire them together, and expose what callers need through root outputs.

```hcl
output "note_paths" {
  value = {
    welcome = module.welcome.path
    goodbye = module.goodbye.path
  }
}
```

Good modules are small, have few inputs with sensible defaults, validate them, and return what callers need (ids, paths, names). Pin versions of modules you take from a registry.

[[lab-task:2]]

## for_each and moved blocks

```hcl
module "note" {
  source   = "./modules/note"
  for_each = local.notes          # a map; one instance per key
  name     = each.key
  title    = each.value.title
  body     = each.value.body
}

moved {
  from = module.welcome
  to   = module.note["welcome"]
}
```

`count` indexes instances by number, so removing the first item shifts everything; `for_each` uses a key, so only that instance changes. A `moved` block records a rename or refactor in code, and the next apply updates the state instead of destroying and recreating. It replaces most hand-run `terraform state mv`.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d59-q1", "type": "mcq",
    "prompt": "The root module needs the id of a resource created inside a child module. How does it get it?",
    "options": [
      {"id": "a", "text": "The child declares an output and the root reads module.NAME.output_name"},
      {"id": "b", "text": "The root references module.NAME.resource_type.resource_name directly"},
      {"id": "c", "text": "The root reads the child's variables"},
      {"id": "d", "text": "Resources in modules are global and can be referenced by name"}
    ],
    "correct": "a",
    "explanation": "A module is a boundary: only its outputs are visible to the caller, which keeps the internals free to change." },
  { "id": "d59-q2", "type": "mcq",
    "prompt": "You manage servers with count and delete the first element of the list. What goes wrong, and what avoids it?",
    "options": [
      {"id": "a", "text": "Later elements shift index and get replaced; use for_each with stable keys"},
      {"id": "b", "text": "Nothing, count tracks items by name"},
      {"id": "c", "text": "Terraform refuses to plan; use workspaces"},
      {"id": "d", "text": "Only the first element is replaced; use depends_on"}
    ],
    "correct": "a",
    "explanation": "count addresses instances by position, so removing one renumbers the rest. for_each addresses them by key, so only the removed key is affected." }
] }
```
