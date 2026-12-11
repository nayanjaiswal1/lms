---
kind: lesson
stable_key: ai-security/governance/frameworks
course: ai-security
section: governance
section_title: 'Chapter 6: AI Governance, Secure AI Lifecycle and Careers'
section_position: 6
title: 'Frameworks: NIST AI RMF, ISO 42001, EU AI Act and India'
estimated_minutes: 25
source:
  - NIST AI Risk Management Framework 1.0 (AI 100-1)
  - ISO/IEC 42001:2023 AI management systems
  - EU Artificial Intelligence Act (Regulation (EU) 2024/1689)
  - MeitY India AI Governance Guidelines 2025
  - India Digital Personal Data Protection Act 2023
---

## Why governance matters to a security engineer

Most AI security work in companies starts with a policy question: *are we
allowed to use this model, with this data, for this decision?* You'll be
asked to map controls to frameworks, so know their shape.

| Framework | What it is | Use it for |
|-----------|-----------|------------|
| **NIST AI RMF** | voluntary US framework: Govern, Map, Measure, Manage; plus the Generative AI Profile (NIST AI 600-1) | structuring an AI risk programme |
| **ISO/IEC 42001** | certifiable AI management system standard (like ISO 27001 for AI) | audits, customer assurance |
| **EU AI Act** | law: risk tiers (prohibited, high-risk, limited, minimal) and duties for general-purpose AI models | any product used in the EU |
| **India: DPDP Act 2023 + MeitY AI governance guidelines** | personal-data duties (consent, purpose limitation, breach notice) and principles-based AI guidance | Indian products handling personal data |
| **OWASP LLM Top 10 / MITRE ATLAS** | technical risk lists and attack knowledge | threat models and tests |

```knowledge-check
{
 "questions": [
  {
   "id": "ais-gov-rmf-q1",
   "type": "mcq",
   "prompt": "What are the four functions of the NIST AI RMF?",
   "options": [
    {
     "id": "a",
     "text": "Identify, Protect, Detect, Respond"
    },
    {
     "id": "b",
     "text": "Plan, Do, Check, Act"
    },
    {
     "id": "c",
     "text": "Collect, Train, Deploy, Monitor"
    },
    {
     "id": "d",
     "text": "Govern, Map, Measure, Manage"
    }
   ],
   "correct": "d",
   "explanation": "Identify/Protect/Detect/Respond/Recover is the Cybersecurity Framework; the AI RMF uses Govern, Map, Measure, Manage."
  }
 ]
}
```

## A secure AI lifecycle

1. **Design:** threat model, data classification, decide what the model may
   never touch.
2. **Build:** pinned and scanned models, secrets outside prompts, tool
   policies in code, output handling.
3. **Test:** red-team suite and evals in CI (chapter 5).
4. **Deploy:** rate and cost limits, logging with redaction, kill switch.
5. **Operate:** monitoring and alerts, incident runbooks for AI incidents
   (prompt leak, harmful output, agent misuse), periodic re-evaluation when
   the model changes.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-gov-life-q1",
   "type": "mcq",
   "prompt": "Your provider silently upgrades the model behind an API. Which lifecycle step catches new weaknesses?",
   "options": [
    {
     "id": "a",
     "text": "The original design review"
    },
    {
     "id": "b",
     "text": "Rate limiting"
    },
    {
     "id": "c",
     "text": "The privacy policy"
    },
    {
     "id": "d",
     "text": "Re-running the evaluation and red-team suite on model change"
    }
   ],
   "correct": "d",
   "explanation": "Model changes are code changes; re-test them."
  }
 ]
}
```
