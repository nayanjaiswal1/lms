---
kind: lesson
stable_key: blue-team/intel-and-careers/threat-intel
course: blue-team
section: intel-and-careers
section_title: 'Chapter 6: Threat Intelligence, Hardening and SOC Careers'
section_position: 6
title: Threat Intelligence and Hardening
estimated_minutes: 25
source:
  - David Bianco, The Pyramid of Pain
  - OASIS STIX 2.1 and TAXII 2.1
  - CIS Critical Security Controls v8
  - MITRE D3FEND
---

## Indicators and the Pyramid of Pain

Threat intelligence turns other people's incidents into your detections.
Not all indicators are equal. The **Pyramid of Pain** ranks them by how much
it hurts the attacker when you detect them:

```
          TTPs (behaviour)          <- hardest for attackers to change
        Tools
      Network/host artefacts (user agents, file paths, registry keys)
    Domain names
  IP addresses
Hash values                         <- trivial to change
```

Block hashes and IPs from feeds (cheap and fast), but invest in detecting
**behaviour** (encoded PowerShell from Word, beacon timing, new UID-0
accounts), which keeps working after the attacker changes infrastructure.

Intel is shared as **STIX** objects over **TAXII** feeds, in platforms such as
MISP and OpenCTI. Indian organisations also receive advisories from
**CERT-In** and sector CSIRTs.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-ti-pyramid-q1",
   "type": "mcq",
   "prompt": "Which detection hurts an attacker most according to the Pyramid of Pain?",
   "options": [
    {
     "id": "a",
     "text": "Blocking one domain"
    },
    {
     "id": "b",
     "text": "Detecting their techniques and behaviour"
    },
    {
     "id": "c",
     "text": "Blocking a file hash"
    },
    {
     "id": "d",
     "text": "Blocking one IP address"
    }
   ],
   "correct": "b",
   "explanation": "Behaviour is costly to change; hashes and IPs are trivial to rotate."
  }
 ]
}
```

## Hardening that prevents this course's incidents

| Incident in this course | Hardening |
|-------------------------|-----------|
| SSH password brute force | `PasswordAuthentication no`, keys only, fail2ban, VPN for admin |
| Web shell upload | store uploads outside the web root, disallow execution, validate type |
| Encoded PowerShell from Word | block Office child processes (ASR rules), constrained language mode, macro policy |
| New domain admin | tiered admin model, alert on privileged group changes, MFA |
| C2 beacon and DNS tunnel | egress filtering, force DNS through resolvers, proxy with TLS inspection where lawful |

The **CIS Controls** and **CIS Benchmarks** give prioritised, checkable
hardening lists; **MITRE D3FEND** maps defensive techniques to the ATT&CK
techniques they counter.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-ti-hard-q1",
   "type": "mcq",
   "prompt": "Which single setting would have stopped the deploy account compromise in chapter 2?",
   "options": [
    {
     "id": "a",
     "text": "Longer log retention"
    },
    {
     "id": "b",
     "text": "Disabling SSH password authentication"
    },
    {
     "id": "c",
     "text": "Changing the SSH port"
    },
    {
     "id": "d",
     "text": "Enabling IPv6"
    }
   ],
   "correct": "b",
   "explanation": "Without password auth, guessing passwords gets nothing."
  }
 ]
}
```
