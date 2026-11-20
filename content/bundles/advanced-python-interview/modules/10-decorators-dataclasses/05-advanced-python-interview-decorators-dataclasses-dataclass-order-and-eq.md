---
kind: lesson
stable_key: advanced-python-interview/decorators-dataclasses/dataclass-order-and-eq
course: advanced-python-interview
section: decorators-dataclasses
section_title: Decorators, Dataclasses & Metaprogramming
section_position: 10
section_group: Advanced
title: Dataclass order=True, eq=False and field options
position: 5
estimated_minutes: 10
source:
  - knowledge/backend/python/python-dataclasses.md
---

Adds the dataclass options the earlier dataclass lesson did not cover: ordering, turning off generated equality, and hiding a field from `repr`.

## `order=True`: comparisons by field order

`@dataclass(order=True)` generates `<`, `<=`, `>`, `>=` that compare instances as tuples of their fields **in declaration order**, so field order decides the sort. It requires `eq=True` (the default) and compares only same-class instances.

```python
from dataclasses import dataclass


@dataclass(order=True)
class Player:
    score: int
    name: str


a, b = Player(10, "zed"), Player(10, "amy")
print(a > b)                                   # True: scores tie, then "zed" > "amy"
print(sorted([Player(5, "x"), Player(1, "y"), Player(3, "z")]))
# [Player(score=1, name='y'), Player(score=3, name='z'), Player(score=5, name='x')]
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-decorators-dataclasses-order-q1", "type": "mcq",
      "prompt": "With @dataclass(order=True) and fields (score, name), how are two instances compared?",
      "options": [
        {"id": "a", "text": "As tuples (score, name), in field declaration order"},
        {"id": "b", "text": "Alphabetically by field name"},
        {"id": "c", "text": "By id()"},
        {"id": "d", "text": "Only by the first field, ties are errors"}
      ],
      "correct": "a",
      "explanation": "Generated ordering compares (self.score, self.name) < (other.score, other.name)." }
] }
```

## `eq=False` and `field(repr=False)`

By default a dataclass generates `__eq__` comparing all fields, which also sets `__hash__` to `None` (unhashable) unless `frozen=True`. `eq=False` skips that: instances keep identity equality (`a == b` only if the same object) and stay hashable by identity, which is right for entities with lifecycle (connections, sessions). `field(repr=False)` hides a field, such as a password, from the generated `__repr__` (and so from logs).

```python
from dataclasses import dataclass, field


@dataclass
class Point:
    x: int
    y: int


@dataclass(eq=False)
class Session:
    user: str
    token: str = field(repr=False)


print(Point(1, 2) == Point(1, 2))              # True (field-wise)
try:
    hash(Point(1, 2))
except TypeError:
    print("unhashable")                        # eq=True without frozen removes __hash__
s1, s2 = Session("amy", "secret"), Session("amy", "secret")
print(s1 == s2, s1 == s1, hash(s1) is not None)  # False True True
print(s1)                                      # Session(user='amy')   token hidden
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-decorators-dataclasses-eq-q1", "type": "mcq",
      "prompt": "Two @dataclass(eq=False) instances hold identical field values. What does a == b return?",
      "options": [
        {"id": "a", "text": "True"},
        {"id": "b", "text": "False, equality falls back to identity"},
        {"id": "c", "text": "TypeError"},
        {"id": "d", "text": "None"}
      ],
      "correct": "b",
      "explanation": "No __eq__ is generated, so object's identity comparison applies." },
    { "id": "advanced-python-interview-decorators-dataclasses-eq-q2", "type": "mcq",
      "prompt": "Why is a default @dataclass (eq=True, not frozen) unhashable?",
      "options": [
        {"id": "a", "text": "Field-wise equality on mutable data would make hashes change, so __hash__ is set to None"},
        {"id": "b", "text": "Dataclasses cannot define __hash__"},
        {"id": "c", "text": "Only frozen=True is allowed"},
        {"id": "d", "text": "hash() only works on ints"}
      ],
      "correct": "a",
      "explanation": "Mutable value-equal objects must not be dict keys; use frozen=True (or unsafe_hash=True deliberately) for hashability." },
    { "id": "advanced-python-interview-decorators-dataclasses-eq-q3", "type": "mcq",
      "prompt": "What does field(repr=False) do?",
      "options": [
        {"id": "a", "text": "Removes the attribute from the instance"},
        {"id": "b", "text": "Leaves the field out of the generated __repr__"},
        {"id": "c", "text": "Makes the field read-only"},
        {"id": "d", "text": "Excludes it from __eq__"}
      ],
      "correct": "b",
      "explanation": "repr=False only affects the generated repr; use compare=False to exclude it from equality." }
] }
```

## Key takeaways

- `order=True`: comparisons use field declaration order as a tuple; needs `eq=True`.
- Default dataclass is value-equal and unhashable; `frozen=True` restores hashing, `eq=False` keeps identity semantics.
- `field(repr=False)` hides secrets from `repr`; `compare=False` excludes from equality.
