---
kind: lesson
stable_key: networking-hands-on/dns/how-dns-works
course: networking-hands-on
section: dns
section_title: 'Chapter 5: DNS'
section_position: 5
title: How DNS Resolution Works
estimated_minutes: 25
source:
  - RFC 1034 Domain Names - Concepts and Facilities
  - RFC 1035 Domain Names - Implementation and Specification
  - RFC 8484 DNS Queries over HTTPS
---

## From name to address

When you open `shop.example`, your machine asks a **recursive resolver**
(your ISP's, 1.1.1.1, 8.8.8.8 or the company's). If the resolver has no cached
answer, it walks the hierarchy:

1. a **root** server: "ask the `.example` servers";
2. the **TLD** server: "ask `ns1.shop.example`";
3. the **authoritative** server: "shop.example is 203.0.113.80".

The resolver caches the answer for the record's **TTL** (seconds) and returns
it. Queries normally use UDP port 53; large answers and zone transfers use
TCP 53.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-dns-res-q1",
   "type": "mcq",
   "prompt": "Which server holds the real, official answer for shop.example?",
   "options": [
    {
     "id": "a",
     "text": "The authoritative name server for shop.example"
    },
    {
     "id": "b",
     "text": "The root server"
    },
    {
     "id": "c",
     "text": "Your laptop's hosts file"
    },
    {
     "id": "d",
     "text": "The recursive resolver"
    }
   ],
   "correct": "a",
   "explanation": "Root and TLD only refer you onward; the recursive resolver only caches what the authoritative server said."
  }
 ]
}
```

## Record types

| Type | Holds |
|------|-------|
| A / AAAA | IPv4 / IPv6 address |
| CNAME | alias to another name |
| MX | mail server, with a preference number (lower wins) |
| TXT | free text: SPF, DKIM, domain verification tokens |
| NS | the authoritative servers for a zone |
| SOA | zone metadata: primary server, admin, serial, timers |
| PTR | reverse lookup: IP to name |

```bash
dig shop.example A +short
dig shop.example MX
dig -x 203.0.113.80          # reverse (PTR)
dig @1.1.1.1 shop.example    # ask a specific server
```

```knowledge-check
{
 "questions": [
  {
   "id": "nho-dns-types-q1",
   "type": "mcq",
   "prompt": "Which record tells other mail servers which hosts may send email for a domain?",
   "options": [
    {
     "id": "a",
     "text": "The SOA record"
    },
    {
     "id": "b",
     "text": "A TXT record containing SPF (v=spf1 ...)"
    },
    {
     "id": "c",
     "text": "The MX record"
    },
    {
     "id": "d",
     "text": "The PTR record"
    }
   ],
   "correct": "b",
   "explanation": "MX says where to deliver mail for the domain; SPF in TXT says who may send it."
  }
 ]
}
```
