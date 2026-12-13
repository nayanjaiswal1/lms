---
kind: lesson
stable_key: 100-days/day-88/lesson
course: 100-days-of-devops
section: day-88-dependency-sast
section_title: 'Day 88: Dependency and code scanning'
section_position: 105
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Day 88: Write a SAST rule, fix the code and triage dependency findings'
estimated_minutes: 55
source:
  - original
---

Your own code is one source of vulnerabilities; the libraries you import are the other, usually bigger one. Two kinds of scanner cover them. **SCA** (software composition analysis, what trivy did on day 86) matches your dependencies against known vulnerabilities. **SAST** (static application security testing, semgrep today) reads your source for dangerous patterns. Both run in CI and can fail the build. Semgrep needs no internet when you give it local rule files, as in this lab.

## Writing a SAST rule

A semgrep rule pairs a pattern written as ordinary code with a message and a severity. `...` matches any arguments, `$X` any expression. Because it matches syntax trees, formatting, line breaks and variable names do not matter.

```yaml
rules:
  - id: no-eval
    languages: [python]
    severity: ERROR
    message: eval runs arbitrary code
    pattern: eval(...)
```

```bash
semgrep --config rules/mine.yml --metrics=off --disable-version-check svc
```

A good rule is tested like code: a file of bad examples it must flag and a file of good ones it must leave alone.

[[lab-task:1]]

## Fixing findings the right way

Read each finding, understand the attack, and change the code so the problem cannot happen. Add or keep a test that proves the behaviour, then rerun the scanner. Suppressing a line with `# nosemgrep` is for a false positive that a reviewer has checked, never for convenience.

[[lab-task:2]]

## Triage dependency findings

For each finding ask: is there a fixed version, is the vulnerable code reachable in my use, and what is the cost of upgrading? Prefer upgrading. For a finding that nobody can fix yet, record a deliberate, time-limited exception next to the code, so it is reviewed in code review and expires on its own.

```yaml
# .trivyignore.yaml
vulnerabilities:
  - id: CVE-2024-23342
    statement: "No fix exists; used for verification only."
    expired_at: 2026-12-31
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d88-q1", "type": "mcq",
    "prompt": "A SAST rule flags 200 findings per build and 190 are false positives. What is the likely outcome and the right response?",
    "options": [
      {"id": "a", "text": "Developers start ignoring all findings; narrow the rule with better patterns and tests against good and bad examples"},
      {"id": "b", "text": "Nothing, more findings are always better"},
      {"id": "c", "text": "Disable the scanner for the whole repository"},
      {"id": "d", "text": "Raise every severity to CRITICAL"}
    ],
    "correct": "a",
    "explanation": "Noise destroys trust. A precise rule that people act on is worth more than a broad one they learn to skip." },
  { "id": "d88-q2", "type": "mcq",
    "prompt": "Why should an accepted vulnerability in an ignore file have an expiry date?",
    "options": [
      {"id": "a", "text": "So the decision is reviewed again when a fix or a better option may exist, instead of being forgotten"},
      {"id": "b", "text": "Because the scanner crashes on files without dates"},
      {"id": "c", "text": "Vulnerabilities disappear after 90 days"},
      {"id": "d", "text": "To make the file longer"}
    ],
    "correct": "a",
    "explanation": "Risk acceptance is a temporary decision. The expiry makes the scanner fail again on that day and forces a conscious renewal." }
] }
```
