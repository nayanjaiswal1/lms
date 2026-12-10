---
kind: lesson
stable_key: networking-hands-on/routing-firewalls/routing-and-nat
course: networking-hands-on
section: routing-firewalls
section_title: 'Chapter 7: Routing, NAT and Firewalls'
section_position: 7
title: Routing, Traceroute and NAT
estimated_minutes: 25
source:
  - RFC 1812 Requirements for IP Version 4 Routers
  - RFC 3022 Traditional IP Network Address Translator
  - RFC 4271 BGP-4
---

## How a host picks a route

Every host and router has a **routing table**. For each packet it picks the
route with the **longest matching prefix**; the `default` route (0.0.0.0/0)
matches everything and is used last.

```bash
ip route                  # the table
ip route get 10.50.7.9    # which route this destination would use
```

Each router decrements the IP **TTL**; at 0 the packet is dropped and an
ICMP "time exceeded" is sent back. `traceroute` (`tracert` on Windows)
abuses that to list every hop. Between organisations, routes are exchanged
with **BGP**; a bad or malicious BGP announcement (**route hijack**) can
divert a whole country's traffic.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-rt-lpm-q1",
   "type": "mcq",
   "prompt": "A host has routes 10.0.0.0/8 via A, 10.20.0.0/16 via B and default via C. Where does traffic to 10.20.5.5 go?",
   "options": [
    {
     "id": "a",
     "text": "It is load-balanced across all three"
    },
    {
     "id": "b",
     "text": "Via B - the longest matching prefix"
    },
    {
     "id": "c",
     "text": "Via A - it was listed first"
    },
    {
     "id": "d",
     "text": "Via C - the default"
    }
   ],
   "correct": "b",
   "explanation": "/16 is more specific than /8; default is used only when nothing else matches."
  }
 ]
}
```

## NAT and port forwarding

Source NAT (masquerade) rewrites inside `192.168.1.23:51515` to the public
`198.51.100.7:40001` and stores that mapping in a connection table; replies
are rewritten back. **Destination NAT / port forwarding** does the reverse
for inbound connections.

Security notes:

- NAT hides internal addresses but is **not** a firewall policy: a single
  port forward or UPnP-opened port exposes an internal host.
- Logs at a server show only the public IP; investigating which internal
  device it was needs the router's NAT logs and timestamps.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-rt-nat-q1",
   "type": "mcq",
   "prompt": "A web server's log shows an attack from 198.51.100.7, a company's NAT address. How do you find the internal machine?",
   "options": [
    {
     "id": "a",
     "text": "Reverse DNS on 198.51.100.7"
    },
    {
     "id": "b",
     "text": "It's impossible"
    },
    {
     "id": "c",
     "text": "Ping 198.51.100.7"
    },
    {
     "id": "d",
     "text": "Match the time and source port against the company router's NAT translation logs"
    }
   ],
   "correct": "d",
   "explanation": "Many devices share the public IP; only the NAT table maps a time+port back to one inside host."
  }
 ]
}
```
