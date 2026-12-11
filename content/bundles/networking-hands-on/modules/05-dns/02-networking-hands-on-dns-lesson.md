---
kind: lesson
stable_key: networking-hands-on/dns/lesson
course: networking-hands-on
section: dns
section_title: 'Chapter 5: DNS'
section_position: 5
title: 'Lab: Interrogate a DNS Server'
position: 2
estimated_minutes: 30
source:
  - dig(1)
---

## The scenario

You are authorised to assess ShopX's public DNS. Their name server for
`shopx.test` is running on `127.0.0.1:5353` in your sandbox. Every `dig`
needs `@127.0.0.1 -p 5353`.

```bash
cd ~/work
dig @127.0.0.1 -p 5353 shopx.test
```

## Task 1: A record

[[lab-task:1]]

## Task 2: MX

[[lab-task:2]]

## Task 3: SPF

[[lab-task:3]]

## Task 4: zone transfer

[[lab-task:4]]

## Task 5: the leak

[[lab-task:5]]

In your report: "Restrict AXFR to secondary servers and move internal
records to an internal-only zone."
