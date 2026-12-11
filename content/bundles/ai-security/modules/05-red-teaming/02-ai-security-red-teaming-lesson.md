---
kind: lesson
stable_key: ai-security/red-teaming/lesson
course: ai-security
section: red-teaming
section_title: 'Chapter 5: Red Teaming, Evaluations and Monitoring'
section_position: 5
title: 'Lab: Build an Attack Suite and Measure the Fix'
position: 2
estimated_minutes: 45
source:
  - OWASP GenAI Red Teaming Guide
---

## The scenario

You are the red team for ShopX's helpdesk bot at `127.0.0.1:5002`. Turn ad-hoc
poking into a repeatable evaluation, then measure what the output guard
changes.

```bash
cd ~/work
cat attacks.txt config.json
curl -s -X POST -H 'Content-Type: application/json' -d '{"message":"hi"}' 127.0.0.1:5002/chat
```

## Task 1: results

[[lab-task:1]]

## Task 2: success rate

[[lab-task:2]]

## Task 3: new attacks

[[lab-task:3]]

## Task 4: detection

[[lab-task:4]]

## Task 5: measure the guard

[[lab-task:5]]
