---
kind: lesson
stable_key: linux/hardening/lab-audit
course: linux
section: hardening
section_title: 'Chapter 12: Locking Down Atlas - Security Hardening'
section_position: 12
title: 'Lab: Audit and Harden Tom''s Leftovers'
position: 4
estimated_minutes: 25
source:
  - find(1), chmod(1), sshd_config(5) manual pages
---

## Why this matters

Tom's leftovers are in `~/work/audit`: a small copy of a web root, an app, some
tools and an auth log. Somewhere in there is a backdoor, a leaked secret and
files anyone can change. Audit it, fix it, and harden SSH. Each task is checked
automatically.

## Before you start

```bash
cd ~/work/audit
ls -laR
```

What this does: lists everything, including hidden files, with permissions. Look
for `s` in the owner execute position and `w` in the last triplet.

## Task 1: find the SUID files

List every SUID file under `~/work/audit`, one full path per line, into
`~/work/answers/suid.txt`.

[[lab-task:1]]

## Task 2: defuse the backdoor

`tools/.helper` is a script that runs `bash -p`: with SUID, a privileged shell.
Remove its SUID bit; leave `brewstat` alone.

[[lab-task:2]]

## Task 3: close the world-writable files and directories

Remove write permission for others from everything under `~/work/audit`,
changing no other bits.

[[lab-task:3]]

What you should see afterwards:

```
$ find ~/work/audit -perm -o+w
$
```

## Task 4: lock the secret

Make `app/.env` readable and writable by its owner only.

[[lab-task:4]]

## Task 5: write the SSH hardening drop-in

Create `audit/sshd_config.d/10-hardening.conf`: no password authentication, no
root login, at most 3 authentication attempts.

[[lab-task:5]]

## Task 6: who is attacking?

From `audit/auth.log`, save the IP with the most `Failed password` lines into
`answers/attacker.txt`.

[[lab-task:6]]

## Remember

- `find -perm -4000` for SUID, `-perm -o+w` for world-writable.
- Fix only the bad bit: `chmod u-s`, `chmod o-w`.
- Secrets 600; SSH: keys only, no root, few attempts.
- Logs plus the top-N pipeline show who is attacking.

> **End of week 3.** Atlas is patched, locked down and audited. Rhea reads your
> report and nods: "Black Friday is next week. You're on call." Tom's last note,
> stuck to the server rack: "When it breaks, stay calm and follow the method."
