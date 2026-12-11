---
kind: lesson
stable_key: white-hat-hacking/linux-privesc/lesson
course: white-hat-hacking
section: linux-privesc
section_title: 'Chapter 7: Linux Privilege Escalation Audits'
section_position: 7
title: 'Lab: Audit and Harden a Server'
position: 2
estimated_minutes: 35
source:
  - CIS Ubuntu Linux Benchmark
  - GTFOBins
---

## The engagement

ShopX asked for a host security review of an application server. Copies of
the relevant files are in `~/work/box/` (paths inside it mirror the server,
so `box/etc/crontab` is `/etc/crontab`), and `~/work/suid-list.txt` is the
server's SUID listing.

```bash
cd ~/work
find box -type f | sort
ls -l box/opt/scripts/
cat box/etc/crontab
```

What this does: lists every file you have to review, shows the scripts'
permissions, and prints the system crontab.

## Task 1: exposed secret

[[lab-task:1]]

## Task 2: writable root cron job

[[lab-task:2]]

## Task 3: risky sudo rule

[[lab-task:3]]

## Task 4: unexpected SUID binary

[[lab-task:4]]

## Task 5: remediate

[[lab-task:5]]

## Writing it up

Each finding needs: what you saw (evidence), why it matters (impact), and
how to fix it. Chapter 9 turns findings like these into a report.
