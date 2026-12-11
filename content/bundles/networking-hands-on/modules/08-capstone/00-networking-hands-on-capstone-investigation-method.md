---
kind: lesson
stable_key: networking-hands-on/capstone/investigation-method
course: networking-hands-on
section: capstone
section_title: 'Chapter 8: Capstone - Investigate a Network Incident'
section_position: 8
title: A Method for Network Investigations
estimated_minutes: 20
source:
  - NIST SP 800-61 Rev. 3 Incident Response Recommendations
  - SANS Network Forensics (FOR572) public resources
---

## Start wide, then narrow

Opening a capture with thousands of packets and scrolling never works. Use
statistics first:

```bash
capinfos incident.pcap                                 # duration, packet count
tshark -r incident.pcap -q -z conv,ip                  # who talked to whom, how much
tshark -r incident.pcap -q -z io,phs                   # protocol hierarchy
tshark -r incident.pcap -T fields -e dns.qry.name -Y dns | sort | uniq -c | sort -n
```

Then ask:

1. Who talks to **many ports or many hosts**? (scanning, lateral movement)
2. What **clear-text** protocols are present? (FTP, Telnet, HTTP, SMTP
   without TLS: credentials and data visible)
3. Which **rare destinations** appear? (C2, exfiltration)
4. What is unusual for **this host's role**? A database should not make DNS
   TXT queries to a new domain.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-cap-method-q1",
   "type": "mcq",
   "prompt": "What is the best first step with an unknown 50,000-packet capture?",
   "options": [
    {
     "id": "a",
     "text": "Follow the first TCP stream"
    },
    {
     "id": "b",
     "text": "Run conversation and protocol statistics to find the outliers"
    },
    {
     "id": "c",
     "text": "Read every packet in order"
    },
    {
     "id": "d",
     "text": "Delete DNS traffic"
    }
   ],
   "correct": "b",
   "explanation": "Statistics show who, what and how much; then you drill into the anomalies."
  }
 ]
}
```

## From findings to a timeline

Write each finding with **time, source, destination, evidence and meaning**,
then order them. A typical story: an internal host scans the database
(recon), credentials cross the network in clear text (credential access),
and data leaves over DNS (exfiltration). Map each step to MITRE ATT&CK
(T1046 Network Service Discovery, T1040 Network Sniffing,
T1048 Exfiltration Over Alternative Protocol). That shared vocabulary is what
SOC teams and reports use.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-cap-attack-q1",
   "type": "mcq",
   "prompt": "Which ATT&CK technique describes data leaving through DNS queries?",
   "options": [
    {
     "id": "a",
     "text": "T1110 Brute Force"
    },
    {
     "id": "b",
     "text": "T1566 Phishing"
    },
    {
     "id": "c",
     "text": "T1048 Exfiltration Over Alternative Protocol"
    },
    {
     "id": "d",
     "text": "T1046 Network Service Discovery"
    }
   ],
   "correct": "c",
   "explanation": "Exfiltration through DNS, ICMP or other non-primary protocols is T1048."
  }
 ]
}
```
