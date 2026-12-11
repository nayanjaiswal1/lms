---
kind: lesson
stable_key: networking-hands-on/link-layer/lesson
course: networking-hands-on
section: link-layer
section_title: 'Chapter 3: Ethernet, ARP and VLANs'
section_position: 3
title: 'Lab: Catch an ARP Spoofer'
position: 2
estimated_minutes: 30
source:
  - tshark(1)
  - RFC 826
---

## The scenario

Users on ShopX's office LAN report "the internet is slow and sometimes the
bank site shows a certificate warning". The network team captured traffic on
a switch port into `~/work/lan.pcap`.

```bash
cd ~/work
tshark -r lan.pcap
```

## Task 1: ARP requests

[[lab-task:1]]

## Task 2: the real gateway

[[lab-task:2]]

## Task 3: the spoofer

[[lab-task:3]]

## Task 4: VLAN tags

[[lab-task:4]]

## Task 5: the fix

[[lab-task:5]]

## Why the certificate warning?

The attacker could intercept HTTPS but not fake a trusted certificate, so the
browser warned. TLS is what makes a LAN man-in-the-middle visible. Users who
click through that warning are what makes it dangerous.
