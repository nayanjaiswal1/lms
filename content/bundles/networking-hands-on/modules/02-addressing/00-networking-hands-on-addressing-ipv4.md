---
kind: lesson
stable_key: networking-hands-on/addressing/ipv4
course: networking-hands-on
section: addressing
section_title: 'Chapter 2: IP Addressing and Subnetting'
section_position: 2
title: IPv4 Addresses, Private Ranges and NAT
estimated_minutes: 20
source:
  - RFC 791 Internet Protocol
  - RFC 1918 Address Allocation for Private Internets
  - RFC 6598 Shared Address Space
  - RFC 5737 IPv4 Address Blocks Reserved for Documentation
---

## An IPv4 address is 32 bits

`192.168.1.23` is four **octets** (8 bits each) written in decimal:

```
192      .168      .1        .23
11000000 .10101000 .00000001 .00010111
```

That gives about 4.3 billion addresses, far fewer than devices on the
internet, which is why private ranges and NAT exist.

Every address has two parts: the **network** part (which network) and the
**host** part (which device on it). The **prefix length** (`/24`) or
**subnet mask** (`255.255.255.0`) says where the split is.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-ipv4-bits-q1",
   "type": "mcq",
   "prompt": "In 192.168.1.23/24, which part identifies the network?",
   "options": [
    {
     "id": "a",
     "text": "192"
    },
    {
     "id": "b",
     "text": "1.23"
    },
    {
     "id": "c",
     "text": "192.168.1"
    },
    {
     "id": "d",
     "text": "23"
    }
   ],
   "correct": "c",
   "explanation": "A /24 means the first 24 bits (three octets) are the network; the last octet is the host."
  }
 ]
}
```

## Special ranges you must recognise

| Range | Purpose |
|-------|---------|
| `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` | **private** (RFC 1918): never routed on the internet |
| `127.0.0.0/8` | loopback: this machine |
| `169.254.0.0/16` | link-local: no DHCP answer (and the cloud metadata service at 169.254.169.254) |
| `100.64.0.0/10` | carrier-grade NAT (ISPs, Tailscale) |
| `0.0.0.0` | "any address" when binding a server; "unknown" as a source |
| `255.255.255.255` | broadcast on the local network |
| `192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24` | documentation examples |
| `224.0.0.0/4` | multicast |

Security relevance: a server bound to `0.0.0.0` listens on every interface,
including public ones; bound to `127.0.0.1` it is only reachable locally.
Many breaches are a database bound to `0.0.0.0` with a cloud firewall left
open.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-ipv4-ranges-q1",
   "type": "mcq",
   "prompt": "Which address is a private (RFC 1918) address?",
   "options": [
    {
     "id": "a",
     "text": "8.8.8.8"
    },
    {
     "id": "b",
     "text": "172.20.5.9"
    },
    {
     "id": "c",
     "text": "172.32.5.9"
    },
    {
     "id": "d",
     "text": "100.64.1.1"
    }
   ],
   "correct": "b",
   "explanation": "172.16.0.0/12 covers 172.16.0.0 to 172.31.255.255. 172.32 is outside it; 100.64/10 is carrier-grade NAT, not RFC 1918."
  }
 ]
}
```

## NAT in one paragraph

Your home router has one public IP. Devices behind it have private ones.
**NAT** (network address translation) rewrites the source address (and port)
of outgoing packets to the public IP and remembers the mapping so replies go
back to the right device. Side effect: devices behind NAT can't be reached
from outside unless you **port-forward**. NAT is not a firewall, but it
hides internal addressing; chapter 7 goes deeper.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-ipv4-nat-q1",
   "type": "mcq",
   "prompt": "A web server inside a home network at 192.168.1.50 must be reachable from the internet. What is needed on the router?",
   "options": [
    {
     "id": "a",
     "text": "Changing the subnet mask to /32"
    },
    {
     "id": "b",
     "text": "A port forward from the public IP's port to 192.168.1.50"
    },
    {
     "id": "c",
     "text": "Nothing, private addresses are routable"
    },
    {
     "id": "d",
     "text": "A DNS record for 192.168.1.50 is enough"
    }
   ],
   "correct": "b",
   "explanation": "Inbound connections reach only the router's public IP; a port forward maps them to the internal host."
  }
 ]
}
```
