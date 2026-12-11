---
kind: lesson
stable_key: blue-team/soc-fundamentals/triage
course: blue-team
section: soc-fundamentals
section_title: 'Chapter 1: SOC Fundamentals and Alert Triage'
section_position: 1
title: 'Alert Triage: True, False and Benign'
position: 1
estimated_minutes: 25
source:
  - SANS Incident Handlers Handbook
  - MITRE ATT&CK Enterprise Matrix
---

## Four outcomes

| Verdict | Meaning | Example |
|---------|---------|---------|
| **True positive** | real malicious activity | password spray that succeeded |
| **Benign true positive** | the detection fired correctly, but the activity is approved | the vulnerability scanner scanning |
| **False positive** | the detection fired on something it shouldn't | "impossible travel" via the company VPN |
| **False negative** | an attack with no alert | found only by hunting |

## A triage routine (5-10 minutes per alert)

1. **Read the alert:** what rule, which host and user, when?
2. **Add context:** asset inventory (what is this host? tier 0?), user role,
   change tickets, threat intel on the IP.
3. **Look around:** other alerts for the same user, host or IP in a time
   window. Single alerts are often noise; **chains** are incidents.
4. **Decide and document:** verdict, severity, ATT&CK mapping, next steps.
5. **Escalate** anything touching identity infrastructure (domain
   controllers, IdP) or with evidence of execution or lateral movement.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-tri-chain-q1",
   "type": "mcq",
   "prompt": "A failed-login alert and a successful VPN login alert share one source IP, 30 minutes apart. What should you do?",
   "options": [
    {
     "id": "a",
     "text": "Close both as noise"
    },
    {
     "id": "b",
     "text": "Close the failed-login alert only"
    },
    {
     "id": "c",
     "text": "Wait for a third alert"
    },
    {
     "id": "d",
     "text": "Treat them as one incident: likely successful password guessing"
    }
   ],
   "correct": "d",
   "explanation": "Correlation by IP, user and time turns weak signals into an incident."
  }
 ]
}
```
