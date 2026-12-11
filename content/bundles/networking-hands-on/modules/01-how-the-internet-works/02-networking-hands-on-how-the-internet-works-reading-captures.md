---
kind: lesson
stable_key: networking-hands-on/how-the-internet-works/reading-captures
course: networking-hands-on
section: how-the-internet-works
section_title: 'Chapter 1: How Data Crosses the Internet'
section_position: 1
title: Reading Packet Captures with tcpdump and tshark
position: 2
estimated_minutes: 20
source:
  - tcpdump(8), pcap-filter(7), tshark(1), wireshark-filter(4) manual pages
---

## Captures are evidence

A **pcap** file is a recording of packets. Incident responders ask for one
first, pentesters capture traffic to find credentials sent in clear text, and
network engineers use them to settle "is it the network or the app?" arguments.

Two families of tools read them:

- **tcpdump:** small, on every Linux server. Uses **capture filters** (BPF).
- **Wireshark / tshark:** deep protocol decoders. tshark is Wireshark without
  the GUI, ideal in a terminal. Uses **display filters**.

Capturing live traffic needs root or special capabilities. In this course's
labs you get captures already recorded, which is also how real investigations
work: someone captures, you analyse.

```bash
tcpdump -r capture.pcap -n              # read a file, no DNS lookups
tcpdump -r capture.pcap -n 'tcp port 80'
tshark  -r capture.pcap                 # one summary line per packet
tshark  -r capture.pcap -V -c 1         # every field of the first packet
```

Always use `-n` with tcpdump during an investigation: reverse DNS lookups are
slow and can tip off an attacker who watches their DNS server.

```knowledge-check
{ "questions": [
  { "id": "nho-capt-tools-q1", "type": "mcq",
    "prompt": "Why add -n when reading a capture with tcpdump during an incident?",
    "options": [{"id":"a","text":"It decrypts TLS"},{"id":"b","text":"It stops reverse DNS lookups, which are slow and can alert an attacker who controls that DNS"},{"id":"c","text":"It shows packet numbers"},{"id":"d","text":"It is required to read files"}],
    "correct": "b",
    "explanation": "Without -n, tcpdump resolves every IP to a name, sending DNS queries for attacker IPs to servers the attacker may watch." }
] }
```

## Two filter languages

**Capture filters (BPF)**, used by tcpdump and `tshark -f`, decide what is
recorded. They are simple and fast:

```
host 203.0.113.80
net 192.168.1.0/24
tcp port 443
udp and port 53
tcp[tcpflags] & tcp-syn != 0
```

**Display filters**, used by Wireshark and `tshark -Y`, decide what is shown
from a file. They know every protocol field:

```
ip.addr == 203.0.113.80
tcp.flags.syn == 1 && tcp.flags.ack == 0
http.request.method == "POST"
dns.qry.name contains "example"
tls.handshake.extensions_server_name
```

Mixing them up is the most common beginner error: `tcp port 80` is BPF,
`tcp.port == 80` is a display filter.

```knowledge-check
{ "questions": [
  { "id": "nho-capt-filters-q1", "type": "mcq",
    "prompt": "Which is a valid tshark display filter (-Y) for packets to or from port 443?",
    "options": [{"id":"a","text":"tcp port 443"},{"id":"b","text":"port 443"},{"id":"c","text":"tcp.port == 443"},{"id":"d","text":"dst port 443"}],
    "correct": "c",
    "explanation": "Display filters use protocol.field syntax. The other three are BPF capture-filter syntax." }
] }
```

## Pulling out fields

The real power of tshark in scripts is `-T fields`: print chosen fields, one
packet per line, ready for `sort`, `uniq` and `awk`.

```bash
# who talked to whom
tshark -r capture.pcap -T fields -e ip.src -e ip.dst | sort | uniq -c

# every hostname looked up in DNS
tshark -r capture.pcap -Y dns.flags.response==0 -T fields -e dns.qry.name

# every HTTP request
tshark -r capture.pcap -Y http.request -T fields -e http.host -e http.request.uri

# the protocol stack of each packet
tshark -r capture.pcap -T fields -e frame.number -e frame.protocols

# conversation statistics
tshark -r capture.pcap -q -z conv,tcp
```

This is what an analyst does at 3 a.m.: turn 50,000 packets into a ten-line
answer.

```knowledge-check
{ "questions": [
  { "id": "nho-capt-fields-q1", "type": "mcq",
    "prompt": "You want a list of every distinct destination IP in a capture, with counts. Which pipeline fits?",
    "options": [{"id":"a","text":"tshark -r c.pcap -V | grep dst"},{"id":"b","text":"tshark -r c.pcap -T fields -e ip.dst | sort | uniq -c"},{"id":"c","text":"tcpdump -r c.pcap -c 1"},{"id":"d","text":"tshark -r c.pcap -z dst"}],
    "correct": "b",
    "explanation": "-T fields -e ip.dst prints one destination per packet; sort | uniq -c counts each distinct value." }
] }
```
