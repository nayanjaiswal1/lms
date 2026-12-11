---
kind: lesson
stable_key: networking-hands-on/how-the-internet-works/encapsulation
course: networking-hands-on
section: how-the-internet-works
section_title: 'Chapter 1: How Data Crosses the Internet'
section_position: 1
title: Encapsulation, Headers and MTU
position: 1
estimated_minutes: 15
source:
  - RFC 791 Internet Protocol
  - RFC 894 IP datagrams over Ethernet
  - RFC 1191 Path MTU Discovery
---

## Encapsulation: envelopes inside envelopes

Each layer adds its own **header** in front of what the layer above gave it.
Think of a letter inside an envelope, inside a courier bag, inside a truck.

```
+----------+---------+---------+----------------------+-----+
| Ethernet | IP      | TCP     | HTTP data            | FCS |
| 14 bytes | 20 bytes| 20 bytes| "GET /menu HTTP/1.1" | 4 B |
+----------+---------+---------+----------------------+-----+
  layer 2    layer 3   layer 4       layer 7          layer 2 trailer
```

- **Ethernet header:** destination MAC, source MAC, EtherType (0x0800 means
  "IPv4 inside", 0x86DD means IPv6, 0x0806 means ARP).
- **IP header:** version, TTL, protocol (6 = TCP, 17 = UDP, 1 = ICMP), source
  and destination IP.
- **TCP header:** source port, destination port, sequence and acknowledgement
  numbers, flags (SYN, ACK, FIN, RST, PSH).

Each header has a field that says what comes next: EtherType says "IP",
the IP protocol field says "TCP", the TCP port says "probably HTTP". That chain
is how Wireshark and tshark decode a packet, and how an IDS knows where to look.

```knowledge-check
{ "questions": [
  { "id": "nho-encap-headers-q1", "type": "mcq",
    "prompt": "Inside an IPv4 header, which field tells the receiver whether the payload is TCP, UDP or ICMP?",
    "options": [{"id":"a","text":"TTL"},{"id":"b","text":"Protocol"},{"id":"c","text":"EtherType"},{"id":"d","text":"Destination port"}],
    "correct": "b",
    "explanation": "The IP protocol field (6 TCP, 17 UDP, 1 ICMP) names the next header. EtherType does the same job one layer down, inside the Ethernet header." }
] }
```

## TTL: how packets die, and how traceroute works

The IP header carries a **TTL** (time to live). Every router subtracts 1. At 0
the router drops the packet and sends back an ICMP "time exceeded" message.
This stops packets looping forever.

Two security uses:

- **traceroute** sends packets with TTL 1, 2, 3... and collects the "time
  exceeded" replies, mapping every router on the path.
- **OS fingerprinting:** Linux starts at TTL 64, Windows at 128, many network
  devices at 255. A reply arriving with TTL 52 probably came from a Linux box
  12 hops away. Tools like nmap use this as one clue.

```knowledge-check
{ "questions": [
  { "id": "nho-encap-ttl-q1", "type": "mcq",
    "prompt": "A reply from a server arrives with TTL 116. What is the best guess?",
    "options": [{"id":"a","text":"A Linux host 52 hops away"},{"id":"b","text":"A Windows host about 12 hops away"},{"id":"c","text":"A router 139 hops away"},{"id":"d","text":"TTL says nothing about the sender"}],
    "correct": "b",
    "explanation": "Windows starts at 128; 128 - 116 = 12 hops. Linux starting at 64 could never arrive with 116." }
] }
```

## MTU and fragmentation

The **MTU** (maximum transmission unit) is the largest IP packet a link
carries. Ethernet's is 1500 bytes. Take away 20 bytes of IP and 20 of TCP and
you get the classic **MSS** (maximum segment size) of 1460 bytes of data per
TCP segment.

If a packet is bigger than a link's MTU, IPv4 can **fragment** it into pieces
that are reassembled at the destination. Fragmentation has a long security
history:

- **Evasion:** splitting an attack string across fragments so a naive IDS
  never sees it whole.
- **Teardrop / overlapping fragments:** malformed offsets that crashed old
  kernels.

Modern stacks avoid fragmentation with **Path MTU Discovery**: they set the
"don't fragment" bit and lower their packet size when a router returns ICMP
"fragmentation needed". Blocking *all* ICMP at a firewall breaks this, and you
get connections that open fine but hang on large transfers. That is why
"block all ICMP" is bad advice.

```knowledge-check
{ "questions": [
  { "id": "nho-encap-mtu-q1", "type": "mcq",
    "prompt": "After a firewall change, SSH logins work but copying large files over the VPN hangs. What should you suspect first?",
    "options": [{"id":"a","text":"DNS is broken"},{"id":"b","text":"ICMP 'fragmentation needed' is being blocked, breaking Path MTU Discovery"},{"id":"c","text":"The TCP handshake is failing"},{"id":"d","text":"The server's disk is full"}],
    "correct": "b",
    "explanation": "Small packets fit, large ones exceed the tunnel's smaller MTU. Without the ICMP signal the sender never shrinks its packets, so they are silently dropped." }
] }
```
