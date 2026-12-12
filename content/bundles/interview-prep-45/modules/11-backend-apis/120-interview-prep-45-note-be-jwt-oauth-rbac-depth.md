---
kind: lesson
stable_key: interview-prep-45/note-be-jwt-oauth-rbac-depth
course: interview-prep-45
section: backend-apis
section_title: APIs, Security & Deployment
section_position: 11
section_group: Backend
title: 'Notes: JWT Verification Traps, Revocation Options, OAuth Flow Choice and RBAC/ABAC in DRF'
position: 120
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day48-authentication-authorization.md
---

"API Security and Authentication" builds a JWT login, refresh-token rotation with reuse detection, session vs JWT, CSRF and the Authorization Code flow. "Notes: DRF Authentication, Permissions, Throttling and Production" covers DRF's authentication classes, permission classes and SimpleJWT settings. This note covers the follow-up questions that come after those basics. Which claims must a verifier check? How do the `alg: none` and RS256-to-HS256 attacks work? What are the ways to revoke an access token before it expires, and what does each cost? Which OAuth flow fits which client, and where does OpenID Connect come in? How do you build RBAC with row-level scoping in DRF, and when does the problem outgrow roles and need ABAC?

## What a verifier must check, not just the signature

A JWT's payload is base64url-encoded JSON. It is **signed, not encrypted**: anyone holding the token can read every claim. Never put secrets or more personal data than needed in it. If the contents must be confidential, use JWE (encrypted JWT) or an opaque token.

| Claim | Meaning | Verifier must |
|---|---|---|
| `sub` | Subject, the user ID (a string) | Load the user from it |
| `exp` | Expiry time | Reject when past (PyJWT does by default) |
| `nbf`, `iat` | Not-before, issued-at | Reject future-dated tokens |
| `iss` | Who issued it | Match your auth server exactly |
| `aud` | Who it is for | Match *this* service, so a token minted for service A is rejected by service B |
| `jti` | Unique token ID | Use for revocation lists and replay detection |

```python
import jwt  # PyJWT 2.x

claims = jwt.decode(
    token,
    key=PUBLIC_KEY,                 # or the HS256 secret
    algorithms=["RS256"],           # pinned by the server, never read from the token
    audience="orders-api",
    issuer="https://auth.example.com",
    options={"require": ["exp", "iat", "sub", "iss", "aud"]},
    leeway=30,                      # seconds of clock skew allowed
)
```

Two details trip people up in PyJWT 2.x. First, `sub` must be a string (`str(user.id)`), and recent versions reject an integer `sub` as invalid. Second, build timestamps with `datetime.now(timezone.utc)`, because `datetime.utcnow()` is deprecated.

## The two algorithm attacks

**`alg: none`.** The JWT spec allows an "unsecured" token with an empty signature. If the verifier takes the algorithm from the token header, an attacker can edit the payload (`"role": "admin"`), set `"alg": "none"`, drop the signature, and get in.

**Key confusion (RS256 to HS256).** The server signs with an RSA private key and verifies with the public key, which is public by design. An attacker changes the header to `"alg": "HS256"` and signs the forged token with HMAC, using *the public key bytes as the HMAC secret*. A verifier that calls `decode(token, public_key)` and trusts the header now runs an HMAC check with that same public key, and the check passes.

The fix for both is the same: **the server decides the algorithm**. Always pass `algorithms=[...]` with exactly the algorithm you issue. Never accept a list that mixes symmetric and asymmetric algorithms for the same key. Modern PyJWT refuses to use a PEM public key as an HMAC secret, but that is a library safety net, not your design.

**HS256 or RS256?** With HS256 every service that verifies tokens holds the secret that *creates* them, so one leaked service can mint tokens for all of them. With RS256 (or ES256/EdDSA), only the auth server holds the private key. Other services fetch the public keys from a JWKS endpoint (`/.well-known/jwks.json`) and pick the right one by the header's `kid` (key ID). That also makes key rotation simple: publish the new key next to the old one, start signing with it, and remove the old key once every token it signed has expired.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-jwt-alg-q1", "type": "mcq",
    "prompt": "In the RS256-to-HS256 key-confusion attack, what does the attacker use as the HMAC secret?",
    "options": [
      {"id":"a","text":"A brute-forced private key"},
      {"id":"b","text":"The server's public key, which is public by design"},
      {"id":"c","text":"The user's password"},
      {"id":"d","text":"An empty string"}],
    "correct": "b",
    "explanation": "A verifier that trusts the header's alg will run HMAC with the key it was given, the RSA public key, so a token HMAC-signed with that public key verifies. Pinning algorithms=['RS256'] stops it." },
  { "id": "ip45-be-jwt-alg-q2", "type": "mcq",
    "prompt": "A token issued for the billing service is replayed against the orders service and accepted. Which check was missing?",
    "options": [
      {"id":"a","text":"exp"},
      {"id":"b","text":"aud (audience)"},
      {"id":"c","text":"jti"},
      {"id":"d","text":"iat"}],
    "correct": "b",
    "explanation": "aud says which service a token is meant for. Each service must require its own audience value." }
] }
```

## Revoking an access token before it expires

The rotation lesson shows how to kill a *refresh* chain. The live access token still works until `exp`. When "log out everywhere now", "password changed" or "user banned" must take effect immediately, you have four options:

| Strategy | How | Cost |
|---|---|---|
| Short access TTL only | 5-15 min access tokens; revoke the refresh token | Up to one TTL of continued access |
| `jti` denylist | On logout, put the token's `jti` in Redis with TTL = its remaining lifetime; check on every request | One Redis lookup per request; the list stays small because entries expire |
| Per-user token version | Store `token_version` (or `tokens_valid_after` timestamp) on the user and in the token; bump it on password change or "log out all devices"; reject a token whose value is older | One cached per-user lookup; kills every token for that user at once |
| Introspection / opaque tokens | Resource servers ask the auth server whether a token is active | A network call per request (usually cached briefly); this is a session store again |

```python
# Per-user version check inside a DRF authentication class
def authenticate(self, request):
    claims = decode_access_token(token)                    # signature, exp, aud, iss
    user = get_user_cached(claims["sub"])                  # e.g. 60 s cache
    if claims.get("ver") != user.token_version:
        raise AuthenticationFailed("Token has been revoked")
    if redis.exists(f"jwt:deny:{claims['jti']}"):           # single-token logout
        raise AuthenticationFailed("Token has been revoked")
    return (user, claims)
```

The honest answer to say in an interview: once you check server state on every request, you have given up part of the "stateless" benefit. Teams accept that because the check is a cheap cache lookup and the security gain is large. A version counter is better than tricks like embedding part of the password hash in the token: it also covers "log out all devices" and role changes, and it reveals nothing about the password.

## Roles inside the token go stale

Putting `role` in the access token saves a database query per request, but the token keeps the role it had at login. Demote an admin and they stay admin until the token expires. Ways to handle it:

- Keep access tokens short and accept the window, for low-risk roles.
- Bump `token_version` when roles change, so old tokens fail the version check above.
- For sensitive actions (delete a tenant, change billing, grant roles), re-check the role from the database whatever the token says.

Never take a role or permission from anything the client controls (request body, query string, a header the client sets). Only claims your own server signed count.

## Picking the OAuth 2.0 flow

| Flow | Client | Human user? | Notes |
|---|---|---|---|
| Authorization Code + PKCE | Web apps with a backend, SPAs, mobile apps | Yes | The default for everything with a user. PKCE is recommended even when a client secret exists |
| Client Credentials | Service-to-service, cron jobs | No | Service authenticates as itself with its own ID and secret (or a signed JWT assertion); scopes describe what the service may do |
| Device Authorization | Smart TVs, CLIs, devices without a browser | Yes | Device shows a short code; the user approves on a phone; the device polls the token endpoint |
| Refresh Token grant | Any of the above | n/a | Exchanges a refresh token for a new access token |
| Implicit, Resource Owner Password | Legacy | Yes | Deprecated by OAuth 2.0 Security Best Current Practice; do not use in new systems |

**PKCE in one paragraph.** The client generates a random `code_verifier` and sends its SHA-256 hash (`code_challenge`) in the authorize request. When it redeems the code, it must send the original verifier. An attacker who intercepts the authorization code (a malicious app registered for the same redirect scheme on a phone, or a leaked log) cannot redeem it without the verifier, which never left the real client.

**`state` and login CSRF.** `state` is a random value the client stores in the user's session before redirecting and compares on the callback. Without it, an attacker can start a login with *their own* account, then send the victim to the callback URL with the attacker's code. The victim ends up logged in to the attacker's account, and anything they then save (a card, a document) goes to the attacker. Reject the callback if `state` is missing or does not match.

**OAuth is not login, OIDC is.** OAuth gives your app an access token meant for an *API*. It says nothing reliable about who the user is. OpenID Connect adds an **ID token**, a JWT about the user for your app. To log a user in with "Sign in with Google", validate the ID token: signature against the provider's JWKS, `iss`, `aud` equal to *your* client ID, `exp`, and the `nonce` you sent. Do not treat "I received an access token" as proof of identity, because a token issued to some other app would pass that test.

**Linking social accounts.** Identify the user by the provider's stable `sub`, not by email. If you auto-link a social login to an existing local account by email, do it only when the provider says `email_verified` is true. Otherwise an attacker registers the victim's address at a careless provider and takes over the victim's account.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-oauth-q1", "type": "mcq",
    "prompt": "A nightly billing job must call the invoices API. No user is involved. Which OAuth flow fits?",
    "options": [
      {"id":"a","text":"Authorization Code + PKCE"},
      {"id":"b","text":"Client Credentials"},
      {"id":"c","text":"Device Authorization"},
      {"id":"d","text":"Implicit"}],
    "correct": "b",
    "explanation": "Client Credentials is for machine-to-machine calls where the service acts as itself." },
  { "id": "ip45-be-oauth-q2", "type": "mcq",
    "prompt": "What does PKCE protect against?",
    "options": [
      {"id":"a","text":"XSS on the login page"},
      {"id":"b","text":"An intercepted authorization code being redeemed by someone who does not hold the original code_verifier"},
      {"id":"c","text":"Brute-forcing passwords"},
      {"id":"d","text":"Expired access tokens"}],
    "correct": "b",
    "explanation": "Only the client that generated the verifier can prove it, so a stolen code alone is useless." },
  { "id": "ip45-be-oauth-q3", "type": "mcq",
    "prompt": "For 'Sign in with Google', which token proves who the user is to your app?",
    "options": [
      {"id":"a","text":"The access token"},
      {"id":"b","text":"The OIDC ID token, after validating its signature, iss, aud (your client ID), exp and nonce"},
      {"id":"c","text":"The refresh token"},
      {"id":"d","text":"The authorization code"}],
    "correct": "b",
    "explanation": "Access tokens are for APIs and are not addressed to your app. The ID token is the identity assertion, and aud binds it to your client." }
] }
```

## RBAC in DRF: one policy table, three enforcement points

Keep the policy in one place, then enforce it at three points. **Action** checks decide whether this role may do this verb at all. **Queryset** scoping decides which rows this user can see. **Object** checks decide whether this user may change this specific row.

```python
# permissions/policy.py
POLICY = {
    "admin":   {"report": {"list", "retrieve", "create", "update", "destroy"}},
    "manager": {"report": {"list", "retrieve", "create", "update"}},
    "viewer":  {"report": {"list", "retrieve"}},
}

def can(user, resource: str, action: str) -> bool:
    role = getattr(user, "role", None)
    return action in POLICY.get(role, {}).get(resource, set())   # deny by default


# permissions/drf.py
from rest_framework.permissions import BasePermission

def RolePermission(resource: str):
    """Factory: one permission class per resource, mapped from the ViewSet action."""
    class _RolePermission(BasePermission):
        def has_permission(self, request, view):
            action = "update" if view.action == "partial_update" else view.action
            return request.user.is_authenticated and can(request.user, resource, action)
    return _RolePermission
```

```python
# views.py
class ReportViewSet(ModelViewSet):
    serializer_class = ReportSerializer
    permission_classes = [RolePermission("report")]

    def get_queryset(self):
        user = self.request.user
        qs = Report.objects.select_related("owner", "team")
        if user.role == "admin":
            return qs
        if user.role == "manager":
            return qs.filter(team_id=user.team_id)
        return qs.filter(owner=user)        # viewers see only their own rows

    def perform_create(self, serializer):
        serializer.save(owner=self.request.user, team_id=self.request.user.team_id)
```

Why this shape works:

- **Deny by default.** An unknown role, resource or custom `@action` gets an empty set. You must add every new action to the table on purpose.
- **Queryset scoping is the row-level rule.** A viewer asking for someone else's report gets 404 from `get_object()`, which also hides whether the report exists.
- **`perform_create` sets the owner and team from the server side**, so a client cannot create rows in another team by sending `team_id`.
- **Test the matrix.** One parametrized test per (role, action) pair, checking 200/201/204 vs 403/404, catches a policy regression before an attacker does.

## When roles stop being enough: ABAC

RBAC asks "does this role allow this action?". Some rules depend on attributes of the user, the resource and the context:

> A manager may approve an expense only if it belongs to their department, it is still pending, it is under their approval limit, and they did not submit it themselves.

Encoding that as roles leads to role explosion (`finance_manager_under_10k`, ...). Instead, keep roles for coarse access and add a policy function for the fine rule, called from `has_object_permission`:

```python
def can_approve(user, expense) -> bool:
    return (
        user.role == "manager"
        and expense.department_id == user.department_id
        and expense.status == "pending"
        and expense.amount <= user.approval_limit
        and expense.submitted_by_id != user.id      # no self-approval
    )

class CanApproveExpense(BasePermission):
    def has_object_permission(self, request, view, obj):
        return can_approve(request.user, obj)
```

When rules multiply across many services, teams move them out of code into a policy engine (Open Policy Agent with Rego, AWS Cedar, Casbin) so every service evaluates the same policy. For per-object grants ("share this document with Bob") the options are a grants table or `django-guardian`. At larger scale, a relationship-based system modelled on Google Zanzibar (OpenFGA, SpiceDB) does the same job.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-rbac-q1", "type": "mcq",
    "prompt": "A viewer requests GET /reports/77, which belongs to another user. With the ViewSet above, what do they get, and why?",
    "options": [
      {"id":"a","text":"403, from RolePermission"},
      {"id":"b","text":"404, because get_queryset scopes viewers to their own rows, so get_object cannot find it"},
      {"id":"c","text":"200, because viewers may retrieve"},
      {"id":"d","text":"401"}],
    "correct": "b",
    "explanation": "The role allows retrieve, so the action check passes, but the scoped queryset does not contain row 77. Returning 404 also avoids revealing that it exists." },
  { "id": "ip45-be-rbac-q2", "type": "mcq",
    "prompt": "An admin is demoted to viewer, but keeps admin access for 30 minutes. What design caused this, and what is a fix?",
    "options": [
      {"id":"a","text":"The role is read from a long-lived access token; bump a per-user token_version on role change, or re-check the role from the DB for sensitive actions"},
      {"id":"b","text":"DRF caches permission classes; restart the server"},
      {"id":"c","text":"The refresh token was not rotated; rotate it"},
      {"id":"d","text":"Nothing, this is unavoidable"}],
    "correct": "a",
    "explanation": "Claims are frozen at issue time. Version-checking tokens or re-reading the role for sensitive operations closes the gap." }
] }
```

## Key takeaways

- A JWT is readable by anyone. Verify signature, `exp`, `iss`, `aud` and required claims, with `algorithms` pinned by the server. Keep `sub` a string.
- `alg: none` and RS256-to-HS256 key confusion both come from trusting the header's `alg`. Use asymmetric keys with JWKS and `kid` when several services verify tokens.
- Early revocation needs server state: a `jti` denylist in Redis with TTL, or a per-user token version for "log out everywhere" and role changes.
- Roles in tokens go stale. Re-check sensitive actions, and never trust client-supplied roles.
- Use Authorization Code + PKCE for users, Client Credentials for services and Device flow for TVs and CLIs. Do not use Implicit or the password grant in new systems. `state` stops login CSRF. OIDC ID tokens (validate `aud` and `nonce`) are what log a user in. Link social accounts only by `sub` or by a verified email.
- RBAC in DRF: one deny-by-default policy table, an action check, queryset scoping (404, not 403), and server-set ownership. Move to ABAC policy functions or a policy engine when rules depend on attributes.
