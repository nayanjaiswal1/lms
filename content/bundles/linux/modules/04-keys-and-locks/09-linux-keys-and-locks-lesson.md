---
kind: lesson
stable_key: linux/keys-and-locks/lesson
course: linux
section: keys-and-locks
section_title: 'Chapter 4: Keys and Locks - Users and Permissions'
section_position: 4
title: 'Lab: Lock Up Atlas'
position: 9
estimated_minutes: 25
source:
  - chmod(1), chown(1), umask(2), passwd(5), group(5), shadow(5), sudoers(5) manual pages
  - useradd(8), usermod(8), setfacl(1) manual pages
---

## Why this matters

Last night someone read the database password because a script was
world-readable. In this lab you read the staff register, lock the deploy script
and the secrets, build a shared drop box, and make new files private by default.
Each task is checked automatically.

## Before you start

```bash
id
umask
ls -ld ~ ~/work /tmp
```

What this does: shows who you are, your current umask, and three directory
modes to compare with later.

## Task 1: read the staff register

Using `/etc/passwd`, save labuser's numeric UID and login shell, separated by
one space, into `~/work/answers/passwd-check.txt` (for example `1234 /bin/sh`).

[[lab-task:1]]

## Task 2: lock the deploy script

Create `~/work/keys/deploy.sh` (any content). The owner may read, write and
execute; the group may only read; others get nothing.

[[lab-task:2]]

## Task 3: hide the secrets

Create `keys/secrets.env` containing the line `DB_PASSWORD=espresso`, readable
and writable by its owner only.

[[lab-task:3]]

What you should see:

```
$ ls -l ~/work/keys
-rwxr----- 1 labuser labuser 15 ... deploy.sh
-rw------- 1 labuser labuser 21 ... secrets.env
```

## Task 4: a shared drop box

Create `keys/drop`, a directory everyone can write into, where users can only
delete their own files: the same behaviour as `/tmp`.

[[lab-task:4]]

## Task 5: safer defaults for new files

Set your umask to `027` permanently in `~/.bashrc`, so new files are never
readable by others.

[[lab-task:5]]

Check yourself: open a new shell with `bash`, run `touch t && ls -l t`, and you
should see `-rw-r-----`.

## Remember

- `/etc/passwd`: name:x:UID:GID:comment:home:shell.
- 740 script, 600 secrets, 1777 shared drop box.
- `umask 027` in `~/.bashrc` makes new files 640.

> **End of day 4.** The deploy script is locked, secrets are 600, and new files
> are private by default. Rhea checks the sudo log and finds the culprit: a
> forgotten test account. Tom's next note was taped under a desk: "Atlas is
> never doing just one thing."
