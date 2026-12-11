---
kind: lesson
stable_key: white-hat-hacking/windows-ad/lesson
course: white-hat-hacking
section: windows-ad
section_title: 'Chapter 8: Windows and Active Directory'
section_position: 8
title: 'Lab: Read the Domain Controller Logs'
position: 2
estimated_minutes: 35
source:
  - Microsoft Learn - Audit Kerberos Service Ticket Operations (4769)
  - jq manual
---

## The engagement

During an assumed-breach test at ShopX, the client's SOC exported a domain
controller's Security log for the test window (`~/work/security-events.jsonl`)
and an inventory of service accounts (`~/work/svc-accounts.csv`). Show them
what the activity looks like in their own logs, and which accounts to fix
first.

```bash
cd ~/work
head -3 security-events.jsonl | jq .
jq -r '.EventID' security-events.jsonl | sort | uniq -c
```

What this does: pretty-prints the first events, then counts events by ID so
you know what is in the file.

## Task 1: who sprayed passwords?

[[lab-task:1]]

## Task 2: which account fell?

[[lab-task:2]]

## Task 3: Kerberoasting

[[lab-task:3]]

## Task 4: prioritise service accounts

[[lab-task:4]]

## Task 5: remediation plan

[[lab-task:5]]
