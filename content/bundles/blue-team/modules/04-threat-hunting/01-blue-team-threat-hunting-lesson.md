---
kind: lesson
stable_key: blue-team/threat-hunting/lesson
course: blue-team
section: threat-hunting
section_title: 'Chapter 4: Network Threat Hunting with Zeek'
section_position: 4
title: 'Lab: Hunt Through a Day of Zeek Logs'
position: 1
estimated_minutes: 45
source:
  - Zeek documentation
---

## The scenario

After chapter 1's incident, the team suspects ws-17 is still infected and
wants to know what else happened on the network. You have eight hours of
Zeek logs from the office sensor.

```bash
cd ~/work/zeek
head -6 conn.log
grep -v '^#' conn.log | wc -l
```

## Task 1: beacon

[[lab-task:1]]

## Task 2: timing

[[lab-task:2]]

## Task 3: DNS

[[lab-task:3]]

## Task 4: volume

[[lab-task:4]]

## Task 5: make it repeatable

[[lab-task:5]]
