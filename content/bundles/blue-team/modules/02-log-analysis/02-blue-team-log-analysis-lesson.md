---
kind: lesson
stable_key: blue-team/log-analysis/lesson
course: blue-team
section: log-analysis
section_title: 'Chapter 2: Log Analysis on Linux and the Web'
section_position: 2
title: 'Lab: Reconstruct an Intrusion from Logs'
position: 2
estimated_minutes: 40
source:
  - grep(1), awk(1)
---

## The scenario

`web01` behaved oddly overnight. You have its SSH log and its nginx access
log in `~/work/logs/`. Find out who got in, how, and when.

```bash
cd ~/work
wc -l logs/*
head -3 logs/auth.log logs/access.log
```

## Task 1: password guessing

[[lab-task:1]]

## Task 2: success

[[lab-task:2]]

## Task 3: timeline

[[lab-task:3]]

## Task 4: SQL injection

[[lab-task:4]]

## Task 5: web shell

[[lab-task:5]]

Notice the `sudo ... cat /etc/shadow` line right after the deploy login:
two separate attackers, or one with two ways in. Either way, both paths
need closing.
