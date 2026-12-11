---
kind: lesson
stable_key: white-hat-hacking/reporting/cvss-and-reports
course: white-hat-hacking
section: reporting
section_title: 'Chapter 9: Reporting and Your Career'
section_position: 9
title: CVSS and Writing Reports That Get Fixed
estimated_minutes: 20
source:
  - FIRST CVSS v3.1 Specification Document
  - FIRST CVSS v4.0 Specification
  - PTES Reporting guidelines
  - SANS - Writing a Penetration Testing Report
---

## CVSS: scoring severity consistently

The **Common Vulnerability Scoring System** turns facts about a bug into a
0-10 score. The v3.1 base metrics:

| Metric | Values | Question |
|--------|--------|----------|
| AV Attack Vector | N network, A adjacent, L local, P physical | from where? |
| AC Attack Complexity | L low, H high | need special conditions? |
| PR Privileges Required | N none, L low, H high | need an account? |
| UI User Interaction | N none, R required | must a victim click? |
| S Scope | U unchanged, C changed | does impact cross a security boundary? (XSS: server bug, browser impact) |
| C / I / A | H, L, N | confidentiality, integrity, availability impact |

Ratings: 0.1-3.9 **Low**, 4.0-6.9 **Medium**, 7.0-8.9 **High**,
9.0-10.0 **Critical**. Calculate with FIRST's official calculator
(first.org/cvss/calculator/3.1). CVSS v4.0 (2023) refines this, and many
programs now accept both; v3.1 is still what most reports and NVD use.

Common examples:

- Unauthenticated SQLi with full DB access:
  `AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H` = **9.8**
- IDOR reading other users' data:
  `AV:N/AC:L/PR:L/UI:N/S:U/C:H/I:N/A:N` = **6.5**
- Stored XSS: `AV:N/AC:L/PR:L/UI:R/S:C/C:L/I:L/A:N` = **5.4**

```knowledge-check
{ "questions": [
  { "id": "whh-cvss-metric-q1", "type": "mcq",
    "prompt": "A bug can only be exploited by someone already logged in as a normal user. Which metric captures that?",
    "options": [{"id":"a","text":"PR:L"},{"id":"b","text":"UI:R"},{"id":"c","text":"AV:L"},{"id":"d","text":"AC:H"}],
    "correct": "a",
    "explanation": "Privileges Required: Low = an ordinary account. UI is about a victim acting; AV:L means local access to the machine." }
] }
```

## Anatomy of a good report

1. **Executive summary** (one page, no jargon): overall risk, the 2-3 most
   important problems in business terms, and the headline recommendation.
2. **Scope and method:** what was tested, when, from where, with what
   access, and what was out of scope.
3. **Findings**, most severe first. Each one has:
   - Title (what and where): "SQL injection in /login allows authentication bypass"
   - Severity with CVSS vector
   - Description: what the weakness is
   - **Evidence / steps to reproduce:** exact requests, screenshots,
     enough for an engineer to reproduce in minutes
   - **Impact:** what an attacker gains, in this client's context
   - **Remediation:** a specific fix, plus references (OWASP cheat sheet)
4. **Appendices:** tools, raw scan output, test accounts used.

Rules: **redact** secrets and personal data in evidence; state facts, not
blame; never invent impact you didn't demonstrate.

```knowledge-check
{ "questions": [
  { "id": "whh-report-parts-q1", "type": "mcq",
    "prompt": "Who is the executive summary written for?",
    "options": [{"id":"a","text":"The developers who will fix the bugs"},{"id":"b","text":"Decision makers who need the business risk and priorities without technical detail"},{"id":"c","text":"Other pentesters"},{"id":"d","text":"The auditors only"}],
    "correct": "b",
    "explanation": "Engineers read the findings section; the summary lets leadership decide on budget and priority." }
] }
```

## Bug bounty reports

Bug bounty triagers read hundreds of reports. Make yours the easy one:
clear title, one vulnerability per report, numbered reproduction steps,
a concrete impact statement, and a minimal proof (your own test accounts,
not other users' data). Duplicates and "no impact" reports are the most
common rejections: check the program's out-of-scope list (self-XSS, missing
headers without impact, rate limiting on non-sensitive forms) before you
submit.

```knowledge-check
{ "questions": [
  { "id": "whh-report-bounty-q1", "type": "mcq",
    "prompt": "Which bug bounty report is most likely to be accepted quickly?",
    "options": [{"id":"a","text":"'Your site is hackable, pay me and I will tell you'"},{"id":"b","text":"One IDOR with numbered steps using two of your own test accounts and a clear impact statement"},{"id":"c","text":"A list of 30 missing security headers"},{"id":"d","text":"An automated scanner's full PDF output"}],
    "correct": "b",
    "explanation": "Reproducible, impactful, in scope and ethical. The first is extortion; the others are usually informational or out of scope." }
] }
```
