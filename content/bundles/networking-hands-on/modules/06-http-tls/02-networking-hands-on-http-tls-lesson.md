---
kind: lesson
stable_key: networking-hands-on/http-tls/lesson
course: networking-hands-on
section: http-tls
section_title: 'Chapter 6: HTTP and TLS'
section_position: 6
title: 'Lab: Inspect and Trust TLS Correctly'
position: 2
estimated_minutes: 30
source:
  - openssl-s_client(1)
  - curl(1)
---

## The scenario

ShopX's internal order API uses certificates from a private CA. You need to
check two endpoints: `https://localhost:8443` and `https://localhost:8444`.
The CA certificate is `~/work/ca.pem`.

```bash
cd ~/work
openssl x509 -in ca.pem -noout -subject
curl https://localhost:8443/
```

What this does: shows the CA's name, then fails, because your system doesn't
trust that CA yet.

## Task 1: issuer

[[lab-task:1]]

## Task 2: trusted fetch

[[lab-task:2]]

## Task 3: protocol version

[[lab-task:3]]

## Task 4: the broken endpoint

[[lab-task:4]]

## Task 5: headers

[[lab-task:5]]
