---
kind: lesson
stable_key: white-hat-hacking/auth-attacks/lesson
course: white-hat-hacking
section: auth-attacks
section_title: 'Chapter 6: Passwords, Sessions and Tokens'
section_position: 6
title: 'Lab: Crack, Spray, Forge, Fix'
position: 3
estimated_minutes: 45
source:
  - John the Ripper documentation
  - hydra(1)
  - PyJWT documentation
---

## The engagement

ShopX's auth service runs at `http://127.0.0.1:8080`. You also have a Linux
shadow extract, a token the API issued to you, and a short wordlist of
common Indian and global passwords, all in `~/work`.

```bash
cd ~/work
ls
cat token.txt | cut -d. -f2 | base64 -d 2>/dev/null; echo
```

What this does: lists your files, then decodes the JWT payload. Notice that
anyone can read it; the signature only stops changes.

## Task 1: crack the shadow hash

[[lab-task:1]]

## Task 2: brute force the login

[[lab-task:2]]

## Task 3: crack the JWT secret

[[lab-task:3]]

## Task 4: forge an admin token

[[lab-task:4]]

## Task 5: fix password storage

[[lab-task:5]]
