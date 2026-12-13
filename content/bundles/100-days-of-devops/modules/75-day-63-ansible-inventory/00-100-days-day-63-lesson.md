---
kind: lesson
stable_key: 100-days/day-63/lesson
course: 100-days-of-devops
section: day-63-ansible-inventory
section_title: 'Day 63: Ansible inventory and ad hoc commands'
section_position: 75
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 63: Telling Ansible what it manages'
estimated_minutes: 45
source:
  - original
---

Ansible manages machines by running small programs, called modules, on them. It needs to know which machines exist and how to reach them: that list is the inventory. Everything today runs on the lab itself with `ansible_connection=local`, so one terminal stands in for a whole fleet. On real servers the same inventory uses SSH and the commands are identical.

## Inventory: hosts, groups and variables

An INI inventory lists hosts under group headings. Groups can contain other groups with `:children`, and `[all:vars]` or `[group:vars]` sets variables for everyone in them.

```ini
[web]
web1 ansible_connection=local
web2 ansible_connection=local http_port=8081

[db]
db1 ansible_connection=local

[app:children]
web
db

[all:vars]
env=lab
```

Always check what Ansible understood rather than trusting your eyes:

```bash
ansible-inventory -i inventory.ini --list     # JSON: groups and merged host variables
ansible-inventory -i inventory.ini --graph    # tree of groups
ansible -i inventory.ini all -m ping          # "pong" means connection and Python work
```

Every host belongs to `all`, and hosts outside any group appear in `ungrouped`. YAML inventories and dynamic inventories (scripts or plugins that ask a cloud API) are alternatives with the same model.

[[lab-task:1]]

## Ad hoc commands and modules

`ansible PATTERN -m MODULE -a "ARGS"` runs one module on the matching hosts. Use ad hoc commands for quick facts and one-off fixes, and playbooks for anything you will repeat.

```bash
ansible web -i inventory.ini -m command -a "uname -s"                    # run a program, no shell features
ansible web -i inventory.ini -m copy -a "dest=/tmp/x content='hello'"    # write a file
ansible db  -i inventory.ini -m file -a "path=/tmp/d state=directory mode=0750"
```

Modules describe a desired state ("this file has this content", "this directory exists") and report `changed` only if they had to act. That is idempotency. `command` and `shell` are the exception: they run every time unless you give `creates=` or `removes=`. Arguments are Jinja2 templates evaluated per host, so `{{ inventory_hostname }}` and any variable can be used.

[[lab-task:2]]

## Patterns: choosing the hosts

The first argument is a pattern. `all`, a group, a host, a union with `:` (`web:db`), an exclusion with `:!` (`web:!web2`), an intersection with `:&`. In playbooks the same syntax is used by `hosts:` and by the command line option `--limit`. Quote patterns that contain `!` or `&`. `lineinfile` is a good module for safe repeated edits: it ensures one line exists and leaves the rest of the file alone.

[[lab-task:3]]

## group_vars and host_vars

Beyond the inventory file, Ansible reads `group_vars/<group>.yml` and `host_vars/<host>.yml` beside the inventory. When the same variable is set in several places the more specific one wins: roughly `all` group, then parent group, then child group, then host, and finally `-e` extra variables on the command line beat everything. Use `ansible-inventory --host NAME` to see the final values of one host.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d63-q1", "type": "mcq",
    "prompt": "You run the same ad hoc copy command twice and the second run prints changed: false. What does that tell you?",
    "options": [
      {"id": "a", "text": "The module compared the current state with the desired state and found nothing to do"},
      {"id": "b", "text": "The command failed silently"},
      {"id": "c", "text": "Ansible cached the first result"},
      {"id": "d", "text": "The host was unreachable"}
    ],
    "correct": "a",
    "explanation": "Most modules are idempotent: they check the target first and only change what differs. changed: false with ok means the host already matched." },
  { "id": "d63-q2", "type": "mcq",
    "prompt": "A host is in group web where port is 80 and also has port 8082 in host_vars. Which value does the host get, and what overrides both?",
    "options": [
      {"id": "a", "text": "8082, and a -e port=... on the command line overrides both"},
      {"id": "b", "text": "80, because group variables win"},
      {"id": "c", "text": "8082, and nothing can override it"},
      {"id": "d", "text": "Ansible reports a conflict and stops"}
    ],
    "correct": "a",
    "explanation": "Host variables are more specific than group variables and win over them. Extra variables passed with -e have the highest precedence of all." }
] }
```
