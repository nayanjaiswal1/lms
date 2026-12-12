---
kind: lesson
stable_key: interview-prep-45/note-be-fastapi-crud-schemas-patch
course: interview-prep-45
section: backend-fastapi
section_title: FastAPI
section_position: 8
section_group: Backend
title: 'Notes: A Production CRUD Resource, Schema Split, PATCH and Session Rules'
position: 120
estimated_minutes: 20
source:
  - learning/interview-prep-60days/day50-fastapi.md
  - learning/interview-prep-60days/day51-rest-day-backend-review.md
---

The FastAPI lessons already explain ASGI and the event loop, how `Depends` resolves and caches, `yield` dependencies, Pydantic v2 basics and `response_model` filtering, async SQLAlchemy and testing with dependency overrides. What they do not do is assemble one complete resource and explain each decision. This note does that: separate Create, Update and Response schemas, a PATCH that only touches the fields the client sent, a reusable "load or 404" dependency that shares the request's session, when to `flush` vs `commit`, why `expire_on_commit=False` matters with async sessions, and dependency factories for role checks.

## Three schemas per resource, not one

```python
from typing import Optional
from pydantic import BaseModel, ConfigDict, Field, field_validator, model_validator

class ProductBase(BaseModel):
    name: str = Field(min_length=2, max_length=100)
    price: float = Field(gt=0)
    stock: int = Field(default=0, ge=0)
    sale_price: Optional[float] = Field(default=None, gt=0)

    @field_validator("name")
    @classmethod
    def strip_name(cls, v: str) -> str:
        if not v.strip():
            raise ValueError("name cannot be blank")
        return v.strip()

    @model_validator(mode="after")                 # cross-field rule, runs after field validation
    def sale_below_price(self):
        if self.sale_price is not None and self.sale_price >= self.price:
            raise ValueError("sale_price must be lower than price")
        return self

class ProductCreate(ProductBase):
    pass

class ProductUpdate(BaseModel):                    # every field optional for PATCH
    name: Optional[str] = Field(default=None, min_length=2, max_length=100)
    price: Optional[float] = Field(default=None, gt=0)
    stock: Optional[int] = Field(default=None, ge=0)

class ProductOut(ProductBase):
    id: int
    is_active: bool
    model_config = ConfigDict(from_attributes=True)   # build from an ORM object
```

Why split: the client must not send `id` or `is_active`, PATCH needs every field optional, and the response must never echo internal columns. One model for all three either lets clients write server-owned fields or forces every field to be optional everywhere. A Money field in real code should be `Decimal`, not `float`.

Pydantic v1 to v2 renames to recognise in a code review: `@validator` became `@field_validator`, `@root_validator` became `@model_validator`, `orm_mode` became `from_attributes`, `.dict()` became `.model_dump()`, `Field(regex=...)` became `Field(pattern=...)`.

## PATCH must use exclude_unset

```python
@router.patch("/products/{product_id}", response_model=ProductOut)
async def update_product(
    payload: ProductUpdate,
    product: Product = Depends(get_product_or_404),
    db: AsyncSession = Depends(get_db),
):
    for field, value in payload.model_dump(exclude_unset=True).items():
        setattr(product, field, value)
    await db.commit()
    return product
```

`model_dump()` alone returns every field, with `None` for the ones the client did not send, so a body of `{"price": 29.99}` would also write `name=None` and `stock=None`: the PATCH silently behaves like a destructive PUT. `exclude_unset=True` keeps only keys present in the request. It still keeps an explicit `null`, which is how a client can deliberately clear a nullable field. Do not reach for `exclude_none=True` instead: it makes clearing a field impossible.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-fa-crud-q1", "type": "mcq", "prompt": "A client PATCHes {\"price\": 29.99}. The handler applies payload.model_dump() without arguments. What happens?",
    "options": [
      {"id":"a","text":"Only price changes"},
      {"id":"b","text":"name and stock are overwritten with None"},
      {"id":"c","text":"FastAPI returns 422"},
      {"id":"d","text":"Nothing changes"}],
    "correct": "b",
    "explanation": "Unset optional fields dump as None. exclude_unset=True limits the dict to fields the client actually sent." }
] }
```

## A "load or 404" dependency that shares the session

```python
async def get_product_or_404(product_id: int, db: AsyncSession = Depends(get_db)) -> Product:
    product = await db.get(Product, product_id)
    if product is None:
        raise HTTPException(status_code=404, detail="Product not found")
    return product

@router.get("/products/{product_id}", response_model=ProductOut)
async def read_product(product: Product = Depends(get_product_or_404)):
    return product

@router.delete("/products/{product_id}", status_code=204)
async def delete_product(product: Product = Depends(get_product_or_404),
                         db: AsyncSession = Depends(get_db)):
    await db.delete(product)
    await db.commit()
```

The path parameter `product_id` flows into the dependency by name. Because dependency results are cached per request, `get_db` runs once, so the route and `get_product_or_404` hold the same session and the loaded object is attached to the session the route commits. Every route that needs "this product or 404" gets it in one line, with the 404 written once.

## Session rules: factory global, session per request

```python
engine = create_async_engine(DATABASE_URL, pool_size=10, max_overflow=20, pool_pre_ping=True)
SessionLocal = async_sessionmaker(engine, expire_on_commit=False)   # the factory is global

async def get_db():
    async with SessionLocal() as session:          # a fresh session per request
        yield session                              # closed on exit, rolls back anything uncommitted
```

- **Never share one session across requests.** An `AsyncSession` is not safe for concurrent use; a module-level session mixes transactions between requests.
- **`expire_on_commit=False`.** By default, `commit()` expires every loaded attribute. Touching `product.name` afterwards would trigger a lazy reload, and with an async session an implicit lazy load raises `MissingGreenlet` instead of quietly querying. Turning expiry off lets you return the committed object for serialization.
- **`flush` vs `commit`.** `flush()` sends the pending SQL inside the open transaction, which is how you get a generated `id` before committing (for example to create child rows); `commit()` ends the transaction. `refresh(obj)` re-reads server-generated values such as defaults or triggers.
- **Where to commit.** Commit explicitly in the route or a service function. Committing in the dependency's teardown is tempting, but depending on the FastAPI version the teardown can run after the response is already sent, so a failed commit could not turn a 200 into an error.

```python
@router.post("/products", response_model=ProductOut, status_code=201)
async def create_product(payload: ProductCreate, db: AsyncSession = Depends(get_db)):
    product = Product(**payload.model_dump())
    db.add(product)
    await db.commit()
    await db.refresh(product)        # load id and server defaults
    return product
```

```knowledge-check
{ "questions": [
  { "id": "ip45-be-fa-crud-q2", "type": "mcq", "prompt": "With an async session using the default expire_on_commit=True, the route commits and then returns the ORM object for serialization. What is the likely failure?",
    "options": [
      {"id":"a","text":"The commit is rolled back"},
      {"id":"b","text":"Attribute access triggers an implicit lazy reload, which fails in async (MissingGreenlet)"},
      {"id":"c","text":"Pydantic ignores from_attributes"},
      {"id":"d","text":"The connection pool is exhausted"}],
    "correct": "b",
    "explanation": "Commit expires loaded attributes; reloading them implicitly is not allowed on an async session. Set expire_on_commit=False or refresh explicitly." }
] }
```

## Dependency chains and factories for authorization

```python
oauth2_scheme = OAuth2PasswordBearer(tokenUrl="/auth/token")

async def get_current_user(token: str = Depends(oauth2_scheme),
                           db: AsyncSession = Depends(get_db)) -> User:
    user = await user_from_token(token, db)          # decode, verify, load
    if user is None:
        raise HTTPException(401, "Invalid credentials", headers={"WWW-Authenticate": "Bearer"})
    return user

async def get_active_user(user: User = Depends(get_current_user)) -> User:
    if not user.is_active:
        raise HTTPException(403, "Inactive user")
    return user

def require_role(*roles: str):                       # factory: returns a dependency
    async def checker(user: User = Depends(get_active_user)) -> User:
        if user.role not in roles:
            raise HTTPException(403, "Insufficient role")
        return user
    return checker

admin_router = APIRouter(prefix="/admin", dependencies=[Depends(require_role("admin"))])

@router.delete("/products/{product_id}", dependencies=[Depends(require_role("admin", "manager"))])
async def delete_product(...): ...
```

`dependencies=[...]` on a route or router runs a guard whose return value the handler does not need. 401 means "who are you?" (missing or bad token); 403 means "I know who you are, and no".

A reusable pagination dependency keeps limits consistent across list routes:

```python
class Page:
    def __init__(self, skip: int = Query(0, ge=0), limit: int = Query(20, ge=1, le=100)):
        self.skip, self.limit = skip, limit

@router.get("/products", response_model=list[ProductOut])
async def list_products(page: Page = Depends(), db: AsyncSession = Depends(get_db)):
    rows = await db.scalars(select(Product).where(Product.is_active)
                            .order_by(Product.id).offset(page.skip).limit(page.limit))
    return rows.all()
```

## Key takeaways

- Separate Create, Update (all optional) and Out (`from_attributes=True`) schemas per resource.
- PATCH applies `model_dump(exclude_unset=True)`; `exclude_none` would block clearing a field.
- A "get or 404" dependency shares the request's cached session.
- Global session factory, one session per request, `expire_on_commit=False` for async, explicit commits.
- Compose auth as a chain (`current_user` to `active_user` to `require_role(...)`) and attach guards with `dependencies=[...]`.
