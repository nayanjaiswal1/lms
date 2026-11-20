---
kind: lesson
stable_key: linux/the-logbook/lesson
course: linux
section: the-logbook
section_title: 'Chapter 3: The Logbook - Text Tools and Pipes'
section_position: 3
title: 'Lab: Read the Logbook'
position: 6
estimated_minutes: 25
source:
  - grep(1), sort(1), uniq(1), cut(1), sed(1), awk(1), tee(1) manual pages
  - GNU Bash Reference Manual, "Redirections" and "Pipelines"
---

## Why this matters

Checkout is broken and the logs hold the answer. In this lab you turn hundreds of
log lines into five precise answers, the same way you would during a real
incident. Each task is checked automatically.

## Before you start

```bash
cd ~/work/logbook
wc -l *.log
head -2 access.log app.log
```

What this does: sizes up both logs and shows their format. In `access.log` the
IP is field 1, the path field 7 and the status code field 9.

## Task 1: how bad is it?

Count how many lines in `app.log` contain `ERROR` and save just the number into
`~/work/answers/errors.txt`.

[[lab-task:1]]

## Task 2: who is hammering the shop?

Find the IP address that made the most requests in `access.log` and save only
that IP into `answers/top-ip.txt`. Use the top-N pipeline from lesson 4.

[[lab-task:2]]

What you should see while building it:

```
$ awk '{print $1}' access.log | sort | uniq -c | sort -rn
     95 192.168.1.20
     60 172.16.0.9
     60 10.0.0.7
     60 10.0.0.5
```

## Task 3: which pages are crashing?

Save the distinct request paths that returned status 500 into
`answers/500-paths.txt`, one per line, sorted alphabetically with no duplicates.

[[lab-task:3]]

## Task 4: hide the leaked passwords

Create `logbook/app-clean.log`, a copy of `app.log` where every
`password=VALUE` becomes `password=***`, using `sed`. Leave `app.log`
unchanged: it is evidence.

[[lab-task:4]]

## Task 5: separate the good from the bad

Run `ls /home/labuser/work/logbook /no/such/dir` as one command so that normal
output goes to `answers/out.txt` and the error goes to `answers/err.txt`.

[[lab-task:5]]

What you should see:

```
$ cat answers/err.txt
ls: cannot access '/no/such/dir': No such file or directory
```

## Remember

- `grep -c` counts; `awk 'COND {print $N}'` filters and slices.
- `sort | uniq -c | sort -rn | head` answers every "top N" question.
- `sed 's/x/y/' in > out` makes a clean copy without touching the original.
- `>` and `2>` split stdout and stderr.

> **End of day 3.** The pipeline told the story: `/checkout` and `/api/orders`
> were throwing 500s, and one IP was hammering the cart. You masked the leaked
> passwords before anyone saw them. In the corner of the log you spot Tom's next
> note: "Not everyone should have every key."
