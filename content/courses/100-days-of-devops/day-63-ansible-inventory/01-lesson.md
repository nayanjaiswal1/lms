---
kind: lesson
id_key: 100-days/day-63/lesson
course: 100-days-of-devops
section: day-63-ansible-inventory
section_title: "Day 63: Ansible inventory and ad hoc commands"
section_position: 75
title: "Day 63: Telling Ansible what it manages"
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
    mkdir -p /home/labuser/work/day-63
  tasks:
  - id_key: write-inventory
    title: Write an inventory with groups and variables
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-63/` create `inventory.ini` describing a small fleet. Every host runs on this machine, so each one needs `ansible_connection=local`.
      Group `web` has hosts `web1` and `web2`; group `db` has host `db1`; a parent group `app` contains the groups `web` and `db`. Host `web2` has the variable `http_port=8081`. Every host gets `env=lab`, set once for all hosts. `ansible -i inventory.ini all -m ping` must succeed for all three hosts.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-63 || exit 1
      J=$(ansible-inventory -i inventory.ini --list 2>/dev/null) || exit 1
      echo "$J" | jq -e '. as $r |
        (.web.hosts|sort)==["web1","web2"] and .db.hosts==["db1"] and (.app.children|sort)==["db","web"]
        and (["web1","web2","db1"] | all($r._meta.hostvars[.] | .ansible_connection=="local" and .env=="lab"))
        and (._meta.hostvars.web2.http_port|tostring)=="8081"
        and (._meta.hostvars.web1.http_port==null)' >/dev/null || exit 1
      n=$(ansible -i inventory.ini all -m ping 2>/dev/null | grep -c '"ping": "pong"')
      [ "$n" -eq 3 ]
    hint_context: |
      Hint 1: INI inventory: `[group]` lines followed by one host per line, with `name key=value` for host variables. A group of groups is `[parent:children]`, and variables for every host go in `[all:vars]`.
      Hint 2: write `ansible_connection=local` on each host line (or once in `[all:vars]` as well). `ansible-inventory -i inventory.ini --list` shows what Ansible understood.
      Hint 3: sections `[web]`, `[db]`, `[app:children]` with `web` and `db`, and `[all:vars]` with `env=lab`; the host lines are `web1 ansible_connection=local`, `web2 ansible_connection=local http_port=8081`, `db1 ansible_connection=local`.
    explanation_context: 'The inventory is the list of targets and their variables. `ansible_connection=local` makes Ansible run modules on the control machine instead of over SSH, which is how this lab can show a whole fleet without a network. The check does not read your file; it asks Ansible itself to parse it with `ansible-inventory --list` and compares groups, membership and host variables, then pings all hosts.'
    solution_script: |
      cd /home/labuser/work/day-63
      cat > inventory.ini <<'EOF'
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
      EOF
  - id_key: adhoc-copy-file
    title: "Ad hoc: copy and file modules"
    points: 25
    is_stateful: true
    description: |
      Using only ad hoc commands (`ansible ... -m MODULE -a "..."`), prepare `/home/labuser/work/day-63/out/`. First create the directory `out`. Then for the `web` group create `out/<host>.txt` with the content `<host> serves <port>` without a newline, where `<host>` is `inventory_hostname` and `<port>` is the host's `http_port`, or `80` when it has none (so `web1 serves 80` and `web2 serves 8081`). Finally, for the `db` group only, create the directory `out/db` with mode `0750`.
    verification_script: |
      #!/bin/bash
      O=/home/labuser/work/day-63/out
      [ "$(cat $O/web1.txt 2>/dev/null)" = "web1 serves 80" ] || exit 1
      [ "$(cat $O/web2.txt 2>/dev/null)" = "web2 serves 8081" ] || exit 1
      [ "$(stat -c %a $O/db 2>/dev/null)" = "750" ] && [ -d $O/db ] || exit 1
      [ ! -e $O/db1.txt ]
    hint_context: |
      Hint 1: `ansible GROUP -i inventory.ini -m copy -a "dest=... content=..."` and `-m file -a "path=... state=directory mode=..."`. Module arguments are Jinja2 templates, so `{{ inventory_hostname }}` is replaced per host.
      Hint 2: `copy` does not create missing parent directories, so run the `file` module for `out` first (any single host, for example `all` or `db`, is enough since all run locally). The default filter: `{{ http_port | default(80) }}`.
      Hint 3: `ansible db -i inventory.ini -m file -a "path=$PWD/out state=directory"`, then `ansible web -i inventory.ini -m copy -a "dest=$PWD/out/{{ inventory_hostname }}.txt content='{{ inventory_hostname }} serves {{ http_port | default(80) }}'"`, then the `file` module with `mode=0750` on `$PWD/out/db`.
    explanation_context: 'Ad hoc commands run one module once, with no playbook. The module, not the shell, does the work, so they are idempotent: run the same `copy` again and it reports `changed: false`. Because the content uses each host''s own variables, the files differ per host; a hand-made file with the same text passes too, since Ansible only guarantees the end state. The check reads the files, not the console output.'
    solution_script: |
      cd /home/labuser/work/day-63
      O=/home/labuser/work/day-63/out
      ansible db -i inventory.ini -m file -a "path=$O state=directory" >/dev/null 2>&1
      ansible web -i inventory.ini -m copy -a "dest=$O/{{ inventory_hostname }}.txt content='{{ inventory_hostname }} serves {{ http_port | default(80) }}'" >/dev/null 2>&1
      ansible db -i inventory.ini -m file -a "path=$O/db state=directory mode=0750" >/dev/null 2>&1
  - id_key: adhoc-pattern
    title: Target hosts with patterns
    points: 25
    is_stateful: true
    description: |
      Maintenance mode must be switched on for every web host except `web2`. With one ad hoc command using a host pattern, make sure the file `out/<host>.txt` contains the line `maintenance=on` exactly once (use the `lineinfile` module, which does nothing if the line is already there). Run it twice to see `changed` turn to `false`. `out/web2.txt` must stay untouched.
    verification_script: |
      #!/bin/bash
      O=/home/labuser/work/day-63/out
      [ "$(grep -c '^maintenance=on$' $O/web1.txt 2>/dev/null)" = "1" ] || exit 1
      [ "$(grep -c 'maintenance' $O/web2.txt 2>/dev/null)" = "0" ] || exit 1
      [ "$(head -n1 $O/web1.txt)" = "web1 serves 80" ] || exit 1
      [ "$(cat $O/web2.txt)" = "web2 serves 8081" ]
    hint_context: |
      Hint 1: a pattern joins groups and hosts: `web:db` is a union, `web:!web2` means the web group without web2, `web:&db` an intersection. Quote it so the shell keeps `!` and `&`.
      Hint 2: `lineinfile` takes `path=` and `line=`. It appends the line when missing.
      Hint 3: `ansible 'web:!web2' -i inventory.ini -m lineinfile -a "path=$PWD/out/{{ inventory_hostname }}.txt line=maintenance=on"`.
    explanation_context: 'Patterns are how you control the blast radius of an ad hoc command or playbook; `--limit` applies the same syntax. `lineinfile` is idempotent, so running it twice leaves one line; the check requires exactly one. The check also makes sure web2 was excluded and that the file''s earlier content survived, because `copy` would have replaced the whole file.'
    solution_script: |
      cd /home/labuser/work/day-63
      ansible 'web:!web2' -i inventory.ini -m lineinfile -a "path=/home/labuser/work/day-63/out/{{ inventory_hostname }}.txt line=maintenance=on" >/dev/null 2>&1
  - id_key: group-host-vars
    title: Put variables in group_vars and host_vars
    points: 25
    is_stateful: true
    description: |
      Move settings out of the inventory file into variable files next to it. Create `group_vars/web.yml` that sets `service_port: 80` for the group `web`, and `host_vars/web2.yml` that sets `service_port: 8082` for that one host. `ansible-inventory --list` must show `service_port` 80 for `web1`, 8082 for `web2`, and no such variable for `db1`.
    verification_script: |
      #!/bin/bash
      cd /home/labuser/work/day-63 || exit 1
      ansible-inventory -i inventory.ini --list 2>/dev/null | jq -e '
        (._meta.hostvars.web1.service_port|tostring)=="80"
        and (._meta.hostvars.web2.service_port|tostring)=="8082"
        and (._meta.hostvars.db1.service_port==null)
        and (._meta.hostvars.web2.http_port|tostring)=="8081"' >/dev/null
    hint_context: |
      Hint 1: Ansible loads `group_vars/<group>.yml` and `host_vars/<host>.yml` from the directory of the inventory file (or of the playbook) automatically.
      Hint 2: the files are YAML mappings, for example `service_port: 80`. Create the two directories first.
      Hint 3: `mkdir -p group_vars host_vars && echo 'service_port: 80' > group_vars/web.yml && echo 'service_port: 8082' > host_vars/web2.yml`.
    explanation_context: 'Variable files keep data out of the inventory and let each host or group be reviewed on its own. Precedence decides conflicts: a host variable beats the group variable, which is why web2 gets 8082 although its group says 80. The check asks Ansible for the merged result per host, so a mistyped file name or a wrong directory is caught.'
    solution_script: |
      cd /home/labuser/work/day-63
      mkdir -p group_vars host_vars
      echo 'service_port: 80' > group_vars/web.yml
      echo 'service_port: 8082' > host_vars/web2.yml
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
