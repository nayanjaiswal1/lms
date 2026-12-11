---
kind: lesson
stable_key: blue-team/log-analysis/linux-logs
course: blue-team
section: log-analysis
section_title: 'Chapter 2: Log Analysis on Linux and the Web'
section_position: 2
title: Reading Linux Logs
estimated_minutes: 25
source:
  - sshd(8), journalctl(1) manual pages
  - MITRE ATT&CK T1110 Brute Force
  - CIS Benchmark for Ubuntu Linux
---

## Where Linux writes evidence

| Source | What's in it |
|--------|--------------|
| `/var/log/auth.log` (Debian/Ubuntu), `/var/log/secure` (RHEL) | SSH logins, sudo, su, user changes |
| `journalctl -u ssh` | the same via systemd's journal |
| `/var/log/syslog` | services, cron, kernel |
| `last`, `lastb`, `wtmp` | login history, failed logins |
| auditd (`/var/log/audit/audit.log`) | detailed syscall and file-access auditing, if enabled |
| `~/.bash_history` | commands (easy to delete, so absence is also a signal) |

Key SSH lines:

```
Failed password for root from 203.0.113.77 port 51022 ssh2
Failed password for invalid user admin from ...          # user doesn't exist
Accepted password for deploy from 203.0.113.77 ...       # password login succeeded
Accepted publickey for ravi from 10.0.1.12 ...           # key login
```

```knowledge-check
{
 "questions": [
  {
   "id": "bt-log-ssh-q1",
   "type": "mcq",
   "prompt": "Which auth.log line is the most important to find after a brute-force alert?",
   "options": [
    {
     "id": "a",
     "text": "An 'Accepted password' line from the attacking IP"
    },
    {
     "id": "b",
     "text": "'Invalid user admin' lines"
    },
    {
     "id": "c",
     "text": "Session closed lines"
    },
    {
     "id": "d",
     "text": "Cron entries"
    }
   ],
   "correct": "a",
   "explanation": "Failures are attempts; an Accepted line means the attacker got in."
  }
 ]
}
```

## The analyst's command-line toolkit

```bash
grep "Failed password" auth.log | grep -oE "from [0-9.]+" | sort | uniq -c | sort -rn | head
grep -E "Accepted (password|publickey)" auth.log
awk '{print $1, $2, $3}' auth.log | cut -c1-12 | uniq -c        # events per minute
grep -c "sudo:" auth.log
```

`sort | uniq -c | sort -rn` is the single most useful pattern in log
analysis: "count by X, biggest first". Learn it by heart.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-log-uniq-q1",
   "type": "mcq",
   "prompt": "What does 'sort | uniq -c | sort -rn' produce?",
   "options": [
    {
     "id": "a",
     "text": "Each distinct line with its count, most frequent first"
    },
    {
     "id": "b",
     "text": "Only unique lines, alphabetically"
    },
    {
     "id": "c",
     "text": "A random sample"
    },
    {
     "id": "d",
     "text": "Line numbers"
    }
   ],
   "correct": "a",
   "explanation": "uniq -c needs sorted input; the final sort ranks by count."
  }
 ]
}
```
