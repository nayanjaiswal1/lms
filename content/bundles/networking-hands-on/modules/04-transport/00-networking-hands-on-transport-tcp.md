---
kind: lesson
stable_key: networking-hands-on/transport/tcp
course: networking-hands-on
section: transport
section_title: 'Chapter 4: TCP, UDP and Ports'
section_position: 4
title: 'TCP: Handshakes, Flags and States'
estimated_minutes: 25
source:
  - RFC 9293 Transmission Control Protocol
  - RFC 4987 TCP SYN Flooding Attacks and Common Mitigations
---

## Ports: which program gets the data

IP gets a packet to a host; a **port** (0-65535) gets it to a program.
A connection is identified by the **5-tuple**: protocol, source IP, source
port, destination IP, destination port.

- 0-1023 **well-known** (22 SSH, 25 SMTP, 53 DNS, 80 HTTP, 443 HTTPS,
  445 SMB, 3389 RDP); binding them needs root on Linux.
- 1024-49151 registered (3306 MySQL, 5432 PostgreSQL, 6379 Redis, 8080).
- 49152-65535 ephemeral: picked by the OS for the client side.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-tcp-ports-q1",
   "type": "mcq",
   "prompt": "When your browser connects to https://shop.example, which port is usually random?",
   "options": [
    {
     "id": "a",
     "text": "Neither, TCP has no ports"
    },
    {
     "id": "b",
     "text": "The source port on your machine"
    },
    {
     "id": "c",
     "text": "The destination port 443"
    },
    {
     "id": "d",
     "text": "Both are always 443"
    }
   ],
   "correct": "b",
   "explanation": "The client uses an ephemeral source port; the server listens on the well-known destination port."
  }
 ]
}
```

## The three-way handshake and flags

TCP is reliable and ordered. Before data flows:

```
client -> server  SYN        seq=1000          "I want to talk, my numbers start at 1000"
server -> client  SYN, ACK   seq=5000 ack=1001 "OK, mine start at 5000, I got yours"
client -> server  ACK        ack=5001          "got yours"
```

Flags you will read in every capture:

| Flag | Meaning |
|------|---------|
| SYN | start a connection |
| ACK | acknowledges data up to a number |
| PSH | deliver this data to the application now |
| FIN | I'm done sending (graceful close) |
| RST | abort: no such connection / nobody listening here |

How a port scanner reads the answers:

- SYN -> **SYN-ACK**: port **open**.
- SYN -> **RST**: port **closed** (host reachable, nothing listening).
- SYN -> **nothing** (the OS retransmits the SYN after 1s, 2s, 4s...):
  **filtered** by a firewall.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-tcp-flags-q1",
   "type": "mcq",
   "prompt": "You send SYN to port 3389 and receive RST/ACK. What do you conclude?",
   "options": [
    {
     "id": "a",
     "text": "RDP is open"
    },
    {
     "id": "b",
     "text": "A firewall silently dropped the packet"
    },
    {
     "id": "c",
     "text": "The host is down"
    },
    {
     "id": "d",
     "text": "The host is up but nothing listens on 3389"
    }
   ],
   "correct": "d",
   "explanation": "An RST is an explicit 'no listener here'. A firewall drop produces silence."
  }
 ]
}
```

## States, SYN floods and resets

`ss -tan` shows socket states: `LISTEN`, `SYN-SENT`, `SYN-RECV`,
`ESTABLISHED`, `FIN-WAIT`, `TIME-WAIT`, `CLOSE-WAIT`.

- **SYN flood:** attackers send many SYNs (often from spoofed IPs) and never
  finish the handshake, filling the server's half-open queue (`SYN-RECV`).
  Defence: **SYN cookies** (`net.ipv4.tcp_syncookies=1`), rate limiting,
  upstream DDoS protection.
- **RST injection:** an on-path attacker (or a censor) forges an RST to kill
  a connection; it needs to guess the sequence number window.
- Lots of `CLOSE-WAIT` means *your* app isn't closing sockets: a bug, not an
  attack.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-tcp-syn-q1",
   "type": "mcq",
   "prompt": "ss shows thousands of connections in SYN-RECV from random IPs and legitimate users can't connect. What is happening?",
   "options": [
    {
     "id": "a",
     "text": "The app is leaking file handles (CLOSE-WAIT)"
    },
    {
     "id": "b",
     "text": "DNS is down"
    },
    {
     "id": "c",
     "text": "A SYN flood is filling the half-open connection queue"
    },
    {
     "id": "d",
     "text": "Normal traffic"
    }
   ],
   "correct": "c",
   "explanation": "Handshakes that never complete pile up in SYN-RECV; SYN cookies are the standard kernel defence."
  }
 ]
}
```
