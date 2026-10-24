---
kind: lesson
id_key: 100-days/day-07/lesson
course: 100-days-of-devops
section: day-07-scheduling
section_title: "Day 7: Scheduling with cron"
section_position: 8
title: "Day 7: Run work on a schedule"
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
    D=/home/labuser/work/day-07
    mkdir -p "$D/bin"
    if [ ! -x "$D/bin/mytool" ]; then
      tok="tok$RANDOM$RANDOM"
      printf '#!/bin/sh\necho "report-%s"\n' "$tok" > "$D/bin/mytool"
      chmod +x "$D/bin/mytool"
    fi
    chmod +x "$D/backup.sh" "$D/report.sh" "$D/slow.sh"
  files:
  - path: day-07/backup.sh
    content: |
      #!/bin/bash
      echo "backup ok"
  - path: day-07/report.sh
    content: |
      #!/bin/bash
      # Writes the report using our helper tool.
      D=/home/labuser/work/day-07
      mytool > "$D/report.out"
  - path: day-07/slow.sh
    content: |
      #!/bin/bash
      # A job that takes a few seconds; two copies must never overlap.
      echo run >> /home/labuser/work/day-07/slow.log
      sleep 3
  tasks:
  - id_key: nightly-entry
    title: Schedule a nightly job
    points: 20
    is_stateful: true
    description: |
      Add a line to **your user crontab** (not a file in /etc) that runs `/home/labuser/work/day-07/backup.sh` every day at 02:30. Append both its output and its errors to `/home/labuser/work/day-07/backup.log`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-07
      line=$(crontab -l 2>/dev/null | grep -E '^30 2 \* \* \* .*backup\.sh' | head -1)
      [ -n "$line" ] || exit 1
      cmd=$(echo "$line" | cut -d' ' -f6-)
      rm -f "$D/backup.log"
      env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$cmd" || exit 1
      grep -qx 'backup ok' "$D/backup.log"
    hint_context: |
      Hint 1: `crontab -e` edits your table; `crontab -l` shows it. A line is five time fields then the command.
      Hint 2: the fields are minute, hour, day of month, month, day of week. `>>` appends and `2>&1` sends errors to the same place.
      Hint 3: `30 2 * * * /home/labuser/work/day-07/backup.sh >> /home/labuser/work/day-07/backup.log 2>&1`
    explanation_context: 'The five fields are minute (0-59), hour (0-23), day of month, month and day of week; `*` means every value. Cron mails or discards a job`s output unless you redirect it, so jobs should always log to a file. The check pulls your command out of the table and runs it, so a wrong path or redirect fails here too. This lab has no cron daemon running; on a real host crond reads the same table.'
    solution_script: |
      (crontab -l 2>/dev/null | grep -v 'backup\.sh'; echo '30 2 * * * /home/labuser/work/day-07/backup.sh >> /home/labuser/work/day-07/backup.log 2>&1') | crontab -
  - id_key: cron-environment
    title: Make a script work under cron's environment
    points: 25
    is_stateful: true
    description: |
      Cron starts jobs with a tiny environment (`PATH=/usr/bin:/bin`, no login profile). `report.sh` calls a helper named `mytool` that lives in `/home/labuser/work/day-07/bin`, so it works in your shell but would fail under cron. Fix `report.sh` so it succeeds with cron's minimal `PATH` and writes `report.out`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-07
      [ -x "$D/report.sh" ] || exit 1
      rm -f "$D/report.out"
      env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$D/report.sh" || exit 1
      [ -s "$D/report.out" ] || exit 1
      [ "$(cat "$D/report.out")" = "$("$D/bin/mytool")" ]
    hint_context: |
      Hint 1: try it the way cron does: `env -i PATH=/usr/bin:/bin /bin/sh -c ./report.sh`.
      Hint 2: either call the helper by its full path or set `PATH` at the top of the script.
      Hint 3: change `mytool` to `/home/labuser/work/day-07/bin/mytool`.
    explanation_context: '"Works in my terminal, fails in cron" is almost always the environment: PATH, HOME, working directory and shell differ. Use absolute paths in cron jobs or set PATH explicitly. `env -i` is the quick way to reproduce a clean environment.'
    solution_script: |
      sed -i 's#^mytool #/home/labuser/work/day-07/bin/mytool #' /home/labuser/work/day-07/report.sh
  - id_key: no-overlap
    title: Stop a slow job overlapping itself
    points: 25
    is_stateful: true
    description: |
      Add a second crontab line that runs `/home/labuser/work/day-07/slow.sh` every five minutes. If the previous run is still going, the new one must be skipped rather than started in parallel. Keep your first (backup) line.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-07
      crontab -l 2>/dev/null | grep -qE '^30 2 \* \* \* .*backup\.sh' || exit 1
      line=$(crontab -l 2>/dev/null | grep -E '^\*/5 \* \* \* \* .*slow\.sh' | head -1)
      [ -n "$line" ] || exit 1
      cmd=$(echo "$line" | cut -d' ' -f6-)
      rm -f "$D/slow.log"
      env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$cmd" &
      sleep 0.7
      env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$cmd" &
      wait
      [ "$(wc -l < "$D/slow.log")" = 1 ]
    hint_context: |
      Hint 1: `flock` takes a lock file; with `-n` it gives up at once if someone else holds it.
      Hint 2: put `flock -n LOCKFILE` in front of the command. `*/5` means every fifth minute.
      Hint 3: `*/5 * * * * flock -n /home/labuser/work/day-07/slow.lock /home/labuser/work/day-07/slow.sh`
    explanation_context: 'Cron does not care whether the last run finished. A job slower than its interval piles up copies and can exhaust the machine. `flock -n` serialises runs. The check runs your command twice at the same moment and requires that only one actually executed.'
    solution_script: |
      (crontab -l 2>/dev/null | grep -v 'slow\.sh'; echo '*/5 * * * * flock -n /home/labuser/work/day-07/slow.lock /home/labuser/work/day-07/slow.sh') | crontab -
---

Backups, log rotation, certificate renewal and report generation all happen when nobody is watching. On Linux the classic tool for that is **cron**: a daemon that reads schedule tables and starts commands at the right minute.

## The crontab format

Every user has a **crontab** (cron table). Edit yours with `crontab -e`, list it with `crontab -l`, replace it from a file with `crontab FILE`, and remove it with `crontab -r`. Each line is five time fields and a command:

```
┌ minute (0-59)
│ ┌ hour (0-23)
│ │ ┌ day of month (1-31)
│ │ │ ┌ month (1-12)
│ │ │ │ ┌ day of week (0-7, 0 and 7 are Sunday)
* * * * *  command
```

```bash
30 2 * * *      /opt/backup.sh        # every day at 02:30
*/15 * * * *    /opt/poll.sh          # every 15 minutes
0 9-17 * * 1-5  /opt/hourly.sh        # on the hour, 09-17, Monday to Friday
0 0 1 * *       /opt/monthly.sh       # midnight on the 1st
@reboot         /opt/on-boot.sh       # shortcut strings: @daily, @hourly, @reboot
```

`*` is any value, `,` lists, `-` ranges, `/` steps. Cron does not run a job twice if the machine was off; use systemd timers with `Persistent=true` or anacron when missed runs matter. `crontab` refuses a table with a syntax error and tells you the line, so a bad entry cannot be installed by accident.

Output that a job does not redirect is mailed to the user or lost, so give every job a log: `>> /var/log/job.log 2>&1`.

[[lab-task:1]]

## The cron environment

Cron runs each command with `/bin/sh`, `PATH=/usr/bin:/bin`, your `HOME`, no login profile and the home directory as its working directory. Anything that relies on your interactive shell setup (extra PATH entries, aliases, `~/.bashrc`, virtualenvs) breaks. Rules of thumb:

- Use absolute paths for the script and for everything it calls, or set `PATH=` at the top of the script or crontab.
- `%` is special in a crontab command and must be written `\%`.
- Reproduce the failure by hand: `env -i PATH=/usr/bin:/bin HOME=$HOME /bin/sh -c 'COMMAND'`.

[[lab-task:2]]

## Overlap, and the alternatives to cron

If a job takes longer than its interval, cron simply starts another copy. Wrap it with `flock -n LOCKFILE command` so the second copy exits immediately, or have the script take its own lock.

Other tools you will meet:

- `at` runs a command once at a later time (`echo 'cmd' | at 14:00`, `atq`, `atrm`). It needs the `atd` daemon, which this lab image does not include.
- `systemd` **timers** (`.timer` units paired with a `.service`) give you logging in the journal, `Persistent=true` catch-up and randomised delay.
- `/etc/cron.d/`, `/etc/cron.daily/` and friends hold system-wide jobs; files in `/etc/cron.d/` have an extra user field.
- Kubernetes `CronJob` uses the same five-field syntax, so what you learn here carries straight over.

[[lab-task:3]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d07-q1", "type": "mcq",
    "prompt": "Which crontab schedule means 'every ten minutes during 08:00 to 18:59, Monday to Friday'?",
    "options": [
      {"id": "a", "text": "*/10 8-18 * * 1-5"},
      {"id": "b", "text": "10 8-18 * * 1-5"},
      {"id": "c", "text": "*/10 * * * 1-5"},
      {"id": "d", "text": "8-18 */10 * * 1-5"}
    ],
    "correct": "a",
    "explanation": "Minute */10, hour 8-18, any day and month, weekday 1-5. Option b runs once an hour at minute 10, and d swaps the minute and hour fields." },
  { "id": "d07-q2", "type": "mcq",
    "prompt": "Your cron job needs to run exactly once at 14:00 tomorrow and never again. What fits best?",
    "options": [
      {"id": "a", "text": "A crontab line you remember to delete later"},
      {"id": "b", "text": "at 14:00 tomorrow"},
      {"id": "c", "text": "@reboot"},
      {"id": "d", "text": "A crontab with a * in every field"}
    ],
    "correct": "b",
    "explanation": "at is made for one-off jobs. A crontab line repeats until someone removes it, which is easy to forget." }
] }
```
