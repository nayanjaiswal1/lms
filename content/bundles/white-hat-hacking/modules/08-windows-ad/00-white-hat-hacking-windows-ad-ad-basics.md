---
kind: lesson
stable_key: white-hat-hacking/windows-ad/ad-basics
course: white-hat-hacking
section: windows-ad
section_title: 'Chapter 8: Windows and Active Directory'
section_position: 8
title: How Active Directory Works
estimated_minutes: 20
source:
  - Microsoft Learn - Active Directory Domain Services overview
  - RFC 4120 The Kerberos Network Authentication Service (V5)
  - Microsoft Learn - NTLM overview
---

## Why AD is the crown jewel

About 90% of large organisations run **Active Directory (AD)**: one
directory that holds every user, computer, group and policy, and decides who
can log in where. Whoever controls AD controls the company. Internal
pentests and real ransomware attacks both aim at the same goal: **Domain
Admin**.

Key pieces:

- **Domain controller (DC):** the servers that run AD, Kerberos and DNS.
- **Users, groups, computers:** objects in the directory. Groups like
  *Domain Admins* and *Enterprise Admins* are the targets.
- **Group Policy (GPO):** settings pushed to every machine.
- **Trusts:** links between domains and forests.
- **NTDS.dit:** the DC's database file containing every account's password
  hash.

```knowledge-check
{ "questions": [
  { "id": "whh-ad-basics-q1", "type": "mcq",
    "prompt": "Which file, if copied from a domain controller, exposes the password hashes of every domain account?",
    "options": [{"id":"a","text":"NTDS.dit"},{"id":"b","text":"hosts"},{"id":"c","text":"boot.ini"},{"id":"d","text":"GPO.xml"}],
    "correct": "a",
    "explanation": "NTDS.dit is the AD database. Its hashes let an attacker authenticate as anyone, which is why DCs are tier-0 assets." }
] }
```

## Kerberos and NTLM in one page

**Kerberos** (default):

1. The user proves their password to the DC's KDC and gets a
   **TGT** (ticket-granting ticket).
2. To use a service (file share, SQL server), the user presents the TGT and
   asks for a **service ticket (TGS)** for that service's **SPN** (service
   principal name, e.g. `MSSQLSvc/db01:1433`).
3. The service ticket is encrypted with the **service account's password
   hash**. The user hands it to the service.

That last point is the root of *Kerberoasting*: any domain user can request a
service ticket, and if the service account has a weak password, the ticket
can be cracked offline to recover it. Weak encryption (RC4) makes that
cracking much faster than AES.

**NTLM** (legacy, still everywhere): challenge-response based on the
password's NT hash. Its weaknesses (relay attacks, pass-the-hash where the
hash itself works as a credential) are why Microsoft is phasing it out.

```knowledge-check
{ "questions": [
  { "id": "whh-ad-kerb-q1", "type": "mcq",
    "prompt": "Why can a service account's weak password be recovered from a Kerberos service ticket?",
    "options": [{"id":"a","text":"The ticket contains the password in plain text"},{"id":"b","text":"The ticket is encrypted with a key derived from the service account's password, so it can be guessed against offline"},{"id":"c","text":"Kerberos sends passwords over HTTP"},{"id":"d","text":"It can't"}],
    "correct": "b",
    "explanation": "Offline guessing against the ticket needs no further contact with the DC; strong random passwords (gMSA) make it infeasible." }
] }
```
