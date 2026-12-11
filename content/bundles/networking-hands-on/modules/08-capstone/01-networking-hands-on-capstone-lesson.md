---
kind: lesson
stable_key: networking-hands-on/capstone/lesson
course: networking-hands-on
section: capstone
section_title: 'Chapter 8: Capstone - Investigate a Network Incident'
section_position: 8
title: 'Lab: Investigate the ShopX Incident'
position: 1
estimated_minutes: 45
source:
  - tshark(1)
  - NIST SP 800-61
---

## The scenario

ShopX's payment processor reported that cards used at ShopX are being abused.
The network team captured traffic on the server network into
`~/work/incident.pcap`. Reconstruct what happened using everything from this
course.

```bash
cd ~/work
capinfos incident.pcap
tshark -r incident.pcap -q -z conv,ip
```

## Task 1: recon

[[lab-task:1]]

## Task 2: results of the scan

[[lab-task:2]]

## Task 3: clear text

[[lab-task:3]]

## Task 4: the channel out

[[lab-task:4]]

## Task 5: the evidence

[[lab-task:5]]

## Write it up

You now have a timeline: scan of the database, clear-text FTP login, and card
data leaving over DNS. Recommended fixes: segment the database so only the
app tier reaches it, replace FTP with SFTP, force all DNS through the company
resolver and alert on long random labels, and block direct outbound DNS from
servers.
