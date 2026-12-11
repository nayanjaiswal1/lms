---
kind: lesson
stable_key: white-hat-hacking/server-side/lesson
course: white-hat-hacking
section: server-side
section_title: 'Chapter 5: Server-Side Attacks'
section_position: 5
title: 'Lab: Tools App - Traversal, Injection, SSRF'
position: 3
estimated_minutes: 45
source:
  - PortSwigger Web Security Academy - path traversal, OS command injection and SSRF labs
---

## The engagement

ShopX's internal "tools" app runs at `http://127.0.0.1:8080`: a file
downloader, a ping checker and a URL fetcher. A simulated cloud metadata
service runs at `127.0.0.1:9001`, but it only answers requests that come from
the app itself (try it: you get 403).

```bash
cd ~/work
curl -s http://127.0.0.1:8080/
curl -s 'http://127.0.0.1:8080/download?file=menu.txt'
curl -s -G --data-urlencode 'host=127.0.0.1' http://127.0.0.1:8080/ping
```

## Task 1: path traversal

[[lab-task:1]]

## Task 2: command injection

[[lab-task:2]]

## Task 3: SSRF to the metadata service

[[lab-task:3]]

## Task 4: fix the traversal

[[lab-task:4]]

## Task 5: fix the command injection

[[lab-task:5]]
