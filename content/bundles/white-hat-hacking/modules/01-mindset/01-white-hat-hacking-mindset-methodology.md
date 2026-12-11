---
kind: lesson
stable_key: white-hat-hacking/mindset/methodology
course: white-hat-hacking
section: mindset
section_title: 'Chapter 1: The White Hat Mindset, Law and Method'
section_position: 1
title: The Pentest Methodology and Kill Chain
position: 1
estimated_minutes: 15
source:
  - PTES Penetration Testing Execution Standard
  - OWASP Web Security Testing Guide v4.2
  - Lockheed Martin Cyber Kill Chain
  - MITRE ATT&CK
---

## Phases of a penetration test

Professionals follow a method so nothing is missed and every step is
defensible. The Penetration Testing Execution Standard (PTES) phases:

1. **Pre-engagement:** scope, rules, authorisation (previous lesson).
2. **Reconnaissance / intelligence gathering:** passive (OSINT, DNS, public
   code, job posts) then active (scanning).
3. **Threat modelling:** which assets matter, who would attack them, how.
4. **Vulnerability analysis:** map services and versions to known weaknesses;
   test the application logic.
5. **Exploitation:** prove the vulnerability is real, carefully.
6. **Post-exploitation:** what can an attacker reach from here? Privilege
   escalation, lateral movement, data access - within scope.
7. **Reporting:** the actual product you sell (chapter 9).

Beginners rush to step 5. Experienced testers spend most of their time in 2
and 4, because good recon finds the bugs.

```knowledge-check
{ "questions": [
  { "id": "whh-meth-phases-q1", "type": "mcq",
    "prompt": "Which phase produces the deliverable a client actually pays for?",
    "options": [{"id":"a","text":"Exploitation"},{"id":"b","text":"Reconnaissance"},{"id":"c","text":"Reporting"},{"id":"d","text":"Post-exploitation"}],
    "correct": "c",
    "explanation": "A pentest without a clear report is worthless to the client. The report is the product; everything else produces its evidence." }
] }
```

## Kinds of test

- **Black box:** you get only a name or IP, like an outside attacker.
- **Grey box:** you get a normal user account or some documentation. Most
  common, because it is the best value for limited time.
- **White box:** full source code and architecture access. Finds the most.

Also by target: external network, internal network, web application, mobile,
cloud configuration, Active Directory, wireless, physical, social
engineering. And by goal: a **pentest** finds as many weaknesses as possible;
a **red team** exercise pursues one objective stealthily to test detection
and response (the blue team, Part 3 of this track).

```knowledge-check
{ "questions": [
  { "id": "whh-meth-kinds-q1", "type": "mcq",
    "prompt": "A bank wants to know whether its SOC would notice a real attacker trying to reach the SWIFT servers. What do they need?",
    "options": [{"id":"a","text":"A black box web app pentest"},{"id":"b","text":"A red team engagement"},{"id":"c","text":"A vulnerability scan"},{"id":"d","text":"A code review"}],
    "correct": "b",
    "explanation": "Testing detection and response against a goal-driven, stealthy attacker is exactly what red teaming is for." }
] }
```

## Kill chain and MITRE ATT&CK

Defenders describe attacks with shared models; you should speak the same
language in your reports.

The **Cyber Kill Chain**: reconnaissance, weaponisation, delivery,
exploitation, installation, command and control, actions on objectives.

**MITRE ATT&CK** is the detailed version used everywhere today: tactics (the
*why*: Initial Access, Execution, Persistence, Privilege Escalation, Defense
Evasion, Credential Access, Discovery, Lateral Movement, Collection,
Exfiltration, Impact) and hundreds of techniques with IDs, like **T1190
Exploit Public-Facing Application** or **T1110 Brute Force**. Tagging your
findings with ATT&CK IDs lets the blue team build detections from your
report.

```knowledge-check
{ "questions": [
  { "id": "whh-meth-attack-q1", "type": "mcq",
    "prompt": "In MITRE ATT&CK, 'Credential Access' and 'Lateral Movement' are examples of what?",
    "options": [{"id":"a","text":"Techniques"},{"id":"b","text":"Tactics - the attacker's goal at that step"},{"id":"c","text":"CVE identifiers"},{"id":"d","text":"Malware families"}],
    "correct": "b",
    "explanation": "Tactics are the why (the goal); techniques like T1110 Brute Force are the how." }
] }
```
