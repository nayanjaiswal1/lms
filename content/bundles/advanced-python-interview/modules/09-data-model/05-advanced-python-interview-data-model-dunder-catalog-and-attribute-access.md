---
kind: lesson
stable_key: advanced-python-interview/data-model/dunder-catalog-and-attribute-access
course: advanced-python-interview
section: data-model
section_title: Data Model & Descriptors
section_position: 9
section_group: Advanced
title: Dunder Catalog, Attribute Access & Class State
position: 5
estimated_minutes: 20
source:
  - knowledge/backend/python/python-oop-lld.md
  - knowledge/backend/python/python-core.md
---

The first data-model lesson covered the dunders interviewers ask about most. This one is the rest of the catalog (reflected and in-place operators, truthiness, containers, formatting, `__new__`/`__del__`), the attribute-access hooks and their recursion trap, `functools.total_ordering`, and the class-versus-instance state questions that always sit next to them.

## Operators: reflected, in-place and unary

`a + b` first tries `a.__add__(b)`. If that returns `NotImplemented` (or `a`'s type has no `__add__`), Python tries the **reflected** method `b.__radd__(a)`. That is why `sum([Money(1), Money(2)])` needs `__radd__`: `sum` starts from the int `0`, so the first step is `0 + Money(1)`. `a += b` tries `__iadd__` first (mutate and return `self`), and falls back to `a = a + b` when it is missing. Unary operators have their own hooks.

```python
class Money:
    def __init__(self, amount):
        self.amount = amount

    def __repr__(self):
        return f"Money({self.amount})"

    def __add__(self, other):
        if isinstance(other, Money):
            return Money(self.amount + other.amount)
        if isinstance(other, int):
            return Money(self.amount + other)
        return NotImplemented

    def __radd__(self, other):          # int + Money lands here
        return self.__add__(other)

    def __iadd__(self, other):          # += mutates in place
        self.amount += other.amount
        return self

    def __neg__(self):
        return Money(-self.amount)

    def __abs__(self):
        return Money(abs(self.amount))


print(5 + Money(10))                    # Money(15)  -> __radd__
print(sum([Money(1), Money(2)]))        # Money(3)   -> 0 + Money(1) needs __radd__
m = Money(1)
alias = m
m += Money(4)
print(alias)                            # Money(5)   -> __iadd__ mutated the shared object
print(-m, abs(Money(-3)))               # Money(-5) Money(3)
```

Immutable types (`int`, `str`, `tuple`) have no `__iadd__`, so `x += 1` rebinds the name; mutable ones (`list`) implement it and change the object in place, which is why `alias` above sees the change.

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-operators-q1", "type": "mcq",
      "prompt": "sum([Money(1), Money(2)]) raises TypeError for a class with __add__ but no __radd__. Why?",
      "options": [
        {"id": "a", "text": "sum starts with the int 0, so the first step is 0 + Money(1), which needs Money.__radd__"},
        {"id": "b", "text": "sum requires __iadd__"},
        {"id": "c", "text": "sum requires __len__"},
        {"id": "d", "text": "__add__ can only be used with the + operator, never inside sum"}
      ],
      "correct": "a",
      "explanation": "int.__add__ returns NotImplemented for a Money, so Python tries Money.__radd__(0). Without it the addition fails." },
    { "id": "advanced-python-interview-data-model-dunder-catalog-operators-q2", "type": "mcq",
      "prompt": "What does a += b do when the left operand's class defines __iadd__?",
      "options": [
        {"id": "a", "text": "Calls __add__ and rebinds the name"},
        {"id": "b", "text": "Calls __iadd__ and rebinds the name to whatever it returns (normally self, mutated in place)"},
        {"id": "c", "text": "Calls __radd__ on b"},
        {"id": "d", "text": "Raises TypeError"}
      ],
      "correct": "b",
      "explanation": "__iadd__ is tried first; its return value is bound to the name. Returning self is the convention for in-place mutation." }
] }
```

## Truthiness: `__bool__`, `__len__` and `__index__`

Every object has a boolean context in `if`, `while` and `filter()`. Falsy: `0`, `0.0`, `""`, `[]`, `{}`, `()`, `set()`, `None`, `False`; everything else is truthy. For your own classes Python calls `__bool__`; if that is missing it falls back to `__len__` (zero is falsy); if neither exists the object is always truthy. `__index__` is the hook for "usable as an integer index": slicing, `range`, `hex()` and `bin()` all call it, and it is stricter than `__int__` (a float must not be usable as an index).

```python
a = [1, 0, "0", [], {}, (), "hello", ""]
print(list(filter(bool, a)))        # [1, '0', 'hello']  ("0" is a non-empty string, so truthy)


class Basket:
    def __init__(self, items):
        self.items = items

    def __len__(self):
        return len(self.items)


class Flag:
    def __bool__(self):
        return False


class Slot:
    def __index__(self):
        return 2


print(bool(Basket([])), bool(Basket([1])))   # False True  (falls back to __len__)
print(bool(Flag()))                          # False
print(["a", "b", "c", "d"][Slot()])          # c   -> __index__ makes it a valid index
print(hex(Slot()), bin(Slot()))              # 0x2 0b10
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-truthiness-q1", "type": "mcq",
      "prompt": "A class defines __len__ returning 0 and no __bool__. What is bool(instance)?",
      "options": [
        {"id": "a", "text": "True, objects are truthy by default"},
        {"id": "b", "text": "False, truthiness falls back to __len__ when __bool__ is missing"},
        {"id": "c", "text": "TypeError"},
        {"id": "d", "text": "None"}
      ],
      "correct": "b",
      "explanation": "Lookup order is __bool__, then __len__, then default True." },
    { "id": "advanced-python-interview-data-model-dunder-catalog-truthiness-q2", "type": "mcq",
      "prompt": "Which dunder lets an object be used directly as a list index or slice bound?",
      "options": [
        {"id": "a", "text": "__int__"},
        {"id": "b", "text": "__float__"},
        {"id": "c", "text": "__index__"},
        {"id": "d", "text": "__getitem__"}
      ],
      "correct": "c",
      "explanation": "__index__ marks a lossless integer conversion; sequences, range, hex and bin call it." }
] }
```

## Containers: `__contains__`, `__setitem__`, `__delitem__`

`len(obj)` and `obj[key]` are only part of the container protocol. `key in obj` calls `__contains__` (without it Python falls back to iterating via `__iter__`/`__getitem__`, which is O(n)), `obj[key] = v` calls `__setitem__`, and `del obj[key]` calls `__delitem__`. Any custom data structure should implement the set it supports so it behaves like a built-in.

```python
class Registry:
    def __init__(self):
        self._data = {}

    def __len__(self):
        return len(self._data)

    def __getitem__(self, key):
        return self._data[key]

    def __setitem__(self, key, value):
        self._data[key] = value

    def __delitem__(self, key):
        del self._data[key]

    def __contains__(self, key):        # O(1), no iteration needed
        return key in self._data


r = Registry()
r["a"] = 1
print("a" in r, "b" in r, len(r))       # True False 1
del r["a"]
print("a" in r)                         # False
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-containers-q1", "type": "mcq",
      "prompt": "Which statement triggers __delitem__?",
      "options": [
        {"id": "a", "text": "del obj"},
        {"id": "b", "text": "del obj[key]"},
        {"id": "c", "text": "obj.pop(key)"},
        {"id": "d", "text": "obj[key] = None"}
      ],
      "correct": "b",
      "explanation": "del obj only unbinds the name; del obj[key] calls type(obj).__delitem__(obj, key)." }
] }
```

## Representation: `__str__` vs `__repr__`, `__format__`, `__bytes__`

`__repr__` is for developers: unambiguous, ideally eval-able. `__str__` is for end users. Ask `repr()` "what is this object?" and `str()` "how do I display this?". Always define `__repr__`; add `__str__` only when you want a different user-facing format.

| Scenario | Which is called |
|---|---|
| `print(obj)` | `__str__` |
| `repr(obj)`, debugger, logs | `__repr__` |
| Inside a list `[obj]` | `__repr__` |
| `f"{obj!r}"` | `__repr__` (`!r` forces repr, `!s` forces str) |
| `__str__` not defined | falls back to `__repr__` |
| `__repr__` not defined | default `<Point object at 0x...>` |

`format(obj, spec)` and f-string specs (`f"{obj:spec}"`) call `__format__(self, spec)`; `bytes(obj)` calls `__bytes__`. Built-ins use the same hook: `format(10, "b")` is `'1010'` and `format(10, "X")` is `'A'`.

```python
class Point:
    def __init__(self, x, y):
        self.x = x
        self.y = y

    def __repr__(self):
        return f"Point({self.x}, {self.y})"      # dev-friendly, recreatable

    def __str__(self):
        return f"({self.x}, {self.y})"           # user-friendly

    def __format__(self, spec):
        if spec == "polar":
            return f"r={(self.x ** 2 + self.y ** 2) ** 0.5:.1f}"
        return str(self)

    def __bytes__(self):
        return f"{self.x},{self.y}".encode()


p = Point(3, 4)
print(repr(p))                 # Point(3, 4)
print(str(p))                  # (3, 4)
print(p)                       # (3, 4)  <- print uses __str__
print([p])                     # [Point(3, 4)]  <- containers use __repr__
print(f"{p!r} {p} {p:polar}")  # Point(3, 4) (3, 4) r=5.0
print(bytes(p))                # b'3,4'


class OnlyRepr:
    def __repr__(self):
        return "OnlyRepr()"


print(str(OnlyRepr()))         # OnlyRepr()  <- __str__ falls back to __repr__
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-repr-q1", "type": "mcq",
      "prompt": "A class defines only __repr__. What does print(obj) show?",
      "options": [
        {"id": "a", "text": "The default <... object at 0x...> text"},
        {"id": "b", "text": "Whatever __repr__ returns, because __str__ falls back to __repr__"},
        {"id": "c", "text": "An AttributeError"},
        {"id": "d", "text": "An empty string"}
      ],
      "correct": "b",
      "explanation": "object.__str__ calls repr(self). The reverse is not true: a class with only __str__ still prints the default text for repr()." },
    { "id": "advanced-python-interview-data-model-dunder-catalog-repr-q2", "type": "mcq",
      "prompt": "What does f\"{obj!r}\" do?",
      "options": [
        {"id": "a", "text": "Formats using __format__ with spec 'r'"},
        {"id": "b", "text": "Calls repr(obj) before formatting"},
        {"id": "c", "text": "Calls str(obj)"},
        {"id": "d", "text": "Reverses the string"}
      ],
      "correct": "b",
      "explanation": "!r applies repr(), !s applies str(), !a applies ascii(), before the format spec runs." }
] }
```

## Attribute access: `__getattr__` vs `__getattribute__`

`__getattribute__` runs on **every** attribute read. `__getattr__` is the fallback, called only when normal lookup (instance dict, class, MRO) fails. `__setattr__` and `__delattr__` intercept writes and deletes; `__dir__` customizes what `dir(obj)` lists.

The trap: inside `__getattribute__` (or `__setattr__`), touching `self.anything` re-enters the same hook and recurses forever. Delegate to `super()` or `object.__getattribute__` instead.

```python
class Lazy:
    def __init__(self):
        self.real = 1

    def __getattr__(self, name):                    # only for MISSING attributes
        return f"<default for {name}>"


class Logged:
    def __init__(self):
        self.value = 42

    def __getattribute__(self, name):               # EVERY read, even self.value
        print(f"reading {name}")
        return super().__getattribute__(name)       # NOT self.__dict__[name]


class Broken:
    value = 1

    def __getattribute__(self, name):
        return self.value                            # self.value calls __getattribute__ again


l = Lazy()
print(l.real, l.missing)        # 1 <default for missing>
print(Logged().value)           # reading value / 42
try:
    Broken().value
except RecursionError:
    print("RecursionError")
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-attr-access-q1", "type": "mcq",
      "prompt": "When is __getattr__ called?",
      "options": [
        {"id": "a", "text": "On every attribute read"},
        {"id": "b", "text": "Only when normal lookup fails to find the attribute"},
        {"id": "c", "text": "Only when assigning attributes"},
        {"id": "d", "text": "Only for dunder attributes"}
      ],
      "correct": "b",
      "explanation": "__getattribute__ is the unconditional hook; __getattr__ is the fallback after it raises AttributeError." },
    { "id": "advanced-python-interview-data-model-dunder-catalog-attr-access-q2", "type": "mcq",
      "prompt": "Why does reading self.x inside __getattribute__ cause infinite recursion?",
      "options": [
        {"id": "a", "text": "self.x is itself an attribute read, which calls __getattribute__ again"},
        {"id": "b", "text": "Python forbids attribute reads in dunder methods"},
        {"id": "c", "text": "__getattribute__ runs only once per object"},
        {"id": "d", "text": "x is missing, so __getattr__ is called forever"}
      ],
      "correct": "a",
      "explanation": "Use super().__getattribute__(name) or object.__getattribute__(self, name) to read without re-entering the hook." }
] }
```

## `functools.total_ordering`

Sorting and comparing needs `__lt__`, `__le__`, `__gt__`, `__ge__` plus `__eq__`. Define `__eq__` and **one** ordering method, decorate the class, and `total_ordering` generates the rest. It costs a little speed per comparison versus hand-written methods, so for hot paths write them out (or use `@dataclass(order=True)`, covered in the dataclasses lessons).

```python
from functools import total_ordering


@total_ordering
class Version:
    def __init__(self, major, minor):
        self.major, self.minor = major, minor

    def __eq__(self, other):
        return (self.major, self.minor) == (other.major, other.minor)

    def __lt__(self, other):
        return (self.major, self.minor) < (other.major, other.minor)

    def __repr__(self):
        return f"v{self.major}.{self.minor}"


print(Version(1, 2) <= Version(1, 3))                    # True  (__le__ generated)
print(Version(2, 0) > Version(1, 9))                     # True  (__gt__ generated)
print(sorted([Version(2, 0), Version(1, 5), Version(1, 2)]))  # [v1.2, v1.5, v2.0]
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-total-ordering-q1", "type": "mcq",
      "prompt": "What must a class define for @total_ordering to work?",
      "options": [
        {"id": "a", "text": "__eq__ and exactly one of __lt__, __le__, __gt__, __ge__"},
        {"id": "b", "text": "All four ordering methods"},
        {"id": "c", "text": "Only __hash__"},
        {"id": "d", "text": "__index__"}
      ],
      "correct": "a",
      "explanation": "The decorator derives the other three ordering methods from __eq__ plus one given method." }
] }
```

## Lifecycle: `__new__`, `__del__`, `__dir__`

`__new__(cls, ...)` **creates** the instance (a static method returning it); `__init__` then initializes it. Override `__new__` for immutable subclasses (`int`, `str`, `tuple`), singletons and caching. `__del__` runs when the object is about to be destroyed; its timing is not guaranteed (see the garbage-collection lessons), so never rely on it for releasing resources, use a context manager. `__dir__` customizes `dir(obj)`.

```python
class Singleton:
    _instance = None

    def __new__(cls, *args, **kwargs):
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance

    def __init__(self, value):
        self.value = value                 # runs on EVERY Singleton(...) call


class Celsius(float):
    def __new__(cls, degrees):            # immutable type: value fixed at creation
        return super().__new__(cls, degrees)

    def __dir__(self):
        return ["degrees_f"]

    @property
    def degrees_f(self):
        return self * 9 / 5 + 32


a, b = Singleton(1), Singleton(2)
print(a is b, a.value)                     # True 2   (same object, re-initialized)
print(Celsius(100).degrees_f)              # 212.0
print(dir(Celsius(0)))                     # ['degrees_f']
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-lifecycle-q1", "type": "mcq",
      "prompt": "Which runs first when you call MyClass()?",
      "options": [
        {"id": "a", "text": "__init__, then __new__"},
        {"id": "b", "text": "__new__ creates the instance, then __init__ initializes it"},
        {"id": "c", "text": "__del__"},
        {"id": "d", "text": "Only __init__ exists; __new__ is optional sugar"}
      ],
      "correct": "b",
      "explanation": "__new__ returns the instance; if it returns an instance of cls, __init__ is then called on it." }
] }
```

## Metaprogramming hooks: `__class_getitem__`, `__instancecheck__`

`__class_getitem__(cls, key)` makes `MyClass[int]` valid syntax on the **class** (this is how `list[int]` works). `__instancecheck__` is defined on a **metaclass** and customizes `isinstance(obj, SomeClass)`; `__subclasscheck__` does the same for `issubclass`.

```python
class Box:
    def __class_getitem__(cls, item):
        return f"{cls.__name__}[{item.__name__}]"


class EvenMeta(type):
    def __instancecheck__(cls, instance):
        return isinstance(instance, int) and instance % 2 == 0


class Even(metaclass=EvenMeta):
    pass


print(Box[int])                     # Box[int]
print(isinstance(4, Even), isinstance(3, Even))   # True False
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-meta-hooks-q1", "type": "mcq",
      "prompt": "Where must __instancecheck__ be defined to change isinstance(x, Cls)?",
      "options": [
        {"id": "a", "text": "On Cls itself as an instance method"},
        {"id": "b", "text": "On Cls's metaclass"},
        {"id": "c", "text": "On x's class"},
        {"id": "d", "text": "In the builtins module"}
      ],
      "correct": "b",
      "explanation": "isinstance(x, Cls) calls type(Cls).__instancecheck__(Cls, x), so the hook lives on the metaclass." }
] }
```

## Class vs instance variables, `@classmethod` state and `.mro()`

A class variable lives on the class and is shared; an instance variable lives in the instance `__dict__`. Reading `obj.attr` finds the instance value first, then the class's. **Assigning** `obj.attr = ...` always creates or updates the instance attribute and *shadows* the class one, while `Class.attr = ...` changes it for every instance that has not shadowed it. A `@classmethod` can change class state (not only act as an alternate constructor); a `@staticmethod` is a namespaced utility with no access to class or instance. `Cls.mro()` (same list as `Cls.__mro__`, as a list) shows lookup order, and `super()` follows it.

```python
class Dog:
    species = "Canis lupus"          # class variable, shared

    def __init__(self, name):
        self.name = name             # instance variable, per object


d1, d2 = Dog("Bruno"), Dog("Max")
print(d1.species, d2.species)        # Canis lupus Canis lupus
Dog.species = "Changed"
print(d1.species, d2.species)        # Changed Changed
d1.species = "Shadowed"              # creates an instance attribute only
print(d1.species, d2.species, Dog.species)   # Shadowed Changed Changed


class Pizza:
    base_price = 10

    def __init__(self, toppings):
        self.toppings = toppings

    @classmethod
    def margherita(cls):
        return cls(["mozzarella", "basil"])        # alternate constructor

    @classmethod
    def update_base_price(cls, new_price):
        cls.base_price = new_price                 # modifies class attribute

    @staticmethod
    def is_valid_topping(topping):
        return topping in ["mozzarella", "basil", "pepperoni"]   # no class/instance access


pizza = Pizza.margherita()
Pizza.update_base_price(12)
print(pizza.base_price, Pizza.is_valid_topping("basil"))   # 12 True


class A: pass
class B(A): pass
class C(A): pass
class D(B, C): pass
print([k.__name__ for k in D.mro()])   # ['D', 'B', 'C', 'A', 'object']
```

Python has no enforced `private`. The convention is `_name` for internal, `__name` (mangled to `_Class__name`) to avoid subclass collisions, and `@property` for controlled access; the philosophy is "we are all consenting adults here". Related earlier lessons: Encapsulation and `@staticmethod`/`@classmethod` (OOP section), MRO (this section).

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-model-dunder-catalog-class-state-q1", "type": "mcq",
      "prompt": "After d1.species = 'X' (where species is a class variable), what does d2.species return?",
      "options": [
        {"id": "a", "text": "'X'"},
        {"id": "b", "text": "The class value; the assignment only created an attribute on d1"},
        {"id": "c", "text": "AttributeError"},
        {"id": "d", "text": "None"}
      ],
      "correct": "b",
      "explanation": "Assignment through an instance never writes to the class; it shadows the class attribute on that instance only." },
    { "id": "advanced-python-interview-data-model-dunder-catalog-class-state-q2", "type": "mcq",
      "prompt": "Pizza.update_base_price(12) is a @classmethod doing cls.base_price = 12. What changes?",
      "options": [
        {"id": "a", "text": "Only the instance that called it"},
        {"id": "b", "text": "The class attribute, visible to every instance that has not shadowed it"},
        {"id": "c", "text": "Nothing, classmethods are read-only"},
        {"id": "d", "text": "It raises because cls is immutable"}
      ],
      "correct": "b",
      "explanation": "cls is the class object, so assigning to it changes shared class state." }
] }
```

## Key takeaways

- `+` tries `__add__`, then the other operand's `__radd__` (this is what `sum` needs); `+=` tries `__iadd__` then falls back to `__add__`.
- Truthiness: `__bool__`, then `__len__`, then always true. `__index__` means "safe as an integer index".
- `print` and `str` use `__str__` (fallback `__repr__`); containers and `!r` use `__repr__`; always define `__repr__`.
- `__getattribute__` runs on every read, `__getattr__` only on misses; use `super().__getattribute__` inside to avoid infinite recursion.
- `total_ordering`: `__eq__` plus one ordering method gives all six comparisons.
- `__new__` creates, `__init__` initializes, `__del__` is not a cleanup mechanism.
- Writing through an instance shadows a class variable; writing through the class or a `@classmethod` changes it for everyone.
