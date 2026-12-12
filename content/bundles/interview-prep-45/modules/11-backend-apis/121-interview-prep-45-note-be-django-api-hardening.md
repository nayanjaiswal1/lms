---
kind: lesson
stable_key: interview-prep-45/note-be-django-api-hardening
course: interview-prep-45
section: backend-apis
section_title: APIs, Security & Deployment
section_position: 11
section_group: Backend
title: 'Notes: Hardening a Django API: Injection Beyond SQL Strings, CORS Config, SSRF and Security Settings'
position: 121
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day53-api-security.md
---

"API Security and Authentication" teaches parameterized queries, CSRF and the OWASP **API** Top 10. "Notes: Web and API Security Checklist" covers SQL injection types, XSS types, secret storage and `ALLOWED_HOSTS` vs CORS. The frontend web-security lesson explains the CORS preflight. This note is the Django- and FastAPI-specific layer underneath them. It covers how the OWASP **web** Top 10 maps to Django, the raw-SQL and ORM injection traps that survive "we use the ORM", configuring `django-cors-headers` (including one setting combination that is far more dangerous than it looks), defending against SSRF, login throttling that works behind a proxy, and the Django security settings that are current today.

## OWASP Top 10 (web, 2021) mapped to Django

The API Top 10 is the list for API design reviews. Interviewers also ask about the general web list. Know what each item means in a Django codebase:

| # | Risk | In a Django/DRF codebase |
|---|---|---|
| A01 | Broken Access Control | Queryset scoping, object permissions, deny-by-default `DEFAULT_PERMISSION_CLASSES` |
| A02 | Cryptographic Failures | HTTPS everywhere, Django's password hashers (Argon2/PBKDF2), no home-made crypto |
| A03 | Injection (includes XSS) | ORM or bound parameters; template auto-escaping; no `\|safe` on user data |
| A04 | Insecure Design | Threat-model flows such as password reset, refunds and invitations |
| A05 | Security Misconfiguration | `DEBUG = False`, `ALLOWED_HOSTS`, `manage.py check --deploy` |
| A06 | Vulnerable and Outdated Components | `pip-audit` in CI, Dependabot or Renovate |
| A07 | Identification and Authentication Failures | Login throttling, MFA, session and token expiry |
| A08 | Software and Data Integrity Failures | Pinned, hash-checked dependencies; never `pickle.loads` untrusted data |
| A09 | Security Logging and Monitoring Failures | Log auth failures and permission denials, never secrets |
| A10 | Server-Side Request Forgery | Validate outbound URLs (section below) |

The 2025 revision of the list reshuffles it: SSRF is folded into Broken Access Control, and software supply-chain failures and mishandled exceptional conditions get their own entries. The ideas are the same, so learn the concepts rather than the numbering.

## Injection that survives "we use the ORM"

`filter()`, `exclude()`, `get()` and `annotate()` bind values as parameters. Every way out of that is your responsibility.

**1. Quoting the placeholder.** The driver adds the quotes itself. Quoting `%s` yourself breaks the query, and with some drivers and inputs it reopens injection.

```python
cursor.execute("SELECT * FROM users WHERE name = '%s'", [name])   # WRONG: quoted placeholder
cursor.execute("SELECT * FROM users WHERE name = %s", [name])     # right
User.objects.raw("SELECT * FROM auth_user WHERE id = %s", [user_id])
```

Placeholders differ by driver: `%s` for psycopg and Django's cursor, `?` for the stdlib `sqlite3` module. Never fill them with Python's `%` operator or an f-string.

**2. The raw escape hatches take params too.** `RawSQL`, `extra()` and `.raw()` all accept a separate parameter list. Use it:

```python
from django.db.models.expressions import RawSQL

Order.objects.annotate(
    score=RawSQL("ts_rank(search_vector, plainto_tsquery(%s))", (term,))
)
```

`extra()` is a legacy API that Django plans to deprecate. Prefer expressions (`Func`, `RawSQL`, `Subquery`).

**3. Identifiers cannot be parameters.** Placeholders work for *values* only, not column names, table names, `ASC`/`DESC` or `ORDER BY` targets. Map user input through an allowlist:

```python
SORTABLE = {"date": "created_at", "-date": "-created_at", "amount": "amount", "-amount": "-amount"}

def list_orders(request):
    ordering = SORTABLE.get(request.GET.get("sort"), "-created_at")   # unknown -> default
    return Order.objects.filter(owner=request.user).order_by(ordering)
```

The ORM will not let `order_by(user_input)` inject SQL, but the allowlist still matters. `?sort=owner__password` sorts rows by another table's password hashes, and an attacker can recover information one comparison at a time from the order of the results.

**4. User-controlled lookup keys.** The same leak, through filters:

```python
Order.objects.filter(**request.GET.dict())    # WRONG
# ?owner__password__startswith=pbkdf2_sha256$600000$a  -> 200 with rows or empty: an oracle
```

Accept only known filter names (a `django-filter` `FilterSet` with explicit fields, plugged into DRF, does exactly that).

**5. `LIKE` wildcards in raw SQL.** Binding a parameter escapes quotes, not `%` and `_`. A search for `%` matches every row and can force an expensive scan. The ORM's `contains`/`icontains` lookups escape them for you. In raw SQL, escape them yourself or use the ORM.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-hard-sqli-q1", "type": "mcq",
    "prompt": "An endpoint does Order.objects.order_by(request.GET['sort']). Django rejects unknown fields, so what is the remaining risk?",
    "options": [
      {"id":"a","text":"None, the ORM makes it safe"},
      {"id":"b","text":"Sorting by a sensitive related field such as owner__password leaks information through result order; map sort keys through an allowlist"},
      {"id":"c","text":"It disables pagination"},
      {"id":"d","text":"It turns off CSRF"}],
    "correct": "b",
    "explanation": "It is not classic SQL injection, but ordering by a secret column turns the endpoint into an oracle. Allowlist the sortable fields." },
  { "id": "ip45-be-hard-sqli-q2", "type": "mcq",
    "prompt": "Which can never be passed as a bound query parameter?",
    "options": [
      {"id":"a","text":"A user's email in WHERE"},
      {"id":"b","text":"A column name in ORDER BY"},
      {"id":"c","text":"A LIMIT value"},
      {"id":"d","text":"A date in BETWEEN"}],
    "correct": "b",
    "explanation": "Placeholders stand for values. Identifiers such as column and table names must come from an allowlist (or a driver identifier helper such as psycopg.sql.Identifier)." }
] }
```

## Configuring CORS in Django and FastAPI

```python
# settings.py  (pip install django-cors-headers)
INSTALLED_APPS += ["corsheaders"]

MIDDLEWARE = [
    "corsheaders.middleware.CorsMiddleware",      # as high as possible: before CommonMiddleware
    "django.middleware.security.SecurityMiddleware",
    "django.middleware.common.CommonMiddleware",
    # ...
]

CORS_ALLOWED_ORIGINS = [
    "https://app.example.com",                     # exact scheme + host + port, no trailing slash
]
CORS_ALLOW_CREDENTIALS = True                      # only if the SPA sends cookies
CORS_URLS_REGEX = r"^/api/.*$"                     # don't add CORS headers to admin and other pages
CORS_PREFLIGHT_MAX_AGE = 86400                     # let browsers cache the OPTIONS answer
# Default CORS_ALLOW_HEADERS already includes authorization, content-type and x-csrftoken
```

The middleware must sit above anything that can return a response early (`CommonMiddleware` redirects, for example). Otherwise those responses go out without CORS headers, and the browser reports a CORS error that hides the real status.

```python
# FastAPI / Starlette
from fastapi.middleware.cors import CORSMiddleware

app.add_middleware(
    CORSMiddleware,
    allow_origins=["https://app.example.com"],
    allow_credentials=True,
    allow_methods=["GET", "POST", "PUT", "PATCH", "DELETE"],
    allow_headers=["Authorization", "Content-Type"],
    max_age=86400,
)
```

**The dangerous combination.** It is often said that "allow all origins plus credentials" is harmless because browsers refuse `Access-Control-Allow-Origin: *` with credentials. The browser rule is true, but both libraries work around it. With `CORS_ALLOW_ALL_ORIGINS = True` and `CORS_ALLOW_CREDENTIALS = True`, django-cors-headers **echoes the caller's origin back** instead of sending `*`. Starlette does the same for credentialed requests when `allow_origins=["*"]`. Then *any* website the victim visits can make cookie-authenticated requests to your API and read the responses. Use an explicit list whenever credentials are on.

**Regex origins need anchoring and escaped dots.** `r"^https://\w+\.example\.com$"` is correct. `r"https://.*example.com"` also matches `https://evil-example.com` and `https://example.com.attacker.net`.

**What CORS is not.** It only controls whether *browser JavaScript on another origin may read the response*. `curl`, mobile apps and other servers ignore it, and a "simple" cross-site POST still reaches your server and runs. CORS is not authentication, not rate limiting and not CSRF protection.

**Debug order for "No 'Access-Control-Allow-Origin' header".** Check that the app is installed and the middleware is near the top. Check that the origin matches exactly, including scheme and port. Check whether the response is really a 500 or a redirect (error pages often lack the headers). Check that the preflight `OPTIONS` request is not blocked by an auth layer that demands a token.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-hard-cors-q1", "type": "mcq",
    "prompt": "A Django API sets CORS_ALLOW_ALL_ORIGINS = True and CORS_ALLOW_CREDENTIALS = True and uses session cookies. What can a malicious site do?",
    "options": [
      {"id":"a","text":"Nothing, browsers block wildcard origins with credentials"},
      {"id":"b","text":"Make cookie-authenticated requests and read the responses, because the library reflects the caller's Origin instead of sending *"},
      {"id":"c","text":"Only send GET requests"},
      {"id":"d","text":"Only read public endpoints"}],
    "correct": "b",
    "explanation": "Reflecting any Origin with Allow-Credentials: true satisfies the browser for every site. Always use an explicit allow-list with credentials." }
] }
```

## Server-Side Request Forgery (SSRF)

Any feature that fetches a URL the user supplies (webhooks, "import from URL", link previews, PDF rendering of a page) can be pointed inward. Examples are `http://169.254.169.254/latest/meta-data/` (cloud instance credentials), `http://localhost:6379` (Redis) or an internal admin service. The server makes the request from inside your network.

Defenses, in layers:

1. **Allowlist** destinations when the feature allows it (only `hooks.slack.com`, only your S3 bucket).
2. Allow only `https` (and maybe `http`). Reject `file:`, `gopher:`, `ftp:` and the rest.
3. **Resolve the hostname and reject private addresses**: loopback, private ranges, link-local (which includes the metadata IP), and their IPv6 equivalents.
4. **Connect to the IP you checked.** If you check and then let the HTTP client resolve the name again, a DNS-rebinding attacker answers "public IP" the first time and `127.0.0.1` the second.
5. **Disable redirects**, or re-check every hop, since `https://good.example/redirect?to=http://169.254.169.254` passes a one-time check.
6. Set short timeouts and a response size limit. At the infrastructure level, run fetchers in a network segment with no route to internal services, and require IMDSv2 on AWS.

```python
import ipaddress, socket
from urllib.parse import urlsplit

def resolve_public_ip(url: str) -> str:
    parts = urlsplit(url)
    if parts.scheme not in {"https", "http"} or not parts.hostname:
        raise ValueError("unsupported URL")
    port = parts.port or (443 if parts.scheme == "https" else 80)
    infos = socket.getaddrinfo(parts.hostname, port, proto=socket.IPPROTO_TCP)
    ips = {ipaddress.ip_address(info[4][0]) for info in infos}
    if not ips or any(not ip.is_global for ip in ips):   # rejects private, loopback, link-local, reserved
        raise ValueError("destination not allowed")
    return str(next(iter(ips)))   # pin this IP for the actual connection; send Host/SNI for the name
```

Pinning the IP while keeping TLS verification for the hostname takes some client-specific work. For webhook-heavy products, an egress proxy that enforces these rules (for example Smokescreen) is easier than getting it right in every service.

## Login throttling that actually works

The DRF throttling lesson shows `ScopedRateThrottle`. Two production details are usually missed:

- **Behind a load balancer, `REMOTE_ADDR` is the proxy's IP.** Every user then shares one bucket, so either everyone gets locked out or nobody is limited. Throttle on the real client IP from the forwarded header your proxy sets, and trust only the hop you control. In DRF that is `NUM_PROXIES`. In `django-ratelimit` it is `RATELIMIT_IP_META_KEY`.
- **Key on both IP and account.** Credential stuffing spreads attempts over thousands of IPs, so add a per-username limit. Respond to it with growing delays or a CAPTCHA rather than a hard lockout, because hard lockouts let anyone lock a victim out of their own account.

A detail in `django-ratelimit`: with `block=True` the decorator raises `Ratelimited` before your view runs, so code inside the view that checks `request.limited` never executes. Django turns that exception into a 403 by default. To answer with 429, add `django_ratelimit.middleware.RatelimitMiddleware` and point `RATELIMIT_VIEW` at a view that returns 429 (the setting does nothing without the middleware). Use `block=False` only when the view itself should decide.

## Django security settings, current versions

```python
DEBUG = False
ALLOWED_HOSTS = ["api.example.com"]

SECURE_SSL_REDIRECT = True
SECURE_PROXY_SSL_HEADER = ("HTTP_X_FORWARDED_PROTO", "https")   # only behind a proxy that sets it
SECURE_HSTS_SECONDS = 31536000            # start small (e.g. 3600) and raise once HTTPS is confirmed
SECURE_HSTS_INCLUDE_SUBDOMAINS = True     # only if every subdomain serves HTTPS
SECURE_HSTS_PRELOAD = True                # browser preload lists are hard to leave; opt in deliberately
SECURE_CONTENT_TYPE_NOSNIFF = True        # default True
SECURE_REFERRER_POLICY = "strict-origin-when-cross-origin"   # default "same-origin"
SECURE_CROSS_ORIGIN_OPENER_POLICY = "same-origin"            # default
X_FRAME_OPTIONS = "DENY"                  # default since Django 3.0

SESSION_COOKIE_SECURE = True
CSRF_COOKIE_SECURE = True
SESSION_COOKIE_HTTPONLY = True            # default True
CSRF_TRUSTED_ORIGINS = ["https://app.example.com"]   # needed for cross-origin unsafe requests
```

Corrections to settings lists you may find in older notes:

- `SECURE_BROWSER_XSS_FILTER` was **removed in Django 4.0**. The `X-XSS-Protection` header it set is obsolete. Modern browsers dropped the filter, and the old filter could itself be abused. Omit the header or send `X-XSS-Protection: 0`, and rely on output escaping and CSP.
- **CSP:** Django 6.0 added built-in Content-Security-Policy support (the `SECURE_CSP` setting with `ContentSecurityPolicyMiddleware`). On older versions, use the `django-csp` package.
- `Permissions-Policy` is not set by Django. Add it at the proxy or with a small middleware if you need it.
- HSTS is sticky. Once a browser has seen a year-long `max-age`, you cannot go back to HTTP for that domain. That is why you roll it out gradually.

Run `python manage.py check --deploy` in CI against production settings so a regression fails the build.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-hard-settings-q1", "type": "mcq",
    "prompt": "An old checklist says to set SECURE_BROWSER_XSS_FILTER = True. What is the current guidance?",
    "options": [
      {"id":"a","text":"Keep it, it is the main XSS defense"},
      {"id":"b","text":"The setting was removed in Django 4.0 and the X-XSS-Protection header is obsolete; rely on escaping and CSP"},
      {"id":"c","text":"Replace it with X_FRAME_OPTIONS"},
      {"id":"d","text":"Set it in CORS settings instead"}],
    "correct": "b",
    "explanation": "Browsers removed their XSS auditors, so the header does nothing useful (or harm). Escaping output and a CSP are the real defenses." },
  { "id": "ip45-be-hard-ssrf-q1", "type": "mcq",
    "prompt": "A link-preview feature validates that the URL's hostname resolves to a public IP, then calls requests.get(url). What can still go wrong?",
    "options": [
      {"id":"a","text":"Nothing, the check is sufficient"},
      {"id":"b","text":"DNS rebinding (the second resolution returns an internal IP) or a redirect to an internal address; pin the checked IP and disable or re-check redirects"},
      {"id":"c","text":"CORS will block the request"},
      {"id":"d","text":"CSRF tokens are missing"}],
    "correct": "b",
    "explanation": "The check and the connection resolve the name separately, and redirects are followed after the check. Both must be closed." }
] }
```

## Key takeaways

- Know the web Top 10 alongside the API Top 10, and the Django control for each item.
- ORM safety ends at raw SQL, quoted placeholders, identifiers, user-controlled `order_by` or `filter(**kwargs)` keys, and `LIKE` wildcards. Pass params, allowlist identifiers and filter names.
- `CorsMiddleware` goes at the top. Use exact origins, and anchored regexes with escaped dots. "Allow all" plus credentials reflects any origin, so never combine them. CORS protects browser users only.
- SSRF: allowlist, scheme check, reject non-global IPs, pin the resolved IP, no blind redirects, isolated egress.
- Throttle logins on the real client IP and on the account. With `django-ratelimit`, `block=True` raises before the view runs.
- Current Django: no `SECURE_BROWSER_XSS_FILTER`, CSP is built in from 6.0, roll out HSTS gradually, and run `check --deploy` in CI.
