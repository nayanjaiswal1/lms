---
kind: lesson
stable_key: white-hat-hacking/sql-injection/lesson
course: white-hat-hacking
section: sql-injection
section_title: 'Chapter 3: SQL Injection'
section_position: 3
title: 'Lab: Break In, Then Fix It'
position: 3
estimated_minutes: 40
source:
  - PortSwigger Web Security Academy - SQL injection labs
---

## The engagement

ShopX's login page and product search run at `http://127.0.0.1:8080`. Both
build SQL with string formatting. Exploit them, then patch the same bug in
`~/work/fixme/accounts.py`.

```bash
cd ~/work
curl -s http://127.0.0.1:8080/
curl -s 'http://127.0.0.1:8080/search?q=chai'
```

Tip: let curl do URL encoding for you with `--data-urlencode`, so quotes,
spaces and `#` survive.

## Task 1: detect

[[lab-task:1]]

## Task 2: authentication bypass

[[lab-task:2]]

## Task 3: UNION extraction

Count columns first with `ORDER BY`, then UNION in the `users` table.

[[lab-task:3]]

## Task 4: the fix

[[lab-task:4]]

The grader runs your function with normal users (including one whose name
contains a quote, `o'brien`) and with injection payloads.

## Optional: let sqlmap confirm it

```bash
sqlmap -u 'http://127.0.0.1:8080/search?q=chai' --batch --tables
```

What this does: sqlmap finds the same injection and lists the tables
automatically. Compare its payloads with yours.
