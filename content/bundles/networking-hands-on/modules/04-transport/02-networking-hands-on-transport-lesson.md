---
kind: lesson
stable_key: networking-hands-on/transport/lesson
course: networking-hands-on
section: transport
section_title: 'Chapter 4: TCP, UDP and Ports'
section_position: 4
title: 'Lab: Read a Port Scan and Open a Port'
position: 2
estimated_minutes: 30
source:
  - tshark(1), ss(8), nc(1)
---

## The scenario

Someone probed a ShopX database server, `10.0.5.80`, and the network team
saved the packets in `~/work/probe.pcap`. Work out what the prober learned,
then open a port of your own and see it from the host's point of view.

```bash
cd ~/work
tshark -r probe.pcap
```

## Task 1: open

[[lab-task:1]]

## Task 2: closed

[[lab-task:2]]

## Task 3: filtered

[[lab-task:3]]

## Task 4: retransmissions

[[lab-task:4]]

## Task 5: be the server

[[lab-task:5]]

```bash
ss -tln
nc -vz 127.0.0.1 9090
```

What this does: lists listening sockets (your 9090 is there) and connects to
it the way a scanner would.
