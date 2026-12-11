---
kind: lesson
stable_key: white-hat-hacking/reporting/lesson
course: white-hat-hacking
section: reporting
section_title: 'Chapter 9: Reporting and Your Career'
section_position: 9
title: 'Lab: From Notes to Client Report'
position: 2
estimated_minutes: 35
source:
  - FIRST CVSS v3.1 calculator
---

## The engagement

The ShopX test is over. Your rough notes are in `~/work/findings.md` and one
piece of evidence is in `~/work/evidence.json`. Turn them into something the
client can act on.

```bash
cd ~/work
cat findings.md
jq . evidence.json
```

## Task 1: score F1

[[lab-task:1]]

## Task 2: score F2

[[lab-task:2]]

## Task 3: severity ratings

[[lab-task:3]]

## Task 4: the report

[[lab-task:4]]

## Task 5: redact evidence

[[lab-task:5]]

## You finished the course

You can now scope an engagement, recon a target, exploit and fix the OWASP
Top 10, attack and harden authentication, audit Linux hosts, read AD attack
evidence, and write the report. Next in the track: **Blue Team**, the
defender's side of everything you did here.
