---
kind: lesson
stable_key: white-hat-hacking/recon/scanning-with-nmap
course: white-hat-hacking
section: recon
section_title: 'Chapter 2: Reconnaissance and Scanning'
section_position: 2
title: Active Scanning with nmap
position: 1
estimated_minutes: 25
source:
  - nmap(1) manual page
  - Nmap Network Scanning, Gordon Lyon (nmap.org/book)
---

## Host discovery and port states

Active scanning sends packets to the target: only ever inside scope.

```bash
nmap -sn 10.10.0.0/24            # which hosts are up (ping sweep, no port scan)
nmap 10.10.0.7                   # top 1000 TCP ports
nmap -p- 10.10.0.7               # all 65535 TCP ports
nmap -p 22,80,443 10.10.0.7      # specific ports
```

nmap reports each port as:

- **open:** something accepted the connection. This is attack surface.
- **closed:** the host answered with a TCP RST: reachable, nothing listening.
- **filtered:** no answer at all: a firewall dropped the probe.

```knowledge-check
{ "questions": [
  { "id": "whh-nmap-states-q1", "type": "mcq",
    "prompt": "nmap shows port 3306 as 'filtered'. What does that mean?",
    "options": [{"id":"a","text":"MySQL is running and accepting connections"},{"id":"b","text":"The host replied with RST, nothing listens"},{"id":"c","text":"No reply came back - something (usually a firewall) dropped the probe"},{"id":"d","text":"The port is open but needs a password"}],
    "correct": "c",
    "explanation": "Filtered means silence. Closed means an explicit RST. Open means a service answered." }
] }
```

## Scan types

| Flag | Name | How | Needs root |
|------|------|-----|------------|
| `-sS` | SYN (half-open) | sends SYN, reads SYN-ACK, sends RST, never completes | yes |
| `-sT` | Connect | full TCP handshake through the OS | no |
| `-sU` | UDP | sends UDP probes; slow, many results "open\|filtered" | yes |
| `-sV` | Version detection | talks to each open port and matches responses | no |
| `-O` | OS detection | TTL, window size, options fingerprint | yes |
| `-sC` | Default scripts | NSE scripts: banners, titles, anon FTP, etc. | no |
| `-A` | Aggressive | `-sV -sC -O` plus traceroute | yes |

A typical first pass on a real engagement:

```bash
sudo nmap -sS -p- --min-rate 2000 -oA full 10.10.0.7     # every port, fast
sudo nmap -sV -sC -p 22,80,6379 -oA detail 10.10.0.7     # deep look at what is open
sudo nmap -sU --top-ports 50 10.10.0.7                    # don't forget UDP (DNS, SNMP, TFTP)
```

`-oA` saves normal, XML and grepable output: always keep scan output as
evidence. In this course's sandbox you have no root, so you use `-sT`.

```knowledge-check
{ "questions": [
  { "id": "whh-nmap-types-q1", "type": "mcq",
    "prompt": "You are on a Linux box without root and must scan for open TCP ports. Which scan works?",
    "options": [{"id":"a","text":"-sS"},{"id":"b","text":"-sT"},{"id":"c","text":"-sU"},{"id":"d","text":"-O"}],
    "correct": "b",
    "explanation": "-sT uses the normal connect() call, which any user may make. SYN, UDP and OS scans need raw sockets, i.e. root." }
] }
```

## Speed, noise and the Nmap Scripting Engine

Timing templates `-T0` (paranoid) to `-T5` (insane) trade speed for stealth
and reliability; `-T4` is the common choice on internal networks. A full,
fast scan is loud: IDS products flag it instantly. Red teamers slow down;
pentesters usually don't need to.

The **Nmap Scripting Engine (NSE)** has 600+ scripts:

```bash
nmap --script http-enum,http-title -p 80 10.10.0.7
nmap --script smb-enum-shares,smb-os-discovery -p 445 10.10.0.20
nmap --script vuln -p 80,443 10.10.0.7           # known-vulnerability checks
ls /usr/share/nmap/scripts | grep ftp
```

```knowledge-check
{ "questions": [
  { "id": "whh-nmap-nse-q1", "type": "mcq",
    "prompt": "Why save scans with -oA during an engagement?",
    "options": [{"id":"a","text":"It makes the scan faster"},{"id":"b","text":"It is evidence for the report and lets you re-parse results with tools later"},{"id":"c","text":"It hides the scan from IDS"},{"id":"d","text":"It is required for -sV"}],
    "correct": "b",
    "explanation": "Saved output proves what you saw and when, and the XML feeds other tools. Scans you did not save might as well not have happened." }
] }
```
