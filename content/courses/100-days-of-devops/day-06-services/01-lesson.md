---
kind: lesson
id_key: 100-days/day-06/lesson
course: 100-days-of-devops
section: day-06-services
section_title: "Day 6: Services and unit files"
section_position: 7
title: "Day 6: Turn a script into a service"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 45
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-06
    mkdir -p "$D"
    chmod +x "$D/hello.sh"
  files:
  - path: day-06/hello.sh
    content: |
      #!/bin/bash
      # The program our service will run.
      while true; do echo "hello from the service"; sleep 5; done
  - path: day-06/broken.service
    content: |
      [Unit]
      Description=Broken demo service

      [Service]
      Type=simple
      ExecStart=hello.sh
      Restart=sometimes

      [Install]
      WantedBy=multi-user.target
  tasks:
  - id_key: write-unit
    title: Write a unit file
    points: 20
    is_stateful: true
    description: |
      Create `/home/labuser/work/day-06/hello.service` for the program `/home/labuser/work/day-06/hello.sh`. It needs a `Description`, an `ExecStart` that uses the **absolute path** of the script, a restart policy that restarts it only when it fails, and an `[Install]` section that starts it in the normal multi-user boot target. It must pass `systemd-analyze verify` with no warnings.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-06
      f=$D/hello.service
      [ -s "$f" ] || exit 1
      grep -qE '^Description=.+' "$f" || exit 1
      grep -qx "ExecStart=$D/hello.sh" "$f" || exit 1
      grep -qx 'Restart=on-failure' "$f" || exit 1
      grep -qx 'WantedBy=multi-user.target' "$f" || exit 1
      [ -x "$D/hello.sh" ] || exit 1
      out=$(systemd-analyze verify "$f" 2>&1) || exit 1
      [ -z "$out" ]
    hint_context: |
      Hint 1: a unit file has `[Unit]`, `[Service]` and `[Install]` sections, each with `Key=value` lines.
      Hint 2: the keys you need are `Description=` (Unit), `ExecStart=` and `Restart=` (Service), `WantedBy=` (Install).
      Hint 3: `Restart=on-failure` and `WantedBy=multi-user.target`; run `systemd-analyze verify hello.service` and read what it prints.
    explanation_context: 'systemd reads declarative unit files instead of init scripts. ExecStart must be an absolute path because systemd does not search PATH or use your shell. `systemd-analyze verify` catches typos and bad paths before you ever start the service. A real host would load this with `systemctl daemon-reload` and `systemctl enable --now`; this lab has no systemd running, so verification is on the file.'
    solution_script: |
      cat > /home/labuser/work/day-06/hello.service <<'U'
      [Unit]
      Description=Hello demo service

      [Service]
      ExecStart=/home/labuser/work/day-06/hello.sh
      Restart=on-failure

      [Install]
      WantedBy=multi-user.target
      U
  - id_key: fix-unit
    title: Fix a broken unit file
    points: 20
    is_stateful: true
    description: |
      `broken.service` in your work folder has two mistakes that `systemd-analyze verify` reports. Edit it in place so verification prints nothing, while keeping it a service for `hello.sh` that restarts on failure.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-06
      f=$D/broken.service
      [ -s "$f" ] || exit 1
      grep -qx "ExecStart=$D/hello.sh" "$f" || exit 1
      grep -qE '^Restart=(on-failure|always|on-abnormal)$' "$f" || exit 1
      grep -qE '^Description=Broken demo service$' "$f" || exit 1
      out=$(systemd-analyze verify "$f" 2>&1) || exit 1
      [ -z "$out" ]
    hint_context: |
      Hint 1: run `systemd-analyze verify broken.service` and read both messages.
      Hint 2: one is about the `ExecStart` path, the other about the value of `Restart=`.
      Hint 3: use the full path to hello.sh, and pick a valid restart value such as `on-failure`.
    explanation_context: 'Each error message names the line. Valid Restart values are no, on-success, on-failure, on-abnormal, on-watchdog, on-abort and always. A relative ExecStart is rejected because systemd has no working directory or PATH to resolve it against.'
    solution_script: |
      cd /home/labuser/work/day-06
      sed -i 's#^ExecStart=.*#ExecStart=/home/labuser/work/day-06/hello.sh#; s#^Restart=.*#Restart=on-failure#' broken.service
  - id_key: supervisor
    title: Write a restart supervisor
    points: 25
    is_stateful: true
    description: |
      Without systemd, the same idea is a loop. Write an executable `/home/labuser/work/day-06/supervise.sh` that runs the command given as its arguments (`./supervise.sh CMD ARG...`), runs it again after a one second pause whenever it exits with a non-zero status, and itself exits 0 as soon as the command succeeds.
    verification_script: |
      #!/bin/bash
      S=/home/labuser/work/day-06/supervise.sh
      [ -x "$S" ] || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cat > "$T/flaky.sh" <<'F'
      #!/bin/bash
      n=$(cat "$1" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$1"
      [ "$n" -ge 3 ]
      F
      cat > "$T/ok.sh" <<'F'
      #!/bin/bash
      echo run >> "$1"
      F
      chmod +x "$T/flaky.sh" "$T/ok.sh"
      timeout 30 "$S" "$T/flaky.sh" "$T/count" >/dev/null 2>&1 || exit 1
      [ "$(cat "$T/count")" = 3 ] || exit 1
      timeout 10 "$S" "$T/ok.sh" "$T/okcount" >/dev/null 2>&1 || exit 1
      [ "$(wc -l < "$T/okcount")" = 1 ]
    hint_context: |
      Hint 1: an endless `while true` loop that exits when the command succeeds is all you need.
      Hint 2: `"$@"` runs the arguments as a command; `&&` and `||` branch on its exit status.
      Hint 3: `while true; do "$@" && exit 0; sleep 1; done`, then `chmod +x supervise.sh`.
    explanation_context: 'This is what Restart=on-failure with RestartSec=1 does for you. Exit status 0 means success, anything else means failure, and a supervisor that restarts on success would never let a finished job end. The check runs your script against a command of its own that fails twice and then succeeds, so a hard-coded answer cannot pass.'
    solution_script: |
      cat > /home/labuser/work/day-06/supervise.sh <<'S'
      #!/bin/bash
      while true; do
        "$@" && exit 0
        echo "exited non-zero, restarting" >&2
        sleep 1
      done
      S
      chmod +x /home/labuser/work/day-06/supervise.sh
---

Most DevOps work ends up running something that must stay up: a web server, a queue worker, an agent. On modern Linux the thing that starts, stops and restarts those programs is **systemd**, and what it reads is a small text file called a **unit file**.

## What a service manager does

PID 1 starts everything else. systemd is the PID 1 on most distributions, and it replaces hand-written init scripts with declarative **units**: services (`.service`), timers (`.timer`), mount points and more. You describe what to run and when; systemd handles ordering, restarts, logging and resource limits.

```bash
systemctl status nginx          # state, PID, last log lines
systemctl start|stop|restart nginx
systemctl enable --now nginx    # start at boot and right now
systemctl daemon-reload         # re-read unit files after you edit them
journalctl -u nginx -f          # follow the service's logs
```

Unit files shipped by packages live in `/usr/lib/systemd/system/`. Yours go in `/etc/systemd/system/`, which wins on conflict. This lab image has no systemd running, so you will write and check the files, which is the part you do by hand anyway.

## Anatomy of a unit file

```ini
[Unit]
Description=Hello demo service
After=network.target            # ordering only, not a dependency

[Service]
ExecStart=/opt/hello/hello.sh   # absolute path, no shell features
Restart=on-failure              # restart if it exits non-zero or is killed
RestartSec=2
User=hello                      # do not run as root without a reason
Environment=LOG_LEVEL=info

[Install]
WantedBy=multi-user.target      # what `enable` hooks it into
```

`ExecStart` is run directly, not through a shell, so pipes, `$VARS` and `~` are not expanded. `Type=simple` (the default) means the process started by `ExecStart` is the service and must stay in the foreground; daemons that fork into the background need `Type=forking`, but a foreground process is almost always better. `Restart=on-failure` restarts after a non-zero exit or a crash, but not after a clean exit 0; `always` restarts even then.

[[lab-task:1]]

## Checking a file before you use it

`systemd-analyze verify FILE` parses a unit and reports unknown keys, invalid values and missing executables. It prints nothing when the file is clean, so an empty output is the success signal. It needs no running systemd, which makes it a good CI check.

```bash
systemd-analyze verify ./hello.service
# hello.service:6: Failed to parse service restart specifier, ignoring: sometimes
# hello.service: Command hello.sh is not executable: No such file or directory
```

Warnings do not change the exit status, so in a script test that the output is empty, not only the exit code.

[[lab-task:2]]

## What a supervisor really is

Under the unit file, a service manager is a loop with good manners: start the command, wait for it, look at the exit status, decide whether to start it again, and wait a moment so a crash loop does not burn the CPU. Seeing it once in shell makes `Restart=` and `RestartSec=` concrete. It also explains why containers often run a single foreground process and let the platform restart it.

```bash
while true; do
  mycmd && break          # exit 0 means done
  sleep 1                 # RestartSec
done
```

Real supervisors add start limits (stop after too many fast failures), logging to the journal and proper signal handling, which you will meet with Kubernetes `restartPolicy` later in the course.

[[lab-task:3]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d06-q1", "type": "mcq",
    "prompt": "Which sequence makes systemd pick up an edited unit file and start the service at boot and now?",
    "options": [
      {"id": "a", "text": "systemctl daemon-reload, then systemctl enable --now NAME"},
      {"id": "b", "text": "systemctl enable NAME, nothing else"},
      {"id": "c", "text": "Reboot the machine and hope"},
      {"id": "d", "text": "systemctl restart systemd"}
    ],
    "correct": "a",
    "explanation": "daemon-reload makes systemd re-read the files; enable --now both links the unit into its target for boot and starts it immediately." },
  { "id": "d06-q2", "type": "mcq",
    "prompt": "A worker exits with status 0 after finishing its queue. With Restart=on-failure, what does systemd do?",
    "options": [
      {"id": "a", "text": "Restarts it forever"},
      {"id": "b", "text": "Leaves it stopped, because a clean exit is not a failure"},
      {"id": "c", "text": "Marks the unit as masked"},
      {"id": "d", "text": "Reboots the host"}
    ],
    "correct": "b",
    "explanation": "on-failure restarts only on a non-zero exit, a signal or a timeout. Use always if a clean exit should also restart it." }
] }
```
