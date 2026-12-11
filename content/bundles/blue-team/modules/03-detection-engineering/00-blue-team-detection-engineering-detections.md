---
kind: lesson
stable_key: blue-team/detection-engineering/detections
course: blue-team
section: detection-engineering
section_title: 'Chapter 3: Detection Engineering'
section_position: 3
title: From Attack to Detection
estimated_minutes: 25
source:
  - SigmaHQ Sigma specification
  - MITRE ATT&CK T1059.001 PowerShell
  - Palantir Alerting and Detection Strategy Framework
---

## Detection as code

A detection is a query plus context: what it looks for, why it matters,
known false positives, and what the analyst should do. Treat detections like
software: version control, tests with known-bad and known-good samples, peer
review.

**Sigma** is the open, vendor-neutral format:

```yaml
title: Encoded PowerShell command line
logsource:
  product: windows
  category: process_creation
detection:
  selection:
    Image|endswith: '\powershell.exe'
    CommandLine|contains: [' -enc ', ' -encodedcommand ']
  condition: selection
level: high
tags: [attack.t1059.001]
```

`sigma convert -t splunk rule.yml` turns it into SPL; other backends output
KQL (Sentinel), Lucene (Elastic) and more.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-det-sigma-q1",
   "type": "mcq",
   "prompt": "What is the main benefit of writing detections in Sigma?",
   "options": [
    {
     "id": "a",
     "text": "It blocks attacks"
    },
    {
     "id": "b",
     "text": "It replaces logging"
    },
    {
     "id": "c",
     "text": "One rule can be converted to many SIEM query languages"
    },
    {
     "id": "d",
     "text": "It runs faster than SPL"
    }
   ],
   "correct": "c",
   "explanation": "Sigma is to detections what YAML schemas are to config: portable."
  }
 ]
}
```

## Precision, recall and tuning

- **Recall:** does it catch the variants? Attackers abbreviate parameters
  (`-e`, `-ec`), change case, add extra spaces or use other interpreters.
  Test them all.
- **Precision:** of the alerts it raises, how many are real? A rule that
  fires 300 times a day on the patch tool gets ignored, and then the real
  alert is missed (**alert fatigue**).
- **Tune narrowly:** exclude the specific known-good parent, path or signed
  binary, never "all of SYSTEM", or you've built the attacker a hiding
  place.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-det-tune-q1",
   "type": "mcq",
   "prompt": "An encoded-PowerShell rule fires constantly from the SCCM agent. Which tuning is safest?",
   "options": [
    {
     "id": "a",
     "text": "Exclude events whose parent is the SCCM agent's CcmExec.exe"
    },
    {
     "id": "b",
     "text": "Exclude all events from SYSTEM"
    },
    {
     "id": "c",
     "text": "Disable the rule"
    },
    {
     "id": "d",
     "text": "Only alert on weekdays"
    }
   ],
   "correct": "a",
   "explanation": "Narrow exclusions keep coverage for attackers using other parents."
  }
 ]
}
```
