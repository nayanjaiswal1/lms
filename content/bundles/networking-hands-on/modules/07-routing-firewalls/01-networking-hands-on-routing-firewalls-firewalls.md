---
kind: lesson
stable_key: networking-hands-on/routing-firewalls/firewalls
course: networking-hands-on
section: routing-firewalls
section_title: 'Chapter 7: Routing, NAT and Firewalls'
section_position: 7
title: Firewalls, Segmentation and Rule Audits
position: 1
estimated_minutes: 25
source:
  - NIST SP 800-41 Rev. 1 Guidelines on Firewalls and Firewall Policy
  - netfilter iptables / nftables documentation
  - CIS Controls v8 Control 12 Network Infrastructure Management
---

## Stateful packet filters

A firewall evaluates rules **top to bottom; first match wins**, then the
chain's **default policy** applies. Stateful firewalls track connections, so
one rule `ESTABLISHED,RELATED -j ACCEPT` lets every reply in, and you only
write rules for *new* connections.

```
*filter
:INPUT DROP                                         # default deny
-A INPUT -i lo -j ACCEPT
-A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
-A INPUT -p tcp --dport 443 -j ACCEPT               # public web
-A INPUT -p tcp --dport 22 -s 10.0.0.0/24 -j ACCEPT # SSH from admin net only
```

The same idea appears as cloud **security groups**, Kubernetes
**NetworkPolicies**, and nftables on modern Linux.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-fw-order-q1",
   "type": "mcq",
   "prompt": "Rules: 1) -p tcp --dport 22 -j DROP  2) -p tcp --dport 22 -s 10.0.0.5 -j ACCEPT. Can 10.0.0.5 SSH in?",
   "options": [
    {
     "id": "a",
     "text": "Yes - the more specific rule wins"
    },
    {
     "id": "b",
     "text": "Yes - ACCEPT always beats DROP"
    },
    {
     "id": "c",
     "text": "Only over IPv6"
    },
    {
     "id": "d",
     "text": "No - rule 1 matches first and drops it"
    }
   ],
   "correct": "d",
   "explanation": "Firewall rules are first match, not most specific. Put exceptions before the general rule."
  }
 ]
}
```

## Auditing a ruleset

What to look for:

1. **Default policy ACCEPT** on inbound chains.
2. Management and data ports (22, 3389, 3306, 5432, 6379, 9200, 27017) open
   with **no source restriction**.
3. Rules shadowed by an earlier, broader rule (dead or misleading rules).
4. `any any` rules "temporarily" added during an incident.
5. No egress filtering: a compromised server can reach the whole internet
   (reverse shells, exfiltration).

**Segmentation:** put web, app, database and admin networks in separate
zones and allow only the flows that are needed (web -> app -> db). Then a
compromised web server can't scan the whole company. That's the core of
**zero trust**: never trust a connection just because it is "inside".

```knowledge-check
{
 "questions": [
  {
   "id": "nho-fw-audit-q1",
   "type": "mcq",
   "prompt": "Which rule is the worst finding in a server firewall audit?",
   "options": [
    {
     "id": "a",
     "text": "-A INPUT -p tcp --dport 6379 -j ACCEPT (Redis, no source restriction)"
    },
    {
     "id": "b",
     "text": "-A INPUT -i lo -j ACCEPT"
    },
    {
     "id": "c",
     "text": "-A INPUT -p tcp --dport 443 -j ACCEPT on a public web server"
    },
    {
     "id": "d",
     "text": "-A INPUT -m conntrack --ctstate ESTABLISHED -j ACCEPT"
    }
   ],
   "correct": "a",
   "explanation": "Unauthenticated data stores open to the world are routinely mass-exploited."
  }
 ]
}
```
