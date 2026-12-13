---
kind: lesson
stable_key: 100-days/day-100/lesson
course: 100-days-of-devops
section: day-100-capstone-incident
section_title: 'Day 100: Capstone, incident and postmortem'
section_position: 119
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 100: Capstone part 3, handle an incident and write the postmortem'
estimated_minutes: 60
source:
  - original
---

This is the end of the course, and it is a test of everything in it. A release went out an hour ago, customers are complaining, and the pipeline, the deployment and the monitor you built in the last two days are all you have. You will find out what happened, stop the damage, and write down what the team should learn. The environment is seeded with the result of day 99: a deployed service on port 18991, background traffic, and the logs. Work in `/home/labuser/work/day-100/`.

## Diagnose: when, where, what changed

Start with the facts, in this order: **when** did it start, **what** is affected, **what changed** just before. The log gives the first two directly; the deploy history gives the third. Narrow before you theorise: one endpoint failing for some requests is a very different problem from the whole service being down, and a failure that depends on a property of the request (a large quantity, a certain user) points at code, not at the machine.

```bash
awk '$4 >= 500' logs/app.log | head          # the first failures
cat deploy.log                                # what changed, and when
grep 'qty=' logs/app.log | sort | uniq -c     # which requests succeed, which fail
```

Resist the urge to fix before you understand. A fix based on a guess costs time and can make things worse.

[[lab-task:1]]

## Mitigate: smallest safe step

Stopping the damage and fixing the bug are two different jobs. First **mitigate**: the smallest reversible action that makes users stop failing. A rollback to the last known good release is usually that action: it is quick, it was already running in production, and it is itself easy to undo. Do the real fix afterwards, calmly, with tests. Verify mitigation with a real request against the live service (not by reading a config file), and keep the evidence (the bad release, the logs) for the postmortem.

```bash
ls artifacts/                                  # the releases you can deploy
./deploy.sh artifacts/app-X.Y.Z.tar.gz         # X.Y.Z: the last release that worked
curl "http://127.0.0.1:18991/version"          # is the old release really running?
```

Tell people what is happening while you work: a short, regular status message ("investigating", "mitigated, monitoring") is part of incident response, and so is writing down times as they happen.

[[lab-task:2]]

## Learn: the blameless postmortem

After the incident, write a postmortem within a few days while memory is fresh. Its job is learning, not punishment: a **blameless** postmortem asks how the system, tests and process allowed the mistake to reach production, because people act reasonably on the information they have. Good ones share a structure: summary, impact (with numbers from the logs), a timeline, root cause, resolution, what went well, what went wrong, and **action items** with an owner and a date. At least one action should stop the same failure from shipping again, for example a test for the case that was missed.

```text
Failed requests: 1387        Started: 14:05:09        Mitigated: 14:12:41
- owner: orders team  due: next sprint  action: add a unit test for the request that failed
```

Facts come from evidence (counts and times from the logs), judgements come from discussion, and every action item is concrete enough that someone can tick it off. That is the end of the 100 days: you can now build, ship, run and, when it breaks, explain a service.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d100-q1", "type": "mcq",
    "prompt": "An incident is caused by a release. What should the first action of the responder be?",
    "options": [
      {"id": "a", "text": "Stop the damage with the smallest reversible step, usually a rollback to the last good release, and then investigate"},
      {"id": "b", "text": "Write the permanent fix and deploy it as quickly as possible"},
      {"id": "c", "text": "Find out who wrote the change"},
      {"id": "d", "text": "Wait for the postmortem meeting"}
    ],
    "correct": "a",
    "explanation": "Mitigation comes before root-cause fixing: it limits the impact quickly and safely. The real fix and the learning follow when users are no longer hurt." },
  { "id": "d100-q2", "type": "mcq",
    "prompt": "Which action item is best for a postmortem?",
    "options": [
      {"id": "a", "text": "Owner: orders team, due: next sprint, add a unit test for the input that failed so this case fails the pipeline"},
      {"id": "b", "text": "Be more careful when deploying"},
      {"id": "c", "text": "Remind the developer not to break things"},
      {"id": "d", "text": "Nothing: the incident is over"}
    ],
    "correct": "a",
    "explanation": "A good action item is specific, checkable, owned and dated, and changes the system so the failure cannot silently repeat. Asking people to be more careful is not a control." }
] }
```
