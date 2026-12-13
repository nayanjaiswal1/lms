---
kind: lesson
stable_key: 100-days/day-07/lesson
course: 100-days-of-devops
section: day-07-scheduling
section_title: 'Day 7: Scheduling with cron'
section_position: 8
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 7: Run work on a schedule'
estimated_minutes: 45
source:
  - original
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
