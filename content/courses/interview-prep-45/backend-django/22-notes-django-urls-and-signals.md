---
kind: lesson
id_key: interview-prep-45/note-django-urls-signals
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: Django URL Routing and Signals"
position: 22
estimated_minutes: 25
source:
    - urls.md
    - signals.md
---

Two framework mechanisms that come up constantly in Django interviews: how a URL becomes a view, and how decoupled code reacts to events. The request lifecycle lesson (position 1) shows where URL resolution sits; the caching lesson (position 4) uses `post_save`/`post_delete` receivers for invalidation. This lesson covers the rest of both topics.

## URL configuration concepts and request flow

| Concept | What it is |
|---|---|
| Root URL conf | `ROOT_URLCONF`, the entry-point urls module |
| `include()` | mounts an app's urls under a prefix |
| Namespace | `app_name:url_name`, avoids name clashes |
| Router | auto-generates URLs for ViewSets |
| Manual `path()` | explicit URL to view mapping |
| View vs ViewSet | one class per HTTP verb vs one class of actions |

Flow: root `urls.py` matches the prefix, `include()` hands the remainder to the app's `urls.py`, the pattern resolves to a view, the view returns a response. Patterns are checked top to bottom and the first match wins. Internally `resolve()` walks `URLResolver` (include) and `URLPattern` (leaf) objects and returns a `ResolverMatch` (view, args, kwargs, app_name, namespace); no match raises `Resolver404`.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-urlflow-q1", "type": "mcq",
    "prompt": "Which setting names the module Django loads first to resolve URLs?",
    "options": [
      {"id": "a", "text": "ROOT_URLCONF"},
      {"id": "b", "text": "URL_MODULE"},
      {"id": "c", "text": "INSTALLED_APPS"},
      {"id": "d", "text": "MIDDLEWARE"}
    ],
    "correct": "a",
    "explanation": "ROOT_URLCONF points to the root urls module; include() chains to app-level ones." },
  { "id": "ip45-django-urlflow-q2", "type": "mcq",
    "prompt": "What happens when two patterns could both match a path?",
    "options": [
      {"id": "a", "text": "The most specific wins"},
      {"id": "b", "text": "The first one in the list wins"},
      {"id": "c", "text": "Django raises an error"},
      {"id": "d", "text": "The last one wins"}
    ],
    "correct": "b",
    "explanation": "Resolution is a top-to-bottom scan that stops at the first match, so order matters." }
] }
```

## include(), namespaces and reverse()

`include()` strips the matched prefix and passes the remainder to the app's urls. Namespacing: set `app_name = "users"` in the app's `urls.py` (preferred) or use `include(("users.urls", "users"))`.

```text
reverse("users:detail", kwargs={"pk": 5})
{% url 'users:detail' pk=user.pk %}
```

DRF's `rest_framework.reverse.reverse` takes a `request` and returns an absolute URL. Gotchas: `include("users.urls", namespace="users")` without `app_name` raises `ImproperlyConfigured`; the same URL name in two apps without namespaces reverses to the wrong one silently (the last one wins).

```knowledge-check
{ "questions": [
  { "id": "ip45-django-ns-q1", "type": "mcq",
    "prompt": "Two apps both define a URL named 'detail' with no namespaces. What does reverse('detail') do?",
    "options": [
      {"id": "a", "text": "Raises an error"},
      {"id": "b", "text": "Silently resolves to whichever was registered last"},
      {"id": "c", "text": "Returns both URLs"},
      {"id": "d", "text": "Returns the first"}
    ],
    "correct": "b",
    "explanation": "Without namespaces the later name overrides the earlier, which is a classic silent bug." },
  { "id": "ip45-django-ns-q2", "type": "mcq",
    "prompt": "include('users.urls', namespace='users') fails when users/urls.py:",
    "options": [
      {"id": "a", "text": "Has no app_name"},
      {"id": "b", "text": "Has a router"},
      {"id": "c", "text": "Uses path()"},
      {"id": "d", "text": "Is empty"}
    ],
    "correct": "a",
    "explanation": "An app namespace requires app_name; otherwise ImproperlyConfigured is raised." }
] }
```

## Path converters, path() vs re_path() and custom converters

Built-in converters: `str` (default, no slash), `int`, `slug`, `uuid`, `path` (matches slashes, e.g. `files/<path:filepath>/`). `path()` arrived in Django 2.0; `re_path()` is for regex patterns.

Custom converter:

```text
class FourDigitYearConverter:
    regex = "[0-9]{4}"
    def to_python(self, value): return int(value)
    def to_url(self, value): return "%04d" % value

register_converter(FourDigitYearConverter, "yyyy")
path("articles/<yyyy:year>/", views.year_archive)
```

Extra kwargs: a third argument dict, `path("report/", views.report, {"fmt": "pdf"})`; if the dict has the same key as a captured group, the extra kwarg wins.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-conv-q1", "type": "mcq",
    "prompt": "Which converter matches a value containing slashes?",
    "options": [
      {"id": "a", "text": "str"},
      {"id": "b", "text": "slug"},
      {"id": "c", "text": "path"},
      {"id": "d", "text": "int"}
    ],
    "correct": "c",
    "explanation": "str stops at '/', path includes slashes." },
  { "id": "ip45-django-conv-q2", "type": "mcq",
    "prompt": "A custom converter must define:",
    "options": [
      {"id": "a", "text": "regex, to_python and to_url"},
      {"id": "b", "text": "only regex"},
      {"id": "c", "text": "match and render"},
      {"id": "d", "text": "get and post"}
    ],
    "correct": "a",
    "explanation": "regex matches, to_python converts the captured string to a Python value, to_url converts back for reverse(); then register_converter." }
] }
```

## Routers vs path(), and which view needs which URL

- ModelViewSet, ReadOnlyModelViewSet and mixin-based GenericViewSets use a Router (restrict verbs with `http_method_names`).
- APIView, GenericAPIView plus mixins, `@api_view`, and TemplateView/ListView/DetailView/RedirectView use `path()`.
- You can mix both: `urlpatterns = [path("users/me/", MeView.as_view()), *router.urls]`. Put `users/me/` before `<pk>`; a `<str:username>` pattern above it makes `/users/me/` route to the wrong view (the detail pattern matches `me` as the username).
- `DefaultRouter` generates list/create/retrieve/update/partial_update/destroy, `@action` routes and an API root; `SimpleRouter` has no API root; `SimpleRouter(trailing_slash=False)` drops the slash.
- `basename` is required when the ViewSet has no class-level `queryset`; it yields `user-list` and `user-detail`.
- Registering the same ViewSet twice needs distinct `basename`s.

Common mistakes: a ModelViewSet without a model/queryset, `path()` for plain CRUD you could route, wrong ordering, missing `basename`.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-router-q1", "type": "mcq",
    "prompt": "Why can GET /users/me/ return 404 even though a MeView exists?",
    "options": [
      {"id": "a", "text": "A broader pattern like <str:username>/ listed above it matched first"},
      {"id": "b", "text": "Routers disable path()"},
      {"id": "c", "text": "me is a reserved word"},
      {"id": "d", "text": "APPEND_SLASH is on"}
    ],
    "correct": "a",
    "explanation": "First match wins, so specific literals must come before parameterised routes." },
  { "id": "ip45-django-router-q2", "type": "mcq",
    "prompt": "When must router.register() be given an explicit basename?",
    "options": [
      {"id": "a", "text": "Always"},
      {"id": "b", "text": "When the ViewSet has no class-level queryset to derive it from"},
      {"id": "c", "text": "Only with SimpleRouter"},
      {"id": "d", "text": "Never"}
    ],
    "correct": "b",
    "explanation": "The router derives the basename from queryset.model; without one (for example get_queryset only) you must supply it." },
  { "id": "ip45-django-router-q3", "type": "mcq",
    "prompt": "Which router adds an API root view?",
    "options": [
      {"id": "a", "text": "SimpleRouter"},
      {"id": "b", "text": "DefaultRouter"},
      {"id": "c", "text": "Both"},
      {"id": "d", "text": "Neither"}
    ],
    "correct": "b",
    "explanation": "DefaultRouter adds the root view and format-suffix patterns; SimpleRouter does not." }
] }
```

## Versioning, APPEND_SLASH and resolution pitfalls

Versioning: mount `api/v1/` and `api/v2/` with their own `include()` and namespaces; DRF `URLPathVersioning` sets `request.version`; use separate modules for major breaking changes.

`APPEND_SLASH=True` with `CommonMiddleware` redirects `/users` to `/users/` with a 301, costing two round trips; keep trailing slashes consistent, or set `APPEND_SLASH=False`.

One-liner answers: urls.py maps paths to views via `ROOT_URLCONF`; `path` for simple converters, `re_path` for regex; `include` composes apps; namespaces avoid collisions; Router for ViewSets, `path()` for APIViews; `@action` adds custom routes (`detail=True` for `/<pk>/name/`, `detail=False` for `/name/`).

```knowledge-check
{ "questions": [
  { "id": "ip45-django-ver-q1", "type": "mcq",
    "prompt": "Why can APPEND_SLASH hurt API clients?",
    "options": [
      {"id": "a", "text": "A missing slash triggers a 301 redirect, so each call costs two round trips (and POST bodies are lost)"},
      {"id": "b", "text": "It disables CSRF"},
      {"id": "c", "text": "It removes slashes from URLs"},
      {"id": "d", "text": "It caches 404s"}
    ],
    "correct": "a",
    "explanation": "Be consistent about trailing slashes or disable APPEND_SLASH for API prefixes." },
  { "id": "ip45-django-ver-q2", "type": "mcq",
    "prompt": "What does DRF URLPathVersioning set?",
    "options": [
      {"id": "a", "text": "request.version, taken from the URL path"},
      {"id": "b", "text": "The Accept header"},
      {"id": "c", "text": "A cookie"},
      {"id": "d", "text": "settings.VERSION"}
    ],
    "correct": "a",
    "explanation": "The version captured from the path (for example /v1/) is exposed as request.version." }
] }
```

## Signals: concepts, built-ins and a first example

The observer pattern: a `Signal` is sent by a `sender`, handled by `receiver` functions registered with `@receiver`.

Built-ins: `pre_save`, `post_save`, `pre_delete`, `post_delete`; auth signals `user_logged_in`, `user_logged_out`, `user_login_failed`; request signals `request_started`, `request_finished`, `got_request_exception`.

```text
@receiver(post_save, sender=User)
def create_profile(sender, instance, created, **kwargs):
    if created:
        Profile.objects.create(user=instance)
```

| | `pre_save` | `post_save` |
|---|---|---|
| Use for | modifying data before it is written | side effects after the write |
| `pk` | may be None | always set |

```knowledge-check
{ "questions": [
  { "id": "ip45-django-sig-q1", "type": "mcq",
    "prompt": "In a post_save receiver, how do you run logic only on first creation?",
    "options": [
      {"id": "a", "text": "Check the created argument"},
      {"id": "b", "text": "Check instance.pk is None"},
      {"id": "c", "text": "Use pre_save"},
      {"id": "d", "text": "Compare with sender"}
    ],
    "correct": "a",
    "explanation": "post_save passes created=True for inserts; pk is always set in post_save." },
  { "id": "ip45-django-sig-q2", "type": "mcq",
    "prompt": "Which signal should adjust a field value before it is written?",
    "options": [
      {"id": "a", "text": "post_save"},
      {"id": "b", "text": "pre_save"},
      {"id": "c", "text": "post_delete"},
      {"id": "d", "text": "request_started"}
    ],
    "correct": "b",
    "explanation": "pre_save runs before the INSERT/UPDATE, so changes are persisted. (pk may still be None.)" }
] }
```

## Custom signals and registration in AppConfig.ready()

```text
order_placed = Signal()
order_placed.send(sender=Order, order_id=123)

@receiver(order_placed)
def notify(sender, order_id, **kwargs): ...
```

Register receivers by importing the signals module in `AppConfig.ready()`:

```text
class OrdersConfig(AppConfig):
    name = "orders"
    def ready(self):
        import orders.signals  # noqa
```

Key points: signals are synchronous in the same thread and request; always accept `**kwargs`; avoid heavy logic; they suit cross-app communication, but overuse makes the code hard to trace. Alternatives: override `save()`, or Celery for async work.

`dispatch_uid` prevents double registration (for example a module imported twice). `m2m_changed` uses an `action` argument (`post_add`, ...) and `sender=Order.items.through`.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-sigreg-q1", "type": "mcq",
    "prompt": "Where do you import signals.py so receivers get registered?",
    "options": [
      {"id": "a", "text": "AppConfig.ready()"},
      {"id": "b", "text": "models.py __init__"},
      {"id": "c", "text": "settings.py"},
      {"id": "d", "text": "wsgi.py only"}
    ],
    "correct": "a",
    "explanation": "ready() runs once apps are loaded, making it the standard place to import the signals module." },
  { "id": "ip45-django-sigreg-q2", "type": "mcq",
    "prompt": "What is dispatch_uid for?",
    "options": [
      {"id": "a", "text": "Preventing the same receiver from being registered twice"},
      {"id": "b", "text": "Ordering receivers"},
      {"id": "c", "text": "Making signals async"},
      {"id": "d", "text": "Setting the sender"}
    ],
    "correct": "a",
    "explanation": "A unique identifier makes connect() idempotent when a module is imported more than once." },
  { "id": "ip45-django-sigreg-q3", "type": "mcq",
    "prompt": "Which signal fires for ManyToMany add/remove on an Order.items relation?",
    "options": [
      {"id": "a", "text": "post_save"},
      {"id": "b", "text": "m2m_changed with sender=Order.items.through"},
      {"id": "c", "text": "pre_delete"},
      {"id": "d", "text": "request_finished"}
    ],
    "correct": "b",
    "explanation": "m2m_changed carries an action (pre_add, post_add, ...) and uses the through model as sender." }
] }
```

## Signal pitfalls and when not to use signals

- Recursion: calling `instance.save()` inside a `post_save` receiver retriggers it. Use a guard flag, an `update_fields` early return, or disconnect and reconnect.
- Receiver order is not guaranteed.
- Signals run inside the transaction, so side effects that must happen only after commit belong in `transaction.on_commit()`.
- Do not use signals for business-critical flows, order-dependent logic or transaction-sensitive work; prefer explicit calls, because signals hide control flow.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-sigpit-q1", "type": "mcq",
    "prompt": "A post_save receiver calls instance.save(). What is the likely result?",
    "options": [
      {"id": "a", "text": "Infinite recursion unless guarded"},
      {"id": "b", "text": "Nothing; Django skips it"},
      {"id": "c", "text": "A deadlock only"},
      {"id": "d", "text": "A silent no-op"}
    ],
    "correct": "a",
    "explanation": "save() fires post_save again. Guard with a flag, return early on update_fields, or use QuerySet.update()." },
  { "id": "ip45-django-sigpit-q2", "type": "mcq",
    "prompt": "A receiver sends a payment webhook on post_save, but the transaction later rolls back. The fix:",
    "options": [
      {"id": "a", "text": "Use transaction.on_commit() to defer the call"},
      {"id": "b", "text": "Use pre_save"},
      {"id": "c", "text": "Catch the exception in the receiver"},
      {"id": "d", "text": "Use dispatch_uid"}
    ],
    "correct": "a",
    "explanation": "Signals fire inside the transaction; on_commit runs only if the commit succeeds." }
] }
```

## Key takeaways

- Resolution is top to bottom, first match wins; specific routes go before parameterised ones.
- `include()` strips the prefix; namespaces need `app_name` and are used as `reverse("ns:name")`.
- Converters: str, int, slug, uuid, path, plus custom (`regex`, `to_python`, `to_url`, `register_converter`).
- Routers for ViewSets (`DefaultRouter` adds the API root; `basename` when no queryset); `path()` for APIViews.
- `APPEND_SLASH` causes 301 round trips; extra kwargs override same-named captures.
- Signals are synchronous observers: use `@receiver`, accept `**kwargs`, register in `AppConfig.ready()`, use `dispatch_uid` and `m2m_changed` where relevant.
- Beware recursion, undefined order and transaction timing; use `on_commit` or explicit calls for critical flows.
