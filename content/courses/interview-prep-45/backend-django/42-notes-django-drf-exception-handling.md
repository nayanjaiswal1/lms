---
kind: lesson
id_key: interview-prep-45/note-django-drf-exception-handling
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: Django and DRF Exception Handling"
position: 42
estimated_minutes: 25
source:
    - interview-bank/04-django-drf-fastapi.md
---

Part 2 of the exception series. It builds on the Python core note (previous) and on the request-lifecycle lesson (middleware order). The next note covers DB exceptions, logging, Celery and signals.

## Django's built-in exceptions

From `django.core.exceptions` (and `django.http`):

| Exception | HTTP status | Trigger |
|---|---|---|
| `Http404` | 404 | `get_object_or_404()`, manual raise |
| `PermissionDenied` | 403 | Authorization failures |
| `SuspiciousOperation` | 400 | Bad client behavior |
| `ObjectDoesNotExist` | none | `Model.DoesNotExist` base |
| `MultipleObjectsReturned` | none | `.get()` returns more than 1 |
| `ValidationError` | none | Forms, model `clean()` |
| `ImproperlyConfigured` | 500 | Settings errors |
| `FieldDoesNotExist` | none | Bad field name in query |

`get_object_or_404(User, pk=pk)` internally raises `Http404` if `DoesNotExist`.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dex-q1", "type": "mcq", "prompt": "`Model.objects.get(...)` matches two rows. What is raised?",
    "options": [
      {"id":"a","text":"DoesNotExist"},
      {"id":"b","text":"MultipleObjectsReturned"},
      {"id":"c","text":"Http404"},
      {"id":"d","text":"IntegrityError"}
    ], "correct": "b",
    "explanation": "get() expects exactly one row; zero raises DoesNotExist, many raises MultipleObjectsReturned." }
] }
```

## Django request to response exception flow

```text
Incoming Request
      |
      v
Middleware Stack          <- process_request() top to bottom
      |
      v
URL Resolver              <- raises Http404 if no URL match
      |
      v
View                      <- your code runs here
  raises Http404          --> handler404 (404 response)
  raises PermissionDenied --> handler403 (403 response)
  raises other            --> middleware.process_exception()
                                 |
                                 v
                    each middleware checked:
                    returns None?     -> move to next middleware
                    returns Response? -> use it, stop
                                 |
                                 v
                        handler500 (500)
```

Middleware with `process_exception`:

```text
class ExceptionMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        return self.get_response(request)

    def process_exception(self, request, exception):
        if isinstance(exception, AppException):
            return JsonResponse(
                {"error": str(exception), "code": exception.code},
                status=400
            )
        return None      # None means "I don't handle this, pass it on"
```

Custom error handlers:

```text
# project/urls.py
handler400 = 'myapp.views.errors.bad_request'
handler403 = 'myapp.views.errors.forbidden'
handler404 = 'myapp.views.errors.not_found'
handler500 = 'myapp.views.errors.server_error'

# myapp/views/errors.py
def not_found(request, exception):
    return JsonResponse({"error": "Not found"}, status=404)

def server_error(request):
    return JsonResponse({"error": "Server error"}, status=500)
```

Model-level validation:

```text
class Product(models.Model):
    price = models.DecimalField(...)

    def clean(self):
        if self.price < 0:
            raise ValidationError({"price": "Price cannot be negative"})

    def save(self, *args, **kwargs):
        self.full_clean()          # triggers clean() and field validation
        super().save(*args, **kwargs)
```

`clean()` is not called by `save()` on its own; `full_clean()` is what runs it.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dex-q2", "type": "mcq", "prompt": "What does `return None` from `process_exception` mean?",
    "options": [
      {"id":"a","text":"Return an empty 200"},
      {"id":"b","text":"This middleware does not handle it; Django tries the next middleware, then handler500"},
      {"id":"c","text":"Retry the view"},
      {"id":"d","text":"Swallow the exception"}
    ], "correct": "b",
    "explanation": "None means pass on; a response means stop and use it." },
  { "id": "ip45-dj-dex-q3", "type": "mcq", "prompt": "A model has a `clean()` that raises ValidationError, but `Model.objects.create(price=-1)` succeeds. Why?",
    "options": [
      {"id":"a","text":"clean() only runs via full_clean() (forms call it); save() does not call it unless you do"},
      {"id":"b","text":"Decimal fields skip validation"},
      {"id":"c","text":"ValidationError is ignored in models"},
      {"id":"d","text":"The ORM catches it"}
    ], "correct": "a",
    "explanation": "Call self.full_clean() in save() or validate through a ModelForm/serializer." }
] }
```

## DRF exception hierarchy and flow

```text
Exception
└── APIException                  <- base (status_code = 500, default_detail, default_code)
    ├── ParseError              400  malformed request body
    ├── AuthenticationFailed    401  bad credentials
    ├── NotAuthenticated        401  not logged in
    ├── PermissionDenied        403  no permission
    ├── NotFound                404  resource missing
    ├── MethodNotAllowed        405  wrong HTTP method
    ├── NotAcceptable           406  bad Accept header
    ├── UnsupportedMediaType    415  bad Content-Type
    ├── Throttled               429  rate limit hit
    └── ValidationError         400  serializer invalid
```

```text
Request
  |
  v
APIView.dispatch()
  |-- authentication_classes -> AuthenticationFailed / NotAuthenticated
  |-- permission_classes     -> PermissionDenied
  |-- throttle_classes       -> Throttled
  v
View method (get/post/put/delete)
  |-- serializer.is_valid(raise_exception=True) -> ValidationError (DRF)
  |-- any APIException subclass
  v
APIView.handle_exception(exc)
  |-- translate Django exceptions: Http404 -> NotFound, PermissionDenied -> PermissionDenied (DRF)
  |-- calls EXCEPTION_HANDLER from settings (default: rest_framework.views.exception_handler)
  |-- returns Response or raises further
```

The default handler (simplified):

```text
def exception_handler(exc, context):
    if isinstance(exc, Http404):
        exc = exceptions.NotFound()
    elif isinstance(exc, PermissionDenied):
        exc = exceptions.PermissionDenied()

    if isinstance(exc, exceptions.APIException):
        headers = {}
        if isinstance(exc, exceptions.Throttled):
            headers['Retry-After'] = exc.wait
        data = exc.detail                    # already a dict/list
        return Response(data, status=exc.status_code, headers=headers)

    return None                              # unhandled -> Django 500
```

In `APIView.handle_exception()` Django's `Http404` is converted to `rest_framework.exceptions.NotFound` before reaching the handler.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dex-q4", "type": "mcq", "prompt": "Where is Django's `Http404` turned into a DRF 404 JSON response?",
    "options": [
      {"id":"a","text":"In the URL resolver"},
      {"id":"b","text":"In the exception handler / APIView.handle_exception, which converts it to NotFound"},
      {"id":"c","text":"In the template engine"},
      {"id":"d","text":"By the browser"}
    ], "correct": "b",
    "explanation": "DRF translates Http404 and Django PermissionDenied before building the Response." },
  { "id": "ip45-dj-dex-q5", "type": "mcq", "prompt": "What extra header does the default handler add for a `Throttled` exception?",
    "options": [
      {"id":"a","text":"Retry-After"},
      {"id":"b","text":"X-Rate"},
      {"id":"c","text":"Location"},
      {"id":"d","text":"WWW-Authenticate"}
    ], "correct": "a",
    "explanation": "Throttled carries a wait time, sent as Retry-After." }
] }
```

## The custom exception handler pattern

```text
# myapp/exceptions.py
import logging
from rest_framework.views import exception_handler
from rest_framework.response import Response
from rest_framework import status

logger = logging.getLogger(__name__)

def custom_exception_handler(exc, context):
    # 1. Let DRF handle its own exceptions first
    response = exception_handler(exc, context)

    # 2. If DRF handled it, reshape the response
    if response is not None:
        response.data = {
            "success": False,
            "status_code": response.status_code,
            "error": {"type": exc.__class__.__name__, "detail": response.data},
        }
        return response

    # 3. Handle your custom domain exceptions
    if isinstance(exc, NotFoundException):
        return Response({"success": False,
                         "error": {"type": "NotFound", "detail": str(exc)}},
                        status=status.HTTP_404_NOT_FOUND)

    if isinstance(exc, ValidationException):
        return Response({"success": False,
                         "error": {"type": "Validation", "detail": str(exc)}},
                        status=status.HTTP_400_BAD_REQUEST)

    # 4. Unhandled -> log it, return generic 500
    logger.exception("Unhandled exception", exc_info=exc)
    return Response({"success": False,
                     "error": {"type": "ServerError", "detail": "Internal server error"}},
                    status=status.HTTP_500_INTERNAL_SERVER_ERROR)
```

```text
# settings.py
REST_FRAMEWORK = {
    'EXCEPTION_HANDLER': 'myapp.exceptions.custom_exception_handler'
}
```

If the handler returns `None` for an unhandled exception, DRF falls back to Django's 500 mechanism, which with `DEBUG=False` returns a plain HTML 500 page, not JSON. That is why a custom handler should end with a JSON 500. Never put raw `str(exc)` in a 500 response; log the details server-side.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dex-q6", "type": "mcq", "prompt": "Your custom_exception_handler returns None for an unexpected KeyError. What does an API client receive?",
    "options": [
      {"id":"a","text":"A JSON 500 in your format"},
      {"id":"b","text":"Django's default 500 (an HTML page when DEBUG=False), not your JSON shape"},
      {"id":"c","text":"A 200"},
      {"id":"d","text":"A 404"}
    ], "correct": "b",
    "explanation": "Always end the handler with a JSON 500 so every error has one shape." },
  { "id": "ip45-dj-dex-q7", "type": "mcq", "prompt": "How do you stop internals leaking in 500 responses?",
    "options": [
      {"id":"a","text":"Return str(exc) so clients can debug"},
      {"id":"b","text":"Return a generic message and log the details server-side"},
      {"id":"c","text":"Set DEBUG=True"},
      {"id":"d","text":"Catch and ignore silently"}
    ], "correct": "b",
    "explanation": "Clients get a generic body; the traceback goes to the logs." }
] }
```

## Custom APIException subclasses

```text
from rest_framework.exceptions import APIException
from rest_framework import status

class ServiceUnavailable(APIException):
    status_code = status.HTTP_503_SERVICE_UNAVAILABLE
    default_detail = "Service temporarily unavailable"
    default_code = "service_unavailable"

class BusinessRuleViolation(APIException):
    status_code = status.HTTP_422_UNPROCESSABLE_ENTITY
    default_detail = "Business rule violated"
    default_code = "business_rule_violation"

    def __init__(self, detail=None, rule=None):
        super().__init__(detail)
        self.rule = rule
```

Subclassing `APIException` makes the default handler produce the right status automatically; you only set `status_code`, `default_detail` and `default_code`.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dex-q8", "type": "mcq", "prompt": "What must a custom APIException subclass define to be rendered with the right HTTP status by the default handler?",
    "options": [
      {"id":"a","text":"status_code (plus default_detail/default_code for the message)"},
      {"id":"b","text":"A custom middleware"},
      {"id":"c","text":"handler500"},
      {"id":"d","text":"A serializer"}
    ], "correct": "a",
    "explanation": "The default handler reads status_code and detail from any APIException." }
] }
```

## Serializer validation errors

```text
class UserSerializer(serializers.ModelSerializer):
    class Meta:
        model = User
        fields = ['username', 'email', 'age']

    # Field-level validation
    def validate_email(self, value):
        if User.objects.filter(email=value).exists():
            raise serializers.ValidationError("Email already in use")
        return value

    # Object-level validation
    def validate(self, data):
        if data['age'] < 18 and data['role'] == 'admin':
            raise serializers.ValidationError("Admins must be 18+")
        return data

# In view
serializer = UserSerializer(data=request.data)
if not serializer.is_valid():
    return Response(serializer.errors, status=400)      # manual

serializer.is_valid(raise_exception=True)               # raises ValidationError, handler picks it up
```

Response shape:

```json
{
  "username": ["This field is required."],
  "email": ["Email already in use."],
  "non_field_errors": ["Admins must be 18+"]
}
```

Field errors are keyed by field name. Non-field errors (from `validate()`) are under `non_field_errors`. Prefer `raise_exception=True`, so errors flow through the single exception handler.

ViewSet pattern:

```text
class UserViewSet(viewsets.ModelViewSet):
    queryset = User.objects.all()
    serializer_class = UserSerializer

    def create(self, request, *args, **kwargs):
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)           # let DRF handle

        try:
            user = self.service.create_user(serializer.validated_data)
        except IntegrityError as e:
            raise ValidationError({"detail": "User already exists"}) from e
        except ExternalServiceError as e:
            raise ServiceUnavailable() from e

        return Response(UserSerializer(user).data, status=status.HTTP_201_CREATED)
```

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dex-q9", "type": "mcq", "prompt": "Where do errors raised in `validate()` (object level) appear in the response?",
    "options": [
      {"id":"a","text":"Under the first field"},
      {"id":"b","text":"Under non_field_errors"},
      {"id":"c","text":"They are dropped"},
      {"id":"d","text":"In a header"}
    ], "correct": "b",
    "explanation": "Field validators key by field name; cross-field validate() errors use non_field_errors." }
] }
```

## Key takeaways

- Django: `Http404` -> handler404, `PermissionDenied` -> handler403, other view exceptions go through `process_exception` (None = pass on) then handler500.
- DRF: `APIException` subclasses carry their own status; `handle_exception` translates Django exceptions and calls `EXCEPTION_HANDLER`.
- Wrap the default handler in a custom one, add domain exceptions, and always finish with a generic JSON 500.
- Use `is_valid(raise_exception=True)`; wrap lower-level errors with `raise X from e`.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dex-q10", "type": "mcq", "prompt": "Which single setting wires a project-wide DRF error format?",
    "options": [
      {"id":"a","text":"REST_FRAMEWORK['EXCEPTION_HANDLER']"},
      {"id":"b","text":"handler500 in urls.py"},
      {"id":"c","text":"MIDDLEWARE"},
      {"id":"d","text":"LOGGING"}
    ], "correct": "a",
    "explanation": "It points DRF at your handler function." }
] }
```
