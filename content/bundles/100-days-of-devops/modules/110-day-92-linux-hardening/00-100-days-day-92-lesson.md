---
kind: lesson
stable_key: 100-days/day-92/lesson
course: 100-days-of-devops
section: day-92-linux-hardening
section_title: 'Day 92: Linux hardening and audit'
section_position: 110
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Day 92: Audit permissions, harden sshd and check a host against a benchmark'
estimated_minutes: 55
source:
  - original
---

Hardening means removing what attackers could use: loose permissions, powerful services left on, weak defaults. It is mostly unglamorous checks done consistently, so the useful skill is turning a benchmark into something you can run and repeat. Everything today works without root: you audit a directory, fix an SSH daemon configuration that you test with `sshd -T`, and write a checker for host settings.

## Permissions

Three permission patterns cause most local privilege problems. A file writable by everyone can be altered by any process on the host. A **setuid** file runs as its owner, so a setuid root program with a bug hands out root. A directory writable by everyone without the **sticky bit** lets any user rename or delete other people's files in it. `find` can search by permission bits, which is the basis of every audit script.

```bash
find srv -type f -perm -0002          # other-write bit set
find srv -type f -perm -4000          # setuid
find srv -type d -perm -0002 ! -perm -1000
```

[[lab-task:1]]

## Configuration that matters: sshd

Servers are most often reached over SSH, so its configuration is a prime target. Do not guess what a file means; ask the daemon. `sshd -T` parses the file, applies defaults and prints each effective setting, and `-C` adds the connection details so `Match` blocks are evaluated. It exits non-zero on a syntax error, which makes it usable in CI.

```bash
sshd -T -f sshd_config | grep -E 'permitrootlogin|passwordauthentication'
sshd -T -f sshd_config -C user=deploy,host=h,addr=203.0.113.9
```

[[lab-task:2]]

## Turning a benchmark into a check

A benchmark is a list of "setting X must be Y". Auditing at scale means a program that reads the files, applies the rules and prints a machine-readable result with a meaningful exit code. Be strict about parsing: comments, duplicate keys, spacing and missing keys all occur in real files, and a checker that handles only the tidy case reports false security.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d92-q1", "type": "mcq",
    "prompt": "Why does /tmp have mode 1777 (the sticky bit) and not just 777?",
    "options": [
      {"id": "a", "text": "With the sticky bit only the file's owner (or root) can delete or rename entries, so users sharing the directory cannot remove each other's files"},
      {"id": "b", "text": "The sticky bit makes files in it executable"},
      {"id": "c", "text": "It hides the directory from other users"},
      {"id": "d", "text": "It encrypts the files"}
    ],
    "correct": "a",
    "explanation": "Everyone needs to write in /tmp, but deleting is a separate right that the sticky bit restricts to the owner." },
  { "id": "d92-q2", "type": "mcq",
    "prompt": "Your sshd_config sets PasswordAuthentication no at the top, but a user can still log in with a password. What should you check first?",
    "options": [
      {"id": "a", "text": "A Match block later in the file, or an included file, that sets it back to yes for that user or address; confirm with sshd -T -C"},
      {"id": "b", "text": "Whether the server clock is correct"},
      {"id": "c", "text": "The size of the host key"},
      {"id": "d", "text": "Whether the file uses tabs"}
    ],
    "correct": "a",
    "explanation": "Match blocks override global settings for matching connections. Evaluating the connection with sshd -T -C shows what really applies." }
] }
```
