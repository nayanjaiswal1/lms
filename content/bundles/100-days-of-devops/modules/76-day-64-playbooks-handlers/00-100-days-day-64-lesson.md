---
kind: lesson
stable_key: 100-days/day-64/lesson
course: 100-days-of-devops
section: day-64-playbooks-handlers
section_title: 'Day 64: Playbooks and handlers'
section_position: 76
section_group: 'Block 6: Infrastructure as code (days 56 to 65)'
title: 'Day 64: Playbooks that change only what must change'
estimated_minutes: 45
source:
  - original
---

An ad hoc command does one thing once. A playbook is a file that describes the state you want for a group of hosts, so you can review it, version it and run it again and again. Today the goal is the property that makes that safe: a playbook run changes only what differs from the desired state.

## Anatomy of a playbook

A playbook is YAML: a list of plays; each play picks hosts and runs tasks in order; each task calls one module.

```yaml
- hosts: app
  gather_facts: false          # skip the fact-collection step when you do not use facts
  vars:
    app_port: 8080
  tasks:
    - name: Port is set
      ansible.builtin.lineinfile:
        path: /srv/app.conf
        regexp: '^port='        # which line to replace, so a new value replaces the old
        line: "port={{ app_port }}"
        create: true
```

```bash
ansible-playbook -i inventory.ini site.yml
ansible-playbook -i inventory.ini site.yml -e app_port=9090   # extra variables beat everything else
ansible-playbook -i inventory.ini site.yml --syntax-check
```

Name every task: the name appears in the output and is documentation. The final `PLAY RECAP` shows `ok`, `changed`, `failed` and `unreachable` counts per host. Run the playbook twice: the second recap should show `changed=0`. That is idempotency, and it works because modules compare before they act.

[[lab-task:1]]

## Handlers: react to change

Some actions, such as restarting a service after its configuration changed, must happen only when something changed. A task lists `notify: NAME`; if the task reports `changed`, the handler named NAME is queued and runs once at the end of the play, however many tasks notified it. A task that reported `ok` queues nothing.

```yaml
    - name: Port is set
      ansible.builtin.lineinfile: { ... }
      notify: restart app
  handlers:
    - name: restart app
      ansible.builtin.service: { name: app, state: restarted }
```

A common trap is to restart with an ordinary task. That restarts on every run, so the service blips on every deployment even when nothing changed. Use `meta: flush_handlers` if a later task needs the restart to have already happened.

[[lab-task:2]]

## Check mode and diff

`--check` runs the play without changing anything: each module reports what it would do. `--diff` shows the content differences of files and templates. Together they are your pre-flight inspection, and in review pipelines they are often the evidence attached to a change.

```bash
ansible-playbook -i inventory.ini site.yml --check --diff
```

Limits: `command` and `shell` tasks are skipped in check mode, handlers that depend on skipped changes do not show, and a task that depends on the result of an earlier real change can look different from the real run.

[[lab-task:3]]

## Telling the truth about changes

`command` and `shell` have no idea whether they changed anything and always report `changed`. Fix the report, not the symptom:

```yaml
    - name: Read the OS name
      ansible.builtin.command: uname -s
      register: result            # keep the output for later tasks
      changed_when: false         # reading is not changing
```

Use `creates:`/`removes:` to skip a command when a file exists or not, and `changed_when:` with a condition on `result.stdout` for commands that sometimes change things. An honest recap is what lets you notice real drift.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d64-q1", "type": "mcq",
    "prompt": "Three tasks notify the same handler and all three change something. How often does the handler run in that play?",
    "options": [
      {"id": "a", "text": "Once, at the end of the play"},
      {"id": "b", "text": "Three times, after each task"},
      {"id": "c", "text": "Never, handlers only run with --force-handlers"},
      {"id": "d", "text": "Once per host per task"}
    ],
    "correct": "a",
    "explanation": "Notifications are deduplicated by handler name and the handler runs once per host after the tasks, unless you flush handlers earlier." },
  { "id": "d64-q2", "type": "mcq",
    "prompt": "A pipeline step runs the playbook with --check --diff and shows no changes. What may still differ in the real run?",
    "options": [
      {"id": "a", "text": "Tasks using command or shell, which are skipped in check mode"},
      {"id": "b", "text": "Nothing, check mode is exact"},
      {"id": "c", "text": "Only the order of the tasks"},
      {"id": "d", "text": "Variables are not applied in check mode"}
    ],
    "correct": "a",
    "explanation": "Check mode relies on modules that can predict their change. command and shell cannot, so they are skipped and their effects are not previewed." }
] }
```
