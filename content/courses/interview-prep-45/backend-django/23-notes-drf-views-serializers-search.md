---
kind: lesson
id_key: interview-prep-45/note-drf-views-serializers
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: DRF Views, Serializers and Search"
position: 23
estimated_minutes: 25
source:
    - views.md
    - serializers.md
    - search.md
---

The three DRF layers you touch on every endpoint: views (what runs), serializers (what goes in and out) and search/filtering (how lists are narrowed). It builds on the URL lesson (position 22) for routing and the ORM lessons (3, 20, 21) for N+1 and query tuning; here the focus is how they show up inside DRF.

## View hierarchy and APIView

```text
View -> APIView -> GenericAPIView -> (List/Create/Retrieve/Update/Destroy mixins)
                                  -> ListCreateAPIView, RetrieveUpdateAPIView,
                                     RetrieveDestroyAPIView, RetrieveUpdateDestroyAPIView
ViewSet -> GenericViewSet -> ReadOnlyModelViewSet -> ModelViewSet
```

`APIView` adds the DRF `Request`/`Response`, authentication, permissions, throttling, content negotiation and versioning on top of Django's `View`. Class attributes: `authentication_classes`, `permission_classes`, `throttle_classes`, `renderer_classes`, `parser_classes`, `content_negotiation_class`. Use it for non-model, proxy or custom-logic endpoints.

```text
class BookList(APIView):
    def get(self, request):
        return Response(BookSerializer(Book.objects.all(), many=True).data)
    def post(self, request):
        s = BookSerializer(data=request.data)
        if s.is_valid():
            s.save()
            return Response(s.data, status=201)
        return Response(s.errors, status=400)
```

```knowledge-check
{ "questions": [
  { "id": "ip45-drf-view-q1", "type": "mcq",
    "prompt": "What does APIView add over Django's plain View?",
    "options": [
      {"id": "a", "text": "DRF Request/Response, auth, permissions, throttling, content negotiation and versioning"},
      {"id": "b", "text": "Automatic CRUD for a model"},
      {"id": "c", "text": "Automatic URL generation"},
      {"id": "d", "text": "Database transactions"}
    ],
    "correct": "a",
    "explanation": "CRUD and URL generation come from GenericAPIView/mixins and routers; APIView supplies the DRF request/response cycle and policies." },
  { "id": "ip45-drf-view-q2", "type": "mcq",
    "prompt": "Which is the best fit for an endpoint that proxies a third-party API with no model?",
    "options": [
      {"id": "a", "text": "ModelViewSet"},
      {"id": "b", "text": "APIView"},
      {"id": "c", "text": "ReadOnlyModelViewSet"},
      {"id": "d", "text": "RetrieveUpdateDestroyAPIView"}
    ],
    "correct": "b",
    "explanation": "APIView gives full control without needing a queryset or serializer-model coupling." }
] }
```

## GenericAPIView, mixins and pre-built generics

`GenericAPIView` attributes: `queryset`, `serializer_class`, `lookup_field`, `pagination_class`, `filter_backends`, `search_fields`. Key methods: `get_queryset`, `get_object` (enforces object permissions), `get_serializer`, `get_serializer_class`, `get_permissions`, `filter_queryset`, `paginate_queryset`, `get_paginated_response`.

```text
def get_queryset(self):                       # scope per user
    return Book.objects.filter(owner=self.request.user)

def get_serializer_class(self):               # read vs write serializer
    return BookWriteSerializer if self.request.method in ("POST", "PUT", "PATCH") else BookReadSerializer
```

The five mixins: `ListModelMixin` (filter, paginate, serialize); `CreateModelMixin` (calls `perform_create`, returns 201); `RetrieveModelMixin`; `UpdateModelMixin` (`update` and `partial_update`, where PATCH sets `partial=True`; hook `perform_update`); `DestroyModelMixin` (returns 204; hook `perform_destroy`, e.g. soft delete). Override the `perform_*` hooks, not `create()`:

```text
def perform_create(self, serializer):
    serializer.save(author=self.request.user)

class BookDetail(mixins.RetrieveModelMixin, mixins.DestroyModelMixin, generics.GenericAPIView):
    queryset = Book.objects.all(); serializer_class = BookSerializer
    def get(self, request, *a, **kw):    return self.retrieve(request, *a, **kw)
    def delete(self, request, *a, **kw): return self.destroy(request, *a, **kw)
```

Pre-built generics (use with `path("books/<int:pk>/", ...)`):

| Class | Methods |
|---|---|
| ListAPIView | GET list |
| CreateAPIView | POST |
| RetrieveAPIView | GET one |
| UpdateAPIView | PUT, PATCH |
| DestroyAPIView | DELETE |
| ListCreateAPIView | GET list, POST |
| RetrieveUpdateAPIView | GET, PUT, PATCH |
| RetrieveDestroyAPIView | GET, DELETE |
| RetrieveUpdateDestroyAPIView | GET, PUT, PATCH, DELETE |

```knowledge-check
{ "questions": [
  { "id": "ip45-drf-generic-q1", "type": "mcq",
    "prompt": "To stamp the logged-in user as author on create, you should override:",
    "options": [
      {"id": "a", "text": "perform_create and call serializer.save(author=request.user)"},
      {"id": "b", "text": "create() and rebuild the response"},
      {"id": "c", "text": "get_object"},
      {"id": "d", "text": "the serializer's to_representation"}
    ],
    "correct": "a",
    "explanation": "perform_* hooks are the intended extension points; overriding create() duplicates validation and response logic." },
  { "id": "ip45-drf-generic-q2", "type": "mcq",
    "prompt": "Which status code does DestroyModelMixin return?",
    "options": [
      {"id": "a", "text": "200"},
      {"id": "b", "text": "201"},
      {"id": "c", "text": "204"},
      {"id": "d", "text": "202"}
    ],
    "correct": "c",
    "explanation": "204 No Content on delete; create returns 201." },
  { "id": "ip45-drf-generic-q3", "type": "mcq",
    "prompt": "Which method enforces object-level permissions in GenericAPIView?",
    "options": [
      {"id": "a", "text": "get_queryset"},
      {"id": "b", "text": "get_object, which calls check_object_permissions"},
      {"id": "c", "text": "get_serializer"},
      {"id": "d", "text": "filter_queryset"}
    ],
    "correct": "b",
    "explanation": "get_object looks up the instance and runs object permission checks; a custom get_object must call check_object_permissions itself." }
] }
```

## ViewSets, @action and routers

ViewSets map actions (`list`, `create`, `retrieve`, `update`, `partial_update`, `destroy`) instead of verbs and need a Router. Variants: `ViewSet` (base, custom actions, e.g. an AuthViewSet), `GenericViewSet` plus chosen mixins, `ReadOnlyModelViewSet` (list and retrieve), `ModelViewSet` (all 6 routes). Vary behaviour per action in `get_serializer_class`, `get_permissions` and `get_queryset` by checking `self.action`.

`@action(detail=True|False, methods=[...], url_path=..., url_name=..., permission_classes=[...])` adds routes:

```text
class BookViewSet(ModelViewSet):
    @action(detail=True, methods=["post"])
    def publish(self, request, pk=None):          # POST /books/{pk}/publish/
        book = self.get_object(); book.published = True; book.save()
        return Response({"status": "published"})

    @action(detail=False)
    def bestsellers(self, request):               # GET /books/bestsellers/
        return Response(BookSerializer(Book.objects.filter(sales__gt=1000), many=True).data)

router = DefaultRouter(); router.register("books", BookViewSet)
```

`DefaultRouter` generates list/create at `/books/`, retrieve/update/partial_update/destroy at `/books/{pk}/`, the `@action` routes, and an API root. `SimpleRouter` omits the API root; `SimpleRouter(trailing_slash=False)` drops slashes.

Decision cheat sheet: custom logic uses `APIView`; one simple endpoint uses a generic view; full CRUD uses `ModelViewSet`; read-only uses `ReadOnlyModelViewSet`; custom endpoints on a resource use `@action`.

```knowledge-check
{ "questions": [
  { "id": "ip45-drf-vset-q1", "type": "mcq",
    "prompt": "@action(detail=False) on a BookViewSet method named bestsellers creates:",
    "options": [
      {"id": "a", "text": "/books/bestsellers/ (collection-level)"},
      {"id": "b", "text": "/books/{pk}/bestsellers/"},
      {"id": "c", "text": "/bestsellers/ at root"},
      {"id": "d", "text": "No route; it must be registered manually"}
    ],
    "correct": "a",
    "explanation": "detail=False is collection level; detail=True includes the pk segment." },
  { "id": "ip45-drf-vset-q2", "type": "mcq",
    "prompt": "How do you use different serializers for list vs create inside one ViewSet?",
    "options": [
      {"id": "a", "text": "Override get_serializer_class and branch on self.action"},
      {"id": "b", "text": "Two ModelViewSets on the same URL"},
      {"id": "c", "text": "Pass the serializer in the URL"},
      {"id": "d", "text": "Not possible"}
    ],
    "correct": "a",
    "explanation": "self.action holds the current action name, so get_serializer_class / get_permissions / get_queryset can branch on it." }
] }
```

## Serializers: ModelSerializer, validation and fields

```text
class UserSerializer(serializers.ModelSerializer):
    class Meta:
        model = User
        fields = ["id", "username", "email", "password"]       # explicit, never "__all__"
        read_only_fields = ["id"]
        extra_kwargs = {"password": {"write_only": True}}

    def validate_email(self, value):                           # field-level
        if not value.endswith("@company.com"):
            raise serializers.ValidationError("Use company email")
        return value

    def validate(self, data):                                  # object-level
        if data["password"] != data.pop("confirm_password"):
            raise serializers.ValidationError("Passwords do not match")
        return data
```

Plain `Serializer` requires you to write `create`/`update` yourself; `ModelSerializer` generates them. `Meta` supports `fields`, `exclude`, `read_only_fields`, `extra_kwargs`. Order: field validators, `validate_<field>`, then `validate()`.

| Option | Meaning |
|---|---|
| `read_only` | output only |
| `write_only` | input only (passwords) |
| `required` | must be present |
| `allow_null` | `None` accepted |
| `source` | read from another attribute/path |
| `default` | value when omitted |

Usage: `.is_valid()`, `.validated_data`, `.errors`, `.data`, `.save()`; `partial=True` for PATCH; `many=True` uses `ListSerializer`. `SerializerMethodField` computes read-only values: `full_name = serializers.SerializerMethodField(); def get_full_name(self, obj): return f"{obj.first_name} {obj.last_name}"`.

```knowledge-check
{ "questions": [
  { "id": "ip45-drf-ser-q1", "type": "mcq",
    "prompt": "Which runs first?",
    "options": [
      {"id": "a", "text": "validate() then validate_<field>"},
      {"id": "b", "text": "validate_<field> then validate()"},
      {"id": "c", "text": "They run in parallel"},
      {"id": "d", "text": "Only validate() runs"}
    ],
    "correct": "b",
    "explanation": "Field-level checks run before the object-level validate(), which sees the cleaned data." },
  { "id": "ip45-drf-ser-q2", "type": "mcq",
    "prompt": "How do you keep password out of responses but accept it on input?",
    "options": [
      {"id": "a", "text": "extra_kwargs = {'password': {'write_only': True}}"},
      {"id": "b", "text": "read_only_fields = ['password']"},
      {"id": "c", "text": "exclude = ['password']"},
      {"id": "d", "text": "required=False"}
    ],
    "correct": "a",
    "explanation": "write_only accepts input and omits the field from output; read_only does the opposite; exclude drops it from both." },
  { "id": "ip45-drf-ser-q3", "type": "mcq",
    "prompt": "Why avoid fields = '__all__'?",
    "options": [
      {"id": "a", "text": "It is slower"},
      {"id": "b", "text": "New model fields leak into the API automatically"},
      {"id": "c", "text": "It disables validation"},
      {"id": "d", "text": "It is deprecated"}
    ],
    "correct": "b",
    "explanation": "Explicit field lists keep the contract stable and avoid exposing sensitive columns." }
] }
```

## Nested serializers and writable nesting

Nested serializers are read-only by default; use `many=True` for lists. Writable nested data needs `create`/`update` overrides:

```text
class UserSerializer(serializers.ModelSerializer):
    address = AddressSerializer()
    def create(self, validated_data):
        addr = validated_data.pop("address")
        address = Address.objects.create(**addr)
        return User.objects.create(address=address, **validated_data)
    def update(self, instance, validated_data):
        addr = validated_data.pop("address", None)
        if addr:
            Address.objects.filter(pk=instance.address_id).update(**addr)
        return super().update(instance, validated_data)
```

Wrap multi-table writes in `transaction.atomic` (see the transactions lesson, 21).

```knowledge-check
{ "questions": [
  { "id": "ip45-drf-nest-q1", "type": "mcq",
    "prompt": "A nested serializer field is used on POST and the nested object is ignored or errors. Why?",
    "options": [
      {"id": "a", "text": "Nested writes are not supported automatically; you must override create/update"},
      {"id": "b", "text": "many=True is missing"},
      {"id": "c", "text": "ModelSerializer cannot nest"},
      {"id": "d", "text": "The field must be read_only"}
    ],
    "correct": "a",
    "explanation": "DRF asserts on writable nested data unless create()/update() handle the popped nested dict." }
] }
```

## Serializer performance: N+1, flattening and RAM

N+1 in serializers: a `get_user_name` that returns `obj.user.name` queries per row. Fixes: annotate (`.annotate(user_name=F("user__name"))` with a `CharField`), `select_related("user", "user__address")` for FK/O2O, `prefetch_related("books", "books__category")` for reverse/M2M. Deep nested Order, OrderItem, Product, Category: chain `prefetch_related("items__product__category")`.

Flatten without custom methods using `source`: `serializers.CharField(source="user.name")`, `source="user.address.city"`. Dotted paths work across to-one hops only. A dotted `source` cannot cross a to-many relation like `items` (a manager, not an object); for that use a nested serializer (`ItemSerializer(many=True)`) or a `SerializerMethodField`.

RAM: `only()` or `values()` for needed columns, `iterator(chunk_size=500)` instead of loading everything, and `PageNumberPagination` with `select_related().only()`. For big outputs stream with `StreamingHttpResponse`:

```text
def stream():
    yield "["
    first = True
    for row in Order.objects.values("id", "total").iterator(chunk_size=500):
        yield ("" if first else ",") + json.dumps(row); first = False
    yield "]"
return StreamingHttpResponse(stream(), content_type="application/json")
```

Cache slow-changing lists in Redis (`cache.get(key)`; on miss serialize and `cache.set(key, data, 300)` inside `ListAPIView.list`). Very large exports go to a Celery task: `.values().iterator()` writes CSV, uploads to S3, and the view calls `.delay()` and returns a "report will be emailed" message (see Celery in backend-systems).

Cheat sheet: N+1 uses select/prefetch/annotate; RAM uses `only` + `values` + `iterator`; large export uses streaming or Celery + S3; repeated data uses cache; nested writes override create/update; flattening uses `source`.

```knowledge-check
{ "questions": [
  { "id": "ip45-drf-perf-q1", "type": "mcq",
    "prompt": "A SerializerMethodField returns obj.user.name for 1000 rows. Best fix?",
    "options": [
      {"id": "a", "text": "select_related('user') or annotate(user_name=F('user__name')) in the view queryset"},
      {"id": "b", "text": "Cache each user in a dict"},
      {"id": "c", "text": "Use iterator()"},
      {"id": "d", "text": "Switch to APIView"}
    ],
    "correct": "a",
    "explanation": "Fetching the relation in the queryset removes the per-row query; the serializer then reads loaded data." },
  { "id": "ip45-drf-perf-q2", "type": "mcq",
    "prompt": "Which is right for a 5-million-row export request?",
    "options": [
      {"id": "a", "text": "Serialize everything in the request and return it"},
      {"id": "b", "text": "A Celery task streaming values().iterator() to CSV on S3, or a StreamingHttpResponse"},
      {"id": "c", "text": "prefetch_related everything"},
      {"id": "d", "text": "Increase the gunicorn timeout"}
    ],
    "correct": "b",
    "explanation": "Bound memory with iterator and move heavy work off the request path." },
  { "id": "ip45-drf-perf-q3", "type": "mcq",
    "prompt": "How do you expose each order item's product category name, where items is a to-many relation?",
    "options": [
      {"id": "a", "text": "CharField(source='items.product.category.name')"},
      {"id": "b", "text": "A nested serializer with many=True (or a SerializerMethodField) over items"},
      {"id": "c", "text": "CharField(source='items.all.category')"},
      {"id": "d", "text": "select_related('items')"}
    ],
    "correct": "b",
    "explanation": "Dotted source only traverses to-one relations (user.address.city). A to-many relation yields many objects, so it needs many=True nesting or a method field; pair with prefetch_related." }
] }
```

## Search: Q objects, indexes and django-filter

Basic search ORs fields and de-duplicates M2M joins:

```text
Note.objects.filter(
    Q(title__icontains=q) | Q(content__icontains=q) | Q(tags__name__icontains=q)
).distinct()
```

Model: `title = CharField(db_index=True)`, `Meta.indexes = [Index(fields=["title"]), Index(fields=["user", "created"])]`. URLs: `note-list`, `note-search`.

django-filter, reusable:

```text
class NoteFilter(django_filters.FilterSet):
    q = django_filters.CharFilter(method="search_all")
    def search_all(self, qs, name, value):
        return qs.filter(Q(title__icontains=value) | Q(content__icontains=value)).distinct()

NoteFilter(request.GET, queryset=Note.objects.filter(user=request.user))
```

```knowledge-check
{ "questions": [
  { "id": "ip45-search-basic-q1", "type": "mcq",
    "prompt": "Why add .distinct() when searching across tags__name__icontains?",
    "options": [
      {"id": "a", "text": "The M2M join returns one row per matching tag, duplicating notes"},
      {"id": "b", "text": "icontains is case-sensitive"},
      {"id": "c", "text": "It speeds the query"},
      {"id": "d", "text": "It adds an index"}
    ],
    "correct": "a",
    "explanation": "Joins multiply rows; distinct collapses them back to unique notes." },
  { "id": "ip45-search-basic-q2", "type": "mcq",
    "prompt": "Why scope the filterset queryset with user=request.user?",
    "options": [
      {"id": "a", "text": "Tenancy/ownership: users must only search their own notes"},
      {"id": "b", "text": "Performance only"},
      {"id": "c", "text": "django-filter requires it"},
      {"id": "d", "text": "To enable indexes"}
    ],
    "correct": "a",
    "explanation": "Filters narrow data but do not authorize it; scope the base queryset." }
] }
```

## Search in DRF and Postgres full-text

```text
INSTALLED_APPS += ["django_filters"]
REST_FRAMEWORK = {"DEFAULT_FILTER_BACKENDS": [
    "django_filters.rest_framework.DjangoFilterBackend",
    "rest_framework.filters.SearchFilter",
    "rest_framework.filters.OrderingFilter"]}

class NoteViewSet(ModelViewSet):
    serializer_class = NoteSerializer
    search_fields = ["title", "content"]          # ?search=
    filterset_fields = ["tags", "created"]
    ordering_fields = ["created", "title"]
    ordering = ["-created"]
    def get_queryset(self):
        return Note.objects.filter(user=self.request.user)
# GET /api/notes/?search=python&ordering=-created
```

Postgres full-text, ranked:

```text
from django.contrib.postgres.search import SearchVector, SearchQuery, SearchRank
vector = SearchVector("title", weight="A") + SearchVector("content", weight="B")
Note.objects.annotate(rank=SearchRank(vector, SearchQuery(q))).filter(rank__gte=0.1).order_by("-rank")
```

Index it with GIN (migration `AddIndex`): `GinIndex(SearchVector("title", "content", config="english"), name="note_search_gin_idx")`. Postgres only uses an expression index when the query expression matches it exactly (same fields, same `config`, same weights). The weighted, config-less vector above will not use that index, so either build the query with the same expression, or store a `SearchVectorField` kept current by a trigger and index that column.

Template form:

```html
<form method="get" action="{% url 'note-search' %}">
  <input name="q" value="{{ q }}">
</form>
{% for note in notes %}{{ note.title }} {{ note.content|truncatewords:20 }}{% empty %}No results{% endfor %}
```

| Performance lever | Why |
|---|---|
| `db_index` / composite index | fast filters |
| `select_related` | no N+1 on FK |
| `only()` | fewer columns |
| SearchVector + GIN | real full-text |
| `distinct()` | M2M duplicates |
| Paginator | bounded pages |

Decision guide: simple uses Q + `icontains`; reusable filters use django-filter; API uses `SearchFilter`; Postgres-quality ranking uses `SearchVector` + GIN.

```knowledge-check
{ "questions": [
  { "id": "ip45-search-drf-q1", "type": "mcq",
    "prompt": "Which query parameter does DRF SearchFilter read by default?",
    "options": [
      {"id": "a", "text": "?search="},
      {"id": "b", "text": "?q="},
      {"id": "c", "text": "?filter="},
      {"id": "d", "text": "?query="}
    ],
    "correct": "a",
    "explanation": "SearchFilter's default search_param is 'search', matched against search_fields." },
  { "id": "ip45-search-fts-q1", "type": "mcq",
    "prompt": "A GinIndex is built on SearchVector('title','content', config='english'). Your query uses a weighted vector with no config. What happens?",
    "options": [
      {"id": "a", "text": "The index is not used, because the query expression must match the indexed expression (config and weights), so it seq-scans"},
      {"id": "b", "text": "It is used anyway, giving maximum speed"},
      {"id": "c", "text": "Postgres rewrites the query to match the index"},
      {"id": "d", "text": "Weights are ignored by the planner"}
    ],
    "correct": "a",
    "explanation": "An expression index only serves queries with the identical expression. Match config and weights, or index a stored SearchVectorField maintained by a trigger." },
  { "id": "ip45-search-fts-q2", "type": "mcq",
    "prompt": "What does weight='A' on a SearchVector do?",
    "options": [
      {"id": "a", "text": "Makes matches in that field rank higher than lower-weighted fields"},
      {"id": "b", "text": "Marks the field required"},
      {"id": "c", "text": "Sorts alphabetically"},
      {"id": "d", "text": "Disables stemming"}
    ],
    "correct": "a",
    "explanation": "Weights A to D feed SearchRank so a title hit beats a body hit." }
] }
```

## Key takeaways

- APIView for custom logic, generics/mixins for single endpoints, ViewSets plus a Router for CRUD; override `perform_*` hooks, `get_queryset`, `get_serializer_class`, `get_permissions` (branch on `self.action`).
- `@action(detail=...)` adds resource routes; `DefaultRouter` adds the API root; delete returns 204, create 201.
- Serializers: explicit `Meta.fields`, `validate_<field>` then `validate()`, `write_only` for secrets, writable nested data needs `create`/`update` overrides inside a transaction.
- Kill serializer N+1 with `select_related` / `prefetch_related` / `annotate`; flatten with `source`; bound RAM with `only`, `values`, `iterator`; stream, cache or Celery for big outputs.
- Search ladder: Q + `icontains` (+ `distinct()` for M2M), django-filter, DRF `SearchFilter`/`OrderingFilter`, Postgres `SearchVector` + GIN.
- Always scope the base queryset to the user; filters narrow data, they do not authorize it.
