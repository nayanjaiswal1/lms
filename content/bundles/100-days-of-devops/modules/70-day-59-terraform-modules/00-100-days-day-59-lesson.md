---
kind: lesson
stable_key: 100-days/day-59/lesson
course: 100-days-of-devops
section: day-59-terraform-modules
section_title: 'Day 59: Terraform modules'
section_position: 70
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 59: Package it once, reuse it everywhere'
estimated_minutes: 45
source:
  - original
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
