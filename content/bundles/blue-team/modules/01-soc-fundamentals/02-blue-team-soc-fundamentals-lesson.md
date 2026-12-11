---
kind: lesson
stable_key: blue-team/soc-fundamentals/lesson
course: blue-team
section: soc-fundamentals
section_title: 'Chapter 1: SOC Fundamentals and Alert Triage'
section_position: 1
title: 'Lab: Work the Overnight Alert Queue'
position: 2
estimated_minutes: 35
source:
  - MITRE ATT&CK Enterprise Matrix
---

## The scenario

It's your first morning shift at ShopX's SOC. Eight alerts came in
overnight. Work out which are real, which are noise, and what to escalate.

```bash
cd ~/work
jq -c '{id,time,rule,host,user,src_ip}' alerts.jsonl
column -s, -t assets.csv
```

## Task 1: approved activity

[[lab-task:1]]

## Task 2: true positives

[[lab-task:2]]

## Task 3: ATT&CK

[[lab-task:3]]

## Task 4: priority

[[lab-task:4]]

## Task 5: the note

[[lab-task:5]]
