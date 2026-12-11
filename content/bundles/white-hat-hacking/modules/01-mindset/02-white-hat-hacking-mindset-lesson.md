---
kind: lesson
stable_key: white-hat-hacking/mindset/lesson
course: white-hat-hacking
section: mindset
section_title: 'Chapter 1: The White Hat Mindset, Law and Method'
section_position: 1
title: 'Lab: First Look at a Target'
position: 2
estimated_minutes: 30
source:
  - OWASP Web Security Testing Guide - Information Gathering (WSTG-INFO)
---

## The engagement

ShopX has hired you for a grey box web test. Their rules are in
`~/work/scope.txt`. A staging copy of the site runs at
`http://127.0.0.1:8080` inside your sandbox.

```bash
cd ~/work
cat scope.txt
curl -s http://127.0.0.1:8080/
```

What this does: reads your rules first (always), then fetches the home page
the way a browser would, but showing the raw HTML.

## Task 1: check the scope before anything else

[[lab-task:1]]

## Task 2: robots.txt

[[lab-task:2]]

## Task 3: secrets in the page source

[[lab-task:3]]

## Task 4: the leaked config file

[[lab-task:4]]

## Task 5: fingerprint the stack

[[lab-task:5]]

## What you just did

Without a single exploit you found an admin panel, a password, database
credentials and an end-of-life PHP version. This is why recon comes first:
most real breaches start with exposed files and leaked secrets, not
zero-days.
