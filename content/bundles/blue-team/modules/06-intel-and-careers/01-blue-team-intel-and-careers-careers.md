---
kind: lesson
stable_key: blue-team/intel-and-careers/careers
course: blue-team
section: intel-and-careers
section_title: 'Chapter 6: Threat Intelligence, Hardening and SOC Careers'
section_position: 6
title: Getting a SOC Job
position: 1
estimated_minutes: 15
source:
  - NICE Workforce Framework for Cybersecurity
  - CompTIA Security+ and CySA+ exam objectives
---

## The entry path

- **L1 SOC analyst** is the most common first role. Interviews test: TCP/IP
  basics (see the Networking course), common attacks, log reading, ATT&CK,
  and how you'd triage a given alert out loud.
- Useful certifications (pick one or two): **CompTIA Security+** (baseline),
  **CySA+**, **Blue Team Level 1 (BTL1)**, **Splunk Core Certified User**,
  **Microsoft SC-200** for Sentinel/Defender shops.
- Practice platforms: **TryHackMe SOC Level 1** path, **LetsDefend**,
  **Blue Team Labs Online**, **CyberDefenders**, Splunk **Boss of the SOC**
  datasets.

## A portfolio that stands out

1. A home lab: Wazuh or Elastic plus a Windows VM with Sysmon, a Linux VM.
2. Attack your own lab (with the White Hat Hacking course), then write the
   detection and the incident report for each attack.
3. Publish Sigma rules with test data on GitHub.
4. Write up two or three investigations from CyberDefenders as blog posts.

Show that you can explain *why* something is malicious, not just that a tool
said so.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-car-q1",
   "type": "mcq",
   "prompt": "In a SOC interview you're given an alert. What do interviewers most want to hear?",
   "options": [
    {
     "id": "a",
     "text": "The name of every SIEM"
    },
    {
     "id": "b",
     "text": "Memorised port numbers only"
    },
    {
     "id": "c",
     "text": "That you would escalate everything"
    },
    {
     "id": "d",
     "text": "Your reasoning: context you'd gather, how you'd decide true or false positive, and next steps"
    }
   ],
   "correct": "d",
   "explanation": "Triage thinking is the job."
  }
 ]
}
```
