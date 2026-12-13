---
kind: lesson
stable_key: 100-days/day-93/lesson
course: 100-days-of-devops
section: day-93-incident-triage
section_title: 'Day 93: Incident triage'
section_position: 111
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 93: Triage an outage from the evidence'
estimated_minutes: 45
source:
  - original
---

An incident is a timed investigation. Somebody paged you, users are failing, and you have a pile of logs. The skill is not typing commands fast, it is asking the right questions in the right order: what is broken, since when, what changed just before that, and what is the smallest safe change that restores service. Today you practise that on a recorded outage with `access.log`, `app.log`, `deploy.log` and the configuration repository in `/home/labuser/work/day-93/`.

## Build the timeline

Triage begins with scope and time. Which users, which paths, which minute? Error counts alone mislead, because every system has a baseline of failures; look at the **ratio** per minute and at the **shape**. A single spike that recovers is a transient (a retry storm, a deploy), a ratio that jumps and stays is a state change.

```bash
awk '{ m=substr($1,12,5); n[m]++; if ($4 ~ /^5/) e[m]++ }
     END { for (m in n) printf "%s %d %d\n", m, n[m], e[m] }' access.log | sort | head
```

Group by path as well. If only the endpoints that use one dependency fail, the dependency is your suspect and the cache-served ones tell you the front end is fine.

[[lab-task:1]]

## Find the change and confirm the mechanism

Most outages are caused by a change: a deploy, a config edit, a certificate that expired, a quota. Line the first symptom up with the change log and take the **latest change before it**, not the most interesting one. Then confirm: the cause must also explain the log text and the affected paths. A theory that fits only the timing is a coincidence until the logs agree.

```bash
cat deploy.log
git -C svc show <hash> --stat
grep ERROR app.log | head
```

Keep the decoys in mind: noisy but harmless changes (verbose logging, a cache warning that was there all day) and changes that came after the outage started. Ruling them out explicitly is part of the diagnosis.

[[lab-task:2]]

## Mitigate first, then fix properly

During the incident the goal is to stop the damage, not to find the elegant fix. Prefer the smallest reversible action: roll back, disable the feature flag, add capacity. With git that is `git revert`: a new commit that undoes one commit and leaves the rest.

```bash
git revert --no-edit <hash>
git log --oneline
```

Never rewrite shared history in the middle of an incident (`reset --hard` plus force push): colleagues are deploying from that branch and the record of what happened disappears. Afterwards you write down what you learned (day 100) and fix the underlying cause, for example by reviewing pool size changes against the real number of concurrent queries.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d93-q1", "type": "mcq",
    "prompt": "Errors jump at 10:47 and stay high. A deploy at 10:05 changed logging and a deploy at 11:20 raised a timeout. Which deploy is the prime suspect, and why?",
    "options": [
      {"id": "a", "text": "Neither: look for the latest change before 10:47 that also explains the symptoms in the logs"},
      {"id": "b", "text": "The 11:20 deploy, because it is the most recent"},
      {"id": "c", "text": "The 10:05 deploy, because it is the oldest"},
      {"id": "d", "text": "The one with the longest commit message"}
    ],
    "correct": "a",
    "explanation": "A cause must precede its effect. Take the closest change before the first symptom and then check that it explains the log text; a later change cannot be the cause." },
  { "id": "d93-q2", "type": "mcq",
    "prompt": "Production is failing after a bad deploy and several colleagues have already pulled the branch. What is the safest mitigation?",
    "options": [
      {"id": "a", "text": "Revert the offending commit with a new commit and deploy that"},
      {"id": "b", "text": "Reset the branch to the old commit and force push"},
      {"id": "c", "text": "Delete the repository and re-clone"},
      {"id": "d", "text": "Wait until the next planned release"}
    ],
    "correct": "a",
    "explanation": "A revert is small, reversible and keeps history honest. Rewriting shared history breaks everyone who already pulled it." }
] }
```
