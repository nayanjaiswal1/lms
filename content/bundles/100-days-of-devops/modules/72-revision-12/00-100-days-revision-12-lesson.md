---
kind: lesson
stable_key: 100-days/revision-12/lesson
course: 100-days-of-devops
section: revision-12
section_title: 'Revision & Test 12: days 56 to 60'
section_position: 72
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Revision 12: Terraform basics, variables, state, modules, workspaces (days 56 to 60)'
estimated_minutes: 15
source:
  - original
---

Five days of Terraform in one page. Skim the recap, redo any lab you found slow, then take the test.

## Day 56: The core loop

- `init` installs providers into `.terraform/` and pins them in `.terraform.lock.hcl` (commit the lock file, not `.terraform/`). `plan` diffs configuration against state; `apply` executes; `destroy` removes what the state tracks.
- `plan -out=FILE` then `apply FILE` runs exactly what was reviewed. `plan -detailed-exitcode`: 0 no changes, 2 changes, 1 error. New provider or module means `init` again.

## Day 57: Variables, locals, outputs

- `variable` = input (type, default, `validation`); `locals` = named expression; `output` = return value. Precedence, low to high: default, `TF_VAR_*`, `terraform.tfvars`, `*.auto.tfvars`, `-var-file`/`-var`.
- `sensitive = true` hides values on the console only; they stay in plain text in state. `terraform output -json` is the script interface.

## Day 58: State

- State maps addresses to real objects. `state list/show` read it; `state mv` (or a `moved` block) renames without recreating; `state rm` forgets without destroying (and the block must go too).
- A `backend` decides where state lives; `init -migrate-state` copies it. Local files have no locking or sharing; remote backends add both. State holds secrets: never commit it.

## Day 59: Modules

- A module is a directory with inputs (variables) and outputs; only outputs are visible to the caller. Resources appear in state as `module.NAME.type.name`.
- `for_each` addresses instances by key, `count` by position (removing item 0 shifts the rest). Use `moved` blocks for refactors. New `module` blocks need `init`.

## Day 60: Workspaces and environments

- A workspace is a separate state for the same configuration; `terraform.workspace` is its name; `TF_WORKSPACE` selects without switching. Destroy before deleting a workspace; `default` cannot be deleted.
- Workspaces do not isolate code, backend or credentials. Pair them with a var file per environment, or use a directory or account per environment for production.
