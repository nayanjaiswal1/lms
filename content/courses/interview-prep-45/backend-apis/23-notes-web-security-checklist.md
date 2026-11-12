---
kind: lesson
id_key: interview-prep-45/note-web-security-checklist
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: Web and API Security Checklist"
position: 23
estimated_minutes: 25
source:
    - knowledge/backend/api/security.md
---

Builds on the API security and authentication lesson (JWT/OAuth, CSRF basics, parameterized queries, OWASP list, password hashing, API key lifecycle) and the frontend web-security lesson (XSS, CORS, CSP). This adds the interview detail those skip: SQL injection types and layered defenses, XSS types and sinks, extra CSRF defenses, secret-storage options, ALLOWED_HOSTS vs CORS, and the production API security checklist. Full JWT depth lives in the engineering-playbook api-auth lessons.

## SQL injection: types and layered prevention

An attacker injects SQL through input to manipulate the query. Vulnerable login:

```sql
SELECT * FROM users WHERE username = 'admin' AND password = '123';
```

Attacker input `' OR '1'='1` turns it into:

```sql
SELECT * FROM users WHERE username = '' OR '1'='1' AND password = '' OR '1'='1';
```

This returns all users, so login is bypassed.

| Type | Description |
|---|---|
| Classic | Directly manipulates the query |
| Blind | No visible output; attacker infers from app behaviour |
| Time-based | Uses `SLEEP()` to infer data via response delay |
| Error-based | Extracts data from database error messages |

Prevention, in order of importance:

1. **Parameterized queries / prepared statements**: input is treated as data, not code.

```text
PreparedStatement stmt = conn.prepareStatement(
  "SELECT * FROM users WHERE username = ? AND password = ?"
);
stmt.setString(1, username);
stmt.setString(2, password);
```

2. **Stored procedures**: logic stays in the DB, inputs passed safely.

```sql
EXEC sp_login @username, @password
```

3. **Input validation and whitelisting**: reject unexpected characters (`'`, `-`, `;`, `/*`), accept only expected formats.
4. **ORM** (Hibernate, SQLAlchemy) parameterizes internally.
5. **Least privilege**: the app DB user should not have `DROP`, `ALTER` or admin rights.
6. **Error handling**: never show raw DB errors; log server-side.
7. **WAF**: blocks common SQLi patterns at the network level; an extra layer, not a replacement.

> SQL injection manipulates queries through unsanitized input. The best prevention is prepared statements, combined with input validation, least privilege and proper error handling.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-sqli-q1", "type": "mcq", "prompt": "An attacker uses SLEEP(5) to learn whether a condition is true. Which SQLi type?",
    "options": [{"id":"a","text":"Classic"},{"id":"b","text":"Error-based"},{"id":"c","text":"Time-based blind"},{"id":"d","text":"Stored"}],
    "correct": "c", "explanation": "Time-based injection infers data from response delays when there is no visible output." },
  { "id": "backend-apis-notes-security-sqli-q2", "type": "mcq", "prompt": "Is a WAF a sufficient fix for SQL injection?",
    "options": [{"id":"a","text":"Yes, it replaces prepared statements"},{"id":"b","text":"No, it is an extra layer; use parameterized queries first"},{"id":"c","text":"Yes, if the DB is on a private network"},{"id":"d","text":"Only for blind SQLi"}],
    "correct": "b", "explanation": "A WAF filters known patterns but can be bypassed; the root fix is separating code from data." }
] }
```

## XSS: types and prevention

XSS is an attacker injecting scripts into a page that execute in another user's browser.

| Type | How it works |
|---|---|
| Stored XSS | Malicious script saved in DB, served to all users |
| Reflected XSS | Script in the URL, reflected in the response |
| DOM-based XSS | Script executed via client-side DOM manipulation |

Prevention:

1. **Output encoding**: `<` to `&lt;`, `>` to `&gt;`, `"` to `&quot;`, `'` and `&` too.
2. **CSP header** restricts which scripts run:

```text
Content-Security-Policy: script-src 'self'
```

3. **HttpOnly and Secure cookie flags** (limits session hijacking since JS can't read the cookie):

```text
Set-Cookie: session=abc; HttpOnly; Secure
```

4. **Avoid dangerous sinks**:

```text
element.innerHTML = userInput     // wrong
document.write(userInput)         // wrong
element.textContent = userInput   // safe
```

5. **Validate and sanitize** on client and server (DOMPurify for HTML input).
6. **Modern frameworks** (React, Angular, Vue) auto-escape; avoid `dangerouslySetInnerHTML`.

> XSS is prevented by encoding output, sanitizing input, CSP, HttpOnly cookies, and avoiding sinks like innerHTML with user data.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-xss-q1", "type": "mcq", "prompt": "A comment containing a script is saved and shown to every visitor. Which XSS?",
    "options": [{"id":"a","text":"Reflected"},{"id":"b","text":"Stored"},{"id":"c","text":"DOM-based"},{"id":"d","text":"CSRF"}],
    "correct": "b", "explanation": "Stored XSS persists in the DB and hits everyone who views the content." },
  { "id": "backend-apis-notes-security-xss-q2", "type": "mcq", "prompt": "Which DOM assignment is safe for untrusted text?",
    "options": [{"id":"a","text":"element.innerHTML = s"},{"id":"b","text":"document.write(s)"},{"id":"c","text":"element.textContent = s"},{"id":"d","text":"eval(s)"}],
    "correct": "c", "explanation": "textContent treats the string as text, not markup." }
] }
```

## CSRF: the extra defenses

CSRF exploits the browser's automatic cookie sending: a malicious site makes your logged-in browser call `bank.com/transfer?amount=1000&to=attacker`. The basics (token, SameSite, Origin check) are in the security lesson. Two more, plus the framing:

- **Double submit cookie**: send the CSRF token both as a cookie and as a request parameter; the server checks the two match. Useful for stateless APIs.
- **Custom request header** (for APIs): require e.g. `X-Requested-With: XMLHttpRequest`. Cross-origin requests can't set custom headers without a CORS preflight, which the server denies.
- Origin/Referer checks can be bypassed or missing, so they are not relied on alone.

> CSRF exploits automatic cookie sending. The best defenses are CSRF tokens to validate request origin and SameSite cookies to stop cross-origin cookie sending.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-csrf-q1", "type": "mcq", "prompt": "Why does requiring a custom header like X-Requested-With help against CSRF?",
    "options": [{"id":"a","text":"Browsers encrypt custom headers"},{"id":"b","text":"Cross-origin custom headers trigger a CORS preflight the server denies"},{"id":"c","text":"Cookies are removed"},{"id":"d","text":"It forces HTTPS"}],
    "correct": "b", "explanation": "A plain cross-site form or image can't add custom headers; scripts that try need a preflight which fails." },
  { "id": "backend-apis-notes-security-csrf-q2", "type": "mcq", "prompt": "In double-submit cookie CSRF protection, the server verifies:",
    "options": [{"id":"a","text":"The token in the cookie equals the token in the request body/header"},{"id":"b","text":"The IP address matches"},{"id":"c","text":"The password hash"},{"id":"d","text":"The TLS version"}],
    "correct": "a", "explanation": "An attacker's site can't read the cookie value to echo it in the request, so a mismatch means forgery." }
] }
```

## Password hashing: salt and rainbow tables

Fast hashes (MD5, SHA256) allow billions of guesses per second, so password hashes are intentionally slow. The algorithm table (bcrypt, Argon2id, scrypt, PBKDF2, MD5) is in the security lesson. Concepts worth knowing cold:

| Concept | What it means |
|---|---|
| Salt | Random value added before hashing; prevents rainbow tables |
| Work factor | Controls computation time; raise it as hardware improves |
| Memory hardness | Forces RAM use; slows GPU/ASIC attacks |
| Rainbow table | Precomputed hash lookup; defeated by salting |

bcrypt output embeds algorithm, cost, salt and hash in one string, default cost 10-12 (each increment doubles the work):

```text
$2b$12$<22-char salt><31-char hash>
```

Argon2 variants: `Argon2i` (side-channel resistant), `Argon2d` (faster, GPU-resistant), `Argon2id` (hybrid, recommended).

> Use bcrypt or Argon2id: slow by design, salted, and Argon2id is memory-hard so GPU brute force is very expensive.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-hashing-q1", "type": "mcq", "prompt": "What does a per-password salt defeat?",
    "options": [{"id":"a","text":"Man-in-the-middle"},{"id":"b","text":"Rainbow table (precomputed hash) lookups"},{"id":"c","text":"SQL injection"},{"id":"d","text":"CSRF"}],
    "correct": "b", "explanation": "With a unique salt, precomputed tables are useless and identical passwords hash differently." }
] }
```

## Secret storage options

Secrets: API keys, passwords, DB credentials, tokens, certificates. Never hardcode, commit to Git, or keep in plain text files.

1. **Environment variables**: injected at runtime; `.env` locally, gitignored.
2. **Secret managers** (production standard): AWS Secrets Manager, HashiCorp Vault, Azure Key Vault, GCP Secret Manager. Central storage, access control, rotation, audit logs.
3. **CI/CD secrets**: GitHub Actions Secrets, GitLab CI Variables; injected as env vars, never printed in logs.
4. **Kubernetes Secrets**: base64-encoded objects mounted as env vars or volumes (often paired with Vault for stronger encryption). Base64 is encoding, not encryption.
5. **Encrypted config files**: SOPS or Ansible Vault; the encrypted file is safe to commit.

| Principle | Meaning |
|---|---|
| Least privilege | Only grant access to who/what needs it |
| Rotation | Secrets expire and rotate regularly |
| Audit logging | Track who accessed which secret and when |
| Never log secrets | Mask them in all application logs |

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-secrets-q1", "type": "mcq", "prompt": "Which tool lets you commit an encrypted config file to Git safely?",
    "options": [{"id":"a","text":"SOPS"},{"id":"b","text":"nginx"},{"id":"c","text":"DOMPurify"},{"id":"d","text":"Spectral"}],
    "correct": "a", "explanation": "SOPS (or Ansible Vault) encrypts values so only the encrypted file lives in version control." },
  { "id": "backend-apis-notes-security-secrets-q2", "type": "mcq", "prompt": "A Kubernetes Secret is stored base64-encoded. Is that encryption?",
    "options": [{"id":"a","text":"Yes, AES-256"},{"id":"b","text":"No, it is only encoding; add encryption at rest or Vault"},{"id":"c","text":"Yes, but only in prod"},{"id":"d","text":"It is hashed"}],
    "correct": "b", "explanation": "Base64 is trivially reversible, so protect Secrets with RBAC, encryption at rest or an external manager." }
] }
```

## API keys: frontend exposure and leak response

**"What's wrong with putting an API key in frontend code?"** It is publicly visible to anyone who inspects the source or network requests. Proxy API calls through your backend, which holds the key.

**If a key leaks:**

1. Revoke the key immediately
2. Audit logs for unauthorized usage
3. Generate a new key
4. Investigate how it leaked and fix the cause

Also: send keys in headers (`Authorization: Bearer <key>`), never URLs (URLs get logged); separate keys per environment and per service; rotate about every 90 days; prefer short-lived tokens; alert on unusual volume or unknown IPs.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-apikey-q1", "type": "mcq", "prompt": "Your third-party API key shipped in the React bundle. The right fix is:",
    "options": [{"id":"a","text":"Obfuscate the bundle"},{"id":"b","text":"Call the API via your backend, which holds the key, and rotate the exposed key"},{"id":"c","text":"Move the key to localStorage"},{"id":"d","text":"Add it to the URL"}],
    "correct": "b", "explanation": "Anything shipped to the browser is public; proxy server-side and revoke the leaked key." },
  { "id": "backend-apis-notes-security-apikey-q2", "type": "mcq", "prompt": "First step when a key is confirmed leaked?",
    "options": [{"id":"a","text":"Write a postmortem"},{"id":"b","text":"Revoke it immediately"},{"id":"c","text":"Wait for abuse"},{"id":"d","text":"Rename the env var"}],
    "correct": "b", "explanation": "Revoke first, then audit usage, issue a new key and fix the root cause." }
] }
```

## CORS and ALLOWED_HOSTS

Basics (Same-Origin Policy, preflight, `Allow-Credentials` needing an explicit origin) are in the web-security lesson. Key points to restate:

- CORS is enforced by the **browser**; server-to-server calls aren't affected.
- `Access-Control-Allow-Origin: *` is a bad idea for authenticated APIs.

```text
Access-Control-Allow-Origin: https://frontend.com
Access-Control-Allow-Methods: GET, POST, PUT
Access-Control-Allow-Headers: Content-Type, Authorization
```

Django's two controls are easy to conflate:

| | `ALLOWED_HOSTS` | `CORS_ALLOWED_ORIGINS` |
|---|---|---|
| Protects against | Host header attacks (cache poisoning, password-reset-link poisoning, malicious absolute URLs) | Unauthorized cross-origin JS reading the response |
| Enforced by | Django (server-side) | The browser |
| Checks | Request `Host` header | Request `Origin` header |
| On mismatch | Django returns `400` before any view runs | Browser blocks the response from JS (request may still reach the server) |
| Scope | Which domains this instance serves at all | Which frontend origins may call the API from a browser |

```text
ALLOWED_HOSTS = [
    "example.com",
    "www.example.com",
]
```

Without a locked-down `ALLOWED_HOSTS`, an attacker can send an arbitrary `Host` header and make Django build absolute URLs (password-reset links) pointing at their domain.

Deploy checklist: run `python manage.py check --deploy`; golden rule is `DEBUG = False` plus secure cookie and HTTPS settings before production.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-hosts-q1", "type": "mcq", "prompt": "A request arrives with Host: evil.com. What does Django do when ALLOWED_HOSTS excludes it?",
    "options": [{"id":"a","text":"Serves it normally"},{"id":"b","text":"Returns 400 before any view runs"},{"id":"c","text":"Adds a CORS header"},{"id":"d","text":"Redirects to HTTPS"}],
    "correct": "b", "explanation": "ALLOWED_HOSTS is a server-side Host header check that rejects mismatches with 400." },
  { "id": "backend-apis-notes-security-hosts-q2", "type": "mcq", "prompt": "Which command audits Django production security settings?",
    "options": [{"id":"a","text":"python manage.py check --deploy"},{"id":"b","text":"python manage.py migrate"},{"id":"c","text":"python manage.py collectstatic"},{"id":"d","text":"python manage.py shell"}],
    "correct": "a", "explanation": "check --deploy flags insecure settings such as DEBUG, cookie flags and missing HSTS." }
] }
```

## API security checklist

**Authentication and authorization**
- OAuth 2.0 / OpenID Connect for delegated access
- JWTs: short expiry (15 min access, 7 day refresh), signed with RS256
- API keys for server-to-server only
- RBAC and least privilege per key/token
- Never use Basic Auth in production

**Transport**
- HTTPS / TLS 1.2+ everywhere; redirect HTTP to HTTPS
- Pin certificates for mobile clients
- Enable HSTS:

```text
Strict-Transport-Security: max-age=31536000
```

**Input validation**

```text
Every field -> validate type, length, format, range
Reject unexpected fields (allowlist, not blocklist)
Sanitize before storing: prevent SQLi, XSS, command injection
Parameterized queries, never string-concatenated SQL
```

**Rate limiting**: limit per user/IP (e.g. 100 req/min) against brute force and DDoS; return `429` with `Retry-After`.

| Layer | Tool |
|---|---|
| Global | Nginx / Cloudflare |
| Per-user | Token bucket / sliding window |
| Per-endpoint | Stricter limits on auth routes |

**Data security**: AES-256 at rest, TLS in transit, mask tokens/passwords/PII in logs, bcrypt/Argon2 for passwords (never MD5/SHA1).

**API gateway** (AWS API Gateway, Kong):

```text
Centralize auth at the gateway layer
Strip internal headers before forwarding
Log all requests with correlation IDs
Block unexpected HTTP methods
Set strict CORS policy
```

**Security headers:**

```text
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
Content-Security-Policy: default-src 'self'
X-XSS-Protection: 1; mode=block
```

**Versioning as security**: version the API (`/v1/`, `/v2/`) so old vulnerable versions can be retired.

**Logging and monitoring**: log IP, endpoint, status, latency, user ID. Never log passwords, tokens or full card numbers. Alert on 4xx/5xx spikes, unusual geo-access, brute-force attempts and bursts of 401s. Use SIEM tools (Datadog, Splunk, ELK).

| What | How |
|---|---|
| Pen testing | OWASP ZAP, Burp Suite |
| Dependency vulns | `npm audit`, `pip-audit`, Snyk |
| SAST | SonarQube, Semgrep |
| API spec linting | Spectral (OpenAPI rules) |

**Mindset:** treat every input as hostile, every token as temporary, every secret as already leaked until proven otherwise.

> Secure an API through strong authentication, input validation, rate limiting, HTTPS, proper access control and continuous monitoring.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-checklist-q1", "type": "mcq", "prompt": "What does the HSTS header do?",
    "options": [{"id":"a","text":"Tells browsers to use HTTPS only for the domain for max-age seconds"},{"id":"b","text":"Blocks framing of the page"},{"id":"c","text":"Disables inline scripts"},{"id":"d","text":"Limits request rate"}],
    "correct": "a", "explanation": "Strict-Transport-Security makes browsers refuse plain HTTP to the host, defeating downgrade attacks." },
  { "id": "backend-apis-notes-security-checklist-q2", "type": "mcq", "prompt": "Which header stops your page being embedded in an attacker's iframe (clickjacking)?",
    "options": [{"id":"a","text":"X-Content-Type-Options: nosniff"},{"id":"b","text":"X-Frame-Options: DENY"},{"id":"c","text":"Retry-After"},{"id":"d","text":"Access-Control-Allow-Origin"}],
    "correct": "b", "explanation": "X-Frame-Options: DENY (or CSP frame-ancestors) prevents framing; nosniff stops MIME sniffing." },
  { "id": "backend-apis-notes-security-checklist-q3", "type": "mcq", "prompt": "Which tool finds known-vulnerable Python dependencies?",
    "options": [{"id":"a","text":"pip-audit"},{"id":"b","text":"Burp Suite"},{"id":"c","text":"Spectral"},{"id":"d","text":"Kong"}],
    "correct": "a", "explanation": "pip-audit (like npm audit or Snyk) checks dependencies against vulnerability databases; Burp is for pen testing." }
] }
```

## Key takeaways

- SQLi: prepared statements first, then validation, least privilege, hidden errors, WAF as a bonus layer.
- XSS: encode output, CSP, HttpOnly cookies, avoid innerHTML/document.write.
- CSRF: tokens and SameSite; double-submit cookie and custom headers for APIs.
- Secrets live in env vars or a manager, never in code, Git or logs; rotate and audit.
- ALLOWED_HOSTS guards the Host header server-side; CORS is browser-enforced.
- Ship with HTTPS, HSTS, security headers, rate limits, gateway controls, logging and regular scans.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-security-takeaways-q1", "type": "mcq", "prompt": "Which layer of defense is the PRIMARY fix for SQL injection?",
    "options": [{"id":"a","text":"WAF"},{"id":"b","text":"Parameterized queries"},{"id":"c","text":"HTTPS"},{"id":"d","text":"Rate limiting"}],
    "correct": "b", "explanation": "Parameterized queries keep input as data; the others only reduce exposure or add noise." }
] }
```
