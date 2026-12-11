---
kind: lesson
stable_key: white-hat-hacking/reporting/career
course: white-hat-hacking
section: reporting
section_title: 'Chapter 9: Reporting and Your Career'
section_position: 9
title: Certifications, Practice and Getting Hired
position: 1
estimated_minutes: 15
source:
  - CompTIA Security+ SY0-701 exam objectives
  - Offensive Security OSCP+ exam guide
  - INE eJPT certification
  - Hack The Box CPTS
  - OWASP Web Security Testing Guide
---

## A realistic path

| Stage | Practice | Certification |
|-------|----------|---------------|
| Foundations | Networking for Security (Part 1), Linux, Python | CompTIA Security+ |
| Junior pentester | PortSwigger Web Security Academy (free), TryHackMe Jr Penetration Tester, HTB Starting Point and easy boxes | eJPT or HTB CPTS |
| Professional | HTB / Proving Grounds medium boxes, Active Directory labs, write-ups | OSCP+ (the job-market gold standard) |
| Specialise | Web (OSWE, BSCP), cloud (AWS/Azure security), AD/red team (CRTP, CRTO), mobile, AI security (Part 4) | |

In India, entry roles are titled *Security Analyst*, *VAPT Engineer*,
*Application Security Engineer* and *SOC Analyst L1*. CERT-In empanelled
auditors and the big consulting firms hire VAPT engineers in volume; product
companies hire AppSec engineers, which suits developers moving into security.

```knowledge-check
{ "questions": [
  { "id": "whh-career-path-q1", "type": "mcq",
    "prompt": "You are a developer who wants the fastest credible move into security. Which path fits best?",
    "options": [{"id":"a","text":"Skip fundamentals and buy an expensive red team course"},{"id":"b","text":"PortSwigger Academy plus a web/AppSec focus, publishing write-ups and secure-code fixes, then a practical cert"},{"id":"c","text":"Only collect multiple-choice certificates"},{"id":"d","text":"Start hunting bugs on sites without bounty programs"}],
    "correct": "b",
    "explanation": "AppSec builds on what developers already know; hands-on proof beats certificate lists, and testing without permission is illegal." }
] }
```

## Build proof, not just certificates

- **Write-ups:** for every retired HTB/THM box or lab you solve, a short
  blog post: recon, the bug, the fix. Hiring managers read these.
- **GitHub:** small tools (a scanner script, a CVSS helper), and secure-code
  fixes to open source projects.
- **Bug bounty:** even one valid, well-written report is a strong signal.
- **CTFs:** team events (CTFtime.org) train speed and breadth.

Interview staples: OWASP Top 10 explained with fixes, TCP handshake and
scan types, how you'd test a login page, SQLi/XSS/CSRF/SSRF/IDOR differences,
CVSS scoring of an example, a walkthrough of one box you solved, and how you
handle scope and data you shouldn't have seen.

```knowledge-check
{ "questions": [
  { "id": "whh-career-proof-q1", "type": "mcq",
    "prompt": "An interviewer asks how you would test a login page. Which answer shows professional maturity?",
    "options": [{"id":"a","text":"Run sqlmap and hydra at full speed"},{"id":"b","text":"Confirm scope and lockout rules first, then check injection, enumeration, brute-force protection, session handling, MFA and password reset logic, and report with evidence"},{"id":"c","text":"Try admin/admin"},{"id":"d","text":"Only check whether it uses HTTPS"}],
    "correct": "b",
    "explanation": "Scope and safety first, then a structured checklist, then evidence-based reporting." }
] }
```
