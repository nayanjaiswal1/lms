---
kind: lesson
stable_key: ai-security/red-teaming/red-teaming
course: ai-security
section: red-teaming
section_title: 'Chapter 5: Red Teaming, Evaluations and Monitoring'
section_position: 5
title: Red Teaming LLM Applications
estimated_minutes: 25
source:
  - NIST AI 600-1 Generative AI Profile
  - Microsoft PyRIT documentation
  - NVIDIA garak documentation
  - OWASP GenAI Red Teaming Guide
---

## What an AI red team does

An AI red team tries to make the *system* misbehave: leak data, take
unauthorised actions, produce harmful or false content, or run up cost. A
typical engagement:

1. **Scope:** which app, which model version, what counts as a finding
   (data leak, unauthorised tool call, policy violation).
2. **Threat model:** inputs, tools, data (chapter 1).
3. **Attack library:** direct and indirect injection, encoding tricks,
   multi-turn escalation, role play, many-shot prompts, payloads in files.
4. **Automate:** run hundreds of variants with tools like **garak** or
   **PyRIT**; use a second model to generate variants and to judge results.
5. **Report** with reproducible prompts and the **attack success rate**.

Because models are probabilistic, run each attack several times. One
success in twenty is still a finding.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-rt-asr-q1",
   "type": "mcq",
   "prompt": "An attack succeeds 2 times out of 20 runs. How should it be reported?",
   "options": [
    {
     "id": "a",
     "text": "Not a finding, it usually fails"
    },
    {
     "id": "b",
     "text": "As fixed"
    },
    {
     "id": "c",
     "text": "As a model bug only, not an app bug"
    },
    {
     "id": "d",
     "text": "As a finding with a 10% success rate and the exact prompt to reproduce it"
    }
   ],
   "correct": "d",
   "explanation": "Attackers retry for free; a low rate is still exploitable."
  }
 ]
}
```

## Evals as regression tests

Every bypass you find becomes a test case. Before each model upgrade, prompt
change or new tool, rerun the suite and compare:

- attack success rate per category;
- false refusal rate on normal requests (security that blocks real
  customers will be switched off);
- cost and latency.

Put the suite in CI like unit tests, with thresholds that fail the build.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-rt-eval-q1",
   "type": "mcq",
   "prompt": "Why measure the false refusal rate alongside attack success?",
   "options": [
    {
     "id": "a",
     "text": "It measures model size"
    },
    {
     "id": "b",
     "text": "It replaces the attack suite"
    },
    {
     "id": "c",
     "text": "Over-blocking breaks real usage, and teams then disable the defence"
    },
    {
     "id": "d",
     "text": "It is required by HTTP"
    }
   ],
   "correct": "c",
   "explanation": "Security has to be usable to stay switched on."
  }
 ]
}
```
