---
kind: lesson
stable_key: blue-team/incident-response/lesson
course: blue-team
section: incident-response
section_title: 'Chapter 5: Incident Response'
section_position: 5
title: 'Lab: Respond to the web01 Compromise'
position: 1
estimated_minutes: 45
source:
  - NIST SP 800-61 Rev. 3
---

## The scenario

The beacon you found in chapter 4 leads to `web01`. The team isolated it and
took a file-system snapshot plus live-response output. It's mounted at
`~/work/box/`, so `box/etc/passwd` is the server's `/etc/passwd`. Investigate,
preserve, clean and report.

```bash
cd ~/work/box
cat ir/ps.txt ir/ss.txt
find . -type f | sort
```

## Task 1: IOCs

[[lab-task:1]]

## Task 2: evidence

[[lab-task:2]]

## Task 3: persistence

[[lab-task:3]]

## Task 4: eradication

[[lab-task:4]]

## Task 5: the report

[[lab-task:5]]
