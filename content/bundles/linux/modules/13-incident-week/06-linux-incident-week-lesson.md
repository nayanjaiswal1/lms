---
kind: lesson
stable_key: linux/incident-week/lesson
course: linux
section: incident-week
section_title: 'Chapter 13: Incident Week - Troubleshooting Playbook'
section_position: 13
title: 'Lab: Black Friday Incident Week'
position: 6
estimated_minutes: 40
source:
  - Brendan Gregg, "Linux Performance Analysis in 60,000 Milliseconds" and the USE method (brendangregg.com)
  - lsof(8), dmesg(1), namei(1), timedatectl(1), fsck(8) manual pages
---

## Why this matters

Black Friday is live and six things are broken at once. Everything from the
course gets used: disk, processes, permissions, config, PATH and networking.
Work through them with the method: read the error, check resources, logs,
permissions, changes. Each task is checked automatically.

## Before you start

```bash
cat ~/work/start-incident.sh | head -20
```

What this does: lets you read what the incident script will do. On a real
server you never get this luxury, but reading scripts before running them is a
good habit.

## Task 1: the pager goes off

Run `bash ~/work/start-incident.sh` once to open the incidents.

[[lab-task:1]]

Expected output:

```
PAGER: atlas disk 99% full, brewbot errors, deploy failing. Good luck.
```

## Task 2: scenario 1, the disk is full

Something under `~/work/incident` is eating the disk. Find the largest file and
empty it to 0 bytes **without deleting it** (pretend brewbot still has it
open). Leave the other logs alone.

[[lab-task:2]]

## Task 3: scenario 2, a hung worker

A stuck `brewbot-worker` process is running. Find it and stop it, politely
first.

[[lab-task:3]]

## Task 4: scenario 3, Permission denied

Running `~/work/incident/deploy.sh` fails with `Permission denied`. Fix the
cause (do not work around it with `bash deploy.sh`), then run `./deploy.sh`
successfully.

[[lab-task:4]]

## Task 5: scenario 4, the service will not start

Run `~/work/incident/bin/brewbot-check`, read the error, and fix
`incident/etc/brewbot.conf` so brewbot listens on port 8080 and the check
passes. Keep every other line.

[[lab-task:5]]

## Task 6: scenario 5, command not found

The runbook says `brewctl status`, but bash says `command not found`. The tool is
in `~/work/incident/bin`. Fix your PATH permanently in `~/.bashrc`.

[[lab-task:6]]

What you should see:

```
$ cd /tmp && brewctl status
brewbot: OK
```

## Task 7: scenario 6, the app runs but nobody can reach it

The storefront on port 8088 is unreachable from outside, yet the process runs.
The config is `incident/etc/brewbot-web.conf`, the launcher
`incident/bin/brewbot-web`. Make it listen on every interface and leave a working
listener running.

[[lab-task:7]]

Check yourself:

```
$ ss -tln | grep 8088
LISTEN 0      5            0.0.0.0:8088       0.0.0.0:*
```

## Remember

- Disk: `du -ah | sort -h`, then `truncate -s 0`, not `rm`.
- Processes: `pgrep -af`, TERM before KILL.
- Permission denied: `ls -l`, then `chmod u+x`; never 777.
- Config: read the checker's error, fix one line, validate.
- PATH in `~/.bashrc`; listeners: `ss -tln`, bind `0.0.0.0`, restart.

> **The end of Black Friday.** By 9:40am the disk was clear, the hung worker
> gone, the deploy shipped, brewbot back on port 8080, the storefront reachable
> and the runbook command fixed. Orders hit a record. Rhea lands, reads your
> post-mortem, and pins Tom's notes to the wall, next to your name. You are
> atlas's admin now.
