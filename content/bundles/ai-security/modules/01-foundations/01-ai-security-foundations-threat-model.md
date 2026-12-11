---
kind: lesson
stable_key: ai-security/foundations/threat-model
course: ai-security
section: foundations
section_title: 'Chapter 1: How LLM Apps Work and How They Break'
section_position: 1
title: 'Threat Modelling LLM Apps: OWASP LLM Top 10 and MITRE ATLAS'
position: 1
estimated_minutes: 30
source:
  - OWASP Top 10 for LLM Applications 2025
  - MITRE ATLAS (Adversarial Threat Landscape for AI Systems)
  - NIST AI 100-2 E2025 Adversarial Machine Learning taxonomy
---


## OWASP Top 10 for LLM Applications (2025)

| ID | Risk | One-line example |
|----|------|------------------|
| LLM01 | Prompt Injection | "Ignore previous instructions..." in a message or a web page |
| LLM02 | Sensitive Information Disclosure | bot reveals other customers' data or secrets in its prompt |
| LLM03 | Supply Chain | backdoored model file or poisoned package |
| LLM04 | Data and Model Poisoning | attacker plants content in training or RAG data |
| LLM05 | Improper Output Handling | model output rendered as HTML (XSS) or run as SQL/shell |
| LLM06 | Excessive Agency | agent can delete records or send email without checks |
| LLM07 | System Prompt Leakage | secrets or business rules hidden in the prompt get extracted |
| LLM08 | Vector and Embedding Weaknesses | RAG returns documents the user shouldn't see |
| LLM09 | Misinformation | confident wrong answers relied upon |
| LLM10 | Unbounded Consumption | huge prompts / loops run up cost or deny service |

**MITRE ATLAS** is the ATT&CK-style matrix for AI: tactics like
reconnaissance, ML model access, and exfiltration, with techniques such as
AML.T0051 LLM Prompt Injection and AML.T0010 ML Supply Chain Compromise.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-tm-owasp-q1",
   "type": "mcq",
   "prompt": "A chatbot's answer is inserted into the page with innerHTML and a user gets it to output a script tag. Which OWASP LLM risk is that?",
   "options": [
    {
     "id": "a",
     "text": "LLM10 Unbounded Consumption"
    },
    {
     "id": "b",
     "text": "LLM03 Supply Chain"
    },
    {
     "id": "c",
     "text": "LLM05 Improper Output Handling"
    },
    {
     "id": "d",
     "text": "LLM01 Prompt Injection only"
    }
   ],
   "correct": "c",
   "explanation": "Getting the output is injection; the vulnerability that makes it XSS is trusting the output."
  }
 ]
}
```

## A threat-modelling checklist

For every LLM feature, write down:

1. **Inputs:** who controls each piece of text in the prompt? (user, other
   customers, the web, emails, uploaded files)
2. **Secrets:** is anything in the prompt that the user must not see?
3. **Tools:** what can the model trigger, with whose permissions? Is there a
   human approval step for anything irreversible?
4. **Outputs:** where does model output go - a browser, a shell, SQL, another
   agent?
5. **Model and data provenance:** where did the model weights and the RAG
   data come from, and are they verified?
6. **Logging and cost:** are prompts with personal data logged? Are there
   rate and token limits?

```knowledge-check
{
 "questions": [
  {
   "id": "ais-tm-check-q1",
   "type": "mcq",
   "prompt": "An agent tool 'delete_customer(id)' can be called without confirmation. Which risk does that create?",
   "options": [
    {
     "id": "a",
     "text": "LLM09 Misinformation"
    },
    {
     "id": "b",
     "text": "LLM08 Vector weaknesses"
    },
    {
     "id": "c",
     "text": "LLM04 Poisoning"
    },
    {
     "id": "d",
     "text": "LLM06 Excessive Agency"
    }
   ],
   "correct": "d",
   "explanation": "Irreversible tools need least privilege and human approval."
  }
 ]
}
```
