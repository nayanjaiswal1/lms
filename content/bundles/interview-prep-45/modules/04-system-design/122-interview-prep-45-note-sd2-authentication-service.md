---
kind: lesson
stable_key: interview-prep-45/note-sd2-authentication-service
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Design an Authentication Service'
position: 122
estimated_minutes: 25
source:
  - knowledge/System Design/HLD/hld-designs.md
---

"Design an authentication system" comes up as a full system design round, and it is a different question from the API-level one. The backend lesson API Security and Authentication already covers the building blocks: JWT vs session, the OAuth authorization code flow with PKCE, refresh token rotation code, bcrypt vs Argon2, and CSRF. Observability, Security, and Cost covers authN vs authZ and why JWTs are hard to revoke. This note does not repeat any of that. It puts the pieces into one service design and adds what a design round probes: where verification happens and why, how signing keys rotate without downtime, the race condition that refresh rotation creates, logout from all devices, the MFA step-up token, password reset, and defending against brute force and credential stuffing.

## Requirements

**Functional:** register, log in (password and social login), MFA, password reset, log out of one device or all devices, and let every other service check who is calling.

**Non-functional:** very high availability (if auth is down, the whole product is down), low latency on verification, and security that holds up when the database or a token leaks.

The estimate that shapes the design is the gap between two numbers:

| Operation | How often | Example at 50M DAU |
| --- | --- | --- |
| Login / refresh | A few times per user per day | ~2-5K QPS |
| Token verification | On **every** API request | ~500K+ QPS |

Verification is 100x more frequent than login. So the main design goal is that **verification must not call the auth service**. Login can be slow and careful; verification must be local and close to free.

## High-level design

```text
Client ──► API Gateway ──(verifies JWT locally, using cached public keys)──► Services
   │             ▲
   │             │ fetches JWKS (public keys) every few minutes
   ▼             │
Auth Service ────┴──► User DB (PostgreSQL): credentials, MFA secrets, profiles
   │
   ├──► Token store (Redis, replicated): refresh token hashes, MFA-pending state, rate-limit counters
   ├──► Key management (KMS/HSM): private signing keys
   └──► Email / SMS providers (async via queue): OTPs, reset links
```

- The **Auth Service is stateless**: all state lives in the DB and Redis, so it scales horizontally behind a load balancer.
- The **gateway verifies** the access token's signature and `exp` with a public key it has cached. No network call per request.
- The private signing key never leaves the auth service (ideally it never leaves the KMS: the service asks the KMS to sign).

## Signing keys: asymmetric, identified, rotated

Use an asymmetric algorithm (RS256 or ES256). Every service can verify, only the auth service can mint. With HS256 (one shared secret), every service that verifies could also forge tokens.

Each token carries a **`kid`** (key ID) in its header. The auth service publishes its current public keys at a **JWKS** endpoint (`/.well-known/jwks.json`). Gateways cache it and re-fetch when they see a `kid` they do not know.

Zero-downtime key rotation is a three-step overlap:

1. **Publish** the new public key in JWKS, but keep signing with the old one. Wait until all gateways have refreshed their cache.
2. **Switch** signing to the new key. Old tokens still verify, because the old public key is still published.
3. **Retire** the old public key only after the longest access-token lifetime has passed (for example, 15 minutes plus margin).

If you skip step 1, gateways reject fresh tokens with an unknown `kid`. If you retire the old key too early, every user holding a still-valid token gets logged out at once.

## Tokens and the refresh-rotation race

| Token | Format | Lifetime | Stored server-side? |
| --- | --- | --- | --- |
| Access token | JWT, minimal claims (`sub`, `roles`, `exp`, `kid`, `jti`) | 5-15 min | No |
| Refresh token | Opaque random string | Days to weeks | Yes, only its **hash**, in Redis/DB, grouped into a token *family* per login |

Rotation (every use of a refresh token returns a new one and revokes the old) is covered in API Security and Authentication. The design-level problem it creates is a **race**:

A web app has two tabs open. The access token expires, and both tabs call `/auth/refresh` with the same refresh token within a few milliseconds. The first call rotates it. The second call now presents an already-revoked token, which the reuse-detection rule treats as theft, so the server revokes the whole family and logs the user out. Nothing was stolen.

Fixes, usually combined:

- **Grace window on the server.** When a just-rotated token is reused within a short window (around 10-30 seconds), return the same new token pair that the first call got, instead of flagging theft. Reuse after the window is still treated as compromise.
- **Single-flight on the client.** One shared refresh promise per app, so concurrent requests wait on the same refresh instead of each starting one.
- **Atomic rotation.** Do the "check not revoked, mark revoked, insert new" step as one atomic operation (a Lua script in Redis, or a conditional `UPDATE ... WHERE revoked = false` in SQL), so two concurrent calls cannot both succeed and fork the family.

## Logout: one device vs all devices

- **One device:** revoke that device's refresh token family. The access token on that device still works until it expires (at most 15 minutes). For most products that delay is fine; say so explicitly.
- **All devices** (after "log out everywhere" or a password change): revoke every refresh family for the user.

When the remaining access-token window is not acceptable (banking, a compromised account), add a small, fast check at the gateway without giving up statelessness for the common case:

- Store `revoked_before:{user_id} = <timestamp>` in Redis. The gateway rejects any token whose `iat` is earlier than that timestamp.
- Or store individual `jti` values in a denylist with a TTL equal to the token's remaining lifetime, so the denylist stays tiny.

Both are a single Redis read per request, which is why many systems only do the check for sensitive routes.

## MFA: the step-up (partial) token

1. The user submits a correct password. The account has MFA enabled, so the service does **not** issue real tokens. It issues an **MFA-pending token**: short-lived (around 5 minutes), single-use, and only accepted by `/auth/mfa/verify`.
2. The client submits a TOTP code (or an SMS/email OTP) together with the pending token.
3. On success, the service issues the normal access and refresh tokens and destroys the pending token.

Details that interviewers check:

- The pending token must not be usable as an access token anywhere else. Give it a different audience/type claim, or keep it as an opaque key into Redis.
- **TOTP** codes change every 30 seconds. Accept the current step and one step either side for clock skew, and remember the last step used per user so the same code cannot be **replayed** inside its window.
- **Rate-limit OTP attempts.** A 6-digit code has only 1,000,000 values; without a limit (for example, 5 attempts, then the pending token is burned) it can be brute-forced.
- Prefer TOTP apps or passkeys over SMS, which is vulnerable to SIM swapping.

## Social login: two pitfalls beyond the OAuth flow

The flow is: redirect to the provider, receive an authorization code, exchange it for the user's profile, then create or link a local user and issue **your own** tokens. Never use the provider's token as your session.

- **Validate the `state` parameter** on the callback (a random value you stored before the redirect). Without it, an attacker can complete a login with their own code inside the victim's browser (login CSRF).
- **Account linking.** Only auto-link a social identity to an existing local account by email if the provider says the email is **verified**. Otherwise, an attacker registers at some provider with your email address and takes over your account.

## Password reset

1. `POST /auth/password/reset` with an email. Always return the **same response** whether or not the email exists, so the endpoint cannot be used to find out which emails have accounts.
2. Generate a long random token, store only its **hash** with a short expiry (15-60 minutes), and email a link containing the raw token.
3. On use: check hash and expiry, mark it used (single-use), set the new password, and **revoke all refresh token families** for the user, since the reset may be happening because the account was compromised.

## Defending login: brute force and credential stuffing

| Attack | What it looks like | Defense |
| --- | --- | --- |
| Brute force on one account | Many passwords against one username | Per-account throttle with **progressive delay** (or temporary lock), plus per-IP limits |
| Lockout abuse | Attacker deliberately fails logins to lock real users out | Prefer delays or CAPTCHA over hard lockout; never lock permanently |
| Credential stuffing | Leaked email/password pairs from other sites, one try per account, spread over many IPs | Check new passwords against breached-password lists, risk signals (new device, new country, IP reputation), CAPTCHA or MFA on risky logins |
| Stolen refresh token | Token used from a different device | Rotation with reuse detection; optionally bind the token to a device identifier |

The key insight for credential stuffing: per-account limits do not stop it, because each account gets only one or two tries. Detection has to look at the **pattern across accounts** (failure rate per IP range, per device fingerprint, globally).

Breached-password checks can be done privately: services like Have I Been Pwned offer a *k-anonymity* range API. You send only the first 5 characters of the password's SHA-1 hash and compare the returned suffixes locally, so the password itself never leaves your server.

## Scaling and availability

- **Auth service and gateways** scale horizontally; they are stateless.
- **Redis** for refresh tokens and counters: replicated, with persistence turned on. Losing it logs everyone out at their next refresh, which is a bad day but not data loss.
- **User DB:** read replicas are fine for profile reads, but **read the primary** for credential checks right after a password change, or replication lag lets the old password work for a few seconds.
- **Bcrypt/Argon2 is deliberately CPU-heavy** (tens of ms per login). Size the login fleet for peak login QPS times hash cost, and put rate limiting in front so attackers cannot turn your password hashing into a denial-of-service.
- **Multi-region:** replicate JWKS everywhere so any region's gateway verifies any region's tokens; keep refresh tokens in the user's home region or a globally replicated store.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-auth-q1", "type": "mcq", "prompt": "Two browser tabs refresh at the same moment with the same refresh token, and the user gets logged out. What is the most likely cause?",
      "options": [
        {"id":"a","text":"The access token was signed with the wrong key"},
        {"id":"b","text":"The second refresh presented an already-rotated token, and reuse detection treated it as theft and revoked the family"},
        {"id":"c","text":"Redis evicted the refresh token"},
        {"id":"d","text":"The JWKS cache expired"}],
      "correct": "b",
      "explanation": "Rotation plus reuse detection misfires on concurrent refreshes. A short grace window on the server and single-flight refresh on the client fix it." },
    { "id": "ip45-notes-sd2-auth-q2", "type": "mcq", "prompt": "You are rotating the JWT signing key. Which order avoids rejecting valid tokens?",
      "options": [
        {"id":"a","text":"Switch signing to the new key, then publish its public key"},
        {"id":"b","text":"Publish the new public key, wait for caches to refresh, switch signing, then retire the old public key after the max token lifetime"},
        {"id":"c","text":"Remove the old public key and publish the new one at the same time"},
        {"id":"d","text":"Rotate the key and force every user to log in again"}],
      "correct": "b",
      "explanation": "Verifiers must know the new key before any token is signed with it, and must keep the old key until every token it signed has expired." },
    { "id": "ip45-notes-sd2-auth-q3", "type": "mcq", "prompt": "Why does a per-account login limit fail to stop credential stuffing?",
      "options": [
        {"id":"a","text":"Because attackers use HTTPS"},
        {"id":"b","text":"Because each account is tried only once or twice with a leaked password, spread over many IPs, so no single account hits its limit"},
        {"id":"c","text":"Because bcrypt is too fast"},
        {"id":"d","text":"Because JWTs cannot be revoked"}],
      "correct": "b",
      "explanation": "Stuffing is wide and shallow. Defenses must look across accounts: breached-password checks, IP and device reputation, and step-up challenges on risky logins." }
  ] }
```

## Interview follow-ups

<details>
<summary>JWT or opaque access tokens for this design?</summary>

JWT for the access token, because verification happens on every request and must be local. Opaque for the refresh token, because it is used rarely and must be revocable. If the product needs instant revocation on every request (for example, internal admin tools), opaque access tokens with a Redis lookup are a fair choice; state the latency and availability cost.
</details>

<details>
<summary>What happens if the auth service goes down?</summary>

Users who are already logged in keep working until their access token expires, because gateways verify locally with cached public keys. New logins and refreshes fail. That is why access-token lifetime is also an availability knob: longer tokens survive longer outages, but widen the window for a stolen token.
</details>

<details>
<summary>What goes in the JWT payload?</summary>

Only what services need to authorize a request: user ID, roles or scopes, tenant ID, expiry, `jti`, `kid`. No personal data and nothing secret: a JWT is signed, not encrypted, and anyone holding it can decode the payload.
</details>

## Key takeaways

- Verification outnumbers login about 100 to 1, so verify locally at the gateway with cached public keys; only login and refresh hit the auth service.
- Rotate signing keys in three steps (publish, switch, retire) using `kid` and JWKS.
- Refresh rotation needs a grace window, client single-flight, and atomic rotation, or concurrent refreshes cause false logouts.
- "Log out everywhere" = revoke all refresh families, plus a `revoked_before` timestamp or `jti` denylist if the remaining access-token window is unacceptable.
- MFA uses a short-lived, single-purpose pending token; rate-limit and prevent replay of OTPs.
- Reset tokens: hashed, short-lived, single-use, same response for unknown emails, and revoke sessions after a reset.
- Credential stuffing is wide and shallow; defend across accounts, not per account.
