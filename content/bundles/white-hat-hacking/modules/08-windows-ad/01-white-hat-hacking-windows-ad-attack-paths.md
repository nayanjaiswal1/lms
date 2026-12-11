---
kind: lesson
stable_key: white-hat-hacking/windows-ad/attack-paths
course: white-hat-hacking
section: windows-ad
section_title: 'Chapter 8: Windows and Active Directory'
section_position: 8
title: Common AD Attack Paths and Their Defences
position: 1
estimated_minutes: 25
source:
  - MITRE ATT&CK T1558.003 Kerberoasting
  - MITRE ATT&CK T1110.003 Password Spraying
  - MITRE ATT&CK T1550.002 Pass the Hash
  - Microsoft - Securing privileged access (tiering model)
  - BloodHound documentation
---

## What internal pentests usually find

Internal AD assessments keep finding the same handful of weaknesses. Each
maps to an ATT&CK technique and to a concrete fix:

| Weakness | ATT&CK | How it's detected | Fix |
|----------|--------|-------------------|-----|
| Password spraying works | T1110.003 | many 4625 failures across accounts from one source | MFA, banned-password list, smart lockout, alerting |
| Kerberoastable service accounts with weak passwords | T1558.003 | burst of 4769 events with RC4 (0x17) from one user | **gMSA** or 25+ char random passwords, AES only |
| AS-REP roasting (accounts without pre-auth) | T1558.004 | 4768 without pre-auth | enable Kerberos pre-authentication |
| Credential reuse / local admin password reuse | T1550.002 | same local account logging on everywhere | **LAPS** (unique local admin passwords) |
| LLMNR/NBT-NS poisoning on the LAN | T1557.001 | unexpected responders on the subnet | disable LLMNR and NBT-NS via GPO, enforce SMB signing |
| Over-privileged groups and ACLs | T1098, T1484 | BloodHound shows short paths to Domain Admins | tiering, cleanup of nested groups and ACLs |
| Domain admins logging on to workstations | T1003 | DA logons outside tier 0 | admin tiering, Protected Users group, privileged access workstations |

**BloodHound** maps relationships (group membership, sessions, ACL rights)
and shows the shortest path from any user to Domain Admin. Defenders run it
too, to cut those paths before attackers find them.

```knowledge-check
{ "questions": [
  { "id": "whh-ad-paths-q1", "type": "mcq",
    "prompt": "Which control removes Kerberoasting as a practical risk for a service account?",
    "options": [{"id":"a","text":"Group Managed Service Account (gMSA) with automatically rotated 120-character passwords, AES only"},{"id":"b","text":"Renaming the account"},{"id":"c","text":"Moving the account to another OU"},{"id":"d","text":"Removing its email address"}],
    "correct": "a",
    "explanation": "Tickets can still be requested, but a long random password can't be cracked offline." }
] }
```

## Windows events every tester should know

Pentest findings are stronger when you also tell the blue team how they could
have caught you:

| Event ID | Meaning |
|----------|---------|
| 4624 / 4625 | successful / failed logon (LogonType 3 = network, 10 = RDP) |
| 4768 | Kerberos TGT requested |
| 4769 | Kerberos service ticket requested (`TicketEncryptionType` 0x17 = RC4, 0x12 = AES256) |
| 4720 / 4728 / 4732 | user created / added to global / local group |
| 4672 | special privileges assigned at logon (admin logon) |
| 7045 | a new service was installed |
| 1102 | security log cleared |

```knowledge-check
{ "questions": [
  { "id": "whh-ad-events-q1", "type": "mcq",
    "prompt": "Which event ID would show someone clearing the Security log to hide activity?",
    "options": [{"id":"a","text":"1102"},{"id":"b","text":"4624"},{"id":"c","text":"4769"},{"id":"d","text":"7045"}],
    "correct": "a",
    "explanation": "1102 records the audit log being cleared - always high severity." }
] }
```
