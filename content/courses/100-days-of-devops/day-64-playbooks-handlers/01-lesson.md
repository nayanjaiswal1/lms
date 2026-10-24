---
kind: lesson
id_key: 100-days/day-64/lesson
course: 100-days-of-devops
section: day-64-playbooks-handlers
section_title: "Day 64: Playbooks and handlers"
section_position: 76
title: "Day 64: Playbooks that change only what must change"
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
    D=/home/labuser/work/day-64
    mkdir -p "$D"
    printf '[app]\napp1 ansible_connection=local\n' > "$D/inventory.ini"
  tasks:
  - id_key: first-playbook
    title: Write an idempotent playbook
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-64/inventory.ini` has one host `app1` in group `app`. Write `site.yml` in the same directory: one play on `app` with the play variable `app_port: 8080`, which creates the directory `/home/labuser/work/day-64/out/app` and makes sure `out/app/app.conf` contains the two lines `port=<app_port>` and `mode=prod` (use `lineinfile` so that other lines survive and each line appears once). The first run must change things, a second run must report `changed=0`, and `-e app_port=9090` must change the port line.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-64
      cd "$D" || exit 1
      # Every ansible start and every module costs time and the verifier has 10 s, so the states the playbook must handle are
      # built by hand and all runs go through ONE ansible process: a wrapper playbook imports site.yml and the changed tasks
      # (handlers not counted) are counted per play.
      export ANSIBLE_PYTHON_INTERPRETER=/usr/bin/python3 ANSIBLE_PIPELINING=True ANSIBLE_FORKS=1
      SITE="- import_playbook: $D/site.yml"
      conduct() { # conduct <wrapper text>: runs it, fills CH[play number] with the number of changed tasks
        local W OUT
        W=$(mktemp /tmp/d64.XXXXXX.yml); printf '%s\n' "$1" > "$W"
        OUT=$(ansible-playbook -i inventory.ini "$W" 2>&1); rm -f "$W"
        echo "$OUT" | grep -q 'unreachable=0 *failed=0' || return 1
        CH=(); local n=0 l h=0
        while IFS= read -r l; do
          case "$l" in
            "PLAY RECAP"*) break;;
            "PLAY ["*) n=$((n+1)); CH[$n]=0; h=0;;
            "RUNNING HANDLER"*) h=1;;
            "TASK ["*) h=0;;
            "changed: "*) [ "$h" = 0 ] && CH[$n]=$((CH[$n]+1));;
          esac
        done <<< "$OUT"
      }

      rm -rf out
      conduct "$SITE
      $SITE
      $SITE
        vars:
          app_port: 9090" || exit 1
      # play 1 converges, play 2 changes nothing, play 3 (app_port 9090) rewrites the port
      [ "${CH[1]}" -gt 0 ] && [ "${CH[2]}" = "0" ] && [ "${CH[3]}" -gt 0 ] || exit 1
      [ "$(sort out/app/app.conf)" = "$(printf 'mode=prod\nport=9090')" ]
    hint_context: |
      Hint 1: a playbook is a YAML list of plays. A play has `hosts`, optional `vars`, and `tasks`. Each task calls one module with arguments. `gather_facts: false` skips a slow step you do not need.
      Hint 2: `ansible.builtin.file` with `state: directory` creates the directory. `ansible.builtin.lineinfile` takes `path`, `line`, `create: true` and `regexp` (a pattern for the line to replace, such as `^port=`) so that changing the port replaces the old line instead of adding another.
      Hint 3: tasks for `port` (`regexp: '^port='`, `line: "port={{ app_port }}"`) and `mode` (`regexp: '^mode='`, `line: mode=prod`), both with `create: true`. Run with `ansible-playbook -i inventory.ini site.yml`.
    explanation_context: 'Idempotency is what makes a playbook safe to run on a schedule: the second run finds everything in place and reports no changes. The `regexp` is what lets the same task also correct a wrong value rather than append another line. The check removes `out/` itself and runs your playbook three times in one go: the first run must change things, the second must change nothing, and the third, with `app_port` set to 9090, must change the port line, so only a playbook that really manages the file passes.'
    solution_script: |
      cd /home/labuser/work/day-64
      cat > site.yml <<'EOF'
      - hosts: app
        gather_facts: false
        vars:
          app_port: 8080
          base: /home/labuser/work/day-64/out
        tasks:
          - name: App directory exists
            ansible.builtin.file:
              path: "{{ base }}/app"
              state: directory
          - name: Port is set
            ansible.builtin.lineinfile:
              path: "{{ base }}/app/app.conf"
              regexp: '^port='
              line: "port={{ app_port }}"
              create: true
          - name: Mode is set
            ansible.builtin.lineinfile:
              path: "{{ base }}/app/app.conf"
              regexp: '^mode='
              line: "mode=prod"
              create: true
      EOF
  - id_key: handlers
    title: Restart only when the config changed
    points: 25
    is_stateful: true
    description: |
      Make both config tasks `notify` a handler named `restart app`. The handler (use the `shell` module) appends the word `restarted` as a new line to `/home/labuser/work/day-64/out/restart.log`. On a fresh start the handler must run exactly once (although two tasks notify it), a run with nothing to change must not run it, and a run after someone edits the port in `app.conf` must run it again.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-64
      cd "$D" || exit 1
      # Every ansible start and every module costs time and the verifier has 10 s, so the states the playbook must handle are
      # built by hand and all runs go through ONE ansible process: a wrapper playbook imports site.yml and the changed tasks
      # (handlers not counted) are counted per play.
      export ANSIBLE_PYTHON_INTERPRETER=/usr/bin/python3 ANSIBLE_PIPELINING=True ANSIBLE_FORKS=1
      SITE="- import_playbook: $D/site.yml"
      conduct() { # conduct <wrapper text>: runs it, fills CH[play number] with the number of changed tasks
        local W OUT
        W=$(mktemp /tmp/d64.XXXXXX.yml); printf '%s\n' "$1" > "$W"
        OUT=$(ansible-playbook -i inventory.ini "$W" 2>&1); rm -f "$W"
        echo "$OUT" | grep -q 'unreachable=0 *failed=0' || return 1
        CH=(); local n=0 l h=0
        while IFS= read -r l; do
          case "$l" in
            "PLAY RECAP"*) break;;
            "PLAY ["*) n=$((n+1)); CH[$n]=0; h=0;;
            "RUNNING HANDLER"*) h=1;;
            "TASK ["*) h=0;;
            "changed: "*) [ "$h" = 0 ] && CH[$n]=$((CH[$n]+1));;
          esac
        done <<< "$OUT"
      }

      # A started service whose config is wrong in two places, so two tasks notify the handler.
      rm -rf out; mkdir -p out/app
      printf 'port=1111\nmode=dev\n' > out/app/app.conf
      printf 'restarted\n' > out/restart.log
      conduct "$SITE
      $SITE" || exit 1
      # play 1 repairs both lines, play 2 has nothing to do
      [ "${CH[1]}" -ge 2 ] && [ "${CH[2]}" = "0" ] || exit 1
      [ "$(sort out/app/app.conf)" = "$(printf 'mode=prod\nport=8080')" ] || exit 1
      # the handler ran once for run 1 although two tasks notified it, and not at all for run 2
      [ "$(wc -l < out/restart.log)" = "2" ] && [ "$(sort -u out/restart.log)" = "restarted" ]
    hint_context: |
      Hint 1: `notify: restart app` on a task queues the handler only if that task reports `changed`. Handlers live in a `handlers:` section of the play, at the same level as `tasks:`, and are matched by name.
      Hint 2: handlers run once at the end of the play, however many tasks notified them. The shell module line is `echo restarted >> {{ base }}/restart.log`.
      Hint 3: add `notify: restart app` to the port and mode tasks, then `handlers:` with `- name: restart app` and `ansible.builtin.shell: echo restarted >> {{ base }}/restart.log`.
    explanation_context: 'Handlers separate "something changed" from "react to it". Restarting a service on every run would cause needless outages; a handler restarts it only when a notifying task changed something, and only once per play. The check builds a config that is wrong in two places and runs your playbook twice in one go: the handler must run once for the first run although two tasks notified it, and not at all for the second run, where nothing changes.'
    solution_script: |
      cd /home/labuser/work/day-64
      cat > site.yml <<'EOF'
      - hosts: app
        gather_facts: false
        vars:
          app_port: 8080
          base: /home/labuser/work/day-64/out
        tasks:
          - name: App directory exists
            ansible.builtin.file:
              path: "{{ base }}/app"
              state: directory
          - name: Port is set
            ansible.builtin.lineinfile:
              path: "{{ base }}/app/app.conf"
              regexp: '^port='
              line: "port={{ app_port }}"
              create: true
            notify: restart app
          - name: Mode is set
            ansible.builtin.lineinfile:
              path: "{{ base }}/app/app.conf"
              regexp: '^mode='
              line: "mode=prod"
              create: true
            notify: restart app
        handlers:
          - name: restart app
            ansible.builtin.shell: echo restarted >> {{ base }}/restart.log
      EOF
  - id_key: preview-script
    title: Preview changes with check mode and diff
    points: 25
    is_stateful: true
    description: |
      Before touching production you want to see what a run would do. Write `/home/labuser/work/day-64/preview.sh` that runs `site.yml` against `inventory.ini` in check mode with a diff and exits 0. The check edits `app.conf` to a wrong port, runs your script, and requires that the output shows the change `-port=<wrong>` and `+port=8080` while the file and the restart log stay untouched.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-64
      cd "$D" || exit 1
      export ANSIBLE_PYTHON_INTERPRETER=/usr/bin/python3 ANSIBLE_PIPELINING=True ANSIBLE_FORKS=1
      [ -f preview.sh ] || exit 1
      rm -rf out
      # A converged state with a wrong port, built by hand so no extra ansible run is needed.
      bad=$((RANDOM % 8000 + 1000))
      mkdir -p out/app
      printf 'port=%s\nmode=prod\n' "$bad" > out/app/app.conf
      printf 'restarted\n' > out/restart.log
      before=$(sha256sum out/app/app.conf out/restart.log)
      out=$(bash preview.sh 2>&1); rc=$?
      after=$(sha256sum out/app/app.conf out/restart.log)
      rm -rf out
      [ "$rc" -eq 0 ] && [ "$before" = "$after" ] || exit 1
      echo "$out" | grep -q 'PLAY RECAP' || exit 1
      echo "$out" | grep -qx -- "-port=$bad" || exit 1
      echo "$out" | grep -qx -- '+port=8080'
    hint_context: |
      Hint 1: `ansible-playbook --help` lists `--check` (do not change anything) and `--diff` (show the before and after of changed content).
      Hint 2: the script should `cd` to the day directory or use absolute paths, and run `ansible-playbook -i inventory.ini site.yml --check --diff`.
      Hint 3: `cd /home/labuser/work/day-64 && ansible-playbook -i inventory.ini site.yml --check --diff`. In check mode a skipped handler is normal: nothing was changed, so nothing is notified.
    explanation_context: 'Check mode asks every module to report what it would change without changing it, and `--diff` prints the content difference. It is the safety net before an apply: a clean check means the apply will be a no-op. Not every module supports check mode (`shell` and `command` are skipped), so a green check is strong evidence but not a guarantee. The verifier writes a config with a random wrong port, so the expected diff cannot be written in advance, and it requires that the file and the restart log stay untouched.'
    solution_script: |
      cd /home/labuser/work/day-64
      cat > preview.sh <<'EOF'
      #!/bin/bash
      cd /home/labuser/work/day-64 && ansible-playbook -i inventory.ini site.yml --check --diff
      EOF
  - id_key: quiet-command
    title: Keep a read-only command from reporting changes
    points: 25
    is_stateful: true
    description: |
      Add two tasks to `site.yml`: run `uname -s` with the `command` module and register the result, then write `{{ result.stdout }}` to `/home/labuser/work/day-64/out/os.txt` with `copy`. A `command` task normally reports `changed` on every run, which would break the rule that a second run shows `changed=0`. Tell Ansible that this command never changes anything. The earlier behaviour (handler, idempotent config) must keep working.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-64
      cd "$D" || exit 1
      # Every ansible start and every module costs time and the verifier has 10 s, so the states the playbook must handle are
      # built by hand and all runs go through ONE ansible process: a wrapper playbook imports site.yml and the changed tasks
      # (handlers not counted) are counted per play.
      export ANSIBLE_PYTHON_INTERPRETER=/usr/bin/python3 ANSIBLE_PIPELINING=True ANSIBLE_FORKS=1
      SITE="- import_playbook: $D/site.yml"
      conduct() { # conduct <wrapper text>: runs it, fills CH[play number] with the number of changed tasks
        local W OUT
        W=$(mktemp /tmp/d64.XXXXXX.yml); printf '%s\n' "$1" > "$W"
        OUT=$(ansible-playbook -i inventory.ini "$W" 2>&1); rm -f "$W"
        echo "$OUT" | grep -q 'unreachable=0 *failed=0' || return 1
        CH=(); local n=0 l h=0
        while IFS= read -r l; do
          case "$l" in
            "PLAY RECAP"*) break;;
            "PLAY ["*) n=$((n+1)); CH[$n]=0; h=0;;
            "RUNNING HANDLER"*) h=1;;
            "TASK ["*) h=0;;
            "changed: "*) [ "$h" = 0 ] && CH[$n]=$((CH[$n]+1));;
          esac
        done <<< "$OUT"
      }

      # A converged service except for a wrong port and a stale os.txt: exactly two tasks must report a change.
      rm -rf out; mkdir -p out/app
      printf 'port=1111\nmode=prod\n' > out/app/app.conf
      printf 'restarted\n' > out/restart.log
      printf 'stale\n' > out/os.txt
      conduct "$SITE" || exit 1
      # the port line and the os.txt copy change; the read-only uname command must not count
      [ "${CH[1]}" = "2" ] || exit 1
      [ "$(cat out/os.txt 2>/dev/null)" = "$(uname -s)" ] || exit 1
      [ "$(sort out/app/app.conf)" = "$(printf 'mode=prod\nport=8080')" ] || exit 1
      grep -q 'uname' site.yml && grep -q 'changed_when' site.yml || exit 1
      [ "$(wc -l < out/restart.log)" = "2" ]
    hint_context: |
      Hint 1: `register: result` stores the module output in a variable; `result.stdout` is the printed text. A task keyword decides what counts as a change.
      Hint 2: the keyword is `changed_when`. `changed_when: false` means the task never reports a change.
      Hint 3: `- name: OS name`, `ansible.builtin.command: uname -s`, `register: result`, `changed_when: false`, followed by a `copy` task with `content: "{{ result.stdout }}"` and `dest: "{{ base }}/os.txt"`.
    explanation_context: 'The `command` and `shell` modules cannot know whether a command changed anything, so they report `changed` every time. For read-only commands, `changed_when: false` tells the truth, and a playbook full of false changes hides the real ones. For commands that do change things, use `creates:` or `removes:` or a `changed_when` that inspects the output. The check builds a service with a wrong port and a stale `os.txt` and requires that exactly those two tasks report a change (the `command` task must not be a third), that the files are repaired, and that the handler still ran once.'
    solution_script: |
      cd /home/labuser/work/day-64
      cat > site.yml <<'EOF'
      - hosts: app
        gather_facts: false
        vars:
          app_port: 8080
          base: /home/labuser/work/day-64/out
        tasks:
          - name: App directory exists
            ansible.builtin.file:
              path: "{{ base }}/app"
              state: directory
          - name: Port is set
            ansible.builtin.lineinfile:
              path: "{{ base }}/app/app.conf"
              regexp: '^port='
              line: "port={{ app_port }}"
              create: true
            notify: restart app
          - name: Mode is set
            ansible.builtin.lineinfile:
              path: "{{ base }}/app/app.conf"
              regexp: '^mode='
              line: "mode=prod"
              create: true
            notify: restart app
          - name: Read the OS name
            ansible.builtin.command: uname -s
            register: result
            changed_when: false
          - name: Record the OS name
            ansible.builtin.copy:
              content: "{{ result.stdout }}"
              dest: "{{ base }}/os.txt"
        handlers:
          - name: restart app
            ansible.builtin.shell: echo restarted >> {{ base }}/restart.log
      EOF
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
