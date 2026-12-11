---
kind: lesson
stable_key: white-hat-hacking/server-side/ssrf
course: white-hat-hacking
section: server-side
section_title: 'Chapter 5: Server-Side Attacks'
section_position: 5
title: Server-Side Request Forgery (SSRF)
position: 2
estimated_minutes: 20
source:
  - OWASP Top 10 2021 A10 SSRF
  - OWASP SSRF Prevention Cheat Sheet
  - AWS EC2 Instance Metadata Service v2 documentation
  - CWE-918
---

## Making the server fetch for you

Features like "import from URL", webhooks, link previews and PDF generators
make the **server** send HTTP requests. If you control the URL, the request
comes from inside the server's network, where it can reach things you can't:

- `http://127.0.0.1:8080/admin`: admin panels bound to localhost.
- `http://10.0.0.5:9200/`: internal databases and services.
- `http://169.254.169.254/latest/meta-data/iam/security-credentials/<role>`:
  the **cloud metadata service**, which hands out the machine's temporary
  cloud credentials. This is how the 2019 Capital One breach exposed 100
  million records.

SSRF entered the OWASP Top 10 in 2021 as its own category (A10).

```knowledge-check
{ "questions": [
  { "id": "whh-ssrf-what-q1", "type": "mcq",
    "prompt": "Why is 169.254.169.254 the first SSRF target on a cloud VM?",
    "options": [{"id":"a","text":"It is the default gateway"},{"id":"b","text":"It is the instance metadata service, which can return the VM's IAM credentials"},{"id":"c","text":"It is a public DNS server"},{"id":"d","text":"It always runs SSH"}],
    "correct": "b",
    "explanation": "Metadata credentials let the attacker call the cloud API as the server's role, often reaching storage buckets and databases." }
] }
```

## Bypasses and defences

Filters that block the string `127.0.0.1` are bypassed with: `localhost`,
`127.1`, `0`, `[::1]`, decimal `2130706433`, DNS names that resolve to
internal IPs, **redirects** (an allowed external URL that 302s to an internal
one), and DNS rebinding (the name resolves to a public IP at check time and
to an internal one at fetch time).

Defences that work together:

- **Allowlist** destination hosts where the feature allows it (webhooks to
  known partners).
- Resolve the hostname, **check the resolved IP** against private, loopback
  and link-local ranges, then connect to that exact IP; don't follow
  redirects blindly.
- **Network egress controls:** the fetcher service can't reach internal
  ranges at all.
- **IMDSv2** on AWS (session token required via a PUT, hop limit 1), or
  equivalent protections on GCP/Azure (`Metadata-Flavor` header).

```knowledge-check
{ "questions": [
  { "id": "whh-ssrf-fix-q1", "type": "mcq",
    "prompt": "An app blocks URLs containing '127.0.0.1' and 'localhost'. Which still reaches the local admin panel?",
    "options": [{"id":"a","text":"http://127.1:8080/admin"},{"id":"b","text":"https://example.com/"},{"id":"c","text":"ftp://example.com"},{"id":"d","text":"None of them"}],
    "correct": "a",
    "explanation": "127.1 is shorthand for 127.0.0.1. String blocklists fail; check the resolved IP instead." }
] }
```
