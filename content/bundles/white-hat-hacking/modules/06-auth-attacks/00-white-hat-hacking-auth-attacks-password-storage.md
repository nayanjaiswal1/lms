---
kind: lesson
stable_key: white-hat-hacking/auth-attacks/password-storage
course: white-hat-hacking
section: auth-attacks
section_title: 'Chapter 6: Passwords, Sessions and Tokens'
section_position: 6
title: How Passwords Are Stored and Cracked
estimated_minutes: 20
source:
  - OWASP Password Storage Cheat Sheet
  - NIST SP 800-63B Digital Identity Guidelines
  - crypt(5) manual page
---

## Hashes, salts and slow functions

Systems should never store passwords, only a **hash**: a one-way function of
the password. At login the system hashes what you typed and compares.

- **Fast hashes** (MD5, SHA-1, SHA-256) are built for speed. A single GPU
  tries billions of MD5 guesses per second. Wrong for passwords.
- **Salt:** a random value stored with each hash, so two users with the same
  password get different hashes and precomputed tables (rainbow tables) are
  useless.
- **Slow, salted KDFs:** bcrypt, scrypt, Argon2id, PBKDF2 with a high
  iteration count. Each guess costs real time and memory.

On Linux, `/etc/shadow` stores crypt(5) strings: `$6$salt$hash` is
SHA-512-crypt, `$y$` is yescrypt (Ubuntu default), `$2b$` is bcrypt.

```knowledge-check
{ "questions": [
  { "id": "whh-pw-salt-q1", "type": "mcq",
    "prompt": "What does a per-user salt defeat?",
    "options": [{"id":"a","text":"Weak passwords"},{"id":"b","text":"Precomputed (rainbow) tables and the ability to crack all identical passwords at once"},{"id":"c","text":"Phishing"},{"id":"d","text":"Keyloggers"}],
    "correct": "b",
    "explanation": "Salt makes every hash unique, so attackers must attack each one separately. It does not make a weak password strong." }
] }
```

## Offline cracking

With a stolen hash the attacker guesses offline, unlimited and unlogged.
Strategies, in order of what works:

1. **Wordlists** of real leaked passwords (rockyou.txt has 14 million).
2. **Rules** that mutate words the way people do: `Password` ->
   `Password1`, `P@ssw0rd`, `Password2024!`.
3. **Masks** for known patterns: `?u?l?l?l?l?d?d?d?d` (Capital, 4 lower, 4
   digits).
4. **Brute force:** only for short passwords.

Tools: **John the Ripper** and **hashcat** (GPU).

```bash
john --wordlist=rockyou.txt shadow.txt
john --show shadow.txt
hashcat -m 1800 -a 0 hashes.txt rockyou.txt      # 1800 = sha512crypt
```

In a pentest, cracked passwords show the client that their password policy
fails in practice. Report the percentage cracked, not the passwords
themselves.

```knowledge-check
{ "questions": [
  { "id": "whh-pw-crack-q1", "type": "mcq",
    "prompt": "Why does 'Chennai@2024' fall quickly to cracking even though it meets a 'capital, symbol, digit' policy?",
    "options": [{"id":"a","text":"It is too long"},{"id":"b","text":"Wordlist + rules (word, capitalise, @, year) generate exactly this pattern early"},{"id":"c","text":"Symbols are ignored by hashes"},{"id":"d","text":"It doesn't; it is strong"}],
    "correct": "b",
    "explanation": "Complexity rules produce predictable patterns. Length and randomness (passphrases, password managers) matter far more." }
] }
```

## What good looks like (NIST 800-63B)

- Minimum 8 characters (15 for admin accounts is common), allow long
  passphrases (64+).
- **No** forced composition rules and **no** periodic forced changes; change
  on evidence of compromise.
- **Check new passwords against breached-password lists** (e.g. the Have I
  Been Pwned k-anonymity API).
- Store with Argon2id, scrypt or bcrypt; rate-limit logins; offer MFA.

```knowledge-check
{ "questions": [
  { "id": "whh-pw-nist-q1", "type": "mcq",
    "prompt": "According to NIST SP 800-63B, which policy should you recommend?",
    "options": [{"id":"a","text":"Force password changes every 30 days"},{"id":"b","text":"Block passwords found in breach corpora and allow long passphrases"},{"id":"c","text":"Require exactly 8 characters with 2 symbols"},{"id":"d","text":"Store passwords with SHA-256"}],
    "correct": "b",
    "explanation": "Breached-password screening and length beat rotation and composition rules, which push users into predictable patterns." }
] }
```
