---
kind: lesson
stable_key: 100-days/day-96/lesson
course: 100-days-of-devops
section: day-96-rollback-dr
section_title: 'Day 96: Rollback and DR runbooks'
section_position: 115
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 96: Roll back safely and rehearse disaster recovery'
estimated_minutes: 50
source:
  - original
---

Deploys go wrong and disks die. What matters then is not how good your plan looks but how quickly a tired person can run it correctly. Today you write the two procedures as scripts, so they can be tested, rehearsed and trusted: **rollback** for a bad release and **disaster recovery** from backups. Files are in `/home/labuser/work/day-96/`; `README.txt` explains the layout.

## Rolling back a release

The fastest, safest recovery from a bad release is to go back to the last release that worked. That only works if older releases are kept on disk (or in the registry), if you can tell which of them are healthy, and if switching is atomic and cheap. The classic layout keeps each release in its own directory and a `current` symlink that points at the live one; a deploy or a rollback only moves the link.

```text
app/releases/v1.9/  app/releases/v1.10/  app/releases/v2.0/
app/current -> releases/v2.0
```

Three details matter. Sort by **version**, not by text (`sort -V`). Gate on a **health check** so you do not roll back to another broken release. Switch **atomically**: create the new link under a temporary name and `mv -T` it over `current`, since `rename(2)` replaces the target in one step.

```bash
ln -sfn releases/v1.10 app/current.tmp && mv -T app/current.tmp app/current
```

[[lab-task:1]]

## Disaster recovery: RPO, RTO and verified backups

Disaster recovery covers the failures a rollback cannot: lost data, a destroyed host or zone. Two numbers define it. **RPO** (recovery point objective) is the data you can afford to lose, set by how often you back up. **RTO** (recovery time objective) is the downtime you can afford, set by how fast you can restore. Both must be measured, not assumed, which is why a restore script should print them.

```bash
cd backups && sha256sum -c --status data-20260304T020000.tar.gz.sha256 && echo valid
```

Never trust the newest backup blindly. Verify its checksum and fall back to the previous one if it is damaged; the price is a larger RPO, which is far better than a failed recovery. Write procedures as **runbooks**: numbered steps with the exact commands, the owner, the expected output and what to do if a step fails. Runbooks that are scripts can be run in a drill, and a drill is the only honest test of an RTO.

[[lab-task:2]]

```knowledge-check
{ "questions": [
  { "id": "d96-q1", "type": "mcq",
    "prompt": "The previous release is also broken. What should an automated rollback do?",
    "options": [
      {"id": "a", "text": "Check each older release with a health check and go to the newest healthy one, or stop and report if there is none"},
      {"id": "b", "text": "Always go to the previous release"},
      {"id": "c", "text": "Delete the broken releases and redeploy the newest"},
      {"id": "d", "text": "Roll forward to a newer release"}
    ],
    "correct": "a",
    "explanation": "Blind rollback can land on another broken version. A health gate picks a safe target and a clear failure when no safe target exists tells the operator to escalate." },
  { "id": "d96-q2", "type": "mcq",
    "prompt": "A restore drill takes 45 minutes but the agreed RTO is 30 minutes. What does that show?",
    "options": [
      {"id": "a", "text": "The recovery procedure does not meet the objective: speed it up (automation, warm standby) or renegotiate the RTO"},
      {"id": "b", "text": "Nothing: drills are not representative"},
      {"id": "c", "text": "The RPO is too high"},
      {"id": "d", "text": "The backups are corrupt"}
    ],
    "correct": "a",
    "explanation": "RTO is a promise about downtime. A drill that exceeds it exposes a gap before a real disaster does." }
] }
```
