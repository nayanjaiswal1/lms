---
kind: lesson
id_key: interview-prep-45/note-linux-security-and-backend-roadmap
course: interview-prep-45
section: backend-systems
section_title: "Caching, Queues & Distributed Systems"
section_position: 10
section_group: "Backend"
title: "Notes: Linux, Security Operations and the Backend Roadmap"
position: 40
estimated_minutes: 15
source:
    - sql-system-design-linux.md
---

Backend interviews close with "where do you run it and how do you secure it". This note collects the Linux and security-operations vocabulary that screening rounds expect, and the backend learning roadmap that ties the databases, caching and queue lessons together.

## Linux basics for backend engineers

- **Popular distributions:** Debian, Red Hat, CentOS, Ubuntu.
- **Why Linux:** it is open source, which gives more control over the operating system and over network communication, which is why most servers run it.
- **Terminal emulators:** Terminator, eterm, xterm, Konsole, GNOME Terminal. They are front ends to a shell; the commands are the same in all of them.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-linux-q1", "type": "mcq", "prompt": "Which is a Linux distribution rather than a terminal emulator?",
      "options": [
        {"id":"a","text":"Konsole"},
        {"id":"b","text":"xterm"},
        {"id":"c","text":"Debian"},
        {"id":"d","text":"GNOME Terminal"}],
      "correct": "c",
      "explanation": "Debian, Red Hat, CentOS and Ubuntu are distributions; the others are terminal emulators." }
] }
```

## Security Operations Center (SOC) tooling

A SOC is a security-analysis practice; an operating system can be configured as a strong security-analysis platform. Common tools:

- **Wireshark**: packet capture to observe and analyze network traffic.
- **IDS** (Intrusion Detection System): real-time traffic monitoring and inspection.
- **Firewalls**: allow or block traffic by rule.
- **Log manager / SIEM**: central collection and correlation of logs.
- **Ticketing system**: tracks each alert through investigation to resolution.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-soc-q1", "type": "mcq", "prompt": "Which tool inspects network traffic in real time to flag suspicious activity?",
      "options": [
        {"id":"a","text":"IDS"},
        {"id":"b","text":"A ticketing system"},
        {"id":"c","text":"A terminal emulator"},
        {"id":"d","text":"A load balancer"}],
      "correct": "a",
      "explanation": "An intrusion detection system watches traffic live; Wireshark captures packets for analysis, and a SIEM correlates logs." }
] }
```

## Penetration testing

Penetration testing looks for vulnerabilities in a network or computer by actively attacking it, under authorization. Typical techniques are packet generation, port scanning and proof-of-concept exploits. Contrast with an IDS, which passively watches for attacks.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-pentest-q1", "type": "mcq", "prompt": "What distinguishes penetration testing from an IDS?",
      "options": [
        {"id":"a","text":"Pen testing actively attacks to find weaknesses; an IDS passively monitors for attacks"},
        {"id":"b","text":"They are identical"},
        {"id":"c","text":"An IDS performs port scans against the network"},
        {"id":"d","text":"Pen testing only reads logs"}],
      "correct": "a",
      "explanation": "Pen testing is offensive and authorized; an IDS is defensive monitoring." }
] }
```

## The backend roadmap

Request path: frontend, API request, server, database. Learn in this order:

1. HTTP fundamentals, practised with `curl`.
2. REST APIs: CRUD and HTTP methods.
3. A backend framework: Node.js (JavaScript), Django (Python), Spring (Java).
4. Databases: SQL (MySQL, Oracle; PostgreSQL in this course) and NoSQL (MongoDB, Redis, Firebase, Elasticsearch).
5. Git.
6. Linux commands.
7. Servers.
8. Cloud providers: Google Cloud, AWS, Microsoft Azure.

```bash
curl -i https://api.example.com/health        # inspect status line and headers
curl -X POST https://api.example.com/items -H 'Content-Type: application/json' -d '{"name":"x"}'
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-roadmap-q1", "type": "mcq", "prompt": "Which tool is suggested for learning HTTP fundamentals hands-on?",
      "options": [
        {"id":"a","text":"curl"},
        {"id":"b","text":"Wireshark only"},
        {"id":"c","text":"A bitmap index"},
        {"id":"d","text":"Konsole"}],
      "correct": "a",
      "explanation": "curl lets you send raw requests and read status codes and headers directly." }
] }
```

## Key takeaways

- Linux dominates servers because it is open source and gives control over the OS and network.
- SOC stack: Wireshark, IDS, firewall, SIEM, ticketing. Pen testing is authorized active attack.
- Roadmap: HTTP, REST, framework, SQL/NoSQL, Git, Linux, servers, cloud.
