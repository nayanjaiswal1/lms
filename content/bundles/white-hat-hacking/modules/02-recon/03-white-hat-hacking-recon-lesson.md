---
kind: lesson
stable_key: white-hat-hacking/recon/lesson
course: white-hat-hacking
section: recon
section_title: 'Chapter 2: Reconnaissance and Scanning'
section_position: 2
title: 'Lab: Scan, Enumerate, Loot'
position: 3
estimated_minutes: 40
source:
  - nmap(1), nc(1), curl(1) manual pages
---

## The engagement

An internal ShopX server is represented by `127.0.0.1` in your sandbox. It is
in scope. Find everything it exposes.

```bash
cd ~/work
nmap -sT -p 1-10000 127.0.0.1
```

What this does: a full connect scan of the first 10,000 TCP ports. You will
see your own lab terminal on 7681 too; ignore it.

## Task 1: open ports

[[lab-task:1]]

## Task 2: SSH version

[[lab-task:2]]

## Task 3: from banner to CVE

[[lab-task:3]]

## Task 4: unauthenticated Redis

[[lab-task:4]]

## Task 5: content discovery

[[lab-task:5]]

## What you just did

The standard internal-pentest loop: scan, grab banners, map versions to
CVEs, and poke every service that might not need a password. Two of these
five findings (Redis, the backup folder) would be rated high or critical in a
real report.
