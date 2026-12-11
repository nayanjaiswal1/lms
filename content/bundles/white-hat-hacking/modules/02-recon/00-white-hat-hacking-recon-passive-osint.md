---
kind: lesson
stable_key: white-hat-hacking/recon/passive-osint
course: white-hat-hacking
section: recon
section_title: 'Chapter 2: Reconnaissance and Scanning'
section_position: 2
title: Passive Recon and OSINT
estimated_minutes: 20
source:
  - OWASP WSTG-INFO-01 to INFO-10
  - crt.sh certificate transparency search
  - RFC 6962 Certificate Transparency
---

## Passive first: learn without touching

Passive reconnaissance collects information without sending a single packet
to the target. It is quiet, legal even before an engagement starts, and often
finds the whole attack surface.

What you look for:

- **Domains and subdomains:** every `*.target.com` is a possible forgotten
  server. `staging.`, `dev.`, `old.`, `vpn.`, `jenkins.` are gold.
- **IP ranges and hosting:** who hosts what (cloud, own data centre, CDN).
- **People and emails:** naming format (`first.last@`), for phishing
  scenarios and username lists.
- **Technology:** frameworks, versions, third-party services.
- **Leaked secrets:** API keys in public GitHub repos, pastes, old builds.

```knowledge-check
{ "questions": [
  { "id": "whh-osint-passive-q1", "type": "mcq",
    "prompt": "Which of these is passive reconnaissance?",
    "options": [{"id":"a","text":"Running nmap against the target's IP range"},{"id":"b","text":"Searching certificate transparency logs for the target's subdomains"},{"id":"c","text":"Brute-forcing directories on the target's website"},{"id":"d","text":"Sending a phishing email"}],
    "correct": "b",
    "explanation": "CT logs are public third-party data; the target never sees your query. The others send traffic to the target or its people." }
] }
```

## The OSINT toolbox

| Source | What it gives | How |
|--------|---------------|-----|
| Certificate transparency | Every hostname that ever got a TLS cert | `crt.sh/?q=%25.target.com` |
| DNS | Mail servers, SPF (lists SaaS vendors), TXT verification records | `dig target.com ANY`, `dig MX`, `dig TXT` |
| WHOIS / RDAP | Registrar, dates, sometimes org contacts and IP owner | `whois target.com`, `whois 203.0.113.10` |
| Search engines | Exposed files and panels | Google dorks (below) |
| GitHub / GitLab | Code, configs, leaked keys | org search, `gitleaks`, `trufflehog` |
| Wayback Machine | Old pages, removed endpoints, old JS with API routes | `web.archive.org/web/*/target.com/*` |
| Shodan / Censys | Internet-wide scan results: open ports, banners | `org:"Target"`, `ssl:"target.com"` |
| LinkedIn, job posts | Tech stack ("we use Kafka, Jenkins, Okta") | manual |

**Google dorks** filter search results precisely:

```
site:target.com -www          # subdomains other than www
site:target.com ext:sql OR ext:bak OR ext:env
site:target.com inurl:admin
site:github.com "target.com" password
intitle:"index of" site:target.com
```

```knowledge-check
{ "questions": [
  { "id": "whh-osint-tools-q1", "type": "mcq",
    "prompt": "A company's SPF record is 'v=spf1 include:_spf.google.com include:sendgrid.net ~all'. What do you learn?",
    "options": [{"id":"a","text":"Nothing useful"},{"id":"b","text":"They send mail through Google Workspace and SendGrid - likely targets for phishing pretexts and account checks"},{"id":"c","text":"Their web server is Google"},{"id":"d","text":"Their DNS is hosted on SendGrid"}],
    "correct": "b",
    "explanation": "SPF lists who may send mail for the domain, which reveals the SaaS providers the company uses." }
] }
```

## Secrets in public code

Developers push secrets to public repos every day: AWS keys, database URLs,
Slack tokens. Git keeps history, so a key "removed" in a later commit is still
there. Tools that hunt them:

```bash
gitleaks detect --source ./cloned-repo -v      # scans the full history
git log -p | grep -iE 'password|secret|api_key|AKIA'
```

As a white hat, if you find a live key in a public repo of an in-scope
company, report it immediately; do not use it beyond what the rules allow.
As a defender, a leaked key must be **rotated**, not just deleted from the
repo.

```knowledge-check
{ "questions": [
  { "id": "whh-osint-secrets-q1", "type": "mcq",
    "prompt": "A developer committed an AWS key, then deleted it in the next commit. What is the correct fix?",
    "options": [{"id":"a","text":"Nothing, it is deleted"},{"id":"b","text":"Make the repo private"},{"id":"c","text":"Revoke and rotate the key, then check AWS logs for misuse"},{"id":"d","text":"Force-push to rewrite history and stop there"}],
    "correct": "c",
    "explanation": "The key is in git history and was likely scraped by bots within minutes. Only revoking it removes the risk; logs tell you whether it was abused." }
] }
```
