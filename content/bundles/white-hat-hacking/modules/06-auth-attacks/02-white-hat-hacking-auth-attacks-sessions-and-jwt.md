---
kind: lesson
stable_key: white-hat-hacking/auth-attacks/sessions-and-jwt
course: white-hat-hacking
section: auth-attacks
section_title: 'Chapter 6: Passwords, Sessions and Tokens'
section_position: 6
title: Sessions and JWT Weaknesses
position: 2
estimated_minutes: 20
source:
  - RFC 7519 JSON Web Token
  - RFC 8725 JWT Best Current Practices
  - OWASP JWT Cheat Sheet
  - PortSwigger - JWT attacks
---

## Session cookies done right

A session id is as good as a password while it lives. Checklist:

- Long and random (128+ bits) from a CSPRNG.
- Cookie flags: `Secure`, `HttpOnly`, `SameSite=Lax` or `Strict`.
- **New id after login** (prevents session fixation) and invalidated on
  logout and password change.
- Idle and absolute timeouts.

```knowledge-check
{ "questions": [
  { "id": "whh-sess-fix-q1", "type": "mcq",
    "prompt": "An app keeps the same session id before and after login. Which attack does that enable?",
    "options": [{"id":"a","text":"Session fixation - the attacker plants a known id, the victim logs in, the attacker reuses it"},{"id":"b","text":"SQL injection"},{"id":"c","text":"SSRF"},{"id":"d","text":"Clickjacking"}],
    "correct": "a",
    "explanation": "Rotating the id on login makes any planted id worthless." }
] }
```

## JWT structure and the classic bugs

A JWT is `header.payload.signature`, each part base64url-encoded. The payload
is **readable by anyone**: never put secrets in it.

```text
{"alg":"HS256","typ":"JWT"} . {"sub":"priya","role":"user","exp":1767225600} . <signature>
```

Bugs testers look for:

1. **Weak HS256 secret:** the signature is an HMAC with a shared secret.
   With one valid token, guess secrets offline; a hit lets you sign any
   claims.
2. **`alg: none`:** old libraries accepted unsigned tokens.
3. **Algorithm confusion:** a server expecting RS256 accepts HS256 and uses
   the *public* key as the HMAC secret.
4. **No expiry check / no `exp`.**
5. **`kid` / `jku` header injection:** the token tells the server where to
   find its key.
6. **Trusting claims for authorisation** without server-side checks (e.g.
   `"role":"admin"` decides everything).

```knowledge-check
{ "questions": [
  { "id": "whh-jwt-bugs-q1", "type": "mcq",
    "prompt": "Why is an HS256 token signed with the secret 'shopx2024' dangerous even though the signature is valid?",
    "options": [{"id":"a","text":"Because HS256 is encrypted"},{"id":"b","text":"Anyone with one token can guess the secret offline from a wordlist, then sign tokens with any claims"},{"id":"c","text":"Because the payload is too long"},{"id":"d","text":"It is not dangerous"}],
    "correct": "b",
    "explanation": "Offline guessing is unlimited and invisible to the server. The secret must be long random bytes (256 bits+)." }
] }
```

## Secure JWT use

- Pin the algorithm on verification (`algorithms=["RS256"]`), never read it
  from the token.
- HS256 secrets: 32+ random bytes from a secrets manager. Prefer asymmetric
  (RS256/EdDSA) when many services verify.
- Short `exp` (minutes) with refresh tokens; keep a revocation path
  (denylist of `jti`, or server-side sessions for high-risk apps).
- Validate `iss`, `aud`, `exp`, `nbf`.

```knowledge-check
{ "questions": [
  { "id": "whh-jwt-secure-q1", "type": "mcq",
    "prompt": "Which verification call is correct in PyJWT?",
    "options": [{"id":"a","text":"jwt.decode(token, key, algorithms=[\"RS256\"], audience=\"shopx-api\")"},{"id":"b","text":"jwt.decode(token, options={\"verify_signature\": False})"},{"id":"c","text":"jwt.decode(token, key, algorithms=jwt.get_unverified_header(token)[\"alg\"])"},{"id":"d","text":"base64-decode the payload and trust it"}],
    "correct": "a",
    "explanation": "Pinning the algorithm and checking the audience prevents alg confusion and token reuse across services." }
] }
```
