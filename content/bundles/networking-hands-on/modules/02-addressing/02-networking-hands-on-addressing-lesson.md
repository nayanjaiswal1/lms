---
kind: lesson
stable_key: networking-hands-on/addressing/lesson
course: networking-hands-on
section: addressing
section_title: 'Chapter 2: IP Addressing and Subnetting'
section_position: 2
title: 'Lab: Subnet Like a Network Engineer'
position: 2
estimated_minutes: 25
source:
  - Python ipaddress module documentation
---

## The scenario

ShopX's office network uses `10.20.37.128/26` for its servers, and a new
branch needs `192.168.50.0/24` split into four equal subnets. Work each answer
by hand first, then check it with Python's `ipaddress` module.

```bash
cd ~/work
cat hosts.txt
python3 -c "import ipaddress as i; print(i.ip_network('10.20.37.0/24').netmask)"
```

## Task 1: network address

[[lab-task:1]]

## Task 2: broadcast address

[[lab-task:2]]

## Task 3: usable hosts

[[lab-task:3]]

## Task 4: membership

[[lab-task:4]]

## Task 5: splitting

[[lab-task:5]]
