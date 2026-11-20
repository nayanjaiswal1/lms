---
kind: lesson
stable_key: linux/teaching-atlas-tricks/lesson
course: linux
section: teaching-atlas-tricks
section_title: 'Chapter 9: Teaching Atlas Tricks - Bash Scripting'
section_position: 9
title: 'Lab: Teach Atlas Its Chores'
position: 6
estimated_minutes: 35
source:
  - GNU Bash Reference Manual (gnu.org/software/bash/manual)
  - bash(1), test(1), date(1) manual pages
---

## Why this matters

Time to make atlas do your chores. You write a loop, a script with proper
arguments and exit codes, a service watchdog and the backup script Rhea asked
for. The checks run your scripts with different inputs, including bad ones, so
error handling matters. Each task is checked automatically.

## Before you start

```bash
cd ~/work/scripts
cat services.txt
```

Expected output:

```
nginx running
brewbot stopped
postgres running
redis failed
cron running
```

## Task 1: five reports with one loop

Using a `for` loop at the prompt, create `~/work/scripts/reports/` with
`report-1.txt` to `report-5.txt`, each holding one line `Report N`.

[[lab-task:1]]

## Task 2: your first real script

Write the executable script `~/work/scripts/greet.sh`. It starts with a bash
shebang and has `set -euo pipefail` in its first lines. `greet.sh Rhea` prints
exactly `Hello, Rhea! Welcome to Atlas.`. With no argument it prints a message
containing `Usage` to stderr and exits with status 1.

[[lab-task:2]]

## Task 3: a service watchdog

Write the executable script `~/work/scripts/check-services.sh`. It takes a file
name; each line is `NAME STATUS`. For every service not `running` it prints
`ALERT: NAME is STATUS`, in file order. Its exit status is the number of
services that are not running (0 when all are fine).

[[lab-task:3]]

What you should see:

```
$ ./check-services.sh services.txt; echo "exit=$?"
ALERT: brewbot is stopped
ALERT: redis is failed
exit=2
```

## Task 4: the backup script Rhea asked for

Write the executable script `~/work/scripts/backup.sh SRC_DIR DEST_DIR`. It
creates `DEST_DIR` if needed and writes `DEST_DIR/NAME-YYYYMMDD.tar.gz`, where
`NAME` is the last part of `SRC_DIR` and `YYYYMMDD` is today's date. If
`SRC_DIR` is not an existing directory it prints an error to stderr and exits
with status 2.

[[lab-task:4]]

What you should see:

```
$ ./backup.sh /home/labuser/work/scripts /tmp/backups
/tmp/backups/scripts-20261014.tar.gz
```

## Remember

- Shebang, `set -euo pipefail`, `chmod +x`.
- Check `$#` and directories first; errors to `>&2` with a non-zero `exit`.
- `while read -r a b; do ...; done < "$1"` processes a file.
- `$(basename "$1")`, `$(date +%Y%m%d)` and quotes everywhere.

> **End of day 9.** Atlas now checks its own services and backs itself up every
> night. Rhea: "Before Black Friday I want you to understand what is really
> going on inside atlas, how to find what is slow, and how to lock it down."
> Tom's note: "Look under the hood."
