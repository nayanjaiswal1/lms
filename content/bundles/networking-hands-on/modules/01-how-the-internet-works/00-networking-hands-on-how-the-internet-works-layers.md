---
kind: lesson
stable_key: networking-hands-on/how-the-internet-works/layers
course: networking-hands-on
section: how-the-internet-works
section_title: 'Chapter 1: How Data Crosses the Internet'
section_position: 1
title: The Layer Models (OSI and TCP/IP)
estimated_minutes: 15
source:
  - RFC 1122 Requirements for Internet Hosts - Communication Layers
  - ISO/IEC 7498-1 OSI Basic Reference Model
---

## Why security people care about layers

Every attack and every defence lives at a layer. ARP spoofing is a layer 2
attack. IP spoofing is layer 3. A SYN flood is layer 4. SQL injection is layer 7.
A firewall that only understands layers 3 and 4 cannot see a SQL injection
inside an HTTPS request. When someone says "that's an L7 problem", they are
telling you which tools can and cannot help.

So the layer model is not exam trivia. It is the map you use to ask:
*where is this traffic, who can see it, and who can change it?*

## The OSI model: seven layers

The OSI model splits networking into seven jobs. Each layer only talks to the
layer directly above and below it.

| # | Layer | Job | Examples | Unit |
|---|-------|-----|----------|------|
| 7 | Application | What the program means | HTTP, DNS, SSH, SMTP | message |
| 6 | Presentation | Encoding, encryption | TLS (roughly), UTF-8, JPEG | |
| 5 | Session | Keeping a conversation open | RPC sessions, TLS sessions | |
| 4 | Transport | Process-to-process delivery, ports | TCP, UDP | segment / datagram |
| 3 | Network | Host-to-host across networks | IP, ICMP | packet |
| 2 | Data link | Hop-to-hop on one local network | Ethernet, Wi-Fi, ARP | frame |
| 1 | Physical | Bits on a wire or radio | cables, fibre, radio | bits |

A memory hook, top to bottom: **A**ll **P**eople **S**eem **T**o **N**eed
**D**ata **P**rocessing.

```knowledge-check
{ "questions": [
  { "id": "nho-layers-osi-q1", "type": "mcq",
    "prompt": "An attacker poisons a switch's view of which MAC address owns an IP (ARP spoofing). Which OSI layer is attacked?",
    "options": [{"id":"a","text":"Layer 2, data link"},{"id":"b","text":"Layer 3, network"},{"id":"c","text":"Layer 4, transport"},{"id":"d","text":"Layer 7, application"}],
    "correct": "a",
    "explanation": "ARP maps IP addresses to MAC addresses on the local link. MACs and frames are layer 2." }
] }
```

## The TCP/IP model: what the internet actually runs

Real stacks follow the simpler four-layer TCP/IP model. OSI layers 5-7 collapse
into "application", and 1-2 into "link".

| TCP/IP layer | OSI layers | Lives in |
|--------------|-----------|----------|
| Application | 5, 6, 7 | your program (browser, curl, nginx) |
| Transport | 4 | the operating system kernel |
| Internet | 3 | the kernel |
| Link | 1, 2 | network card driver and hardware |

That last column matters for security. Anything in the kernel (TCP, IP) is
shared by every program on the machine. Anything in the application is per
program. A bug in the kernel's TCP stack affects everyone; a bug in one web
app affects that app.

People still say "layer 7" and "layer 4" using OSI numbers, even when they
mean TCP/IP. Learn both vocabularies.

```knowledge-check
{ "questions": [
  { "id": "nho-layers-tcpip-q1", "type": "mcq",
    "prompt": "In the TCP/IP model, which layer is handled by the operating system kernel rather than the application?",
    "options": [{"id":"a","text":"Application"},{"id":"b","text":"Transport"},{"id":"c","text":"Presentation"},{"id":"d","text":"Session"}],
    "correct": "b",
    "explanation": "TCP and UDP live in the kernel. Presentation and session are OSI-only layers folded into the application." }
] }
```

## Following one request down and up the stack

You type `curl http://shop.example/menu`. What happens:

1. **Application:** curl builds the text `GET /menu HTTP/1.1 ...`.
2. **Transport:** the kernel wraps it in a TCP segment: source port 51544,
   destination port 80, sequence numbers.
3. **Internet:** it wraps that in an IP packet: source 192.168.1.23,
   destination 203.0.113.80.
4. **Link:** the network card wraps it in an Ethernet frame: source MAC of the
   laptop, destination MAC of the **router** (not of the server).
5. The bits leave the card.

Every router on the way strips the Ethernet frame, looks at the IP header,
decides where to send it next, and wraps it in a *new* frame for the next hop.
The server finally unwraps all the way up to layer 7 and nginx reads the
`GET` line.

You will see exactly this in the chapter lab, in a real capture file.

```knowledge-check
{ "questions": [
  { "id": "nho-layers-path-q1", "type": "mcq",
    "prompt": "Your laptop sends a packet to a web server three routers away. Which header keeps the same destination value the whole way?",
    "options": [{"id":"a","text":"The Ethernet destination MAC"},{"id":"b","text":"The IP destination address"},{"id":"c","text":"Both stay the same"},{"id":"d","text":"Neither stays the same"}],
    "correct": "b",
    "explanation": "The IP destination is end to end. The Ethernet frame is rebuilt at every hop with new MACs. (NAT can rewrite IPs, which you meet in chapter 7.)" }
] }
```
