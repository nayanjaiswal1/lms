---
kind: lesson
stable_key: white-hat-hacking/auth-attacks/online-attacks
course: white-hat-hacking
section: auth-attacks
section_title: 'Chapter 6: Passwords, Sessions and Tokens'
section_position: 6
title: 'Online Attacks: Brute Force, Spraying and Stuffing'
position: 1
estimated_minutes: 15
source:
  - OWASP Authentication Cheat Sheet
  - MITRE ATT&CK T1110 Brute Force
  - hydra(1) manual page
---

## Three kinds of login attack

- **Brute force:** many passwords against one account. Stopped by lockout or
  rate limits.
- **Password spraying:** one or two common passwords (`Welcome@123`,
  `Company2024!`) against *many* accounts, staying under per-account
  lockout thresholds. Very effective against corporate VPNs and Office 365.
- **Credential stuffing:** username/password pairs leaked from *other* sites,
  replayed at scale. Works because people reuse passwords.

```knowledge-check
{ "questions": [
  { "id": "whh-online-kinds-q1", "type": "mcq",
    "prompt": "An attacker tries 'Summer2024!' once against 3,000 employee accounts. Lockout after 5 failures never triggers. What is this?",
    "options": [{"id":"a","text":"Brute force"},{"id":"b","text":"Password spraying"},{"id":"c","text":"Credential stuffing"},{"id":"d","text":"Phishing"}],
    "correct": "b",
    "explanation": "One password, many accounts: spraying. Detection has to look across accounts, e.g. many failures from one source or for one password." }
] }
```

## Testing login forms with hydra

**Only** against systems in scope, and check the rules of engagement: many
clients forbid anything that could lock real users out.

```bash
hydra -l admin -P passwords.txt -s 8080 10.10.0.7 http-post-form \
  "/login:username=^USER^&password=^PASS^:F=Invalid"
hydra -L users.txt -p 'Welcome@123' ssh://10.10.0.7      # spraying SSH
```

`^USER^` and `^PASS^` are replaced per attempt; `F=` is text that appears
only on failure (or `S=` for text on success). Find both by submitting a
wrong login yourself first and reading the response.

```knowledge-check
{ "questions": [
  { "id": "whh-online-hydra-q1", "type": "mcq",
    "prompt": "In hydra's http-post-form syntax, what is F=Invalid?",
    "options": [{"id":"a","text":"The field name of the password"},{"id":"b","text":"A string that appears in the response when a login fails, used to tell failures from successes"},{"id":"c","text":"The output file"},{"id":"d","text":"The number of threads"}],
    "correct": "b",
    "explanation": "hydra needs a way to recognise failure; any response without that text is treated as a hit." }
] }
```

## Defences

- **MFA** (phishing-resistant FIDO2/passkeys best; TOTP good; SMS weakest).
- **Rate limiting** per account *and* per source, with growing delays.
- **Breached-password checks** at sign-up and login.
- **Detection:** alert on many failures across many accounts from one IP or
  ASN, and on impossible travel.
- Same generic error for "no such user" and "wrong password", so usernames
  can't be enumerated.

```knowledge-check
{ "questions": [
  { "id": "whh-online-def-q1", "type": "mcq",
    "prompt": "Which control best defeats credential stuffing?",
    "options": [{"id":"a","text":"Longer password minimum length"},{"id":"b","text":"Multi-factor authentication"},{"id":"c","text":"HTTPS"},{"id":"d","text":"Hiding the login page URL"}],
    "correct": "b",
    "explanation": "Stuffed passwords are correct passwords. Only a second factor stops a valid password from being enough." }
] }
```
