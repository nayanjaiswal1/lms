---
kind: lesson
id_key: interview-prep-45/note-drf-auth-production
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: DRF Authentication, Permissions, Throttling and Production"
position: 25
estimated_minutes: 25
source:
    - auth.md
    - drf.md
---

DRF security and production hardening in one place. It builds on the generic API security lesson (backend-apis) and the request lifecycle (position 1); this adds DRF's concrete classes, settings and the traps interviewers probe.

## The request pipeline and authentication classes

Order: authentication, then permissions (403 on failure), then throttling (429), then the view. An authentication failure produces 401 with a `WWW-Authenticate` header when the first authenticator defines `authenticate_header()`; otherwise it is 403. Authentication sets `request.user` and `request.auth` but does not reject by itself; the first authenticator that returns non-`None` wins, otherwise the user is `AnonymousUser` (configurable via `UNAUTHENTICATED_USER`).

| Class | How it works | Use for |
|---|---|---|
| `BasicAuthentication` | `Authorization: Basic base64(user:pass)` | dev/testing only |
| `SessionAuthentication` | Django session cookie; CSRF enforced on unsafe methods | same-origin browser apps, browsable API |
| `TokenAuthentication` | `Authorization: Token <key>`; one token per user in `authtoken_token` | mobile/CLI |
| `JWTAuthentication` (SimpleJWT) | `Authorization: Bearer <access>`; expiring | SPAs, production |
| `RemoteUserAuthentication` | delegates to `RemoteUserBackend`; web server sets the user (Kerberos/LDAP via nginx/Apache headers) | SSO |

```knowledge-check
{ "questions": [
  { "id": "ip45-auth-pipe-q1", "type": "mcq",
    "prompt": "A valid user lacks the permission for an endpoint. Which status do they get?",
    "options": [
      {"id": "a", "text": "401"},
      {"id": "b", "text": "403"},
      {"id": "c", "text": "429"},
      {"id": "d", "text": "404"}
    ],
    "correct": "b",
    "explanation": "Authenticated but not permitted is 403; 401 means credentials missing/invalid; 429 is throttling." },
  { "id": "ip45-auth-pipe-q2", "type": "mcq",
    "prompt": "What does an authentication class do when it does not recognise the request?",
    "options": [
      {"id": "a", "text": "Raises AuthenticationFailed"},
      {"id": "b", "text": "Returns None so the next authenticator is tried"},
      {"id": "c", "text": "Returns False"},
      {"id": "d", "text": "Sets AnonymousUser immediately"}
    ],
    "correct": "b",
    "explanation": "None means not my scheme; raising AuthenticationFailed means my scheme but bad credentials and ends the chain with 401." },
  { "id": "ip45-auth-pipe-q3", "type": "mcq",
    "prompt": "Which class is the usual choice for a browser SPA in production needing token expiry?",
    "options": [
      {"id": "a", "text": "BasicAuthentication"},
      {"id": "b", "text": "JWT (SimpleJWT) Bearer"},
      {"id": "c", "text": "RemoteUserAuthentication"},
      {"id": "d", "text": "TokenAuthentication, because it expires"}
    ],
    "correct": "b",
    "explanation": "DRF's built-in tokens never expire by default; JWT access tokens are short-lived with refresh." }
] }
```

## Token authentication and custom authenticators

Token setup: add `rest_framework.authtoken` to `INSTALLED_APPS` and run `migrate`; create tokens with `Token.objects.get_or_create(user=user)`; expose `obtain_auth_token` at `path("api/token/", obtain_auth_token)`. Tokens never expire by default.

```text
class LoginView(APIView):
    permission_classes = [AllowAny]; authentication_classes = []
    def post(self, request):
        user = authenticate(username=request.data["username"], password=request.data["password"])
        if not user:
            return Response({"error": "Invalid credentials"}, status=400)
        token, _ = Token.objects.get_or_create(user=user)
        return Response({"token": token.key})

class LogoutView(APIView):
    def post(self, request):
        request.user.auth_token.delete()
        return Response(status=204)
```

Custom authentication: subclass `BaseAuthentication`. `authenticate()` returns `None` to skip, `(user, auth)` on success, or raises `AuthenticationFailed` for an immediate 401. `authenticate_header()` returns the scheme (e.g. `'X-API-Key'`) so 401 includes `WWW-Authenticate`.

```text
class ApiKeyAuthentication(BaseAuthentication):
    def authenticate(self, request):
        key = request.headers.get("X-API-Key")
        if not key:
            return None
        try:
            user = User.objects.get(profile__api_key=key)
        except User.DoesNotExist:
            raise AuthenticationFailed("Invalid API key")
        return (user, key)
    def authenticate_header(self, request):
        return "X-API-Key"
```

Setting auth: globally `REST_FRAMEWORK["DEFAULT_AUTHENTICATION_CLASSES"]`; per view `authentication_classes = [...]`; function views `@api_view` plus `@authentication_classes([...])`.

```knowledge-check
{ "questions": [
  { "id": "ip45-auth-token-q1", "type": "mcq",
    "prompt": "Why does LoginView set authentication_classes = []?",
    "options": [
      {"id": "a", "text": "So a stale or bad token header does not fail the login request before it runs (and session CSRF is skipped)"},
      {"id": "b", "text": "To disable permissions"},
      {"id": "c", "text": "It is required by Token"},
      {"id": "d", "text": "To speed the response"}
    ],
    "correct": "a",
    "explanation": "Login is anonymous by nature; running authenticators could reject or demand CSRF before credentials are even checked." },
  { "id": "ip45-auth-token-q2", "type": "mcq",
    "prompt": "A custom authenticator should raise AuthenticationFailed when:",
    "options": [
      {"id": "a", "text": "The header is absent"},
      {"id": "b", "text": "The header is present but the credential is invalid"},
      {"id": "c", "text": "The user is anonymous"},
      {"id": "d", "text": "Always"}
    ],
    "correct": "b",
    "explanation": "Absent means return None so other authenticators can try; present-but-wrong is a definite failure." }
] }
```

## Permissions

`has_permission` is evaluated on every permission class (all must pass). `has_object_permission` runs only when `check_object_permissions(request, obj)` is called, which `get_object()` does automatically; a custom `get_object` must call it manually.

Built-ins: `AllowAny`; `IsAuthenticated`; `IsAdminUser` (checks `is_staff`); `IsAuthenticatedOrReadOnly`; `DjangoModelPermissions` (needs a `queryset`; GET none or view, POST `add_`, PUT/PATCH `change_`, DELETE `delete_`); `DjangoModelPermissionsOrAnonReadOnly`; `DjangoObjectPermissions` (needs django-guardian).

```text
class IsOwnerOrReadOnly(BasePermission):
    def has_object_permission(self, request, view, obj):
        return request.method in SAFE_METHODS or obj.owner == request.user

class WhitelistedIPPermission(BasePermission):
    def has_permission(self, request, view):
        return request.META["REMOTE_ADDR"] in settings.ALLOWED_IPS

class IsSupervisor(BasePermission):
    message = "Supervisors only."
    def has_permission(self, request, view):
        return request.user.groups.filter(name="supervisor").exists()
```

Combining: a list means AND; `|` is OR and `&` is AND (operators since DRF 3.9), e.g. `permission_classes = [(IsAuthenticated & IsOwnerOrReadOnly) | IsAdminUser]`. Set defaults in `DEFAULT_PERMISSION_CLASSES`, override per view, via `@permission_classes`, or in a ViewSet's `get_permissions` branching on `self.action`. Secure-by-default: set global `IsAuthenticated` and opt out with `AllowAny`.

Real-world setups: public-read/auth-write uses `IsAuthenticatedOrReadOnly`; fully private uses `IsAuthenticated`; mixed keeps the default private and gives `PublicStatsView` `permission_classes = [AllowAny]` and `authentication_classes = []`.

```knowledge-check
{ "questions": [
  { "id": "ip45-auth-perm-q1", "type": "mcq",
    "prompt": "IsOwnerOrReadOnly.has_object_permission is never called in your custom get_object. Why?",
    "options": [
      {"id": "a", "text": "You did not call self.check_object_permissions(request, obj)"},
      {"id": "b", "text": "SAFE_METHODS blocks it"},
      {"id": "c", "text": "has_permission overrides it"},
      {"id": "d", "text": "DRF caches permissions"}
    ],
    "correct": "a",
    "explanation": "Only the default get_object() triggers object permission checks automatically." },
  { "id": "ip45-auth-perm-q2", "type": "mcq",
    "prompt": "permission_classes = [A, B] means:",
    "options": [
      {"id": "a", "text": "A or B must pass"},
      {"id": "b", "text": "Both A and B must pass"},
      {"id": "c", "text": "Only A is checked"},
      {"id": "d", "text": "B overrides A"}
    ],
    "correct": "b",
    "explanation": "A list is AND; use the | operator for OR." },
  { "id": "ip45-auth-perm-q3", "type": "mcq",
    "prompt": "IsAdminUser checks which attribute?",
    "options": [
      {"id": "a", "text": "is_superuser"},
      {"id": "b", "text": "is_staff"},
      {"id": "c", "text": "is_active"},
      {"id": "d", "text": "groups"}
    ],
    "correct": "b",
    "explanation": "IsAdminUser is true for user.is_staff." },
  { "id": "ip45-auth-perm-q4", "type": "mcq",
    "prompt": "What does DjangoModelPermissions require on the view?",
    "options": [
      {"id": "a", "text": "A queryset attribute (to derive the model)"},
      {"id": "b", "text": "django-guardian"},
      {"id": "c", "text": "A throttle scope"},
      {"id": "d", "text": "A router"}
    ],
    "correct": "a",
    "explanation": "It maps HTTP methods to add/change/delete model permissions using the queryset's model; guardian is for per-object permissions." }
] }
```

## Throttling

Built-ins: `AnonRateThrottle` (keyed by IP), `UserRateThrottle` (keyed by user id), `ScopedRateThrottle` (set `throttle_scope = "login"` on a view).

```text
REST_FRAMEWORK = {
  "DEFAULT_THROTTLE_CLASSES": ["rest_framework.throttling.AnonRateThrottle",
                               "rest_framework.throttling.UserRateThrottle"],
  "DEFAULT_THROTTLE_RATES": {"anon": "100/day", "user": "1000/day",
                             "login": "5/min", "uploads": "10/hour"},
}

class BurstRateThrottle(UserRateThrottle):     scope = "burst"       # "60/min"
class SustainedRateThrottle(UserRateThrottle): scope = "sustained"   # "1000/day"
```

Exceeding a rate returns 429; adjust rates when clients hit it.

```knowledge-check
{ "questions": [
  { "id": "ip45-auth-throttle-q1", "type": "mcq",
    "prompt": "To limit only the login endpoint to 5 requests/min you use:",
    "options": [
      {"id": "a", "text": "ScopedRateThrottle with throttle_scope='login' and a 'login': '5/min' rate"},
      {"id": "b", "text": "AnonRateThrottle globally"},
      {"id": "c", "text": "A permission class"},
      {"id": "d", "text": "CONN_MAX_AGE"}
    ],
    "correct": "a",
    "explanation": "Scoped throttles look up the rate by the view's scope name in DEFAULT_THROTTLE_RATES." },
  { "id": "ip45-auth-throttle-q2", "type": "mcq",
    "prompt": "What identifies an anonymous client for AnonRateThrottle?",
    "options": [
      {"id": "a", "text": "User id"},
      {"id": "b", "text": "The client IP address"},
      {"id": "c", "text": "Session key"},
      {"id": "d", "text": "Token"}
    ],
    "correct": "b",
    "explanation": "Anonymous requests are keyed by IP (behind a proxy this needs correct forwarded-header handling)." }
] }
```

## JWT with SimpleJWT and session auth

```text
# pip install djangorestframework-simplejwt
REST_FRAMEWORK = {"DEFAULT_AUTHENTICATION_CLASSES": [
    "rest_framework_simplejwt.authentication.JWTAuthentication"]}
SIMPLE_JWT = {
    "ACCESS_TOKEN_LIFETIME": timedelta(minutes=15),
    "REFRESH_TOKEN_LIFETIME": timedelta(days=7),
    "ROTATE_REFRESH_TOKENS": True,
    "BLACKLIST_AFTER_ROTATION": True,
    "AUTH_HEADER_TYPES": ("Bearer",),
}
urlpatterns = [
    path("api/token/", TokenObtainPairView.as_view()),         # POST -> access + refresh
    path("api/token/refresh/", TokenRefreshView.as_view()),
    path("api/token/verify/", TokenVerifyView.as_view()),
]
```

Flow: POST username/password, get `access` + `refresh`; send `Authorization: Bearer <access>`; when it expires, POST the refresh token for a new access token. Custom claims: subclass `TokenObtainPairSerializer`, override `get_token(cls, user)` to add `token["role"]` and `token["email"]`, and point a `TokenObtainPairView` subclass's `serializer_class` at it.

Session auth uses Django `login()`/`logout()`. DRF enforces CSRF for session-authenticated unsafe requests, so AJAX/fetch must send the `X-CSRFToken` header (value from the `csrftoken` cookie) and `credentials: "same-origin"`:

```text
const csrf = getCookie("csrftoken");
fetch("/api/notes/", {
  method: "POST", credentials: "same-origin",
  headers: {"X-CSRFToken": csrf, "Content-Type": "application/json"},
  body: JSON.stringify(data),
});
```

Decision tree: no auth means `AllowAny`; browser same-origin means Session; need expiry means JWT; otherwise Token. Debug by status: 401 check header format, 403 check permission classes, 429 adjust rates.

```knowledge-check
{ "questions": [
  { "id": "ip45-auth-jwt-q1", "type": "mcq",
    "prompt": "What do ROTATE_REFRESH_TOKENS plus BLACKLIST_AFTER_ROTATION achieve?",
    "options": [
      {"id": "a", "text": "Each refresh issues a new refresh token and invalidates the old one, limiting stolen-token reuse"},
      {"id": "b", "text": "Access tokens never expire"},
      {"id": "c", "text": "Tokens are encrypted"},
      {"id": "d", "text": "Logins are throttled"}
    ],
    "correct": "a",
    "explanation": "Rotation plus blacklisting makes refresh tokens single-use." },
  { "id": "ip45-auth-jwt-q2", "type": "mcq",
    "prompt": "A fetch POST with session auth returns 403 CSRF failed. The fix:",
    "options": [
      {"id": "a", "text": "Send X-CSRFToken from the csrftoken cookie with credentials: 'same-origin'"},
      {"id": "b", "text": "Switch to GET"},
      {"id": "c", "text": "Remove permissions"},
      {"id": "d", "text": "Add a throttle"}
    ],
    "correct": "a",
    "explanation": "SessionAuthentication enforces CSRF on unsafe methods; Token and JWT do not use cookies and are not subject to it." },
  { "id": "ip45-auth-jwt-q3", "type": "mcq",
    "prompt": "How do you add a role claim to the JWT payload?",
    "options": [
      {"id": "a", "text": "Subclass TokenObtainPairSerializer and override get_token"},
      {"id": "b", "text": "Edit SIMPLE_JWT['ROLE']"},
      {"id": "c", "text": "Set it in the permission class"},
      {"id": "d", "text": "Add it to the URL"}
    ],
    "correct": "a",
    "explanation": "get_token builds the token; add your claims there and point the obtain view's serializer_class to it." }
] }
```

## Production: reverse proxy, TextChoices and safe errors

Behind a TLS-terminating proxy Django only sees plain HTTP, so `request.is_secure()`, redirects and absolute URLs are wrong unless you trust the forwarded header:

```text
SECURE_PROXY_SSL_HEADER = ("HTTP_X_FORWARDED_PROTO", "https")   # trust X-Forwarded-Proto
CSRF_TRUSTED_ORIGINS = ["https://app.example.com"]               # cross-domain frontend
```

```text
# nginx
proxy_set_header X-Forwarded-Proto $scheme;
```

Only enable the header when the proxy always sets it (otherwise clients can spoof it).

`TextChoices` members are `str` subclasses: compare directly (`status == Status.ACTIVE`), no `.value` needed.

Sanitise errors: never return `str(err)` to clients. It leaks internals and enables log forging.

```text
# anti-pattern
except Exception as err:
    error_message = str(err)
    logger.error(error_message)
    return create_api_response(message="An unexpected error occurred",
                               http_status=500, errors={"detail": error_message})
```

Log the exception server-side (with context) and return a generic message or a structured error object (a class serialised to JSON) instead of ad-hoc strings. Validate and normalise input at the boundary first:

```text
email = row_data.get("Email", "").strip().lower()
if not is_valid_email(email):
    error_msg = f"Invalid email format in row {row_idx}: {email}"
```

`transaction.atomic` rolls back every write if an exception escapes the block; see the transactions lesson (21).

```knowledge-check
{ "questions": [
  { "id": "ip45-prod-proxy-q1", "type": "mcq",
    "prompt": "Why set SECURE_PROXY_SSL_HEADER behind nginx?",
    "options": [
      {"id": "a", "text": "Django only sees HTTP from the proxy, so it must trust X-Forwarded-Proto to know the original scheme was https"},
      {"id": "b", "text": "To enable gzip"},
      {"id": "c", "text": "To disable CSRF"},
      {"id": "d", "text": "To speed static files"}
    ],
    "correct": "a",
    "explanation": "Without it, is_secure() is False and secure-cookie/redirect/absolute-URL logic misbehaves. Only trust it if the proxy overwrites the header." },
  { "id": "ip45-prod-err-q1", "type": "mcq",
    "prompt": "Why is errors={'detail': str(err)} in a 500 response a problem?",
    "options": [
      {"id": "a", "text": "It leaks internals to clients and can enable log forging; log server-side and return a generic message"},
      {"id": "b", "text": "It is slow"},
      {"id": "c", "text": "JSON cannot hold strings"},
      {"id": "d", "text": "It breaks transactions"}
    ],
    "correct": "a",
    "explanation": "Exception text can contain SQL, paths or user-controlled data." },
  { "id": "ip45-prod-choices-q1", "type": "mcq",
    "prompt": "With class Status(models.TextChoices), how do you compare a field?",
    "options": [
      {"id": "a", "text": "obj.status == Status.ACTIVE (members are str subclasses)"},
      {"id": "b", "text": "obj.status == Status.ACTIVE.value only"},
      {"id": "c", "text": "obj.status is Status.ACTIVE"},
      {"id": "d", "text": "str(obj.status) == Status"}
    ],
    "correct": "a",
    "explanation": "TextChoices members compare equal to their string values, so .value is unnecessary." }
] }
```

## Best practices and multi-tenant feature flags

Why best practices exist: they control complexity, prevent performance degradation, cut technical debt, enforce consistency, reduce regressions and keep code readable and testable.

DRF/API practices:
- A consistent, versionable API surface.
- Avoid N+1: `select_related` for FK/O2O, `prefetch_related` for reverse/M2M.
- Thin views; logic in services or serializers.
- Guard data exposure through explicit serializer fields and scoped querysets.
- Stable frontend/backend contracts: standard error shapes, shared validation, and clear API specs so teams can work in parallel.

Multi-tenant feature flags use a sparse override pattern: tenant tables are empty by default and rows exist only for overrides. Evaluation order: tenant override, then central default, then `False`. Keep a YAML file as the source of truth, cache evaluation per request, use a MurmurHash of the tenant/user id for percentage rollouts, and combine flags with ABAC/state-based access control. Write audit logs asynchronously so they never slow the request.

```knowledge-check
{ "questions": [
  { "id": "ip45-prod-flags-q1", "type": "mcq",
    "prompt": "In a sparse-override feature flag design, what is the evaluation order?",
    "options": [
      {"id": "a", "text": "Tenant override, then central default, then False"},
      {"id": "b", "text": "Central default, then tenant override"},
      {"id": "c", "text": "Always False"},
      {"id": "d", "text": "Random"}
    ],
    "correct": "a",
    "explanation": "Rows exist only for tenants that deviate; everyone else inherits the central default, and an unknown flag is off." },
  { "id": "ip45-prod-flags-q2", "type": "mcq",
    "prompt": "Why hash (MurmurHash) the id for percentage rollouts?",
    "options": [
      {"id": "a", "text": "Deterministic bucketing: the same tenant/user stays in or out as the percentage grows"},
      {"id": "b", "text": "For encryption"},
      {"id": "c", "text": "To avoid caching"},
      {"id": "d", "text": "To order flags"}
    ],
    "correct": "a",
    "explanation": "A stable hash gives consistent assignment without storing per-user state." }
] }
```

## Key takeaways

- Pipeline: authentication, permissions (403), throttling (429), then view; 401 comes with `WWW-Authenticate`. Authenticators return `None` to skip and raise `AuthenticationFailed` to stop.
- Choose by client: Session (same-origin, CSRF), Token (simple/mobile, never expires), JWT (SPAs, short-lived plus rotating refresh), RemoteUser (SSO).
- Permissions are ANDed in a list; `|` and `&` compose; object permissions only run through `check_object_permissions`; default global `IsAuthenticated` and opt out.
- Throttle with Anon/User/Scoped classes and `DEFAULT_THROTTLE_RATES`; 429 on excess.
- Behind a proxy set `SECURE_PROXY_SSL_HEADER` and `CSRF_TRUSTED_ORIGINS`; never return `str(err)`; log server-side and return structured errors.
- Feature flags: sparse tenant overrides, central default, safe `False` fallback, deterministic hashing for rollouts.
