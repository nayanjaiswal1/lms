---
kind: lesson
stable_key: white-hat-hacking/client-side/lesson
course: white-hat-hacking
section: client-side
section_title: 'Chapter 4: XSS, CSRF and Broken Access Control'
section_position: 4
title: 'Lab: Notes App - Exploit and Patch'
position: 3
estimated_minutes: 45
source:
  - PortSwigger Web Security Academy - Access control, XSS and CSRF labs
---

## The engagement

ShopX's internal notes app runs at `http://127.0.0.1:8080`. You have a normal
account: `priya` / `chai4ever`.

```bash
cd ~/work
curl -s http://127.0.0.1:8080/
curl -s -c /tmp/jar -d username=priya -d password=chai4ever http://127.0.0.1:8080/login
curl -s -b /tmp/jar http://127.0.0.1:8080/api/notes/2
```

What this does: reads the endpoint list, logs in saving the session cookie to
`/tmp/jar`, and reads your own note with that cookie.

## Task 1: IDOR

[[lab-task:1]]

## Task 2: stored XSS

[[lab-task:2]]

## Task 3: CSRF proof of concept

[[lab-task:3]]

## Task 4: fix the XSS

[[lab-task:4]]

## Task 5: fix the IDOR

[[lab-task:5]]
