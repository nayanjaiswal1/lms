---
kind: lesson
stable_key: 100-days/day-06/lesson
course: 100-days-of-devops
section: day-06-services
section_title: 'Day 6: Services and unit files'
section_position: 7
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 6: Turn a script into a service'
estimated_minutes: 45
source:
  - original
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
