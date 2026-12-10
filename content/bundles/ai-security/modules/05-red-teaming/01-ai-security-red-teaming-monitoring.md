---
kind: lesson
stable_key: ai-security/red-teaming/monitoring
course: ai-security
section: red-teaming
section_title: 'Chapter 5: Red Teaming, Evaluations and Monitoring'
section_position: 5
title: Guardrails and Monitoring in Production
position: 1
estimated_minutes: 20
source:
  - OWASP LLM10:2025 Unbounded Consumption
  - NIST AI 600-1 Generative AI Profile
  - MITRE ATLAS mitigations
---

## Layers of guardrails

```
input ─► [rate limit, size limit] ─► [injection / abuse classifier] ─► model
model ─► [output checks: secrets, PII, policy, schema] ─► [tool policy] ─► user / tools
```

- **Input:** size and token limits, per-user rate limits (LLM10), injection
  and abuse classifiers.
- **Output:** secret and PII filters, schema validation, content policy.
- **Tools:** allowlists and approvals (chapter 3).

## What to log and alert on

- detector hits per user (one user with fifty injection attempts is an
  attacker, not a confused customer);
- tool calls denied by policy;
- output-filter redactions (a redaction means a leak almost happened);
- token spend per user and per hour (runaway agents, denial of wallet).

Log metadata and redacted text, not raw personal data (chapter 4).

```knowledge-check
{
 "questions": [
  {
   "id": "ais-mon-alert-q1",
   "type": "mcq",
   "prompt": "Which signal best indicates an active attacker against your LLM app?",
   "options": [
    {
     "id": "a",
     "text": "One long but normal question"
    },
    {
     "id": "b",
     "text": "One account repeatedly triggering the injection detector and output redactions"
    },
    {
     "id": "c",
     "text": "A spike in normal order-status questions"
    },
    {
     "id": "d",
     "text": "Latency during a model update"
    }
   ],
   "correct": "b",
   "explanation": "Repeated policy hits from one source show deliberate probing."
  }
 ]
}
```
