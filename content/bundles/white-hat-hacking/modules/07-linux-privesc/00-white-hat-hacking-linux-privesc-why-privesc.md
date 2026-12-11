---
kind: lesson
stable_key: white-hat-hacking/linux-privesc/why-privesc
course: white-hat-hacking
section: linux-privesc
section_title: 'Chapter 7: Linux Privilege Escalation Audits'
section_position: 7
title: Why Local Privileges Matter
estimated_minutes: 15
source:
  - MITRE ATT&CK TA0004 Privilege Escalation
  - CIS Ubuntu Linux Benchmark
  - GTFOBins (gtfobins.github.io)
---

## From foothold to full control

Most real compromises start with a low-privilege foothold: a web app running
as `www-data`, a phished developer's SSH key, a vulnerable service account.
Whether that becomes a full breach depends on how easy it is to go from that
user to **root**. That step is *privilege escalation* (MITRE ATT&CK tactic
TA0004).

In a pentest report, a privilege-escalation path turns "an attacker could
read the web app's files" into "an attacker could take over the server and
everything it can reach". That is why auditors check for it, and why
defenders harden against it.

```knowledge-check
{ "questions": [
  { "id": "whh-pe-why-q1", "type": "mcq",
    "prompt": "Why do pentest reports treat a local privilege-escalation path as serious even when it needs an existing foothold?",
    "options": [{"id":"a","text":"It doesn't matter once an attacker is in"},{"id":"b","text":"It turns a limited compromise (one service account) into full control of the host and whatever it can reach"},{"id":"c","text":"It only affects Windows"},{"id":"d","text":"Because it is always remotely exploitable"}],
    "correct": "b",
    "explanation": "Footholds are common. Escalation paths decide how bad they get, so removing them limits the blast radius." }
] }
```

## The misconfiguration classes auditors check

| Class | What goes wrong | Hardening |
|-------|-----------------|-----------|
| Writable things root runs | cron scripts, systemd units, scripts in root's `PATH` writable by others | root-owned, mode 755 or stricter |
| Over-broad sudo | sudo on general-purpose tools (editors, pagers, interpreters, `find`, `tar`) | sudo only for narrow, purpose-built scripts |
| Unexpected SUID/SGID and capabilities | interpreters or custom binaries with SUID root, `cap_setuid` | baseline and remove anything not needed |
| Exposed secrets | passwords in shell history, config files, environment, backups | secrets manager, file permissions, rotation |
| Weak file permissions | readable `/etc/shadow` backups, writable `/etc/passwd` | package defaults, file-integrity monitoring |
| Unpatched kernel and services | known local root bugs (e.g. Dirty Pipe, CVE-2022-0847) | patching, livepatch |
| Container breakouts | Docker group membership, privileged containers, mounted docker socket | rootless containers, no socket mounts |

**GTFOBins** is the public catalogue of standard Unix programs that can be
abused when they are given sudo or SUID. Defenders use it to review sudoers
files: if a program in a sudo rule is listed there, the rule is effectively
"full root".

```knowledge-check
{ "questions": [
  { "id": "whh-pe-classes-q1", "type": "mcq",
    "prompt": "A developer is in the 'docker' group on a production host. Why do auditors flag this?",
    "options": [{"id":"a","text":"Docker group membership is effectively root, because the user can start a container that mounts the host filesystem"},{"id":"b","text":"It slows down the host"},{"id":"c","text":"It is only a problem on Windows"},{"id":"d","text":"It isn't an issue"}],
    "correct": "a",
    "explanation": "Access to the Docker daemon socket equals root on the host. Use rootless Docker or tightly controlled deploy tooling instead." }
] }
```
