---
kind: lesson
stable_key: networking-hands-on/routing-firewalls/lesson
course: networking-hands-on
section: routing-firewalls
section_title: 'Chapter 7: Routing, NAT and Firewalls'
section_position: 7
title: 'Lab: Trace Routes, Decode NAT, Fix a Firewall'
position: 2
estimated_minutes: 30
source:
  - ip-route(8)
  - iptables-save(8)
---

## The scenario

An app server at ShopX is "reachable from places it shouldn't be". You have
its routing table, its firewall rules and a capture taken on both sides of
the office NAT router.

```bash
cd ~/work
cat routes.txt rules.v4
tshark -r nat.pcap
```

## Task 1: routing

[[lab-task:1]]

## Task 2: NAT

[[lab-task:2]]

## Task 3: audit

[[lab-task:3]]

## Task 4: default deny

[[lab-task:4]]

## Task 5: least privilege

[[lab-task:5]]

On a real server you would load the file with `iptables-restore < rules.v4`
from a console session, so a mistake can't lock you out of SSH.
