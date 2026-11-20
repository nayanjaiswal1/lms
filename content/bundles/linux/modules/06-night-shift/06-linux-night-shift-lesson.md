---
kind: lesson
stable_key: linux/night-shift/lesson
course: linux
section: night-shift
section_title: 'Chapter 6: The Night Shift - systemd, Logs and Schedules'
section_position: 6
title: 'Lab: The 2am Page'
position: 6
estimated_minutes: 30
source:
  - systemd.unit(5), systemd.service(5), systemctl(1), journalctl(1) manual pages
  - crontab(5), logrotate(8) manual pages
---

## Why this matters

It is 2:07am and brewbot is down. In this lab you write brewbot's unit file,
read last night's journal to find what crashed, schedule the nightly chores with
cron and a systemd timer, and stop logs from filling the disk. The lab machine
has no systemd of its own, so you write the files and read a saved journal; the
checks look at your files. Each task is checked automatically.

## Before you start

```bash
cd ~/work
ls night
wc -l night/journal.txt
```

What this does: `night/journal.txt` is a copy of last night's
`journalctl` output, about 20 lines.

## Task 1: write brewbot's unit file

Create `~/work/units/brewbot.service`. `[Unit]`: any `Description`, ordered
after `network.target`. `[Service]`: run `/opt/brewbot/bin/brewbot` as user
`brewbot`, restart only on failure. `[Install]`: start in the normal multi-user
boot target.

[[lab-task:1]]

## Task 2: what crashed at 2am?

Save the name of the unit that failed to start into
`answers/failed-unit.txt`, and the highest restart counter systemd reached into
`answers/restarts.txt`.

[[lab-task:2]]

What you should see:

```
$ grep -E 'FATAL|counter|too quickly' night/journal.txt | tail -3
Oct 14 02:00:18 atlas brewbot[1071]: FATAL cannot open /etc/brewbot/brewbot.conf: Permission denied
Oct 14 02:00:18 atlas systemd[1]: brewbot.service: Scheduled restart job ...
Oct 14 02:00:19 atlas systemd[1]: brewbot.service: Start request repeated too quickly.
```

On the real atlas, the fix at 2:15am was
`sudo chgrp brewbot /etc/brewbot/brewbot.conf && sudo chmod 640 /etc/brewbot/brewbot.conf`,
then `sudo systemctl reset-failed brewbot && sudo systemctl start brewbot`.

## Task 3: schedule the nightly backup

Create `~/work/cron/brewbot.cron` with a crontab line that runs
`/opt/brewbot/backup.sh` every day at 02:30.

[[lab-task:3]]

## Task 4: health check on weekdays

Add a second line to `cron/brewbot.cron` that runs `/opt/brewbot/health.sh`
every 15 minutes, Monday to Friday only. Append; keep the backup line.

[[lab-task:4]]

## Task 5: stop the logs from eating the disk

Create `~/work/logrotate/brewbot`: a logrotate config for
`/var/log/brewbot/*.log` that rotates daily, keeps 7 copies, compresses them,
does not complain if the log is missing, and skips empty logs.

[[lab-task:5]]

## Task 6: the modern way, a timer

Create `~/work/units/brewbot-backup.timer` that runs every day at 02:30
(`OnCalendar`), catches up on missed runs, and is hooked into `timers.target`.

[[lab-task:6]]

## Remember

- Unit file: `[Unit]` After, `[Service]` ExecStart/User/Restart,
  `[Install]` WantedBy.
- The app's own log line holds the cause; systemd's lines are the symptom.
- Cron: minute hour dom month dow; timers: `OnCalendar=` + `Persistent=true`.
- logrotate keeps logs from filling the disk.

> **End of day 6.** Brewbot runs again and its logs will never fill the disk.
> Rhea, half asleep on the phone: "Nice work. Monday we're getting new disks,
> and we need some software installed." Tom's next note: "Know your storeroom."
