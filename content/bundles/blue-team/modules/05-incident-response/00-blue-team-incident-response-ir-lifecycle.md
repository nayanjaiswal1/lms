---
kind: lesson
stable_key: blue-team/incident-response/ir-lifecycle
course: blue-team
section: incident-response
section_title: 'Chapter 5: Incident Response'
section_position: 5
title: The Incident Response Lifecycle
estimated_minutes: 25
source:
  - NIST SP 800-61 Rev. 3 Incident Response Recommendations
  - SANS PICERL incident handling model
  - RFC 3227 Guidelines for Evidence Collection and Archiving
  - CERT-In Directions 2022 (6-hour incident reporting)
---

## Phases

NIST SP 800-61 and the SANS PICERL model describe the same loop:

1. **Preparation:** playbooks, contacts, logging, tools, practice.
2. **Detection and analysis:** confirm the incident, scope it (which hosts,
   accounts, data), set severity.
3. **Containment:** stop the spread *without destroying evidence*: isolate
   the host, block the C2, disable accounts.
4. **Eradication:** remove the attacker's access: malware, persistence,
   backdoor accounts, the initial vulnerability.
5. **Recovery:** restore clean systems, rotate credentials, monitor closely.
6. **Lessons learned:** what failed, what to fix, which detection was
   missing.

In India, **CERT-In** directions require reporting many incident types
within **6 hours** of noticing them; personal-data breaches also have DPDP
obligations. Know your legal timelines before an incident.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-ir-order-q1",
   "type": "mcq",
   "prompt": "Why contain before eradicating?",
   "options": [
    {
     "id": "a",
     "text": "Containment deletes evidence"
    },
    {
     "id": "b",
     "text": "It's alphabetical"
    },
    {
     "id": "c",
     "text": "To stop the attacker acting or spreading while you investigate, without tipping them off by half-cleaning"
    },
    {
     "id": "d",
     "text": "Eradication is optional"
    }
   ],
   "correct": "c",
   "explanation": "Cleaning while the attacker still has access invites them to re-enter or destroy evidence."
  }
 ]
}
```

## Evidence first: order of volatility

Collect the most short-lived evidence first (RFC 3227): memory and running
processes, network connections, then disk, then logs and backups. Hash what
you collect (`sha256sum`), record who did what and when (chain of custody),
and work on copies.

On a live Linux host, a responder captures at least:

```bash
date; uptime; who
ps auxf; ss -tanp
crontab -l -u <user>; ls -la /etc/cron.*
cat /etc/passwd; awk -F: '$3==0' /etc/passwd
find / -mtime -3 -type f 2>/dev/null | grep -v /proc
```

## Where attackers persist on Linux

Cron and systemd timers/services, `~/.ssh/authorized_keys`, new or UID-0
accounts, shell startup files (`.bashrc`, `/etc/profile.d`), web shells,
and modified binaries. ATT&CK lists these under the Persistence tactic.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-ir-vol-q1",
   "type": "mcq",
   "prompt": "Which evidence should you collect first on a live compromised server?",
   "options": [
    {
     "id": "a",
     "text": "Running processes and network connections"
    },
    {
     "id": "b",
     "text": "Old backups"
    },
    {
     "id": "c",
     "text": "The disk image of last month"
    },
    {
     "id": "d",
     "text": "Printed reports"
    }
   ],
   "correct": "a",
   "explanation": "Volatile state disappears on reboot or when the attacker notices."
  }
 ]
}
```
