---
kind: lesson
stable_key: blue-team/threat-hunting/hunting
course: blue-team
section: threat-hunting
section_title: 'Chapter 4: Network Threat Hunting with Zeek'
section_position: 4
title: Threat Hunting on Network Metadata
estimated_minutes: 25
source:
  - 'Zeek documentation: conn.log and dns.log'
  - MITRE ATT&CK T1071 Application Layer Protocol
  - MITRE ATT&CK T1048 Exfiltration Over Alternative Protocol
  - Active Countermeasures, RITA beacon analysis
---

## Hunting vs alerting

Alerts wait for known patterns. **Hunting** starts from a hypothesis ("an
infected host would call home at regular intervals") and searches the data
for it. A successful hunt becomes a new detection.

**Zeek** turns raw traffic into structured logs: one line per connection in
`conn.log` (who, to whom, port, duration, bytes), plus `dns.log`, `http.log`,
`ssl.log` and more. Even with TLS everywhere, this metadata shows behaviour.

```bash
grep -v '^#' conn.log | cut -f3,5 | sort | uniq -c | sort -rn | head    # top talkers
zeek-cut id.orig_h id.resp_h orig_bytes < conn.log                       # with zeek-cut installed
```

```knowledge-check
{
 "questions": [
  {
   "id": "bt-hunt-zeek-q1",
   "type": "mcq",
   "prompt": "Traffic is all TLS-encrypted. What can Zeek conn.log still show a hunter?",
   "options": [
    {
     "id": "a",
     "text": "User passwords"
    },
    {
     "id": "b",
     "text": "Nothing useful"
    },
    {
     "id": "c",
     "text": "Who talked to whom, when, how long and how many bytes"
    },
    {
     "id": "d",
     "text": "The decrypted page content"
    }
   ],
   "correct": "c",
   "explanation": "Metadata reveals beaconing, exfiltration volume and odd destinations."
  }
 ]
}
```

## Three classic hunts

1. **Beaconing (C2):** many connections from one host to one external
   destination with regular gaps and similar sizes. Measure the standard
   deviation of the gaps; humans are irregular, implants are not.
2. **DNS tunnelling:** long, random-looking labels, many unique subdomains
   under one domain, lots of TXT queries.
3. **Exfiltration by volume:** unusually large `orig_bytes` (upload) to an
   external address, especially out of hours or from a server that normally
   only receives.

Always check context before calling it malicious: update services, backup
jobs and monitoring agents beacon too. Allowlist them deliberately.

```knowledge-check
{
 "questions": [
  {
   "id": "bt-hunt-beacon-q1",
   "type": "mcq",
   "prompt": "Which pattern best indicates a C2 beacon?",
   "options": [
    {
     "id": "a",
     "text": "One large download"
    },
    {
     "id": "b",
     "text": "Many connections to many popular sites"
    },
    {
     "id": "c",
     "text": "DNS queries for google.com"
    },
    {
     "id": "d",
     "text": "Connections every ~60s with very low variance and similar byte counts to one external IP"
    }
   ],
   "correct": "d",
   "explanation": "Regular, low-variance, small, repetitive connections are machine-driven."
  }
 ]
}
```
