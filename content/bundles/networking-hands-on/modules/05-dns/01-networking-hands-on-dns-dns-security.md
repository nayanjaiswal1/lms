---
kind: lesson
stable_key: networking-hands-on/dns/dns-security
course: networking-hands-on
section: dns
section_title: 'Chapter 5: DNS'
section_position: 5
title: DNS for Attackers and Defenders
position: 1
estimated_minutes: 25
source:
  - 'MITRE ATT&CK T1071.004 Application Layer Protocol: DNS'
  - 'MITRE ATT&CK T1590.002 Gather Victim Network Information: DNS'
  - RFC 4033 DNS Security Introduction and Requirements
---

## Recon: what DNS gives away

- **Subdomains** reveal the attack surface: `vpn.`, `jenkins.`, `staging.`.
  Certificate transparency logs (crt.sh) list every subdomain that ever got
  a TLS certificate.
- **TXT/SPF** reveals the providers the company uses (Google Workspace,
  SendGrid).
- **Zone transfer (AXFR):** a request meant for secondary DNS servers that
  copies the whole zone. If the server allows it to anyone, you get every
  record, including internal names and private IPs. Test it only inside an
  authorised scope:

```bash
dig @ns1.target.example target.example AXFR
```

Defence: allow AXFR only from the secondary servers' IPs (or with TSIG keys),
and don't publish internal hostnames in public zones (split-horizon DNS).

```knowledge-check
{
 "questions": [
  {
   "id": "nho-dns-axfr-q1",
   "type": "mcq",
   "prompt": "A zone transfer from a company's public name server returns jenkins and db-backup with 10.x addresses. What are the two problems?",
   "options": [
    {
     "id": "a",
     "text": "DNS uses UDP"
    },
    {
     "id": "b",
     "text": "The TTL is too long"
    },
    {
     "id": "c",
     "text": "Nothing, private IPs are unreachable"
    },
    {
     "id": "d",
     "text": "AXFR is open to anyone, and internal hosts are listed in the public zone"
    }
   ],
   "correct": "d",
   "explanation": "The leak maps internal targets; fix both the AXFR permission and split internal names out."
  }
 ]
}
```

## Attacks through DNS

- **Spoofing / cache poisoning:** forged answers inserted into a resolver's
  cache send users to an attacker's IP. **DNSSEC** signs records so resolvers
  can reject forgeries.
- **Tunnelling / exfiltration:** malware encodes data in subdomains
  (`aGVsbG8.x.evil.example`) because DNS is allowed out of almost every
  network. Detection: long random labels, huge query volume to one domain,
  many TXT queries.
- **Subdomain takeover:** a CNAME points to a deleted cloud resource
  (`shop.herokuapp.com`); an attacker claims that name and serves content on
  your subdomain. Defence: remove dangling records.
- **Privacy:** classic DNS is plaintext; DoH/DoT encrypt it (which also hides
  it from corporate monitoring - a real trade-off for defenders).

```knowledge-check
{
 "questions": [
  {
   "id": "nho-dns-tunnel-q1",
   "type": "mcq",
   "prompt": "Which pattern in DNS logs most suggests data exfiltration?",
   "options": [
    {
     "id": "a",
     "text": "A single MX lookup"
    },
    {
     "id": "b",
     "text": "Queries with a short TTL"
    },
    {
     "id": "c",
     "text": "Thousands of queries with long random-looking subdomains of one rarely seen domain"
    },
    {
     "id": "d",
     "text": "Many A queries for google.com"
    }
   ],
   "correct": "c",
   "explanation": "Encoded data makes long high-entropy labels, concentrated on an attacker-controlled domain."
  }
 ]
}
```
