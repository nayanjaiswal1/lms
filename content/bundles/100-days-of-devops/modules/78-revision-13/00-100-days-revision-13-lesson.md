---
kind: lesson
stable_key: 100-days/revision-13/lesson
course: 100-days-of-devops
section: revision-13
section_title: 'Revision & Test 13: days 61 to 65'
section_position: 78
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Revision 13: Backends, drift, Ansible inventory, playbooks, roles and Vault (days 61 to 65)'
estimated_minutes: 15
source:
  - original
---

Five days that finish Terraform and start configuration management with Ansible. Skim the recap, redo any lab you found slow, then take the test.

## Day 61: Backends and locking

- A `backend` block says where state lives; it cannot use variables, so pass settings with `init -backend-config=FILE`. Changing them needs `init -migrate-state` (copy) or `-reconfigure` (start fresh); check with a plan afterwards.
- Writers take a lock; a second writer fails with the holder's ID, who and when. `-lock-timeout` waits. A local lock dies with the process; remote locks can go stale. `force-unlock ID` only after the holder is confirmed gone. `-lock=false` is for read-only commands.

## Day 62: Import and drift

- `import ADDRESS ID` (or an `import` block) writes an existing object into state; you write the configuration and iterate until the plan is empty. Not every resource supports import.
- Drift is a difference Terraform did not cause. `plan -detailed-exitcode` (2 on changes) finds it; `-refresh-only` updates state only. Settle it by reverting (apply) or accepting (change the code first, then apply). `apply -replace=ADDRESS` rebuilds one object.

## Day 63: Ansible inventory and ad hoc

- Inventory = hosts, groups (`[g:children]`), variables (`[all:vars]`, `group_vars/`, `host_vars/`); `ansible-inventory --list` shows the merged result. `ansible_connection=local` runs on the control machine.
- Ad hoc: `ansible PATTERN -m MODULE -a ARGS`. Patterns: `a:b`, `a:!b`, `a:&b`. Modules are idempotent (`changed: false`); `command`/`shell` are not unless you add `creates`, `removes` or `changed_when`.

## Day 64: Playbooks and handlers

- Play = hosts + vars + tasks (+ handlers). A converged second run shows `changed=0`. `notify` queues a handler only when the task changed; it runs once at the end.
- `--check --diff` previews (command and shell are skipped); `-e` overrides all variables; `changed_when: false` for read-only commands.

## Day 65: Roles and Vault

- Role layout: `tasks`, `defaults`, `vars`, `templates`, `files`, `handlers`, `meta`; `ansible-galaxy role init --offline`. Precedence low to high: defaults, inventory, play vars, role vars, role params, `-e`.
- `ansible-vault encrypt/view/edit/rekey`; header `$ANSIBLE_VAULT;1.1;AES256`; the password file stays out of git (mode 0600); `no_log: true` on tasks using secrets.
