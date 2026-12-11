---
kind: lesson
stable_key: ai-security/governance/careers
course: ai-security
section: governance
section_title: 'Chapter 6: AI Governance, Secure AI Lifecycle and Careers'
section_position: 6
title: Careers in AI Security
position: 1
estimated_minutes: 15
source:
  - OWASP GenAI Security Project
  - MITRE ATLAS case studies
---

## Roles

- **AI red teamer / LLM penetration tester:** attacks AI features. Needs web
  pentesting (see the White Hat Hacking course) plus everything here.
- **AI security engineer:** builds guardrails, tool policies, evals and
  secure model pipelines. Needs coding plus cloud security.
- **ML platform / MLSecOps engineer:** secures training and serving
  infrastructure, model registries and supply chain.
- **AI governance / risk analyst:** maps systems to NIST AI RMF, ISO 42001
  and the law.

## A portfolio that gets interviews

1. Write up each lab in this course as a short report: finding, impact, fix.
2. Build a small RAG app, attack it with garak or PyRIT, publish the suite
   and the before/after attack success rates.
3. Play public LLM CTFs (Gandalf by Lakera, prompt-injection challenges at
   security conferences) and write up the techniques.
4. Read and summarise MITRE ATLAS case studies.
5. Pair it with fundamentals: networking, web security, Linux, Python.
   AI security roles still expect a solid security base.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-car-q1",
   "type": "mcq",
   "prompt": "Which background do most AI red-team roles still expect?",
   "options": [
    {
     "id": "a",
     "text": "Only machine-learning research"
    },
    {
     "id": "b",
     "text": "Only legal knowledge"
    },
    {
     "id": "c",
     "text": "Graphic design"
    },
    {
     "id": "d",
     "text": "Solid web and application security plus scripting"
    }
   ],
   "correct": "d",
   "explanation": "Most attacks on AI products go through ordinary app surfaces: APIs, HTML, tools."
  }
 ]
}
```
