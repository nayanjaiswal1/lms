---
kind: lesson
stable_key: 100-days/day-53/lesson
course: 100-days-of-devops
section: day-53-deployment-strategies
section_title: 'Day 53: Deployment strategies'
section_position: 63
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 53: Rolling, blue-green and canary releases as scripts'
estimated_minutes: 55
source:
  - original
---

A deployment is the riskiest moment of a release: the code is the same one you tested, but now real users, real data and real load meet it. **Deployment strategies** are ways to reduce the damage a bad release can do and to undo it fast. Today you write three of them as small scripts against simulated servers (`deploy/lib.sh`), the same logic a pipeline would call from a deploy job. The repository is `deploy-lab`; the deploy job itself is a thin wrapper:

```yaml
on:
  workflow_dispatch:
    inputs:
      strategy: { type: choice, options: [rolling, bluegreen, canary], default: rolling }
      version:  { type: string }
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ROOT=/srv/app deploy/${{ inputs.strategy }}.sh ${{ inputs.version }}
```

(Passing inputs into `run:` like that is shown for brevity; you learned on day 52 to hand them over through `env:`.) Keep the logic in tested scripts, not in YAML, so you can run it on a laptop and test it like any other code.

## Rolling update

Replace instances one at a time, or in small batches. After each one, check its health before moving on; if the check fails, restore that instance and stop. Users keep being served by the instances that were not touched. Requires that the old and new version can run side by side (same database schema, compatible API). Slow for large fleets but needs no extra capacity.

[[lab-task:1]]

## Blue-green

Run two identical environments. Blue serves traffic; deploy the new version to green, test it there, then flip the pointer (load balancer target, DNS record, or here a symlink). Rolling back is flipping back. The flip must be atomic, otherwise there is an instant with no environment; for a symlink the atomic form is "create `live.tmp`, then `mv -T live.tmp live`". It doubles capacity while both exist and does not remove the database compatibility question.

[[lab-task:2]]

## Canary

Send a small share of traffic (say 10 percent) to the new version, watch error rate and latency, then 50, then 100. A rule decides: a threshold on the error rate, evaluated at every step, with an automatic return to 0 percent. It limits the damage to the share of users in the canary and gives you real data before the full release. Choose the metric before the release, not during the incident, and compare it numerically.

```bash
if awk -v r="$rate" 'BEGIN { exit !(r > 2) }'; then   # exit 0 when r is above 2
  abort
fi
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d53-q1", "type": "mcq",
    "prompt": "Why is a rollback in a blue-green setup usually faster than in a rolling update?",
    "options": [
      {"id": "a", "text": "The old environment is still running intact, so rolling back is just pointing traffic at it again"},
      {"id": "b", "text": "Blue-green does not need any health checks"},
      {"id": "c", "text": "Rolling updates cannot be rolled back"},
      {"id": "d", "text": "The old version is rebuilt from source at rollback time"}
    ],
    "correct": "a",
    "explanation": "In a rolling update the old version was replaced instance by instance, so undoing means redeploying it. Blue-green keeps it untouched until you are sure." },
  { "id": "d53-q2", "type": "mcq",
    "prompt": "A canary release shows an error rate of 0.5 percent at 10 percent traffic and 9 percent at 50 percent traffic, and the rule is 'abort above 2 percent'. What should happen?",
    "options": [
      {"id": "a", "text": "Automatically return the traffic to the stable version and stop the rollout"},
      {"id": "b", "text": "Continue to 100 percent, since the first step was fine"},
      {"id": "c", "text": "Wait a day and look again"},
      {"id": "d", "text": "Deploy the canary to the stable servers to fix the errors"}
    ],
    "correct": "a",
    "explanation": "Each step is judged on its own numbers and the rule is automatic. Passing an earlier step does not excuse a bad one." }
] }
```
