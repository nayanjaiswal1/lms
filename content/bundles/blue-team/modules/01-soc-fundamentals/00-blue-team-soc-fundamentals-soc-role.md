---
kind: lesson
stable_key: blue-team/soc-fundamentals/soc-role
course: blue-team
section: soc-fundamentals
section_title: 'Chapter 1: SOC Fundamentals and Alert Triage'
section_position: 1
title: What a SOC Does
estimated_minutes: 20
source:
  - MITRE ATT&CK Enterprise Matrix
  - NIST Cybersecurity Framework 2.0
  - Lockheed Martin Cyber Kill Chain
---

## The security operations centre

A SOC watches an organisation's systems around the clock and responds to
threats. The work is tiered:

- **Tier 1 / L1 analyst:** triages alerts: true or false positive, enough
  context, escalate or close. Most entry-level jobs are here.
- **Tier 2 / incident responder:** investigates confirmed incidents, scopes
  them, contains them.
- **Tier 3 / threat hunter, detection engineer:** hunts for what alerts
  miss and writes new detections.

Tools: a **SIEM** (Splunk, Microsoft Sentinel, Elastic, Wazuh) collects logs
and raises alerts; **EDR** (Defender, CrowdStrike) watches endpoints;
**SOAR** automates response steps.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-soc-tier-q1",
   "type": "mcq",
   "prompt": "Who usually decides first whether an alert is a true or false positive?",
   "options": [
    {
     "id": "a",
     "text": "The attacker"
    },
    {
     "id": "b",
     "text": "The firewall vendor"
    },
    {
     "id": "c",
     "text": "The tier 1 SOC analyst"
    },
    {
     "id": "d",
     "text": "The CEO"
    }
   ],
   "correct": "c",
   "explanation": "Triage is the core L1 task."
  }
 ]
}
```

## Frameworks analysts use every day

- **CIA triad:** confidentiality, integrity, availability: which one does
  this alert threaten?
- **Cyber kill chain:** recon, weaponise, deliver, exploit, install, command
  and control, actions on objectives. The earlier you break it, the cheaper.
- **MITRE ATT&CK:** a matrix of real attacker **tactics** (why: initial
  access, execution, persistence, privilege escalation, credential access,
  lateral movement, exfiltration...) and **techniques** (how: T1110 Brute
  Force, T1059.001 PowerShell). Alerts, detections and reports reference
  technique IDs.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-soc-attack-q1",
   "type": "mcq",
   "prompt": "In ATT&CK, what is 'Credential Access'?",
   "options": [
    {
     "id": "a",
     "text": "A SIEM product"
    },
    {
     "id": "b",
     "text": "A tactic - the attacker's goal at that stage"
    },
    {
     "id": "c",
     "text": "A technique ID"
    },
    {
     "id": "d",
     "text": "A malware family"
    }
   ],
   "correct": "b",
   "explanation": "Tactics are the why; techniques like T1110 are the how."
  }
 ]
}
```
