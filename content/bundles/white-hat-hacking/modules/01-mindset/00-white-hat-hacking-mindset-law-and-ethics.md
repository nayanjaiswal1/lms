---
kind: lesson
stable_key: white-hat-hacking/mindset/law-and-ethics
course: white-hat-hacking
section: mindset
section_title: 'Chapter 1: The White Hat Mindset, Law and Method'
section_position: 1
title: 'Hacking Legally: Law, Permission and Scope'
estimated_minutes: 15
source:
  - IT Act 2000 (India) sections 43 and 66
  - Computer Fraud and Abuse Act (USA)
  - UK Computer Misuse Act 1990
  - HackerOne disclosure guidelines
---

## The one rule: written permission

The only difference between a penetration tester and a criminal is
**written authorisation**. Same tools, same techniques, same exploits. Without
permission, scanning or logging into a system you do not own is a crime in
almost every country:

- **India:** IT Act 2000, section 43 (unauthorised access, damage - civil
  penalty) and section 66 (the same done dishonestly or fraudulently - up to
  3 years in prison). Section 66C covers identity theft, 66F cyber terrorism.
- **USA:** Computer Fraud and Abuse Act (CFAA).
- **UK:** Computer Misuse Act 1990.

"I was only testing" and "I didn't change anything" are not defences. Neither
is "the server was open". Curiosity on someone else's system without
permission is unauthorised access.

Legal places to practise: your own lab, intentionally vulnerable machines
(this course, TryHackMe, Hack The Box, PortSwigger Academy, VulnHub) and bug
bounty programs, inside their published scope.

```knowledge-check
{ "questions": [
  { "id": "whh-law-perm-q1", "type": "mcq",
    "prompt": "You notice your college's student portal leaks other students' marks when you change an ID in the URL. What is the white hat move?",
    "options": [{"id":"a","text":"Download everyone's marks to prove impact"},{"id":"b","text":"Stop, write down only what you saw, and report it to the college IT/security team"},{"id":"c","text":"Post it on social media so they fix it fast"},{"id":"d","text":"Run sqlmap on the portal to look for more bugs"}],
    "correct": "b",
    "explanation": "You have no permission to test, so stop at the accidental discovery, collect no extra data, and report privately. Anything more is unauthorised access." }
] }
```

## Scope and rules of engagement

A real engagement starts with paperwork:

- **Statement of work / contract:** who hires you, what you deliver.
- **Scope:** exactly which IP ranges, domains, apps and accounts you may
  touch. Everything else is out of scope, even if it is obviously related.
- **Rules of engagement (RoE):** testing hours, forbidden techniques (often
  denial of service, social engineering, physical access), who to call if you
  break something, how to handle sensitive data you find.
- **Authorisation letter:** signed by someone who actually owns the systems.
  A developer cannot authorise testing of a cloud provider's infrastructure.

Scope traps that get testers in trouble:

- A domain that *looks* related (`shopx.test.evil.com` is evil.com's).
- Third-party services (payment gateways, SaaS, CDNs) used by the target.
- An IP range that contains one explicitly excluded host.
- Pivoting: you compromise an in-scope server and it can reach an
  out-of-scope network. You stop and ask.

```knowledge-check
{ "questions": [
  { "id": "whh-law-scope-q1", "type": "mcq",
    "prompt": "Scope says 10.10.0.0/24 is in scope, but 10.10.0.5 is out of scope. Which host may you scan?",
    "options": [{"id":"a","text":"10.10.0.5"},{"id":"b","text":"10.10.1.20"},{"id":"c","text":"10.10.0.77"},{"id":"d","text":"All three, they are the same company"}],
    "correct": "c",
    "explanation": "10.10.0.77 is inside the /24 and not excluded. 10.10.0.5 is explicitly excluded; 10.10.1.20 is in a different /24." }
] }
```

## Responsible disclosure and bug bounties

When you find a vulnerability:

1. Stop exploiting once you have proof. Do not dump databases to "show
   impact"; one record (ideally your own test account) is enough.
2. Report privately to the owner: their bug bounty program, `security.txt`
   (`/.well-known/security.txt`), or a security contact. In India, CERT-In
   accepts reports too.
3. Give them time to fix (90 days is the common default) before any public
   write-up, and never publish other people's data.

Bug bounty programs (HackerOne, Bugcrowd, Intigriti, and many Indian
companies' own programs) give you a **safe harbour**: test inside their scope
and rules and they promise not to take legal action. Read every program's
policy before you send a single request.

```knowledge-check
{ "questions": [
  { "id": "whh-law-disclose-q1", "type": "mcq",
    "prompt": "Where should you look first for how to report a bug to a company that has no bug bounty page you know of?",
    "options": [{"id":"a","text":"https://company.example/.well-known/security.txt"},{"id":"b","text":"Their Twitter replies"},{"id":"c","text":"A public GitHub issue on their repo"},{"id":"d","text":"The CEO's personal email"}],
    "correct": "a",
    "explanation": "security.txt (RFC 9116) is the standard place a company publishes its security contact and disclosure policy. Public channels expose the bug before it is fixed." }
] }
```
