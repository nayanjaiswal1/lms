---
kind: lesson
stable_key: networking-hands-on/how-the-internet-works/lesson
course: networking-hands-on
section: how-the-internet-works
section_title: 'Chapter 1: How Data Crosses the Internet'
section_position: 1
title: 'Lab: Dissect a Real Web Request'
position: 3
estimated_minutes: 30
source:
  - tshark(1), wireshark-filter(4) manual pages
---

## The scenario

A teammate captured the traffic of one `curl http://shop.example/menu` from a
laptop and left it at `~/work/capture.pcap`. Answer five questions about it.
Each answer goes in a file under `~/work/answers/` and is checked
automatically.

```bash
cd ~/work
tshark -r capture.pcap
```

What this does: prints one line per packet. Read it top to bottom before
touching any task; the story of the request is all there.

## Task 1: count the packets

[[lab-task:1]]

## Task 2: peel the layers

Find the frame that carries the HTTP request and print its protocol stack.
You should see the encapsulation from the earlier lesson, outermost first.

[[lab-task:2]]

## Task 3: who is the server?

The laptop first asked DNS for `shop.example`. The answer tells you the
address it then connected to.

[[lab-task:3]]

## Task 4: the laptop's MAC

MAC addresses live in the Ethernet header, the outermost layer.

[[lab-task:4]]

## Task 5: fingerprint the server

The HTTP response headers say which software answered.

[[lab-task:5]]

## What you just did

You read DNS, the TCP three-way handshake, an HTTP exchange and a TCP close in
twelve frames, and pulled out the exact fields an analyst reports. Every later
chapter zooms in on one of these layers.
