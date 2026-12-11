---
kind: lesson
stable_key: blue-team/detection-engineering/lesson
course: blue-team
section: detection-engineering
section_title: 'Chapter 3: Detection Engineering'
section_position: 3
title: 'Lab: Build and Tune an Encoded-PowerShell Detection'
position: 1
estimated_minutes: 45
source:
  - SigmaHQ Sigma specification
---

## The scenario

Last chapter's alert A5 (encoded PowerShell on ws-17) came from a vendor
rule. Your lead asks you to own that detection: check how it performs on a
day of Sysmon data, then write a better version.

```bash
cd ~/work
jq -c '{record_id,host,ParentImage,CommandLine}' events.jsonl | head
jq -r .ParentImage events.jsonl | sort | uniq -c | sort -rn
```

## Task 1: baseline

[[lab-task:1]]

## Task 2: Sigma

[[lab-task:2]]

## Task 3: code

[[lab-task:3]]

## Task 4: results

[[lab-task:4]]

## Task 5: scope

[[lab-task:5]]
