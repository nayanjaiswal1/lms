-- ══════════════════════════════════════════════════════════════════════════
-- GENERATED FILE — DO NOT EDIT.
-- Source: canonical markdown content (content/courses/**).
-- Regenerate via: cd backend && go run ./cmd/coursegen generate
-- Generated at: 2026-11-12T14:01:19Z
-- ══════════════════════════════════════════════════════════════════════════

BEGIN;

-- ─── Course: Python: Fundamentals to Advanced ─────────────────────────────────────────────
INSERT INTO courses (id, org_id, creator_id, title, slug, description, cover_url, difficulty, tags, status, is_free, is_public, estimated_hours, enforce_sequential)
VALUES ('a575d044-3374-561b-9cf6-d44aa7b0f855', '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000012', 'Python: Fundamentals to Advanced', 'advanced-python-interview', 'One Python course from core language to senior-interview depth. The Fundamentals block covers types and mutability, copy semantics, functions, scope and closures, exceptions, OOP essentials, complexity, optimization and testing. The Advanced block covers CPython internals and memory, the GIL, threading vs multiprocessing vs asyncio, the data model, iterators and generators, serialization, metaclasses, context managers, weak references, decorators, dataclasses, functools, descriptors, and advanced typing. Every lesson ships runnable "Try it Yourself" Python code boxes.', '/course-covers/advanced-python-interview.svg', 'intermediate', ARRAY['python','interview-prep','concurrency','memory-management','fundamentals','advanced'], 'published', true, false, 20.7, false)
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, description=EXCLUDED.description, cover_url=EXCLUDED.cover_url, tags=EXCLUDED.tags, is_public=EXCLUDED.is_public, estimated_hours=EXCLUDED.estimated_hours, enforce_sequential=EXCLUDED.enforce_sequential, updated_at=now();

UPDATE course_sections SET position = position + 100000 WHERE course_id = 'a575d044-3374-561b-9cf6-d44aa7b0f855';
UPDATE course_modules SET position = position + 100000 WHERE course_id = 'a575d044-3374-561b-9cf6-d44aa7b0f855';

-- Section: Core Language
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('ddde0231-8e2c-52dd-a516-cb2c457edee3', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Core Language', 0, 'Fundamentals')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('02cafbdd-120a-5fe5-8160-ade3ea6d4b0b', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'ddde0231-8e2c-52dd-a516-cb2c457edee3', 'How Python Runs & Data Types', 'notes', 0, $md$Opening interview questions usually probe two things: do you know what actually happens when you run a `.py` file, and do you understand which built-in types can change in place. Most "weird Python behavior" bugs trace back to one of those two.

## How CPython runs your code

Python is dynamically typed and object-oriented, and it is usually called "interpreted" — but the reference implementation (CPython) first **compiles** your source to bytecode, then a **Python Virtual Machine (PVM)** executes that bytecode instruction by instruction. Bytecode is cached in `.pyc` files so unchanged modules skip recompilation. There is no native machine code up front, which is why pure-Python loops are slower than compiled languages.

```python
import dis

def f(a):
    return a + 1

dis.dis(f)  # prints the bytecode the PVM runs: load a, load 1, add, return
```

The exact opcode names differ between Python versions, but the shape is always the same: a short stack-machine program per function.

```text
source (.py) -> CPython compiler -> bytecode (.pyc) -> PVM -> execution
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-runs-q1",
      "type": "mcq",
      "prompt": "What does CPython do with your source file before executing it?",
      "options": [
        { "id": "a", "text": "Compiles it to native machine code for your CPU" },
        { "id": "b", "text": "Compiles it to bytecode, which the Python Virtual Machine then executes" },
        { "id": "c", "text": "Reads and executes each source character directly with no intermediate form" },
        { "id": "d", "text": "Translates it to C and calls the system compiler" }
      ],
      "correct": "b",
      "explanation": "CPython compiles source to bytecode (cached as .pyc) and the PVM interprets that bytecode. It does not emit native machine code."
    }
  ]
}
```

## Mutable vs immutable types

An **immutable** object cannot change after creation; "modifying" it really builds a new object. A **mutable** object changes in place, so every name bound to it sees the change.

- Immutable: `int`, `float`, `bool`, `str`, `tuple`, `None`
- Mutable: `list`, `set`, `dict`

```python
x = "hello"
y = x
y = "world"   # rebinds y to a new object
print(x)      # hello

a = [1, 2, 3]
b = a         # same object, two names
b.append(4)
print(a)      # [1, 2, 3, 4]
```

A tuple is immutable, but only *shallowly*: it fixes which objects it holds, not whether those objects can change.

```python
t = ([1], 2)
t[0].append(9)
print(t)  # ([1, 9], 2)
try:
    t[1] = 3
except TypeError as e:
    print(e)  # 'tuple' object does not support item assignment
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-mutability-q1",
      "type": "mcq",
      "prompt": "After `a = [1, 2, 3]; b = a; b.append(4)`, what is `a`?",
      "options": [
        { "id": "a", "text": "[1, 2, 3]" },
        { "id": "b", "text": "[1, 2, 3, 4]" },
        { "id": "c", "text": "A TypeError is raised" },
        { "id": "d", "text": "[4]" }
      ],
      "correct": "b",
      "explanation": "Assignment copies the reference, not the list. Both names point to one mutable list, so the append is visible through both."
    },
    {
      "id": "core-language-mutability-q2",
      "type": "mcq",
      "prompt": "Given `t = ([1], 2)`, which statement is true?",
      "options": [
        { "id": "a", "text": "`t[0].append(9)` raises TypeError because tuples are immutable" },
        { "id": "b", "text": "`t[0].append(9)` works, but `t[1] = 3` raises TypeError" },
        { "id": "c", "text": "Both operations work" },
        { "id": "d", "text": "Both operations raise TypeError" }
      ],
      "correct": "b",
      "explanation": "A tuple's slots cannot be reassigned, but a mutable object stored inside it can still be mutated."
    }
  ]
}
```

## list vs tuple vs set vs dict

| Type | Ordered | Mutable | Duplicates | Typical use |
|---|---|---|---|---|
| `list` | yes, indexed | yes | allowed | ordered, changing sequence |
| `tuple` | yes, indexed | no | allowed | fixed record; hashable if its items are, so usable as a dict key |
| `set` | no index | yes | removed | uniqueness, fast membership tests |
| `dict` | insertion-ordered (3.7+) | yes | unique keys | key-to-value lookup |

Dict keys and set members must be **hashable**, which in practice means immutable. A tuple of numbers works as a key; a list raises `TypeError: unhashable type`.

```python
print([1, 2, 2, 3])   # [1, 2, 2, 3]
print((1, 2, 2, 3))   # (1, 2, 2, 3)
print({1, 2, 2, 3})   # {1, 2, 3}
print({(0, 0): "origin"}[(0, 0)])  # origin
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-containers-q1",
      "type": "mcq",
      "prompt": "Which of these can be used as a dictionary key?",
      "options": [
        { "id": "a", "text": "[1, 2]" },
        { "id": "b", "text": "{1, 2}" },
        { "id": "c", "text": "(1, 2)" },
        { "id": "d", "text": "{'a': 1}" }
      ],
      "correct": "c",
      "explanation": "Keys must be hashable. A tuple of hashable items is hashable; lists, sets and dicts are mutable and therefore unhashable."
    }
  ]
}
```

## The mutable default argument trap

Default values are evaluated **once**, when the `def` statement runs, not on each call. A mutable default is therefore one shared object across all calls.

```python
def add(item, lst=[]):
    lst.append(item)
    return lst

print(add(1))  # [1]
print(add(2))  # [1, 2] -- same list reused
print(add.__defaults__)  # ([1, 2],)
```

The standard fix is a `None` sentinel, creating the list inside the body.

```python
def add(item, lst=None):
    if lst is None:
        lst = []
    lst.append(item)
    return lst

print(add(1))  # [1]
print(add(2))  # [2]
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-default-arg-q1",
      "type": "mcq",
      "prompt": "Why does `def add(item, lst=[])` accumulate items across calls?",
      "options": [
        { "id": "a", "text": "The default list is created once at function definition time and shared by every call" },
        { "id": "b", "text": "Python caches the return value of every function" },
        { "id": "c", "text": "Lists are global variables by default" },
        { "id": "d", "text": "The default is re-evaluated each call but appended to the previous result" }
      ],
      "correct": "a",
      "explanation": "Defaults are evaluated once when `def` executes. Use `None` and build a fresh list inside the function."
    }
  ]
}
```

## Truthy and falsy values

Every object has a boolean value, used implicitly by `if`, `while` and `filter`. The **falsy** ones are `0`, `0.0`, `""`, `[]`, `{}`, `()`, `set()`, `None` and `False`. Everything else is truthy — including the non-empty string `"0"`, a classic trap.

```python
a = [1, 0, "0", [], {}, (), "hello", ""]
print(list(filter(bool, a)))  # [1, '0', 'hello']
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-truthy-q1",
      "type": "mcq",
      "prompt": "Which value is truthy?",
      "options": [
        { "id": "a", "text": "\"0\"" },
        { "id": "b", "text": "0.0" },
        { "id": "c", "text": "set()" },
        { "id": "d", "text": "None" }
      ],
      "correct": "a",
      "explanation": "Only empty or zero values are falsy. \"0\" is a non-empty string, so it is truthy."
    }
  ]
}
```
$md$, 12, $json$[{"id":"core-language-runs-q1","type":"mcq","correct":"b"},{"id":"core-language-mutability-q1","type":"mcq","correct":"b"},{"id":"core-language-mutability-q2","type":"mcq","correct":"b"},{"id":"core-language-containers-q1","type":"mcq","correct":"c"},{"id":"core-language-default-arg-q1","type":"mcq","correct":"a"},{"id":"core-language-truthy-q1","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('f1133c07-28d5-5d55-aebe-7d44d092a06f', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'ddde0231-8e2c-52dd-a516-cb2c457edee3', 'Numbers: Base Conversion & Float Comparison', 'notes', 1, $md$Two staple warm-up questions: convert a number between bases, and explain why `0.1 + 0.2 != 0.3`. Both have short, precise answers.

## Converting between number bases

`bin`, `oct` and `hex` turn an int into a **string** with a `0b`/`0o`/`0x` prefix. `int(text, base)` goes the other way. To convert between two non-decimal bases, go through an int.

```python
print(bin(10), oct(10), hex(10))   # 0b1010 0o12 0xa
print(int("1010", 2), int("12", 8), int("a", 16))  # 10 10 10
print(hex(int("1010", 2)))         # 0xa
print(bin(10)[2:])                 # 1010
```

`format()` avoids the prefix and controls case and padding.

```python
print(format(10, 'b'))     # 1010
print(format(10, 'X'))     # A
print(format(10, '#010b')) # 0b00001010
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-bases-q1",
      "type": "mcq",
      "prompt": "What does `int(\"a\", 16)` return?",
      "options": [
        { "id": "a", "text": "10" },
        { "id": "b", "text": "'0xa'" },
        { "id": "c", "text": "ValueError" },
        { "id": "d", "text": "16" }
      ],
      "correct": "a",
      "explanation": "int(text, base) parses the string in the given base and returns a decimal int; hex digit 'a' is 10."
    },
    {
      "id": "core-language-bases-q2",
      "type": "mcq",
      "prompt": "Which call returns the binary digits of 10 without the `0b` prefix?",
      "options": [
        { "id": "a", "text": "bin(10)" },
        { "id": "b", "text": "format(10, 'b')" },
        { "id": "c", "text": "int(10, 2)" },
        { "id": "d", "text": "hex(10)" }
      ],
      "correct": "b",
      "explanation": "bin() keeps the prefix; format(10, 'b') returns '1010'. int(10, 2) is invalid because the first argument must be a string when a base is given."
    }
  ]
}
```

## Infinity as a sentinel

`float("inf")` (or the clearer `math.inf`) compares greater than every number, which makes it the natural starting value when tracking a running minimum. It exists only for floats: converting it to int fails.

```python
import math

smallest = math.inf
for n in [7, 3, 9]:
    smallest = min(smallest, n)
print(smallest)  # 3

print(math.inf > 10**100)  # True
try:
    int(float("inf"))
except OverflowError as e:
    print(e)  # cannot convert float infinity to integer
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-inf-q1",
      "type": "mcq",
      "prompt": "What does `int(float(\"inf\"))` do?",
      "options": [
        { "id": "a", "text": "Returns a very large int" },
        { "id": "b", "text": "Returns 0" },
        { "id": "c", "text": "Raises OverflowError" },
        { "id": "d", "text": "Returns None" }
      ],
      "correct": "c",
      "explanation": "Infinity has no integer representation, so the conversion raises OverflowError."
    }
  ]
}
```

## Comparing floats safely

Floats are binary approximations, so many decimal fractions are not exact. Comparing with `==` is a bug waiting to happen. Use `math.isclose`, which applies a relative tolerance (default `1e-09`).

```python
import math

print(0.1 + 0.2)                 # 0.30000000000000004
print(0.1 + 0.2 == 0.3)          # False
print(math.isclose(0.1 + 0.2, 0.3))  # True
```

The default is purely relative, so values near zero need an absolute tolerance too.

```python
import math

print(math.isclose(1e-10, 2e-10))                 # False
print(math.isclose(1e-10, 2e-10, abs_tol=1e-9))   # True
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-isclose-q1",
      "type": "mcq",
      "prompt": "Why is `0.1 + 0.2 == 0.3` False in Python?",
      "options": [
        { "id": "a", "text": "Python's + operator is imprecise for small numbers" },
        { "id": "b", "text": "0.1 and 0.2 cannot be represented exactly in binary floating point, so the sum is slightly off 0.3" },
        { "id": "c", "text": "Floats are stored as strings" },
        { "id": "d", "text": "== always fails on floats" }
      ],
      "correct": "b",
      "explanation": "IEEE-754 binary floats approximate most decimal fractions; the sum is 0.30000000000000004. Use math.isclose instead of ==."
    },
    {
      "id": "core-language-isclose-q2",
      "type": "mcq",
      "prompt": "When comparing numbers very close to zero with `math.isclose`, what should you add?",
      "options": [
        { "id": "a", "text": "rel_tol=0" },
        { "id": "b", "text": "An abs_tol value" },
        { "id": "c", "text": "round() on both sides to 0 digits" },
        { "id": "d", "text": "Nothing; the default always works" }
      ],
      "correct": "b",
      "explanation": "The default tolerance is relative, which is useless near zero; abs_tol sets a fixed allowed difference."
    }
  ]
}
```

## Decimal for money

When exact decimal arithmetic is required, such as currency, use `decimal.Decimal`. Always build it from a **string**: building from a float captures the float's inexact value.

```python
from decimal import Decimal

print(Decimal('0.1') + Decimal('0.2') == Decimal('0.3'))  # True
print(Decimal(0.1))
# 0.1000000000000000055511151231257827021181583404541015625
```

Another common approach for money is integer minor units (paise or cents), which avoids fractions entirely.

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-decimal-q1",
      "type": "mcq",
      "prompt": "Which is the correct way to create an exact Decimal for 0.1?",
      "options": [
        { "id": "a", "text": "Decimal(0.1)" },
        { "id": "b", "text": "Decimal('0.1')" },
        { "id": "c", "text": "Decimal(1) / 10.0" },
        { "id": "d", "text": "float(Decimal(0.1))" }
      ],
      "correct": "b",
      "explanation": "Decimal(0.1) faithfully copies the float's binary error. Passing a string preserves the exact decimal value."
    }
  ]
}
```
$md$, 10, $json$[{"id":"core-language-bases-q1","type":"mcq","correct":"a"},{"id":"core-language-bases-q2","type":"mcq","correct":"b"},{"id":"core-language-inf-q1","type":"mcq","correct":"c"},{"id":"core-language-isclose-q1","type":"mcq","correct":"b"},{"id":"core-language-isclose-q2","type":"mcq","correct":"b"},{"id":"core-language-decimal-q1","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('f4aabe1c-871f-576a-b409-d2c19a36d868', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'ddde0231-8e2c-52dd-a516-cb2c457edee3', 'Shallow vs Deep Copy', 'notes', 2, $md$Assignment never copies in Python; it just adds another name for the same object. When you do need an independent copy of a container, the real question is how deep the copy goes.

## Shallow copy

A shallow copy builds a new outer container but fills it with **references to the same inner objects**. Replacing a top-level element affects only the copy; mutating a shared nested object affects both.

```python
import copy

original = [1, 2, [3, 4]]
shallow = copy.copy(original)  # same idea: original.copy(), list(original), original[:]

shallow[2].append(5)  # mutates the shared inner list
shallow[0] = 99       # rebinds a slot in the copy only
print(original)  # [1, 2, [3, 4, 5]]
print(shallow)   # [99, 2, [3, 4, 5]]
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-shallow-q1",
      "type": "mcq",
      "prompt": "After `s = copy.copy(o)` where `o = [1, 2, [3, 4]]`, you run `s[2].append(5)`. What is `o`?",
      "options": [
        { "id": "a", "text": "[1, 2, [3, 4]]" },
        { "id": "b", "text": "[1, 2, [3, 4, 5]]" },
        { "id": "c", "text": "[1, 2, [5]]" },
        { "id": "d", "text": "An error is raised" }
      ],
      "correct": "b",
      "explanation": "A shallow copy shares the inner list, so appending through the copy changes the original's nested list too."
    },
    {
      "id": "core-language-shallow-q2",
      "type": "mcq",
      "prompt": "Which of these is NOT a shallow copy of list `x`?",
      "options": [
        { "id": "a", "text": "x[:]" },
        { "id": "b", "text": "list(x)" },
        { "id": "c", "text": "x.copy()" },
        { "id": "d", "text": "y = x" }
      ],
      "correct": "d",
      "explanation": "`y = x` creates no new object at all; both names refer to the same list."
    }
  ]
}
```

## Deep copy

`copy.deepcopy` recursively copies every nested object, so the result shares nothing mutable with the original. It also tracks objects it has already copied, so self-referencing structures do not recurse forever.

```python
import copy

original = [1, 2, [3, 4]]
deep = copy.deepcopy(original)
deep[2].append(5)
print(original)  # [1, 2, [3, 4]]
print(deep)      # [1, 2, [3, 4, 5]]

loop = [1]
loop.append(loop)  # list containing itself
clone = copy.deepcopy(loop)
print(clone[1] is clone)  # True -- cycle preserved, no infinite recursion
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-deep-q1",
      "type": "mcq",
      "prompt": "What does `copy.deepcopy` guarantee that a shallow copy does not?",
      "options": [
        { "id": "a", "text": "Nested mutable objects are duplicated, so changing them in the copy leaves the original untouched" },
        { "id": "b", "text": "The copy is faster to create" },
        { "id": "c", "text": "Immutable values are converted to mutable ones" },
        { "id": "d", "text": "The copy shares memory with the original" }
      ],
      "correct": "a",
      "explanation": "deepcopy recursively duplicates nested objects, giving a fully independent structure at the cost of time and memory."
    }
  ]
}
```

## Choosing between them, and the `[[0]*n]*n` trap

Use a shallow copy for flat data, or when sharing inner objects is intended. Use a deep copy for nested mutable structures you will modify independently; it is slower and uses more memory.

The same sharing bug appears when building grids. `*` repeats the **reference**, not the object.

```python
bad = [[0] * 2] * 2         # two references to one inner list
bad[0][0] = 1
print(bad)   # [[1, 0], [1, 0]]

good = [[0] * 2 for _ in range(2)]  # a fresh inner list per row
good[0][0] = 1
print(good)  # [[1, 0], [0, 0]]
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-grid-q1",
      "type": "mcq",
      "prompt": "After `g = [[0] * 2] * 2; g[0][0] = 1`, what is `g`?",
      "options": [
        { "id": "a", "text": "[[1, 0], [0, 0]]" },
        { "id": "b", "text": "[[1, 0], [1, 0]]" },
        { "id": "c", "text": "[[0, 0], [0, 0]]" },
        { "id": "d", "text": "[[1, 1], [1, 1]]" }
      ],
      "correct": "b",
      "explanation": "Multiplying the outer list repeats the same inner list object, so both rows are one list. Use a list comprehension to build independent rows."
    }
  ]
}
```
$md$, 10, $json$[{"id":"core-language-shallow-q1","type":"mcq","correct":"b"},{"id":"core-language-shallow-q2","type":"mcq","correct":"d"},{"id":"core-language-deep-q1","type":"mcq","correct":"a"},{"id":"core-language-grid-q1","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('cff72f5f-5902-55d4-9054-4837cf39da4c', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'ddde0231-8e2c-52dd-a516-cb2c457edee3', 'Monkey Patching', 'notes', 3, $md$Because classes, modules and functions are ordinary objects with mutable attributes, Python lets you change them while the program runs. That power is called monkey patching, and interviewers ask about it to see whether you know both the mechanism and why it is usually discouraged.

## What monkey patching is

Monkey patching means changing the behavior of an existing class, module or function at runtime, without editing its source. The name comes from "guerrilla patching" (quick unofficial fixes), misheard as "gorilla" and then "monkey". In Python it is just attribute assignment.

```python
class Calculator:
    def add(self, a, b):
        return a + b

Calculator.add = lambda self, a, b: a + b + 10  # replace the method on the class

print(Calculator().add(2, 3))  # 15, not 5
```

Patching the **class** affects every instance, including ones created earlier, because method lookup happens at call time. Patching a single **instance** affects only that object.

```python
class Greeter:
    def hello(self):
        return "hello"

a, b = Greeter(), Greeter()
a.hello = lambda: "patched"  # instance attribute shadows the class method
print(a.hello(), b.hello())  # patched hello
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-patch-q1",
      "type": "mcq",
      "prompt": "What is monkey patching?",
      "options": [
        { "id": "a", "text": "Changing a class, module or function's behavior at runtime without editing its source" },
        { "id": "b", "text": "Recompiling a module to bytecode" },
        { "id": "c", "text": "Copying a function so the original is preserved" },
        { "id": "d", "text": "Installing a patch release of a package" }
      ],
      "correct": "a",
      "explanation": "It is runtime modification of existing code objects, done in Python by assigning to attributes."
    },
    {
      "id": "core-language-patch-q2",
      "type": "mcq",
      "prompt": "You assign `Calculator.add = new_func` after creating `calc = Calculator()`. What does `calc.add(1, 2)` use?",
      "options": [
        { "id": "a", "text": "The old method, since calc already exists" },
        { "id": "b", "text": "The new method, because lookup happens on the class at call time" },
        { "id": "c", "text": "Neither; it raises AttributeError" },
        { "id": "d", "text": "Both, and returns a tuple" }
      ],
      "correct": "b",
      "explanation": "Instances do not copy methods; they look them up on the class when called, so the patched version is used."
    }
  ]
}
```

## When it is used, and why it is risky

Legitimate uses: a hotfix for a third-party bug you cannot wait on, working around a framework limitation, and replacing dependencies in tests (this is how `unittest.mock.patch` works, and it restores the original afterward).

The downsides are serious. The change is invisible to anyone reading the original class, it can be silently undone or broken by a library upgrade, and load order decides which patch wins. Prefer subclassing, composition or dependency injection, and treat patching as a last resort that is documented, narrow and reversible.

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-patch-risk-q1",
      "type": "mcq",
      "prompt": "Why is monkey patching generally considered a code smell?",
      "options": [
        { "id": "a", "text": "It is not allowed by the Python interpreter in production" },
        { "id": "b", "text": "The changed behavior is invisible in the original source and can break when the patched library updates" },
        { "id": "c", "text": "It always makes programs slower by a large factor" },
        { "id": "d", "text": "It permanently modifies the library's files on disk" }
      ],
      "correct": "b",
      "explanation": "Patches live outside the original definition, so readers miss them and upgrades can silently invalidate them."
    },
    {
      "id": "core-language-patch-risk-q2",
      "type": "mcq",
      "prompt": "Which is a typical legitimate use of monkey patching?",
      "options": [
        { "id": "a", "text": "Temporarily replacing a network call with a fake during a unit test" },
        { "id": "b", "text": "Renaming every method in your own codebase for style" },
        { "id": "c", "text": "Avoiding writing a subclass in your own new code" },
        { "id": "d", "text": "Hiding bugs from other developers" }
      ],
      "correct": "a",
      "explanation": "Test doubles are the common accepted case, ideally through a scoped tool like unittest.mock.patch that restores the original."
    }
  ]
}
```
$md$, 10, $json$[{"id":"core-language-patch-q1","type":"mcq","correct":"a"},{"id":"core-language-patch-q2","type":"mcq","correct":"b"},{"id":"core-language-patch-risk-q1","type":"mcq","correct":"b"},{"id":"core-language-patch-risk-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Functions & Scope
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Functions & Scope', 1, 'Fundamentals')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('a13be90d-a670-59f6-b4a4-2d81243c2b43', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'Function Arguments', 'notes', 0, $md$Interviewers love function signatures because one line reveals whether you know how Python binds arguments. This lesson covers every way a value can reach a parameter, and the order the language forces on them.

## Positional and keyword arguments

A **positional** argument is matched to a parameter by its place in the call. A **keyword** argument is matched by name, so order stops mattering and the call documents itself. You can mix them, but every positional argument must come before the first keyword argument.

```python
def calculate_cost(item, quantity, price):
    return f"{item}: {quantity * price:.2f}"

print(calculate_cost("apple", 5, 0.99))
print(calculate_cost("apple", quantity=5, price=0.99))
print(calculate_cost("apple", price=0.99, quantity=5))

try:
    eval('calculate_cost(item="apple", 5, 0.99)')
except SyntaxError as e:
    print("SyntaxError:", e.msg)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-arguments-q1",
      "type": "mcq",
      "prompt": "Which call to def f(a, b, c) is a SyntaxError?",
      "options": [
        { "id": "a", "text": "f(1, 2, c=3)" },
        { "id": "b", "text": "f(1, c=3, b=2)" },
        { "id": "c", "text": "f(a=1, 2, 3)" },
        { "id": "d", "text": "f(c=3, b=2, a=1)" }
      ],
      "correct": "c",
      "explanation": "A positional argument cannot follow a keyword argument. The other calls keep positionals first or use only keywords."
    }
  ]
}
```

## Defaults are evaluated once

A default value is created **once, when `def` executes**, and stored on the function object. Every call that omits the argument shares that same object. For immutable defaults (numbers, strings, `None`) this is harmless; for a list or dict it becomes shared state. The standard fix is a `None` sentinel. (The mutable-default trap is treated in depth in the core-language section; here, remember only the rule and the sentinel idiom.)

```python
def add_item(item, bucket=[]):
    bucket.append(item)
    return bucket

print(add_item(1))
print(add_item(2))
print(add_item.__defaults__)

def add_item_safe(item, bucket=None):
    if bucket is None:
        bucket = []
    bucket.append(item)
    return bucket

print(add_item_safe(1))
print(add_item_safe(2))
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-arguments-q2",
      "type": "mcq",
      "prompt": "When is the default value expression in def f(x, y=[]) evaluated?",
      "options": [
        { "id": "a", "text": "Every time f is called without y" },
        { "id": "b", "text": "Once, when the def statement runs" },
        { "id": "c", "text": "Once, the first time f is called" },
        { "id": "d", "text": "At import time of the caller" }
      ],
      "correct": "b",
      "explanation": "Defaults are evaluated at function definition time and stored in __defaults__, so all calls share the same object."
    }
  ]
}
```

## *args and **kwargs

`*args` collects extra positional arguments into a **tuple**; `**kwargs` collects extra keyword arguments into a **dict**. The names are convention, the stars are the syntax. They are how wrappers and decorators forward whatever they were given.

```python
def average(*numbers):
    return sum(numbers) / len(numbers)

def print_info(**kwargs):
    print(type(kwargs).__name__, kwargs)

print(average(1, 2, 3))
print_info(name="Alice", age=25)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-arguments-q3",
      "type": "mcq",
      "prompt": "Inside def f(*args, **kwargs), what are the types of args and kwargs?",
      "options": [
        { "id": "a", "text": "list and dict" },
        { "id": "b", "text": "tuple and dict" },
        { "id": "c", "text": "tuple and tuple" },
        { "id": "d", "text": "list and list of pairs" }
      ],
      "correct": "b",
      "explanation": "*args is packed into a tuple and **kwargs into a dict."
    }
  ]
}
```

## Positional-only (/) and keyword-only (*) parameters

Parameters before a bare `/` can only be passed by position (Python 3.8+), which lets you rename them later without breaking callers. Parameters after a bare `*` (or after `*args`) can only be passed by keyword, which forces readable call sites for flags.

```python
def divide(a, b, /):
    return a / b

def greet(name, *, greeting="Hello", excited=False):
    return f"{greeting}, {name}" + ("!" if excited else "")

print(divide(10, 2))
print(greet("Bob", greeting="Hi", excited=True))

for call in ("divide(a=10, b=2)", 'greet("Dave", "Howdy")'):
    try:
        eval(call)
    except TypeError as e:
        print("TypeError:", e)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-arguments-q4",
      "type": "mcq",
      "prompt": "Given def greet(name, *, greeting=\"Hello\"), what does greet(\"Dave\", \"Howdy\") do?",
      "options": [
        { "id": "a", "text": "Returns 'Howdy, Dave'" },
        { "id": "b", "text": "Returns 'Hello, Dave'" },
        { "id": "c", "text": "Raises TypeError because greeting is keyword-only" },
        { "id": "d", "text": "Raises SyntaxError" }
      ],
      "correct": "c",
      "explanation": "Parameters after the bare * must be passed by keyword; the extra positional argument has nowhere to go, so TypeError."
    },
    {
      "id": "functions-arguments-q5",
      "type": "mcq",
      "prompt": "Why would you put / in a signature?",
      "options": [
        { "id": "a", "text": "To make the parameters required" },
        { "id": "b", "text": "To force the preceding parameters to be passed positionally so their names can change freely" },
        { "id": "c", "text": "To allow unlimited arguments" },
        { "id": "d", "text": "To make the function faster" }
      ],
      "correct": "b",
      "explanation": "Positional-only parameters are not part of the public keyword interface, so renaming them is not a breaking change."
    }
  ]
}
```

## The full parameter order

A signature must list parameter kinds in this order: positional-only, `/`, normal, `*args`, keyword-only, `**kwargs`. Any group may be absent, but the order is fixed.

```python
def ultimate(p1, p2, /, n1, n2, *args, k1, k2="default", **kwargs):
    return p1, p2, n1, n2, args, k1, k2, kwargs

print(ultimate(1, 2, 3, n2=4, k1="x", extra=True))
print(ultimate(1, 2, 3, 4, 5, 6, k1="x"))
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-arguments-q6",
      "type": "mcq",
      "prompt": "Which signature has a valid parameter order?",
      "options": [
        { "id": "a", "text": "def f(**kwargs, *args)" },
        { "id": "b", "text": "def f(a, /, b, *args, c, **kwargs)" },
        { "id": "c", "text": "def f(*args, a, /, b)" },
        { "id": "d", "text": "def f(a, **kwargs, *, c)" }
      ],
      "correct": "b",
      "explanation": "Order is positional-only, /, normal, *args, keyword-only, **kwargs. Option b follows it exactly."
    }
  ]
}
```

## Unpacking in calls

The stars also work at the **call site**: `*iterable` spreads items as positional arguments and `**mapping` spreads key/value pairs as keyword arguments. This is the mirror image of packing, and it is how wrappers forward arguments unchanged.

```python
def add(a, b, c):
    return a + b + c

def greet(first, last):
    return f"Hello, {first} {last}"

print(add(*[1, 2, 3]))
print(greet(**{"first": "John", "last": "Doe"}))
print(add(*(1, 2), **{"c": 10}))
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-arguments-q7",
      "type": "mcq",
      "prompt": "What does greet(**{\"first\": \"John\", \"last\": \"Doe\"}) expand to?",
      "options": [
        { "id": "a", "text": "greet(\"first\", \"last\")" },
        { "id": "b", "text": "greet(\"John\", \"Doe\")" },
        { "id": "c", "text": "greet(first=\"John\", last=\"Doe\")" },
        { "id": "d", "text": "greet({\"first\": \"John\", \"last\": \"Doe\"})" }
      ],
      "correct": "c",
      "explanation": "** unpacks a mapping into keyword arguments, using its keys as parameter names."
    }
  ]
}
```
$md$, 13, $json$[{"id":"functions-arguments-q1","type":"mcq","correct":"c"},{"id":"functions-arguments-q2","type":"mcq","correct":"b"},{"id":"functions-arguments-q3","type":"mcq","correct":"b"},{"id":"functions-arguments-q4","type":"mcq","correct":"c"},{"id":"functions-arguments-q5","type":"mcq","correct":"b"},{"id":"functions-arguments-q6","type":"mcq","correct":"b"},{"id":"functions-arguments-q7","type":"mcq","correct":"c"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('2e2f5ef2-cd25-5b63-9cfa-48dd6df53cf7', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'Scope (LEGB) & Closures', 'notes', 1, $md$Scope questions test whether you can predict which variable a name refers to. Python answers with a fixed lookup rule, and closures are what that rule enables once functions can be returned.

## The LEGB lookup rule

When Python reads a name it searches four scopes in order: **L**ocal (the current function), **E**nclosing (any outer functions), **G**lobal (the module), **B**uilt-in (`len`, `print`, ...). The first match wins, so an inner name *shadows* an outer one without changing it.

```python
x = "global"

def outer():
    x = "enclosing"

    def inner():
        x = "local"
        print(x)

    inner()
    print(x)

outer()
print(x)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-scope-legb-closures-q1",
      "type": "mcq",
      "prompt": "In what order does Python look up a name?",
      "options": [
        { "id": "a", "text": "Global, Enclosing, Local, Built-in" },
        { "id": "b", "text": "Local, Enclosing, Global, Built-in" },
        { "id": "c", "text": "Built-in, Global, Enclosing, Local" },
        { "id": "d", "text": "Local, Global, Enclosing, Built-in" }
      ],
      "correct": "b",
      "explanation": "LEGB: Local, Enclosing, Global, Built-in."
    }
  ]
}
```

## global and nonlocal

Reading an outer name needs no declaration. **Rebinding** one does: `global x` says "this name is the module-level one" and `nonlocal x` says "this name is in the nearest enclosing function". Without them, assignment creates a new local. Note the two keywords target different variables even when names collide.

```python
x = 100

def outer():
    x = 10
    def inner():
        global x
        x += 5
        return x
    print(inner())
    print(x)

outer()
print(x)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-scope-legb-closures-q2",
      "type": "mcq",
      "prompt": "In the example, inner() declares global x and does x += 5. What happens to outer()'s own local x?",
      "options": [
        { "id": "a", "text": "It also becomes 15" },
        { "id": "b", "text": "It is unchanged; only the module-level x was modified" },
        { "id": "c", "text": "It is deleted" },
        { "id": "d", "text": "It raises NameError" }
      ],
      "correct": "b",
      "explanation": "global skips the enclosing scope and binds to the module-level name, so outer's local x stays 10."
    }
  ]
}
```

## The UnboundLocalError trap

If a name is assigned **anywhere** in a function body, the compiler treats it as local for the **whole** body. A read before that assignment does not fall back to the global; it fails.

```python
x = 5

def foo():
    print(x)
    x = 10

try:
    foo()
except UnboundLocalError as e:
    print("UnboundLocalError:", e)
```

The fix is to rename the local, pass the value in, or declare `global x` if you truly mean to rebind the module variable.

```knowledge-check
{
  "questions": [
    {
      "id": "functions-scope-legb-closures-q3",
      "type": "mcq",
      "prompt": "Why does print(x) before x = 10 inside foo() raise UnboundLocalError even though a global x exists?",
      "options": [
        { "id": "a", "text": "Globals cannot be read inside functions" },
        { "id": "b", "text": "The assignment makes x local for the entire function body, decided at compile time" },
        { "id": "c", "text": "print cannot see variables" },
        { "id": "d", "text": "Python runs the last line first" }
      ],
      "correct": "b",
      "explanation": "Scope is determined statically per function: any assignment makes the name local throughout, so the early read hits an unset local."
    }
  ]
}
```

## Closures

A **closure** is an inner function that keeps access to variables of its enclosing function after that function has returned. Each call to the outer function creates a fresh set of those variables, so closures carry private, per-instance state. Use `nonlocal` to rebind them.

```python
def make_counter():
    count = 0

    def increment():
        nonlocal count
        count += 1
        return count

    return increment

c1 = make_counter()
print(c1(), c1())
c2 = make_counter()
print(c2())
print(c1.__closure__[0].cell_contents)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-scope-legb-closures-q4",
      "type": "mcq",
      "prompt": "Two counters come from make_counter(). Calling the first twice and the second once gives which results?",
      "options": [
        { "id": "a", "text": "1, 2 then 3" },
        { "id": "b", "text": "1, 2 then 1" },
        { "id": "c", "text": "2, 2 then 1" },
        { "id": "d", "text": "1, 1 then 1" }
      ],
      "correct": "b",
      "explanation": "Every make_counter() call creates a new count variable, so each closure has independent state."
    },
    {
      "id": "functions-scope-legb-closures-q5",
      "type": "mcq",
      "prompt": "What happens if increment() does count += 1 without nonlocal?",
      "options": [
        { "id": "a", "text": "It works the same" },
        { "id": "b", "text": "UnboundLocalError, because count is treated as local" },
        { "id": "c", "text": "It modifies a global count" },
        { "id": "d", "text": "SyntaxError" }
      ],
      "correct": "b",
      "explanation": "The augmented assignment makes count local to increment, and it is read before being set."
    }
  ]
}
```

## Factory functions

A function that builds and returns configured functions is a **factory**. The configuration lives in the closure, so you avoid classes or repeated arguments. This is also the mechanism underneath decorators.

```python
def create_validator(min_val, max_val):
    def validate(value):
        return min_val <= value <= max_val
    return validate

validate_age = create_validator(0, 120)
print(validate_age(30), validate_age(150))

def make_multiplier(n):
    return lambda x: x * n

double = make_multiplier(2)
print(double(5))
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-scope-legb-closures-q6",
      "type": "mcq",
      "prompt": "Where does validate_age remember min_val and max_val?",
      "options": [
        { "id": "a", "text": "In module-level globals" },
        { "id": "b", "text": "In the closure cells captured from create_validator's call" },
        { "id": "c", "text": "In the function's default arguments" },
        { "id": "d", "text": "In a hidden class instance" }
      ],
      "correct": "b",
      "explanation": "The inner function captures the enclosing variables as closure cells that outlive the outer call."
    }
  ]
}
```
$md$, 13, $json$[{"id":"functions-scope-legb-closures-q1","type":"mcq","correct":"b"},{"id":"functions-scope-legb-closures-q2","type":"mcq","correct":"b"},{"id":"functions-scope-legb-closures-q3","type":"mcq","correct":"b"},{"id":"functions-scope-legb-closures-q4","type":"mcq","correct":"b"},{"id":"functions-scope-legb-closures-q5","type":"mcq","correct":"b"},{"id":"functions-scope-legb-closures-q6","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('8cdceb2d-5918-54c9-999d-8bfd80dbaa6f', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'Lambdas, Return Values, Type Hints & Pure Functions', 'notes', 2, $md$The last pieces of function fundamentals: when a lambda is enough, what a function actually hands back, what type hints do and do not do, and how to write functions that are easy to test.

## Lambda limits

A `lambda` is an anonymous function whose body is a **single expression**. It cannot contain statements (no assignment, `for`, `while`, `return`), and the expression's value is returned automatically. It shines as a throwaway `key=` argument; once you name it or need logic, use `def`.

```python
students = [{"n": "A", "grade": 80}, {"n": "B", "grade": 65}]
print(sorted(students, key=lambda s: s["grade"]))

square = lambda x: x ** 2
print(square(5), square.__name__)

def square_def(x):
    return x ** 2
print(square_def.__name__)
```

Assigning a lambda to a name gains nothing over `def` and loses a useful `__name__` in tracebacks.

```knowledge-check
{
  "questions": [
    {
      "id": "functions-in-practice-q1",
      "type": "mcq",
      "prompt": "Which is NOT allowed inside a lambda body?",
      "options": [
        { "id": "a", "text": "A conditional expression like x if x > 0 else -x" },
        { "id": "b", "text": "A function call" },
        { "id": "c", "text": "An assignment statement or for loop" },
        { "id": "d", "text": "Arithmetic" }
      ],
      "correct": "c",
      "explanation": "A lambda body is one expression; statements such as assignment, for, and while are not allowed."
    }
  ]
}
```

## Return values

A function returns exactly **one** object. `return a, b` builds a tuple, which callers usually unpack. A function with no `return`, or a bare `return`, returns `None`. Printing is not returning: a function that only prints gives its caller nothing to use.

```python
def min_max(numbers):
    return min(numbers), max(numbers)

low, high = min_max([3, 1, 4])
print(low, high, min_max([3, 1, 4]))

def greet(name):
    print(f"Hello, {name}")

result = greet("Ann")
print(result)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-in-practice-q2",
      "type": "mcq",
      "prompt": "What does result hold after result = greet('Ann'), where greet only prints?",
      "options": [
        { "id": "a", "text": "The printed string" },
        { "id": "b", "text": "An empty string" },
        { "id": "c", "text": "None" },
        { "id": "d", "text": "It raises an error" }
      ],
      "correct": "c",
      "explanation": "Without an explicit return, a function implicitly returns None."
    },
    {
      "id": "functions-in-practice-q3",
      "type": "mcq",
      "prompt": "What is the type of the value returned by return min(xs), max(xs)?",
      "options": [
        { "id": "a", "text": "Two separate values" },
        { "id": "b", "text": "A list" },
        { "id": "c", "text": "A tuple" },
        { "id": "d", "text": "A set" }
      ],
      "correct": "c",
      "explanation": "Comma-separated return values are packed into a single tuple."
    }
  ]
}
```

## Type hints are not enforced

Annotations like `a: int` and `-> int` are stored on the function but **never checked at runtime**. They serve editors, static checkers (mypy, pyright), and readers. Do not rely on them for validation; validate at the boundary yourself.

```python
def add(a: int, b: int) -> int:
    return a + b

print(add("hello", "world"))
print(add.__annotations__)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-in-practice-q4",
      "type": "mcq",
      "prompt": "What happens when you call add(\"a\", \"b\") for def add(a: int, b: int) -> int?",
      "options": [
        { "id": "a", "text": "TypeError at call time" },
        { "id": "b", "text": "It runs normally and returns 'ab'; only a static checker would complain" },
        { "id": "c", "text": "SyntaxError at definition" },
        { "id": "d", "text": "Python converts the strings to int" }
      ],
      "correct": "b",
      "explanation": "Hints are metadata only; the interpreter performs no type enforcement."
    }
  ]
}
```

## Guard clauses

Handle invalid or trivial cases first and **return early**, leaving the main logic un-nested at the bottom. It flattens pyramids of `if`s and keeps the happy path readable.

```python
class User:
    def __init__(self, active, allowed):
        self.is_active = active
        self.has_permission = allowed

def process_user(user):
    if user is None:
        return None
    if not user.is_active:
        return None
    if not user.has_permission:
        return None
    return "processed"

print(process_user(None), process_user(User(True, False)), process_user(User(True, True)))
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-in-practice-q5",
      "type": "mcq",
      "prompt": "What is the main benefit of guard clauses?",
      "options": [
        { "id": "a", "text": "They make the function run faster" },
        { "id": "b", "text": "They reject bad input early and avoid deep nesting around the main logic" },
        { "id": "c", "text": "They replace exceptions entirely" },
        { "id": "d", "text": "They are required by Python" }
      ],
      "correct": "b",
      "explanation": "Early returns handle edge cases up front so the main path stays flat and readable."
    }
  ]
}
```

## Pure functions vs mutating input

A **pure** function depends only on its arguments and returns a new value without changing anything else. Mutating an argument is a hidden side effect: the caller's data changes behind its back. Prefer returning a new object; it is also far easier to test.

```python
def double_in_place(numbers):
    for i in range(len(numbers)):
        numbers[i] *= 2
    return numbers

def double_pure(numbers):
    return [n * 2 for n in numbers]

a = [1, 2, 3]
print(double_pure(a), a)
print(double_in_place(a), a)
```

```knowledge-check
{
  "questions": [
    {
      "id": "functions-in-practice-q6",
      "type": "mcq",
      "prompt": "After b = double_pure(a) versus b = double_in_place(a), how does the original list a differ?",
      "options": [
        { "id": "a", "text": "No difference" },
        { "id": "b", "text": "double_pure leaves a unchanged; double_in_place changes it" },
        { "id": "c", "text": "double_in_place leaves a unchanged; double_pure changes it" },
        { "id": "d", "text": "Both change a" }
      ],
      "correct": "b",
      "explanation": "The pure version builds a new list; the in-place version mutates the caller's list, a side effect."
    }
  ]
}
```

## Not Returning Dicts & Lists from Functions

Python passes arguments by **object reference** — a variable never holds a copy of a list or dict, it holds a reference to the same object everyone else who has that variable also points at. That has a direct, easy-to-miss consequence: a function that mutates a list or dict argument doesn't need to `return` it for the caller to see the change.

### The pattern

```python
def add_n_copies(items, n):
    for i in range(n):
        items.append(n)
    # no return statement at all

my_list = []
add_n_copies(my_list, 5)
print(my_list)  # [5, 5, 5, 5, 5] — mutated in place, no return needed
```

`items` inside the function and `my_list` outside it are the same object — `id(items) == id(my_list)` is `True` for the whole call. `.append()` mutates that shared object, so the caller's variable reflects the change the instant the function returns (or even before, if another piece of code peeked at `my_list` mid-call from another thread).

### Where this bites people

The mirror image of this rule is the actual interview trap: relying on mutation when you *meant* to return a new value.

```python
def broken_scale(numbers, factor):
    numbers = [n * factor for n in numbers]  # rebinds the LOCAL name only
    return numbers

original = [1, 2, 3]
result = broken_scale(original, 10)
print(original)  # [1, 2, 3] — untouched, because the function rebound `numbers`
print(result)     # [30, 20 ,10]... [10, 20, 30] — the new list, via the return value
```

`numbers = [...]` inside the function rebinds the local name `numbers` to a brand-new list — it does not touch the object `original` still points to. This is the same reference semantics as the mutation example above, just applied to reassignment instead of `.append()`. The rule that falls out of both examples: if a function **mutates** its argument in place (`.append`, `.update`, `[:] = `, `del items[i]`), the caller sees it with no `return` needed; if a function **rebinds** the parameter name to a new object, the caller sees nothing unless the function returns it.

Being explicit about which one you're doing — and returning a new object rather than silently mutating an argument the caller didn't expect to change — is usually the more maintainable choice, even though Python allows either.

```knowledge-check
{
  "questions": [
    {
      "id": "internals-no-return-mutable-q1",
      "type": "mcq",
      "prompt": "A function does `items.append(n)` on its list argument with no return statement. Does the caller see the change?",
      "options": [
        { "id": "a", "text": "No, lists are always copied into functions" },
        { "id": "b", "text": "Yes — the parameter and the caller's variable reference the same list object, so mutating it in place is visible without returning anything" },
        { "id": "c", "text": "Only if the function is decorated with @mutates" },
        { "id": "d", "text": "Only in Python 2, not Python 3" }
      ],
      "correct": "b",
      "explanation": "Python passes object references. items and the caller's list are the same object, so in-place mutation (append, update, etc.) is visible to the caller immediately, with no return needed."
    },
    {
      "id": "internals-no-return-mutable-q2",
      "type": "mcq",
      "prompt": "Inside a function, `numbers = [n * 2 for n in numbers]` reassigns the parameter. Why doesn't the caller's original list change?",
      "options": [
        { "id": "a", "text": "List comprehensions are read-only and can't reassign" },
        { "id": "b", "text": "Reassignment rebinds the local name to a new object — it doesn't mutate the object the caller's variable still points to" },
        { "id": "c", "text": "Python silently copies lists on reassignment" },
        { "id": "d", "text": "It does change, unless the function returns None" }
      ],
      "correct": "b",
      "explanation": "`numbers = [...]` makes the local name point at a new list; the caller's variable still points at the original object, unaffected. Only in-place mutation (not reassignment) is visible without a return."
    }
  ]
}
```
$md$, 23, $json$[{"id":"functions-in-practice-q1","type":"mcq","correct":"c"},{"id":"functions-in-practice-q2","type":"mcq","correct":"c"},{"id":"functions-in-practice-q3","type":"mcq","correct":"c"},{"id":"functions-in-practice-q4","type":"mcq","correct":"b"},{"id":"functions-in-practice-q5","type":"mcq","correct":"b"},{"id":"functions-in-practice-q6","type":"mcq","correct":"b"},{"id":"internals-no-return-mutable-q1","type":"mcq","correct":"b"},{"id":"internals-no-return-mutable-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('053dda60-8533-5328-894c-fe7282671bef', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'Higher-Order Functions', 'notes', 3, $md$A higher-order function either takes a function as an argument, returns a function, or both. Python treats functions as first-class values — they can be stored in variables, passed around, and stored in data structures exactly like any other object — and higher-order functions are what you build once that's true.

## Taking functions as arguments

```python
def validate(data, *validators):
    for validator in validators:
        if not validator(data):
            return False
    return True

is_non_empty = lambda x: bool(x)
is_alpha = lambda x: x.isalpha()

print(validate("Python", is_non_empty, is_alpha))   # True
print(validate("", is_non_empty, is_alpha))          # False — fails is_non_empty
print(validate("Py3", is_non_empty, is_alpha))       # False — fails is_alpha
```

`validate` doesn't know or care what "valid" means — that logic lives entirely in whichever validator functions get passed in. Adding a new rule (`is_lowercase`, `max_length(20)`) never touches `validate` itself; this is the same shape as Django's form validators or FastAPI's dependency checks.

## Returning functions: closures as configuration

The other direction — a function that *returns* a function — lets you bake in configuration once and reuse the specialized result:

```python
def make_multiplier(factor):
    def multiplier(x):
        return x * factor
    return multiplier

double = make_multiplier(2)
triple = make_multiplier(3)

print(double(5))   # 10
print(triple(5))   # 15
```

`double` and `triple` are both `multiplier` functions, but each closes over its own `factor` — this is a closure, and it's the mechanism behind decorators, middleware chains, and callback factories.

## `filter`: a built-in higher-order function

`filter(predicate, iterable)` takes a predicate (a function returning `True`/`False`) and returns a lazy iterator yielding only the items the predicate accepted.

### Replacing a manual loop

```python
numbers = [1, 2, 3, 4, 5, 6]

# The loop version
evens = []
for n in numbers:
    if n % 2 == 0:
        evens.append(n)
print(evens)  # [2, 4, 6]

# The filter version — same result, one line
evens = list(filter(lambda n: n % 2 == 0, numbers))
print(evens)  # [2, 4, 6]
```

`filter` doesn't build a list itself — it returns a lazy iterator, so `list(...)` (or a `for` loop, or `next()`) is what actually pulls values through it. That laziness matters on large or infinite sequences: `filter` only evaluates the predicate on an item when something asks for the next result, instead of scanning the whole input up front.

### `filter(None, iterable)`: dropping falsy values

Passing `None` instead of a function tells `filter` to use each item's own truthiness as the predicate — a quick way to drop `None`/`0`/`""`/empty containers from a list:

```python
raw = [0, "hello", "", None, 42, [], "world"]
cleaned = list(filter(None, raw))
print(cleaned)  # ['hello', 42, 'world']
```

### `filter` vs. a list comprehension

Both work; the choice is style. `[x for x in items if predicate(x)]` reads naturally when there's also a transformation happening (`[x * 2 for x in items if predicate(x)]`), while `filter(predicate, items)` reads cleanly when there's *only* filtering and the predicate already exists as a named function — `filter(is_valid, records)` is more self-documenting than `[r for r in records if is_valid(r)]`.

## Why this matters at the senior level

Higher-order functions are how you avoid rewriting the same control flow (loop-and-check, loop-and-transform) for every new rule. Instead, the control flow is written once and parameterized by behavior — the same principle behind `sorted(items, key=...)`, `map`/`filter`, and every decorator you've ever used.

```knowledge-check
{
  "questions": [
    {
      "id": "serialization-data-higher-order-functions-q1",
      "type": "mcq",
      "prompt": "What makes validate() in the example a higher-order function?",
      "options": [
        {
          "id": "a",
          "text": "It has more than one parameter"
        },
        {
          "id": "b",
          "text": "It accepts other functions (validators) as arguments and calls them"
        },
        {
          "id": "c",
          "text": "It uses a for loop"
        },
        {
          "id": "d",
          "text": "It returns a boolean"
        }
      ],
      "correct": "b",
      "explanation": "A higher-order function takes a function as input or returns one; validate() takes validator functions as *validators and invokes each one, making it higher-order."
    },
    {
      "id": "serialization-data-higher-order-functions-q2",
      "type": "mcq",
      "prompt": "In make_multiplier, why do double and triple behave differently even though they share the same multiplier function body?",
      "options": [
        {
          "id": "a",
          "text": "Each call to make_multiplier creates a closure that remembers its own factor value"
        },
        {
          "id": "b",
          "text": "Python randomly assigns different factor values"
        },
        {
          "id": "c",
          "text": "double and triple are actually the same function object"
        },
        {
          "id": "d",
          "text": "multiplier reads factor from a global variable that changes each time"
        }
      ],
      "correct": "a",
      "explanation": "Each call to make_multiplier(factor) creates a new closure over that specific factor value, so the returned multiplier function 'remembers' the factor it was created with — 2 for double, 3 for triple."
    },
    {
      "id": "serialization-data-filter-q1",
      "type": "mcq",
      "prompt": "What does filter(lambda n: n % 2 == 0, numbers) return, before wrapping it in list()?",
      "options": [
        {
          "id": "a",
          "text": "A list of even numbers"
        },
        {
          "id": "b",
          "text": "A lazy iterator that yields even numbers only when consumed"
        },
        {
          "id": "c",
          "text": "A tuple of even numbers"
        },
        {
          "id": "d",
          "text": "A boolean indicating whether any even numbers exist"
        }
      ],
      "correct": "b",
      "explanation": "filter() returns a lazy filter object (an iterator) — it doesn't evaluate the predicate on every item until something iterates over it, such as list() or a for loop."
    },
    {
      "id": "serialization-data-filter-q2",
      "type": "mcq",
      "prompt": "What does filter(None, [0, \"hello\", \"\", None, 42]) return, as a list?",
      "options": [
        {
          "id": "a",
          "text": "[0, \"hello\", \"\", None, 42] — unchanged"
        },
        {
          "id": "b",
          "text": "[\"hello\", 42] — only the truthy values"
        },
        {
          "id": "c",
          "text": "[] — an empty list, since None isn't a valid predicate"
        },
        {
          "id": "d",
          "text": "A TypeError is raised"
        }
      ],
      "correct": "b",
      "explanation": "Passing None as the predicate tells filter to use each item's own truthiness — falsy values like 0, empty string, and None are dropped, leaving only 'hello' and 42."
    }
  ]
}
```
$md$, 15, $json$[{"id":"serialization-data-higher-order-functions-q1","type":"mcq","correct":"b"},{"id":"serialization-data-higher-order-functions-q2","type":"mcq","correct":"a"},{"id":"serialization-data-filter-q1","type":"mcq","correct":"b"},{"id":"serialization-data-filter-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('de0f27d6-5b70-55f1-a0bf-9dbcd220b8a2', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'Walrus Operator (`:=`)', 'notes', 4, $md$The walrus operator (`:=`, officially the **assignment expression**, added in Python 3.8) lets you assign a value to a name *and* produce that value as the result of the expression, in one step. Plain `=` is a statement — it can't appear inside an `if` condition or a comprehension. `:=` can.

## Before and after

```python
my_dict = {"my_var": 42}

def lookup_v1(d):
    my_var = d.get("my_var")   # separate assignment statement
    if my_var:
        return my_var

def lookup_v2(d):
    if my_var := d.get("my_var"):  # assign AND test in one expression
        return my_var
```

Both functions behave identically — `lookup_v2` just collapses "assign, then check" into a single line. The win compounds once the value being checked is expensive to compute or you'd otherwise have to write it twice.

## Where it earns its keep

```python
# Without walrus: call the expensive function twice, or add a throwaway line
data = fetch_data()
if data:
    process(data)

# With walrus: compute once, inline in the condition
if (data := fetch_data()):
    process(data)
```

```python
# Comprehensions: filter on a computed value without a nested function call
values = [1, 2, 3, 4, 5, 6]
results = [y for x in values if (y := x * x) > 10]
print(results)  # [16, 25, 36] — y is both the filter and the yielded value
```

That comprehension example is the case a plain `=` genuinely cannot express at all: without `:=`, computing `x * x` once and both filtering *and* returning it would require a helper function or a `map`/`filter` chain — the walrus lets a comprehension reuse an intermediate value without recomputing it.

The operator is deliberately minor — it doesn't change what's *possible* in Python, only how tersely a specific pattern (compute-then-check) can be written — but reaching for it in the right spot (a `while` loop reading chunks, a comprehension filtering on a derived value) is a small, reliable signal of comfort with the language.

```knowledge-check
{
  "questions": [
    {
      "id": "internals-walrus-operator-q1",
      "type": "mcq",
      "prompt": "What can `if (data := fetch_data()):` do that `data = fetch_data(); if data:` cannot?",
      "options": [
        { "id": "a", "text": "Nothing functionally different — it's purely a style preference for this exact case" },
        { "id": "b", "text": "It skips calling fetch_data() entirely" },
        { "id": "c", "text": "It makes fetch_data() run asynchronously" },
        { "id": "d", "text": "It caches the result across multiple calls" }
      ],
      "correct": "a",
      "explanation": "For a simple assign-then-check, := is equivalent to a separate assignment statement followed by a check — its real value shows up where a plain assignment statement isn't syntactically allowed at all, like inside a comprehension's condition."
    },
    {
      "id": "internals-walrus-operator-q2",
      "type": "mcq",
      "prompt": "`[y for x in values if (y := x * x) > 10]` — why is the walrus operator necessary here, not just convenient?",
      "options": [
        { "id": "a", "text": "A comprehension's filter clause can't contain a plain assignment statement, so without :=, x*x would need to be computed twice or via a helper" },
        { "id": "b", "text": "List comprehensions don't support arithmetic without it" },
        { "id": "c", "text": "It's required syntax for any comprehension with a filter" },
        { "id": "d", "text": "It prevents the comprehension from allocating a new list" }
      ],
      "correct": "a",
      "explanation": "A comprehension's `if` clause is an expression context, not a statement context — plain `=` isn't valid there. The walrus operator is what lets the filter both compute and reuse x*x in one expression."
    }
  ]
}
```
$md$, 10, $json$[{"id":"internals-walrus-operator-q1","type":"mcq","correct":"a"},{"id":"internals-walrus-operator-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('005337ef-748c-5ca7-a12a-0ae521338a72', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'yield from and functools.partial', 'notes', 5, $md$Two function-level tools that interviews probe and the earlier lessons only touched: delegating to a sub-generator with `yield from`, and pre-filling arguments with `functools.partial`.

## `yield from`: delegating to a sub-generator

`yield from iterable` yields every item of the inner iterable straight to the caller, replacing a `for x in it: yield x` loop. It also forwards `send()`/`throw()` to a sub-generator and **returns the sub-generator's `return` value**, which a plain loop cannot do.

```python
def chain(*iterables):
    for it in iterables:
        yield from it


print(list(chain([1, 2], "ab", range(2))))   # [1, 2, 'a', 'b', 0, 1]


def inner():
    yield 1
    yield 2
    return "done"                            # becomes the value of the yield-from expression


def outer():
    result = yield from inner()
    print("inner returned", result)
    yield 3


print(list(outer()))                         # inner returned done / [1, 2, 3]
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-functions-yield-from-q1", "type": "mcq",
      "prompt": "What does `result = yield from inner()` give you that `for x in inner(): yield x` does not?",
      "options": [
        {"id": "a", "text": "The sub-generator's return value is assigned to result"},
        {"id": "b", "text": "It runs inner() in a separate thread"},
        {"id": "c", "text": "It makes inner() asynchronous"},
        {"id": "d", "text": "It caches the yielded values"}
      ],
      "correct": "a",
      "explanation": "yield from is an expression whose value is the inner generator's return value, and it also forwards send() and throw()." }
] }
```

## `functools.partial`: freezing arguments

`partial(func, *args, **kwargs)` returns a new callable with some arguments pre-filled. Positional prefills fill from the left; keyword prefills can be overridden at call time. The object exposes `.func`, `.args` and `.keywords`. Unlike a `lambda`, it is introspectable, picklable (for multiprocessing) and does not late-bind variables.

```python
from functools import partial

square = partial(pow, exp=2)
print(square(5))                              # 25

base2 = partial(int, base=2)
print(base2("1010"))                          # 10

add10 = partial(lambda a, b: a + b, 10)       # positional prefill: a=10
print(add10(5))                               # 15

p = partial(print, "LOG:", sep="|")
print(p.func is print, p.args, p.keywords)    # True ('LOG:',) {'sep': '|'}
p("a", "b")                                   # LOG:|a|b

fs = [partial(pow, 2) for _ in range(3)]      # no late-binding surprise, unlike lambda: ... i
print([f(3) for f in fs])                     # [8, 8, 8]
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-functions-partial-q1", "type": "mcq",
      "prompt": "What does partial(int, base=2)('101') return?",
      "options": [
        {"id": "a", "text": "101"},
        {"id": "b", "text": "5"},
        {"id": "c", "text": "'101'"},
        {"id": "d", "text": "TypeError"}
      ],
      "correct": "b",
      "explanation": "base=2 is pre-filled, so the call is int('101', base=2) which is 5." },
    { "id": "advanced-python-interview-functions-partial-q2", "type": "mcq",
      "prompt": "Why is partial often preferred over a lambda for pre-filling arguments?",
      "options": [
        {"id": "a", "text": "It is always faster than any function call"},
        {"id": "b", "text": "It is introspectable (.func/.args/.keywords), picklable, and binds values now rather than late"},
        {"id": "c", "text": "It can modify the original function"},
        {"id": "d", "text": "Lambdas cannot take arguments"}
      ],
      "correct": "b",
      "explanation": "partial stores the frozen arguments as attributes and evaluates them immediately; a lambda closes over variables and reads them at call time." }
] }
```

## Key takeaways

- `yield from it` replaces a yield loop and also forwards `send`/`throw` and returns the sub-generator's `return` value.
- `partial(f, *a, **k)` pre-fills arguments; inspect with `.func`, `.args`, `.keywords`.
- Prefer `partial` over `lambda` for argument freezing (picklable, no late binding).
$md$, 12, $json$[{"id":"advanced-python-interview-functions-yield-from-q1","type":"mcq","correct":"a"},{"id":"advanced-python-interview-functions-partial-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-functions-partial-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Data Structures & Complexity
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('d5c56687-63d6-5979-9b71-094dbc193781', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Data Structures & Complexity', 2, 'Fundamentals')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('a274a895-f337-5b50-bebd-0bb6998b6922', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'd5c56687-63d6-5979-9b71-094dbc193781', 'Built-in Complexity & Comprehension Performance', 'notes', 0, $md$Interviewers love "what is the cost of this line?" Knowing the Big-O of the built-in containers lets you spot an accidental O(n²) at a glance. This lesson covers the cost table and why comprehensions are the idiomatic, faster way to build collections. For how `defaultdict`, `Counter` and `deque` are actually used, see the collections lesson in the Collections & OOP section; here we only care about their costs.

## Complexity of list, dict, set and deque

| Operation | list | dict / set | deque |
|---|---|---|---|
| Index access | O(1) | n/a (dict: O(1) by key) | O(n) in the middle |
| Search (`in`) | O(n) | O(1) average | O(n) |
| Append at end | O(1) amortized | O(1) average | O(1) |
| Insert at start | O(n) | n/a | O(1) |
| Delete | O(n) | O(1) average | O(1) at the ends |

Two things drive almost every answer. A list is a contiguous array, so indexing is instant but inserting or deleting near the front shifts every later element. Dicts and sets are hash tables, so lookup is O(1) *on average* (worst case O(n) with pathological collisions). A `deque` makes both ends cheap but gives up fast random indexing.

```python
import timeit

items = list(range(50_000))
as_set = set(items)

slow = timeit.timeit(lambda: 49_999 in items, number=200)
fast = timeit.timeit(lambda: 49_999 in as_set, number=200)
print(slow > fast * 10)  # True: list scan is O(n), set lookup is O(1)
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-builtin-complexity-q1",
      "type": "mcq",
      "prompt": "Which operation is O(n) on a list but O(1) on a deque?",
      "options": [
        { "id": "a", "text": "Indexing the middle element" },
        { "id": "b", "text": "Inserting or popping at the front" },
        { "id": "c", "text": "Checking membership with `in`" },
        { "id": "d", "text": "Appending at the end" }
      ],
      "correct": "b",
      "explanation": "A list must shift every element when the front changes; a deque is built for O(1) operations at both ends."
    },
    {
      "id": "performance-testing-builtin-complexity-q2",
      "type": "mcq",
      "prompt": "Why is `x in some_set` O(1) on average while `x in some_list` is O(n)?",
      "options": [
        { "id": "a", "text": "Sets keep elements sorted and binary search them" },
        { "id": "b", "text": "Sets are hash tables, so the element's hash points straight at its slot" },
        { "id": "c", "text": "Sets cache the last lookup" },
        { "id": "d", "text": "Lists cannot be compared with `==`" }
      ],
      "correct": "b",
      "explanation": "Hashing jumps directly to the bucket; a list has no index on values, so it scans element by element."
    }
  ]
}
```

## Why comprehensions beat loops

A comprehension compiles to a specialised loop in CPython. Compared with `for ...: out.append(...)` it executes fewer bytecode instructions per item and skips the repeated attribute lookup and method call for `.append`. The gain is a constant factor, not a better Big-O, but it is real and the code is also shorter.

```python
def with_loop(n):
    out = []
    for x in range(n):
        out.append(x * x)
    return out

def with_comprehension(n):
    return [x * x for x in range(n)]

assert with_loop(1000) == with_comprehension(1000)
print("same result, comprehension has less per-item overhead")
```

Avoid comprehensions when the body has side effects (logging, DB writes) or deeply nested conditions; a plain loop is clearer there, and a comprehension used only for side effects builds a throwaway list.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-builtin-complexity-q3",
      "type": "mcq",
      "prompt": "Why is a list comprehension usually faster than an equivalent for-loop with `.append`?",
      "options": [
        { "id": "a", "text": "It changes the algorithm from O(n²) to O(n)" },
        { "id": "b", "text": "It runs in parallel threads" },
        { "id": "c", "text": "It uses fewer bytecode instructions and avoids a method call per item" },
        { "id": "d", "text": "It skips building the result in memory" }
      ],
      "correct": "c",
      "explanation": "Both are O(n); the comprehension just has lower constant overhead per element."
    }
  ]
}
```

## Choosing list, set, dict or generator comprehension

All four have the same shape; pick by the result you need.

- **List `[...]`**: ordered, indexable, eager. All items are in memory at once.
- **Set `{...}`**: de-duplicates and gives O(1) membership; slightly more work per item because each is hashed.
- **Dict `{k: v ...}`**: builds a mapping cleanly, faster than assigning keys in a loop.
- **Generator `(...)`**: lazy, constant memory, but single-pass and not indexable; a little slower per item because each value is produced on demand.

```python
nums = range(10)
print([n % 3 for n in nums])          # [0, 1, 2, 0, 1, 2, 0, 1, 2, 0]
print({n % 3 for n in nums})          # {0, 1, 2}
print({n: n * n for n in range(4)})   # {0: 0, 1: 1, 2: 4, 3: 9}

gen = (n * n for n in range(10**9))   # nothing computed yet
print(next(gen), next(gen), next(gen))  # 0 1 4
```

Rule of thumb: need the whole thing more than once, use a list or set; streaming a huge sequence into `sum`, `any` or a file, use a generator.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-builtin-complexity-q4",
      "type": "mcq",
      "prompt": "You must total a billion computed values and never reuse them. Which is the best fit?",
      "options": [
        { "id": "a", "text": "`sum([f(x) for x in data])`" },
        { "id": "b", "text": "`sum(f(x) for x in data)`" },
        { "id": "c", "text": "`sum({f(x) for x in data})`" },
        { "id": "d", "text": "A list comprehension stored in a variable" }
      ],
      "correct": "b",
      "explanation": "A generator expression streams values one at a time with constant memory. The set version would also change the total by dropping duplicates."
    }
  ]
}
```

## Advanced List Comprehensions

A basic list comprehension — `[expr for x in iterable]` — is familiar to every Python developer. Senior-level fluency is knowing the extra clauses comprehensions support, and knowing when a comprehension stops being readable and a plain loop wins.

### Nested loops inside a comprehension

Multiple `for` clauses in one comprehension flatten nested structures, reading left to right exactly like nested `for` loops would:

```python
matrix = [[1, 2, 3], [4, 5, 6], [7, 8, 9]]
flattened = [num for row in matrix for num in row]
print(flattened)  # [1, 2, 3, 4, 5, 6, 7, 8, 9]
```

This is equivalent to:

```python
flattened = []
for row in matrix:
    for num in row:
        flattened.append(num)
```

### Conditional expressions vs. filtering clauses

These look similar but do different things. An `if/else` *before* the `for` is a conditional expression — it runs for every item and picks between two output values:

```python
numbers = [1, 2, 3, 4, 5]
labels = ["even" if n % 2 == 0 else "odd" for n in numbers]
print(labels)  # ['odd', 'even', 'odd', 'even', 'odd']
```

An `if` *after* the `for` (no `else`) is a filter — it decides whether the item appears in the output at all:

```python
numbers = [1, 2, 3, 4, 5, 6]
evens_only = [n for n in numbers if n % 2 == 0]
print(evens_only)  # [2, 4, 6]
```

The two combine: `[n for n in numbers if n % 2 == 0 if n > 2]` chains filters, and `["big" if n > 3 else "small" for n in numbers if n % 2 == 0]` filters first, then labels what survives.

### Calling functions inline

Any expression is valid as the output, including a function call:

```python
def celsius_to_fahrenheit(c):
    return (c * 9 / 5) + 32

temperatures_c = [0, 20, 30, 40]
temperatures_f = [celsius_to_fahrenheit(t) for t in temperatures_c]
print(temperatures_f)  # [32.0, 68.0, 86.0, 104.0]
```

### Knowing when to stop

A comprehension is the right call when it stays a single, readable transformation. Once it needs more than one `if`/`for` clause stacked together, or the body has real side effects, a plain loop is more debuggable — you can't put a breakpoint inside a comprehension expression as easily as inside a loop body, and a comprehension that needs a comment to explain what it's doing has already lost the readability it was supposed to buy.

```knowledge-check
{
  "questions": [
    {
      "id": "serialization-data-advanced-list-comprehensions-q1",
      "type": "mcq",
      "prompt": "What's the difference between [\"even\" if n % 2 == 0 else \"odd\" for n in numbers] and [n for n in numbers if n % 2 == 0]?",
      "options": [
        { "id": "a", "text": "They produce identical output" },
        { "id": "b", "text": "The first labels every item (conditional expression); the second filters out odd items entirely (filter clause)" },
        { "id": "c", "text": "The first is invalid syntax" },
        { "id": "d", "text": "The second labels every item; the first filters" }
      ],
      "correct": "b",
      "explanation": "An if/else before the for is a conditional expression that runs on every item and picks an output value; an if after the for with no else is a filter that decides whether the item is included at all."
    },
    {
      "id": "serialization-data-advanced-list-comprehensions-q2",
      "type": "mcq",
      "prompt": "When should a senior engineer prefer a plain for loop over a list comprehension?",
      "options": [
        { "id": "a", "text": "Never — comprehensions are always strictly better" },
        { "id": "b", "text": "When the comprehension would need multiple stacked if/for clauses or real side effects, hurting readability and debuggability" },
        { "id": "c", "text": "Only when the list has more than 100 items" },
        { "id": "d", "text": "Comprehensions can't be used with functions, so any function call requires a loop" }
      ],
      "correct": "b",
      "explanation": "Comprehensions are a readability tool. Once one needs multiple conditions/loops stacked together or has side effects, a plain loop is easier to read, debug, and set breakpoints in."
    }
  ]
}
```
$md$, 23, $json$[{"id":"performance-testing-builtin-complexity-q1","type":"mcq","correct":"b"},{"id":"performance-testing-builtin-complexity-q2","type":"mcq","correct":"b"},{"id":"performance-testing-builtin-complexity-q3","type":"mcq","correct":"c"},{"id":"performance-testing-builtin-complexity-q4","type":"mcq","correct":"b"},{"id":"serialization-data-advanced-list-comprehensions-q1","type":"mcq","correct":"b"},{"id":"serialization-data-advanced-list-comprehensions-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('f2bc1121-1b22-595f-abf2-528d7c2f2f59', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'd5c56687-63d6-5979-9b71-094dbc193781', 'The `collections` Module', 'notes', 1, $md$Interviewers ask about `collections` because it's a quick signal of how much of the standard library you actually use day to day. The module ships specialized container types that replace common `dict`/`list` boilerplate with something faster and more expressive.

## `defaultdict`: no more `if key not in dict`

The classic counting pattern with a plain `dict` requires checking whether a key already exists before you can increment it:

```python
counts = {}
for word in ["a", "b", "a", "c", "b", "a"]:
    if word not in counts:
        counts[word] = 0
    counts[word] += 1
print(counts)
```

`defaultdict` removes the check entirely by supplying a factory function that runs the first time a missing key is accessed:

```python
from collections import defaultdict

default_dict = defaultdict(int)
default_dict['a'] += 1
default_dict['b'] += 5
default_dict['a'] += 1

print(dict(default_dict))
print(default_dict['z'])  # missing key: factory int() -> 0, no KeyError
```

`defaultdict(int)` uses `int()` (which returns `0`) as the factory; `defaultdict(list)` is equally common for grouping items under keys without an `if key not in groups: groups[key] = []` guard.

## `Counter`: `defaultdict(int)`, specialized

`Counter` is purpose-built for the counting use case and adds convenience methods `defaultdict` doesn't have:

```python
from collections import Counter

votes = Counter(["python", "go", "python", "rust", "python", "go"])
print(votes)                # Counter({'python': 3, 'go': 2, 'rust': 1})
print(votes.most_common(2)) # [('python', 3), ('go', 2)]
print(votes["java"])        # 0 — missing keys don't raise, same as defaultdict
```

## `deque`: O(1) at both ends

A plain `list` is backed by a contiguous array, so `list.insert(0, x)` and `list.pop(0)` are O(n) — every remaining element shifts. `deque` (double-ended queue) is backed by a doubly linked structure of blocks, making operations at *both* ends O(1):

```python
from collections import deque

queue = deque([1, 2, 3])
queue.appendleft(0)
queue.append(4)
print(queue)        # deque([0, 1, 2, 3, 4])
print(queue.popleft())  # 0 — O(1), unlike list.pop(0)
```

This is why `deque` is the standard choice for BFS queues and sliding-window problems in coding interviews.

## `OrderedDict`: mostly legacy now

Before Python 3.7, plain `dict` did not guarantee insertion order — `OrderedDict` existed specifically to provide that guarantee. Since 3.7, regular `dict` preserves insertion order as a language guarantee, so `OrderedDict` is mainly useful today for its extra methods (`move_to_end`), not for ordering itself. Knowing this history is itself a common interview trivia question.

```knowledge-check
{
  "questions": [
    {
      "id": "oop-collections-collections-module-q1",
      "type": "mcq",
      "prompt": "What does `defaultdict(int)['missing_key']` return, given the key was never set?",
      "options": [
        { "id": "a", "text": "It raises a KeyError" },
        { "id": "b", "text": "0 — int() is called as the factory and the result is stored under that key" },
        { "id": "c", "text": "None" },
        { "id": "d", "text": "It raises a TypeError because int is not callable with no arguments" }
      ],
      "correct": "b",
      "explanation": "defaultdict calls its factory function (int() -> 0) the first time a missing key is accessed, stores the result, and returns it — no KeyError."
    },
    {
      "id": "oop-collections-collections-module-q2",
      "type": "mcq",
      "prompt": "Why is `deque.popleft()` preferred over `list.pop(0)` for a queue?",
      "options": [
        { "id": "a", "text": "deque.popleft() is O(1); list.pop(0) is O(n) because every remaining element must shift" },
        { "id": "b", "text": "list.pop(0) doesn't exist in Python 3" },
        { "id": "c", "text": "deque uses less memory per element than list" },
        { "id": "d", "text": "There is no difference; it's purely a style preference" }
      ],
      "correct": "a",
      "explanation": "list is a contiguous array, so removing the first element shifts everything left — O(n). deque is a doubly linked structure with O(1) operations at both ends."
    }
  ]
}
```
$md$, 15, $json$[{"id":"oop-collections-collections-module-q1","type":"mcq","correct":"b"},{"id":"oop-collections-collections-module-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('1643be0a-43e1-5005-85e6-02e8e24b5337', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'd5c56687-63d6-5979-9b71-094dbc193781', '`heapq`', 'notes', 2, $md$`heapq` gives Python a priority queue built on an ordinary list, kept in **binary heap** order: the smallest element is always at index `0`, and `heappush`/`heappop` maintain that invariant in `O(log n)` instead of the `O(n)` a naive "sort the list every time" approach would cost.

## Why not just sort a list?

To turn an existing list into a heap, call `heapq.heapify(lst)`: it works in place in `O(n)`, cheaper than pushing items one by one (`O(n log n)`).

A plain list can act as a priority queue if you re-sort it after every insert, but that's `O(n log n)` per insert. A heap only restores the invariant along one path from the leaf to the root (or root to leaf), so both `heappush` and `heappop` are `O(log n)` — the difference matters the moment a scheduler is handling thousands of tasks.

## Building a task scheduler

```python
import heapq

class TaskScheduler:
    def __init__(self):
        self.task_queue = []  # a min-heap of (priority, task_name) tuples

    def add_task(self, priority, task_name):
        # Lower priority number = executed sooner
        heapq.heappush(self.task_queue, (priority, task_name))

    def execute_task(self):
        if not self.task_queue:
            print("No tasks to execute.")
            return
        priority, task_name = heapq.heappop(self.task_queue)
        print(f"Executing '{task_name}' (priority {priority})")

    def peek_next_task(self):
        if not self.task_queue:
            print("No tasks in the queue.")
            return
        priority, task_name = self.task_queue[0]
        print(f"Next up: '{task_name}' (priority {priority})")


scheduler = TaskScheduler()
scheduler.add_task(3, "Write report")
scheduler.add_task(1, "Fix critical bug")
scheduler.add_task(2, "Attend team meeting")

scheduler.peek_next_task()   # Fix critical bug is priority 1 — heap keeps it at the front
scheduler.execute_task()
scheduler.execute_task()
scheduler.execute_task()
scheduler.execute_task()     # empty queue
```

`heapq` compares the tuples element by element, so `(1, "Fix critical bug")` sorts before `(2, "Attend team meeting")` purely on the first element — ties on priority fall back to comparing the task name, which is usually fine but worth knowing if two priorities can collide and the names aren't comparable (mixing types there raises `TypeError`).

## Where this shows up

Beyond task schedulers: Dijkstra's shortest-path algorithm pops the "closest known node" every iteration, event simulators pop the "next event in time," and `heapq.nlargest`/`heapq.nsmallest` give you the top-k of a collection without fully sorting it — all the same underlying idea of "give me the extreme element next, cheaply, repeatedly."

```knowledge-check
{
  "questions": [
    {
      "id": "serialization-data-heapq-q1",
      "type": "mcq",
      "prompt": "Why is heapq.heappush faster than re-sorting a list after every insert?",
      "options": [
        { "id": "a", "text": "It only restores the heap invariant along one path, costing O(log n) instead of O(n log n)" },
        { "id": "b", "text": "heapq stores data in a hash table instead of a list" },
        { "id": "c", "text": "It skips maintaining any order at all" },
        { "id": "d", "text": "Python lists are automatically kept sorted" }
      ],
      "correct": "a",
      "explanation": "A heap only needs to bubble the new element up (or down) one path to the root, an O(log n) operation, versus O(n log n) to fully re-sort the list on every insert."
    },
    {
      "id": "serialization-data-heapq-q2",
      "type": "mcq",
      "prompt": "In TaskScheduler, why does heapq.heappush use (priority, task_name) tuples with priority first?",
      "options": [
        { "id": "a", "text": "Tuples must always have exactly two elements" },
        { "id": "b", "text": "heapq compares tuples element-by-element, so ordering by priority first makes the heap sort by priority" },
        { "id": "c", "text": "task_name needs to come first for heapq to work at all" },
        { "id": "d", "text": "It's arbitrary and has no effect on ordering" }
      ],
      "correct": "b",
      "explanation": "heapq.heappush/heappop maintain min-heap order using Python's default tuple comparison, which compares the first element first — putting priority first means the heap orders by priority."
    }
  ]
}
```
$md$, 12, $json$[{"id":"serialization-data-heapq-q1","type":"mcq","correct":"a"},{"id":"serialization-data-heapq-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('d9629e09-6597-5db2-a59b-f18e7bc136e2', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'd5c56687-63d6-5979-9b71-094dbc193781', 'Bounded deque, Sentinels and Number Formatting', 'notes', 3, $md$Small collection tools that come up as follow-ups once `deque` O(1) ends are known.

## `deque(maxlen=n)`: a fixed-size window

With `maxlen`, adding to one end silently evicts from the opposite end. That is a ready-made "last N items" buffer, with O(1) operations on both ends.

```python
from collections import deque

q = deque(maxlen=3)
for i in (1, 2, 3):
    q.append(i)
print(q)               # deque([1, 2, 3], maxlen=3)
q.append(4)            # evicts 1 from the left
print(q)               # deque([2, 3, 4], maxlen=3)
q.appendleft(0)        # evicts 4 from the right
print(q)               # deque([0, 2, 3], maxlen=3)

recent = deque(maxlen=2)
for line in ["a", "b", "c", "d"]:
    recent.append(line)
print(list(recent))    # ['c', 'd']  (last 2 lines)
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-structures-bounded-deque-q1", "type": "mcq",
      "prompt": "q = deque([1, 2, 3], maxlen=3); q.append(4). What is q?",
      "options": [
        {"id": "a", "text": "deque([1, 2, 3, 4])"},
        {"id": "b", "text": "deque([2, 3, 4], maxlen=3)"},
        {"id": "c", "text": "deque([1, 2, 3], maxlen=3)"},
        {"id": "d", "text": "IndexError"}
      ],
      "correct": "b",
      "explanation": "Appending to a full bounded deque drops the item at the opposite (left) end." },
    { "id": "advanced-python-interview-data-structures-bounded-deque-q2", "type": "mcq",
      "prompt": "Which end is evicted when you appendleft() to a full bounded deque?",
      "options": [
        {"id": "a", "text": "The left end"},
        {"id": "b", "text": "The right end"},
        {"id": "c", "text": "A random item"},
        {"id": "d", "text": "Nothing, it raises"}
      ],
      "correct": "b",
      "explanation": "Items fall off the end opposite to where you add." }
] }
```

## Sentinels and binary strings

Use `float("inf")` / `float("-inf")` as sentinels for running min/max so any real value replaces them. For binary text, `bin(10)` gives `'0b1010'` (so slice `[2:]`), while `format(10, "b")` or `f"{10:b}"` gives `'1010'` directly, and `format(10, "08b")` zero-pads.

```python
best = float("inf")
for v in [7, 3, 9]:
    best = min(best, v)
print(best)                    # 3

print(bin(10), bin(10)[2:])    # 0b1010 1010
print(format(10, "b"), f"{10:08b}", format(255, "X"))   # 1010 00001010 FF
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-data-structures-sentinels-q1", "type": "mcq",
      "prompt": "Which expression gives '1010' for 10?",
      "options": [
        {"id": "a", "text": "bin(10)"},
        {"id": "b", "text": "format(10, 'b')"},
        {"id": "c", "text": "hex(10)"},
        {"id": "d", "text": "str(10)"}
      ],
      "correct": "b",
      "explanation": "bin(10) is '0b1010' with a prefix; format(10, 'b') omits it." }
] }
```

## Key takeaways

- `deque(maxlen=n)` is an O(1) last-N buffer; adding at one end evicts from the other.
- `float("inf")` is a clean initial value for running minimums.
- `format(n, "b")` / `f"{n:b}"` beats slicing `bin(n)[2:]`.
$md$, 10, $json$[{"id":"advanced-python-interview-data-structures-bounded-deque-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-structures-bounded-deque-q2","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-structures-sentinels-q1","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Object-Oriented Python
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Object-Oriented Python', 3, 'Fundamentals')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('625b6756-3411-5780-9654-3580edac40d1', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'Encapsulation', 'notes', 0, $md$Encapsulation means hiding an object's internal state and forcing outside code to go through a controlled interface (methods) instead of reaching in and mutating fields directly. It protects invariants — rules that must always hold, like "balance can never go negative."

## Python has no real "private" — it has a convention

Unlike Java's `private` keyword, Python doesn't enforce access restrictions at the language level. Instead it uses naming conventions the whole ecosystem agrees to respect:

- `self.balance` — public, anyone can read/write it
- `self._balance` — single underscore, "internal use, but I trust you" (a hint, nothing more)
- `self.__balance` — double underscore, triggers **name mangling**

```python
class BankAccount:
    def __init__(self, owner, balance):
        self.owner = owner
        self.__balance = balance  # name-mangled to _BankAccount__balance

    def deposit(self, amount):
        if amount > 0:
            self.__balance += amount

    def withdraw(self, amount):
        if 0 < amount <= self.__balance:
            self.__balance -= amount

    def get_balance(self):
        return self.__balance  # controlled, read-only access

account = BankAccount("Alice", 1000)
account.deposit(500)
account.withdraw(200)
print(account.get_balance())  # 1300

# The double underscore doesn't make this impossible, just inconvenient:
print(account._BankAccount__balance)  # 1300 — name mangling, not real privacy
```

## What name mangling actually does

`self.__balance` inside `BankAccount` is rewritten by the interpreter at compile time to `self._BankAccount__balance`. The point isn't security — it's collision avoidance in inheritance: if a subclass also defines `__balance`, the two don't clash, because each gets mangled with its own class name as the prefix. Treat it as "strongly discourage accidental external access," not "make private."

## Why bother, if it's not enforced?

`__slots__` is another encapsulation and memory tool: it fixes the allowed attributes (no stray `obj.typo = 1`) and drops the per-instance `__dict__`, cutting RAM for many small objects.

The `deposit`/`withdraw` methods are the *only* way to change `__balance`, and both validate their input (`amount > 0`, `amount <= self.__balance`) before mutating state. If external code could write `account.balance = -500` directly, that invariant — balance never goes negative — would be trivial to break by accident. Encapsulation isn't about stopping malicious code; it's about making the one correct way to change state the only *easy* way to change state.

```knowledge-check
{
  "questions": [
    {
      "id": "oop-collections-encapsulation-q1",
      "type": "mcq",
      "prompt": "What does Python actually do with an attribute named `self.__balance` inside class `BankAccount`?",
      "options": [
        { "id": "a", "text": "Makes it truly inaccessible from outside the class, like Java's private" },
        { "id": "b", "text": "Renames it to `self._BankAccount__balance` (name mangling) — still accessible, just inconvenient" },
        { "id": "c", "text": "Raises a SyntaxError, since double underscores are reserved" },
        { "id": "d", "text": "Turns it into a class variable shared by all instances" }
      ],
      "correct": "b",
      "explanation": "Python has no enforced privacy. A double-underscore attribute is name-mangled to `_ClassName__attr`, which discourages accidental access but doesn't prevent it."
    },
    {
      "id": "oop-collections-encapsulation-q2",
      "type": "mcq",
      "prompt": "Why does `BankAccount` expose `deposit()`/`withdraw()` methods instead of letting callers set `account.balance` directly?",
      "options": [
        { "id": "a", "text": "Direct attribute access is slower in Python" },
        { "id": "b", "text": "So the class can validate every mutation (e.g. reject a negative withdrawal) and protect its invariants" },
        { "id": "c", "text": "Because Python doesn't allow public numeric attributes" },
        { "id": "d", "text": "It's purely a stylistic convention with no functional benefit" }
      ],
      "correct": "b",
      "explanation": "Routing every state change through validated methods is how the class guarantees an invariant (balance never negative) stays true no matter how the object is used."
    }
  ]
}
```
$md$, 12, $json$[{"id":"oop-collections-encapsulation-q1","type":"mcq","correct":"b"},{"id":"oop-collections-encapsulation-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('59de5905-92d5-5f7f-9371-28753755e3f0', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'Abstraction', 'notes', 1, $md$Abstraction is the design principle of exposing *what* an object does while hiding *how* it does it. Encapsulation (the previous lesson) is the mechanism — hiding fields behind methods; abstraction is the goal — presenting a simple contract so callers never need to know the implementation.

## A contract, not an implementation

In Python, the most common way to express "here is a contract every subclass must fulfill" is an Abstract Base Class:

```python
from abc import ABC, abstractmethod

class Shape(ABC):
    """Defines a strict contract for all shapes — no implementation here."""

    @abstractmethod
    def area(self) -> float:
        """Return the area of the shape."""
        ...

    @abstractmethod
    def perimeter(self) -> float:
        """Return the perimeter of the shape."""
        ...


class Rectangle(Shape):
    def __init__(self, width: float, height: float):
        self.width = width
        self.height = height

    def area(self) -> float:
        return self.width * self.height

    def perimeter(self) -> float:
        return 2 * (self.width + self.height)


shape = Rectangle(5, 10)
print(shape.area())       # 50
print(shape.perimeter())  # 30
```

Code that calls `shape.area()` never needs to know it's a `Rectangle` computing `width * height` — it only needs to know every `Shape` has an `area()` method that returns a float. That's the whole point: the caller depends on the *abstraction* (`Shape`), not the *implementation* (`Rectangle`).

## Why this matters at scale

Without abstraction, callers end up branching on concrete types (`if isinstance(shape, Rectangle): ... elif isinstance(shape, Circle): ...`), which means every new shape requires editing every place that branches. With an abstract contract, adding `Triangle(Shape)` requires touching exactly one file — the caller code that already does `shape.area()` works unmodified. This is the same idea behind interfaces in Java/Go and protocols in TypeScript.

## Abstraction vs. encapsulation, side by side

- **Encapsulation**: `BankAccount` hides `__balance` behind `deposit()`/`withdraw()` — a *data hiding* mechanism.
- **Abstraction**: `Shape` hides *how* area is computed behind a common `area()` signature — a *design* principle about what callers need to know.

They're complementary, and interviewers often use "aren't these the same thing?" as a follow-up to see if you can articulate the distinction rather than just define both terms.

## Abstract Base Classes (`abc`)

The previous lesson used `ABC` and `@abstractmethod` to illustrate abstraction as a *design idea*. This lesson is about the `abc` module's actual *mechanics* — what it enforces, when it enforces it, and how it differs from just raising `NotImplementedError` by hand.

### The enforcement is real, and it's a `TypeError`

```python
from abc import ABC, abstractmethod

class Shape(ABC):
    @abstractmethod
    def area(self):
        pass

    @abstractmethod
    def perimeter(self):
        pass

    def concrete(self):
        # ABCs can mix abstract methods with normal, already-implemented ones
        return "Subscribe"


class Rectangle(Shape):
    def __init__(self, width, height):
        self.width = width
        self.height = height

    def area(self):
        return self.width * self.height

    def perimeter(self):
        return 2 * (self.width + self.height)


rect = Rectangle(4, 5)
print(rect.area())       # 20
print(rect.perimeter())  # 18
print(rect.concrete())   # Subscribe — inherited, non-abstract method
```

Try to instantiate `Shape` itself, or a subclass that skips one of the abstract methods, and Python refuses at construction time:

```python
class IncompleteShape(Shape):
    def area(self):
        return 0
    # perimeter() not implemented

try:
    shape = IncompleteShape()
except TypeError as e:
    print(f"TypeError: {e}")
    # Can't instantiate abstract class IncompleteShape
    # without an implementation for abstract method 'perimeter'
```

### Why this beats hand-rolled `NotImplementedError`

A common alternative is a plain base class where unimplemented methods raise manually:

```python
class Shape:
    def area(self):
        raise NotImplementedError
```

That "contract" is only checked when `area()` is actually *called* — a subclass that forgets to override it will instantiate just fine and blow up later, at runtime, possibly in production. `ABC` + `@abstractmethod` moves that check to **instantiation time**: `IncompleteShape()` fails immediately, long before any code path calls `.perimeter()`. This is the concrete reason ABCs are considered "safer" than the `NotImplementedError` convention — the failure mode shifts from "surprises in production" to "the object never gets created."

### `ABC` can still hold real logic

`Shape.concrete()` above is not abstract — ABCs are not purely interfaces; they can mix abstract methods (the required contract) with fully implemented ones (shared behavior every subclass gets for free). This is exactly the pattern used throughout Django and FastAPI internals: an abstract base defines the required hooks, plus utility methods built on top of those hooks.

```knowledge-check
{
  "questions": [
    {
      "id": "oop-collections-abstraction-q1",
      "type": "mcq",
      "prompt": "What is the main benefit of code calling `shape.area()` on an abstract `Shape` instead of branching on `isinstance(shape, Rectangle)` etc.?",
      "options": [
        {
          "id": "a",
          "text": "It runs faster because isinstance checks are slow"
        },
        {
          "id": "b",
          "text": "Adding a new shape type requires no changes to the calling code — it already works through the shared contract"
        },
        {
          "id": "c",
          "text": "It avoids using the abc module, which is deprecated"
        },
        {
          "id": "d",
          "text": "It removes the need for a Shape class entirely"
        }
      ],
      "correct": "b",
      "explanation": "Calling code that depends on the abstract contract (area()) rather than concrete types doesn't need to change when a new shape is added, since every shape implements that same contract."
    },
    {
      "id": "oop-collections-abstraction-q2",
      "type": "mcq",
      "prompt": "How does abstraction differ from encapsulation?",
      "options": [
        {
          "id": "a",
          "text": "They are exactly the same concept with two names"
        },
        {
          "id": "b",
          "text": "Encapsulation hides an object's internal data behind methods; abstraction hides implementation details behind a shared contract callers rely on"
        },
        {
          "id": "c",
          "text": "Abstraction only applies to abstract base classes; encapsulation only applies to modules"
        },
        {
          "id": "d",
          "text": "Encapsulation is a Python-only concept; abstraction applies to all languages"
        }
      ],
      "correct": "b",
      "explanation": "Encapsulation is the data-hiding mechanism (private-ish attributes plus accessor methods); abstraction is the design principle of exposing a simple contract and hiding the complexity behind it."
    },
    {
      "id": "oop-collections-abstract-base-classes-q1",
      "type": "mcq",
      "prompt": "When does Python raise an error if a subclass of an ABC fails to implement one of its `@abstractmethod`s?",
      "options": [
        {
          "id": "a",
          "text": "At import time, when the subclass is first defined"
        },
        {
          "id": "b",
          "text": "At instantiation time — trying to construct the incomplete subclass raises TypeError"
        },
        {
          "id": "c",
          "text": "Only when the missing method is actually called"
        },
        {
          "id": "d",
          "text": "Never — ABC only issues a warning, not an error"
        }
      ],
      "correct": "b",
      "explanation": "The abc module blocks instantiation of any concrete class that hasn't implemented every abstract method — the error surfaces immediately at construction, not later when the method happens to be called."
    },
    {
      "id": "oop-collections-abstract-base-classes-q2",
      "type": "mcq",
      "prompt": "Why is `ABC` + `@abstractmethod` generally preferred over a base class that raises `NotImplementedError` by hand?",
      "options": [
        {
          "id": "a",
          "text": "ABC classes run faster at runtime"
        },
        {
          "id": "b",
          "text": "ABC fails at instantiation time if a method is missing; NotImplementedError only fails when that specific method is later called"
        },
        {
          "id": "c",
          "text": "NotImplementedError is deprecated in modern Python"
        },
        {
          "id": "d",
          "text": "ABC classes cannot contain any concrete (non-abstract) methods, which is considered safer"
        }
      ],
      "correct": "b",
      "explanation": "Hand-rolled NotImplementedError only surfaces the bug when the unimplemented method is actually invoked, which can be much later and in production. ABC enforcement happens the moment the incomplete class is instantiated."
    }
  ]
}
```
$md$, 27, $json$[{"id":"oop-collections-abstraction-q1","type":"mcq","correct":"b"},{"id":"oop-collections-abstraction-q2","type":"mcq","correct":"b"},{"id":"oop-collections-abstract-base-classes-q1","type":"mcq","correct":"b"},{"id":"oop-collections-abstract-base-classes-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('e09ee0d5-fed8-5122-bf21-a7e8dbe6dad3', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'Inheritance', 'notes', 2, $md$Inheritance lets a subclass reuse a parent's attributes and methods, and override the ones that need to differ. It's the mechanism behind both abstraction (Shape/Rectangle) and polymorphism (next lesson) — but used carelessly it's also the single biggest source of tightly coupled, fragile object hierarchies.

## Overriding a method

```python
class Animal:
    def __init__(self, name):
        self.name = name

    def speak(self):
        raise NotImplementedError("Subclasses must implement this method")

class Dog(Animal):
    def speak(self):
        return f"{self.name} says Woof!"

class Cat(Animal):
    def speak(self):
        return f"{self.name} says Meow!"

dog = Dog("Buddy")
cat = Cat("Kitty")
print(dog.speak())  # Buddy says Woof!
print(cat.speak())  # Kitty says Meow!
```

`Dog` and `Cat` both inherit `__init__` unchanged — `self.name = name` doesn't need to be repeated — but each overrides `speak()` with its own behavior. That's the reuse win: shared logic lives once, in `Animal`, and only the parts that genuinely differ are rewritten.

## The design question: is `Animal` ever instantiated?

`Animal.speak()` raises `NotImplementedError`, which signals "this class is never meant to be used directly — only subclassed." That's a real design decision with two options:

- **The parent is never instantiated on its own** → make it an `ABC` (previous lesson). The interpreter then enforces the contract at instantiation time instead of trusting a comment and a raised exception.
- **The parent is a genuinely usable, concrete class** (e.g. `Animal` could reasonably have a default `speak()` that returns `"..."`) → plain inheritance is the right tool, no `ABC` needed.

Reaching for `NotImplementedError` in a concrete base class, as the example above does, is the middle ground the handbook material calls out directly: it *works*, but an `ABC` communicates the same intent to both the reader and the interpreter more clearly.

## Where inheritance goes wrong

Deep inheritance chains (`D(C)`, `C(B)`, `B(A)`) couple every subclass to decisions made several classes up, so a change to `A` can silently break `D` in ways that are hard to trace. The common senior-level guidance — "favor composition over inheritance" — isn't a rule against inheritance itself; it's a reminder to reach for it only when there's a genuine **is-a** relationship (`Dog` *is an* `Animal`), and to model **has-a** relationships (`Car` *has an* `Engine`) by holding a reference to an object instead of inheriting from it.

```knowledge-check
{
  "questions": [
    {
      "id": "oop-collections-inheritance-q1",
      "type": "mcq",
      "prompt": "In the Animal/Dog/Cat example, why don't Dog and Cat redefine `__init__`?",
      "options": [
        { "id": "a", "text": "They can't — subclasses are never allowed to have their own __init__" },
        { "id": "b", "text": "Because they inherit Animal's __init__ unchanged, which already does everything they need" },
        { "id": "c", "text": "Python auto-generates a blank __init__ for every subclass" },
        { "id": "d", "text": "speak() implicitly calls __init__ every time" }
      ],
      "correct": "b",
      "explanation": "Inheritance means a subclass automatically has every method the parent defines, including __init__, unless the subclass explicitly overrides it. Dog and Cat only override speak() because that's the only behavior that differs."
    },
    {
      "id": "oop-collections-inheritance-q2",
      "type": "mcq",
      "prompt": "When is 'favor composition over inheritance' guidance actually pointing at?",
      "options": [
        { "id": "a", "text": "Inheritance should never be used in Python" },
        { "id": "b", "text": "Prefer modeling has-a relationships (e.g. Car has an Engine) via composition, and reserve inheritance for genuine is-a relationships" },
        { "id": "c", "text": "Composition is always faster at runtime than inheritance" },
        { "id": "d", "text": "Multiple inheritance is banned in modern Python" }
      ],
      "correct": "b",
      "explanation": "Inheritance is the right tool for a real is-a relationship (Dog is an Animal). Modeling has-a relationships as inheritance instead of composition is the classic path to fragile, deeply coupled hierarchies."
    }
  ]
}
```
$md$, 12, $json$[{"id":"oop-collections-inheritance-q1","type":"mcq","correct":"b"},{"id":"oop-collections-inheritance-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('377cc8cf-f45e-505f-a13d-9e2ba01efcf3', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'Composition vs Inheritance, isinstance() vs type(), Overriding vs Overloading', 'notes', 3, $md$Three short questions that come up in almost every OOP interview round: when to build a class out of other objects, how to check types correctly, and what "overloading" means in a language that has none.

## Composition: has-a design

Inheritance models "is-a" (`Dog` is an `Animal`); composition models "has-a" (`Car` has an `Engine`). With composition the outer class holds another object and delegates to it. The parts are loosely coupled: you can swap the engine, test the car with a fake engine, and change `Engine` internals without touching a class hierarchy. The rule of thumb: if you are inheriting only to reuse code and the "is-a" sentence sounds wrong, compose instead.

```python
class Engine:
    def start(self):
        return "Engine started"

class ElectricMotor:
    def start(self):
        return "Motor humming"

class Car:
    def __init__(self, engine):
        self.engine = engine  # injected: Car HAS-A engine

    def drive(self):
        return self.engine.start()

print(Car(Engine()).drive())
print(Car(ElectricMotor()).drive())
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-composition-vs-inheritance-q1",
      "type": "mcq",
      "prompt": "Which is the best reason to prefer composition over inheritance?",
      "options": [
        { "id": "a", "text": "Parts can be swapped or faked without changing a class hierarchy, so coupling is looser" },
        { "id": "b", "text": "Composition is faster at runtime" },
        { "id": "c", "text": "Python forbids inheriting from more than one class" },
        { "id": "d", "text": "Composition automatically exposes the inner object's methods" }
      ],
      "correct": "a",
      "explanation": "A has-a relationship delegates to an injectable collaborator, avoiding rigid, deep hierarchies; delegation methods must still be written explicitly."
    }
  ]
}
```

## isinstance() vs type()

`type(x) == C` is an exact match: a subclass instance fails it. `isinstance(x, C)` also accepts subclasses (and tuples of classes), so it respects polymorphism and is what you want almost always. Use `type(x) is C` only when you truly need the exact class.

```python
class Animal:
    pass

class Dog(Animal):
    pass

d = Dog()
print(type(d) == Animal)
print(isinstance(d, Animal))
print(isinstance(d, (int, Animal)))
print(isinstance(True, int))  # bool subclasses int
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-composition-vs-inheritance-q2",
      "type": "mcq",
      "prompt": "Given `class Dog(Animal)` and `d = Dog()`, what do `type(d) == Animal` and `isinstance(d, Animal)` return?",
      "options": [
        { "id": "a", "text": "True and True" },
        { "id": "b", "text": "False and True" },
        { "id": "c", "text": "True and False" },
        { "id": "d", "text": "False and False" }
      ],
      "correct": "b",
      "explanation": "type() compares the exact class (Dog is not Animal); isinstance() walks the inheritance chain."
    },
    {
      "id": "exceptions-oop-composition-vs-inheritance-q3",
      "type": "mcq",
      "prompt": "What does `isinstance(True, int)` return, and why?",
      "options": [
        { "id": "a", "text": "False, because True is a bool" },
        { "id": "b", "text": "True, because bool is a subclass of int" },
        { "id": "c", "text": "It raises TypeError" },
        { "id": "d", "text": "True, because isinstance ignores subclasses" }
      ],
      "correct": "b",
      "explanation": "bool inherits from int, so isinstance accepts it; type(True) == int would be False."
    }
  ]
}
```

## Overriding vs overloading

**Overriding**: a subclass redefines a parent's method with the same name and signature; Python supports it directly and the subclass version wins. **Overloading**: several methods with the same name but different parameter lists. Python does not support it: defining a name twice just rebinds it to the last definition.

```python
class Math:
    def add(self, a, b):
        return a + b

    def add(self, a, b, c):  # replaces the first add
        return a + b + c

try:
    Math().add(1, 2)
except TypeError as e:
    print(e)
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-composition-vs-inheritance-q4",
      "type": "mcq",
      "prompt": "What happens if a Python class defines `add(self, a, b)` and later `add(self, a, b, c)`?",
      "options": [
        { "id": "a", "text": "Python picks the right one by argument count" },
        { "id": "b", "text": "The second definition replaces the first; only the 3-argument version exists" },
        { "id": "c", "text": "SyntaxError at class creation" },
        { "id": "d", "text": "Both exist and are tried in order" }
      ],
      "correct": "b",
      "explanation": "A class body is ordinary assignment; the second def rebinds the name, so there is no overloading by signature."
    }
  ]
}
```

## Simulating overloading

Three idioms cover most needs. Default arguments handle optional parameters; `*args` handles a variable count; `functools.singledispatch` dispatches on the type of the first argument, the closest thing to real overloading.

```python
from functools import singledispatch

def add(a, b=0, c=0):
    return a + b + c

def total(*nums):
    return sum(nums)

@singledispatch
def describe(x):
    return f"object: {x}"

@describe.register
def _(x: int):
    return f"int: {x}"

@describe.register
def _(x: list):
    return f"list of {len(x)}"

print(add(1, 2), total(1, 2, 3, 4))
print(describe(5), describe([1, 2]), describe("s"))
```

For methods inside a class use `functools.singledispatchmethod`.

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-composition-vs-inheritance-q5",
      "type": "mcq",
      "prompt": "Which standard-library tool dispatches a function to different implementations based on the type of its first argument?",
      "options": [
        { "id": "a", "text": "functools.partial" },
        { "id": "b", "text": "functools.singledispatch" },
        { "id": "c", "text": "functools.lru_cache" },
        { "id": "d", "text": "typing.overload at runtime" }
      ],
      "correct": "b",
      "explanation": "singledispatch registers per-type implementations; typing.overload is only a hint for type checkers and has no runtime effect."
    }
  ]
}
```
$md$, 12, $json$[{"id":"exceptions-oop-composition-vs-inheritance-q1","type":"mcq","correct":"a"},{"id":"exceptions-oop-composition-vs-inheritance-q2","type":"mcq","correct":"b"},{"id":"exceptions-oop-composition-vs-inheritance-q3","type":"mcq","correct":"b"},{"id":"exceptions-oop-composition-vs-inheritance-q4","type":"mcq","correct":"b"},{"id":"exceptions-oop-composition-vs-inheritance-q5","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('0f12c51a-0720-5715-b0aa-0222af498111', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'Polymorphism', 'notes', 4, $md$Polymorphism means "the same interface, different behavior" — code written against a shared method name works correctly no matter which concrete type actually gets passed in, as long as that type implements the method.

## Same call, different behavior per type

```python
class Shape:
    def area(self):
        raise NotImplementedError("Subclasses must implement this method")

class Rectangle(Shape):
    def __init__(self, width, height):
        self.width = width
        self.height = height

    def area(self):
        return self.width * self.height

class Circle(Shape):
    def __init__(self, radius):
        self.radius = radius

    def area(self):
        return 3.14159 * self.radius * self.radius

def print_area(shape):
    print(f"The area is {shape.area()}")

rectangle = Rectangle(5, 10)
circle = Circle(7)

print_area(rectangle)  # The area is 50
print_area(circle)     # The area is 153.93899999999996
```

`print_area()` has no `if isinstance(shape, Rectangle)` branch anywhere. It calls `shape.area()` and trusts that whatever object it received knows how to answer that call correctly. Adding `Triangle(Shape)` tomorrow requires zero changes to `print_area()`.

## Duck typing: Python doesn't even require the shared base class

Because Python resolves `shape.area()` at call time by looking up `area` on the object's actual type — not by checking a declared type upfront — inheritance from `Shape` isn't strictly required for `print_area()` to work:

```python
class Square:  # doesn't inherit from Shape at all
    def __init__(self, side):
        self.side = side

    def area(self):
        return self.side ** 2

print_area(Square(4))  # The area is 16 — works, no shared base class
```

"If it walks like a duck and quacks like a duck, it's a duck": `print_area()` doesn't care what `Square` *is*, only that it *has* an `area()` method. This is polymorphism without a formal interface — a hallmark of how dynamically typed languages differ from statically typed ones, and a near-guaranteed interview follow-up once you mention polymorphism.

## Why it matters

Without polymorphism, adding a new shape means finding every function that branches on shape type and adding a new branch to each one — a maintenance burden that grows with every new type. With it, new types are additive: write the class, implement the shared method, done.

```knowledge-check
{
  "questions": [
    {
      "id": "oop-collections-polymorphism-q1",
      "type": "mcq",
      "prompt": "What does `print_area(shape)` need to know about `shape` in order to work correctly?",
      "options": [
        { "id": "a", "text": "Its exact class name, checked via isinstance" },
        { "id": "b", "text": "Only that it has an area() method that returns a number — nothing about its concrete type" },
        { "id": "c", "text": "That it inherits from a specific base class named Shape" },
        { "id": "d", "text": "Its memory address" }
      ],
      "correct": "b",
      "explanation": "Polymorphic code calls the shared method and trusts the object to implement it correctly — it doesn't need to know or check the object's concrete type."
    },
    {
      "id": "oop-collections-polymorphism-q2",
      "type": "mcq",
      "prompt": "Why does `print_area(Square(4))` work even though `Square` doesn't inherit from `Shape`?",
      "options": [
        { "id": "a", "text": "It doesn't — this would raise an AttributeError" },
        { "id": "b", "text": "Python's duck typing: print_area only needs shape.area() to exist and be callable, regardless of the object's class hierarchy" },
        { "id": "c", "text": "Square is automatically registered as a subclass of Shape" },
        { "id": "d", "text": "print_area() silently converts Square into a Rectangle first" }
      ],
      "correct": "b",
      "explanation": "Python looks up area on the object's actual type at call time — there's no compile-time interface check, so any object with a matching method works, shared base class or not."
    }
  ]
}
```
$md$, 12, $json$[{"id":"oop-collections-polymorphism-q1","type":"mcq","correct":"b"},{"id":"oop-collections-polymorphism-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('3b4b225b-88a2-5fd7-9d54-ff6d8e9e7c79', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', '`@property`: Getters, Setters & Validation', 'notes', 5, $md$Python has no `get_x()`/`set_x()` convention because `@property` lets a plain attribute grow logic later without changing how callers use it. Callers write `person.age`; the class decides what happens behind it.

## Getter: a method that reads like an attribute

Decorating a method with `@property` makes `obj.name` call it with no parentheses. Store the real value in a "protected" attribute (`_age`) and expose the property under the public name. A property with no setter is read-only, which is the idiomatic way to expose computed or immutable values.

```python
class Circle:
    def __init__(self, r):
        self.r = r

    @property
    def area(self):
        return 3.14159 * self.r ** 2

c = Circle(2)
print(c.area)
try:
    c.area = 5
except AttributeError as e:
    print("read-only:", type(e).__name__)
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-property-q1",
      "type": "mcq",
      "prompt": "What happens when you assign to a property defined with only a getter?",
      "options": [
        { "id": "a", "text": "The value is stored silently on the instance" },
        { "id": "b", "text": "AttributeError is raised, making it read-only" },
        { "id": "c", "text": "The getter is called with the new value" },
        { "id": "d", "text": "The property is converted into a normal attribute" }
      ],
      "correct": "b",
      "explanation": "A property is a data descriptor; without a setter, assignment raises AttributeError."
    }
  ]
}
```

## Setter: validate on assignment

Add a setter with `@<name>.setter`. It runs on every `obj.attr = value`, including inside `__init__` if you assign through the property (not the underscore field), so the invariant holds from construction onward.

```python
class Person:
    def __init__(self, age):
        self.age = age  # goes through the setter, so validation applies

    @property
    def age(self):
        return self._age

    @age.setter
    def age(self, val):
        if val < 0:
            raise ValueError("Age must be >= 0")
        self._age = val

p = Person(30)
p.age = 31
print(p.age)
try:
    Person(-1)
except ValueError as e:
    print(e)
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-property-q2",
      "type": "mcq",
      "prompt": "Why does `__init__` assign `self.age = age` rather than `self._age = age`?",
      "options": [
        { "id": "a", "text": "So the setter's validation also runs when the object is constructed" },
        { "id": "b", "text": "Because underscore attributes cannot be set in __init__" },
        { "id": "c", "text": "It is faster" },
        { "id": "d", "text": "Because the getter requires it" }
      ],
      "correct": "a",
      "explanation": "Going through the property applies the same validation to the initial value; writing _age directly would bypass it."
    }
  ]
}
```

## Why properties beat get/set methods

You can start with a plain public attribute and later convert it into a property (adding validation, caching or computation) without breaking any caller, because the access syntax is identical. That is why Python style says: no getters and setters until you need logic. It also gives encapsulation without a `private` keyword, since writes funnel through code you control. Under the hood `property` is a descriptor implementing `__get__`/`__set__`, and an optional `@x.deleter` handles `del obj.x`.

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-property-q3",
      "type": "mcq",
      "prompt": "What is the main advantage of starting with a plain attribute and switching to @property later?",
      "options": [
        { "id": "a", "text": "Callers' code (`obj.x`) stays unchanged while the class gains validation or computation" },
        { "id": "b", "text": "Properties are stored in a faster slot" },
        { "id": "c", "text": "It makes the attribute truly private" },
        { "id": "d", "text": "It avoids needing __init__" }
      ],
      "correct": "a",
      "explanation": "Property access syntax matches attribute access, so adding logic is backward compatible, unlike Java-style getX()/setX()."
    }
  ]
}
```
$md$, 10, $json$[{"id":"exceptions-oop-property-q1","type":"mcq","correct":"b"},{"id":"exceptions-oop-property-q2","type":"mcq","correct":"a"},{"id":"exceptions-oop-property-q3","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('6bee287b-e3df-58d1-b78c-e20c80ccbc29', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'Mixins', 'notes', 6, $md$A mixin is a small class that packages one reusable behavior and is added to other classes through multiple inheritance. It is not meant to be instantiated on its own and does not describe what something *is*, only something extra it can *do*.

## What a mixin looks like

Name it with a `Mixin` suffix, give it methods only, and list it among the bases of the classes that need it.

```python
class LogMixin:
    def log(self, msg):
        print(f"[{self.__class__.__name__}] {msg}")

class SerializeMixin:
    def to_dict(self):
        return dict(vars(self))

class Base:
    def __init__(self, name):
        self.name = name

class User(LogMixin, SerializeMixin, Base):
    pass

u = User("ann")
u.log("hello")
print(u.to_dict())
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-mixins-q1",
      "type": "mcq",
      "prompt": "What is a mixin?",
      "options": [
        { "id": "a", "text": "A class that adds reusable methods to other classes via multiple inheritance and is not used on its own" },
        { "id": "b", "text": "A function that merges two dictionaries" },
        { "id": "c", "text": "A class that must define __init__ to share state" },
        { "id": "d", "text": "A special keyword for abstract classes" }
      ],
      "correct": "a",
      "explanation": "Mixins are small single-purpose classes composed into others through inheritance to share behavior."
    }
  ]
}
```

## Rules and ordering

Place mixins before the main base class so their methods take priority in the lookup order, and Python resolves left to right. A mixin that wants to extend a method should call `super()` so the chain continues.

```python
class Base:
    def hello(self):
        return "base"

class ShoutMixin:
    def hello(self):
        return super().hello().upper()

class Good(ShoutMixin, Base):
    pass

class Bad(Base, ShoutMixin):
    pass

print(Good().hello())  # mixin first: wraps Base
print(Bad().hello())   # Base wins, mixin never runs
print([c.__name__ for c in Good.__mro__])
```

Other conventions: avoid `__init__` and shared state in mixins (they should rely only on the host class's attributes), and keep each mixin to one concern.

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-mixins-q2",
      "type": "mcq",
      "prompt": "Why list mixins before the main base class, as in `class User(LogMixin, Base)`?",
      "options": [
        { "id": "a", "text": "Lookup goes left to right, so mixin methods override the base's and can wrap them with super()" },
        { "id": "b", "text": "Python requires abstract classes to come last" },
        { "id": "c", "text": "It makes the mixin instantiable" },
        { "id": "d", "text": "The order has no effect" }
      ],
      "correct": "a",
      "explanation": "The MRO follows base order, so earlier classes take precedence; putting the base first would shadow the mixin."
    },
    {
      "id": "exceptions-oop-mixins-q3",
      "type": "mcq",
      "prompt": "Which is a good guideline for writing a mixin?",
      "options": [
        { "id": "a", "text": "Give it its own __init__ with state for every host class" },
        { "id": "b", "text": "Keep it stateless, single-purpose, and rely on the host class's attributes" },
        { "id": "c", "text": "Make it inherit from several unrelated mixins" },
        { "id": "d", "text": "Use it to share constructor logic" }
      ],
      "correct": "b",
      "explanation": "Mixins that manage state or constructors make multiple-inheritance chains fragile; keep them behavior-only."
    }
  ]
}
```

## When to use a mixin

Good fits: logging, caching, serialization, comparison helpers, behavior reused across unrelated classes while keeping hierarchies flat. Poor fits: sharing constructor logic, holding state, or anything better expressed as composition. If the behavior needs real collaborators, hold an object instead.

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-mixins-q4",
      "type": "mcq",
      "prompt": "Which task suits a mixin best?",
      "options": [
        { "id": "a", "text": "Adding a to_dict() serialization method to many unrelated classes" },
        { "id": "b", "text": "Sharing complex constructor setup between classes" },
        { "id": "c", "text": "Managing a shared database connection pool" },
        { "id": "d", "text": "Replacing every has-a relationship" }
      ],
      "correct": "a",
      "explanation": "Stateless cross-cutting behavior like serialization or logging is the classic mixin use case."
    }
  ]
}
```
$md$, 10, $json$[{"id":"exceptions-oop-mixins-q1","type":"mcq","correct":"a"},{"id":"exceptions-oop-mixins-q2","type":"mcq","correct":"a"},{"id":"exceptions-oop-mixins-q3","type":"mcq","correct":"b"},{"id":"exceptions-oop-mixins-q4","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('027353fc-0de4-52c8-a442-b0fc1832463c', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', '`@staticmethod` and `@classmethod`', 'notes', 7, $md$A regular method automatically receives the instance as its first argument (`self`). `@staticmethod` and `@classmethod` change what — if anything — gets passed in automatically, and each exists for a different reason.

## `@classmethod`: receives the class, not the instance

```python
class BankAccount:
    interest_rate = 0.03  # class-level default, shared unless overridden per-instance

    def __init__(self, account_type, balance):
        self.account_type = account_type
        self.balance = balance

    @staticmethod
    def is_valid_transaction(amount):
        """No self, no cls — behaves like a plain function namespaced under the class."""
        return amount > 0

    @classmethod
    def create_savings_account(cls, initial_deposit):
        """Factory method: cls is the class itself (BankAccount, or a subclass)."""
        if not cls.is_valid_transaction(initial_deposit):
            raise ValueError("Initial deposit must be positive.")
        return cls("Savings", initial_deposit)  # cls(...) — works for subclasses too

    @classmethod
    def create_business_account(cls, initial_deposit):
        if not cls.is_valid_transaction(initial_deposit):
            raise ValueError("Initial deposit must be positive.")
        account = cls("Business", initial_deposit)
        account.interest_rate = 0.05  # business accounts get a higher rate
        return account

savings = BankAccount.create_savings_account(1000)
business = BankAccount.create_business_account(5000)

print(f"Savings: ${savings.balance}, rate {savings.interest_rate}")   # $1000, 0.03
print(f"Business: ${business.balance}, rate {business.interest_rate}") # $5000, 0.05
```

`create_savings_account` and `create_business_account` are **factory methods** — alternate, named constructors. This is the single most common real-world use of `@classmethod`: `BankAccount.create_savings_account(1000)` reads far more clearly at the call site than `BankAccount("Savings", 1000)`, where the string `"Savings"` gives no hint what it means without reading the constructor.

## `@staticmethod`: no automatic argument at all

`is_valid_transaction` doesn't need `self` (it doesn't touch instance state) or `cls` (it doesn't touch class state) — it's pure logic that happens to belong conceptually to `BankAccount`. Marking it `@staticmethod` means it can be called on the class directly (`BankAccount.is_valid_transaction(-50)`) or on an instance (`account.is_valid_transaction(100)`) with identical behavior, since nothing is auto-injected either way.

## Why `cls` (not the class name) inside a classmethod

`create_savings_account` calls `cls(...)`, not `BankAccount(...)`, specifically so that if a subclass `PremiumAccount(BankAccount)` calls `PremiumAccount.create_savings_account(1000)`, `cls` is `PremiumAccount` — the factory correctly returns a `PremiumAccount` instance, not a plain `BankAccount`. Hardcoding the class name would silently break for every subclass.

```knowledge-check
{
  "questions": [
    {
      "id": "iterators-testing-staticmethod-classmethod-q1",
      "type": "mcq",
      "prompt": "What is automatically passed as the first argument to a method decorated with `@staticmethod`?",
      "options": [
        { "id": "a", "text": "self, the instance" },
        { "id": "b", "text": "cls, the class" },
        { "id": "c", "text": "Nothing — no argument is auto-injected" },
        { "id": "d", "text": "Both self and cls" }
      ],
      "correct": "c",
      "explanation": "@staticmethod strips the automatic first-argument injection entirely — it behaves like a plain function that happens to live in the class's namespace."
    },
    {
      "id": "iterators-testing-staticmethod-classmethod-q2",
      "type": "mcq",
      "prompt": "Why does `create_savings_account` call `cls(...)` instead of `BankAccount(...)`?",
      "options": [
        { "id": "a", "text": "cls(...) is just a stylistic preference with no functional difference" },
        { "id": "b", "text": "So that if a subclass inherits this classmethod, calling it on the subclass returns an instance of the subclass, not BankAccount" },
        { "id": "c", "text": "BankAccount(...) would raise a NameError inside the class body" },
        { "id": "d", "text": "cls(...) is required syntax for any method that returns an instance" }
      ],
      "correct": "b",
      "explanation": "cls is bound to whichever class the method was actually called on. Using cls(...) instead of hardcoding the class name keeps factory methods correct for subclasses."
    }
  ]
}
```
$md$, 12, $json$[{"id":"iterators-testing-staticmethod-classmethod-q1","type":"mcq","correct":"c"},{"id":"iterators-testing-staticmethod-classmethod-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Exceptions & Testing
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('b37c1248-560c-58a0-9553-a6f97e67bdc1', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Exceptions & Testing', 4, 'Fundamentals')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('bc8e48a1-61ea-539f-9b40-c9f844ab6038', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', 'Exception Handling & How It Works Internally', 'notes', 0, $md$Exceptions are Python's normal error-propagation mechanism, so interviewers probe two layers: how you use `try`/`except` correctly, and what the interpreter does when something is raised. This lesson covers both.

## try / except / else / finally

Each clause has one job. `except` handles a failure, `else` runs only if the `try` body raised nothing, and `finally` runs no matter what (including on `return` or an unhandled exception). Keep the `try` body tiny so you only catch what you meant to catch, and put the success-path follow-up in `else`.

```python
def parse(text):
    try:
        value = int(text)
    except ValueError:
        print("not a number")
        return None
    else:
        print("parsed ok")
        return value
    finally:
        print("cleanup always runs")

print(parse("42"))
print(parse("abc"))
```

Catch specific exception types, never a bare `except:` (it also swallows `KeyboardInterrupt` and `SystemExit`). Catching `Exception` is the broadest reasonable net.

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-exceptions-q1",
      "type": "mcq",
      "prompt": "When does the `else` block of a try statement run?",
      "options": [
        { "id": "a", "text": "Only when the try body completed without raising an exception" },
        { "id": "b", "text": "Whenever an exception is raised" },
        { "id": "c", "text": "Always, after finally" },
        { "id": "d", "text": "Only when the exception is not caught" }
      ],
      "correct": "a",
      "explanation": "else is the success path: it runs only if try finished without an exception, and exceptions raised inside else are not caught by the sibling except clauses."
    },
    {
      "id": "exceptions-oop-exceptions-q2",
      "type": "mcq",
      "prompt": "Why is a bare `except:` considered bad practice?",
      "options": [
        { "id": "a", "text": "It is a syntax error in Python 3" },
        { "id": "b", "text": "It also catches KeyboardInterrupt and SystemExit and hides real bugs" },
        { "id": "c", "text": "It disables the finally block" },
        { "id": "d", "text": "It is slower than except Exception" }
      ],
      "correct": "b",
      "explanation": "A bare except catches BaseException subclasses too, so Ctrl+C and sys.exit() get swallowed and programming errors are silently hidden."
    }
  ]
}
```

## Raising and chaining with raise ... from

Use `raise` to signal failure and a bare `raise` inside `except` to re-raise the current exception unchanged. When you translate a low-level error into a domain error, use `raise NewError(...) from err` so the original is kept as `__cause__` and the traceback shows both. `from None` suppresses the chained context when it is just noise.

```python
class ConfigError(Exception):
    pass

def load(value):
    try:
        return int(value)
    except ValueError as err:
        raise ConfigError(f"bad port: {value!r}") from err

try:
    load("http")
except ConfigError as e:
    print(e)
    print(type(e.__cause__).__name__)
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-exceptions-q3",
      "type": "mcq",
      "prompt": "What does `raise ConfigError(...) from err` accomplish?",
      "options": [
        { "id": "a", "text": "Stores err as __cause__ so the traceback shows the original failure that led to the new one" },
        { "id": "b", "text": "Catches err and discards it" },
        { "id": "c", "text": "Makes ConfigError a subclass of type(err)" },
        { "id": "d", "text": "Re-raises err after ConfigError is handled" }
      ],
      "correct": "a",
      "explanation": "Explicit chaining sets __cause__, preserving the root cause when you wrap a low-level error in a domain-specific one."
    }
  ]
}
```

## Stack unwinding and exception tables

When an exception is raised the runtime does not just jump to a handler. It performs **stack unwinding**: look for a matching handler in the current function; if none, run its cleanup code (`finally` blocks, destructors), pop that frame, and repeat in the caller, until a handler is found or the program terminates.

To make the search possible the compiler emits **exception tables**: metadata mapping each protected code region (a `try` body) to its handler location, the exception types it catches, and any cleanup code. This general design is the table-based approach used by C++; the alternative, code-based (setjmp/longjmp style), embeds handler setup into the running code, so raising is cheaper but every call pays overhead.

```text
raise in f()  ->  look in f's table
   no match   ->  run cleanup, pop f's frame
              ->  look in caller's table  ->  ... until handler or exit
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-exceptions-q4",
      "type": "mcq",
      "prompt": "What happens when a raised exception finds no handler in the current function?",
      "options": [
        { "id": "a", "text": "The program terminates immediately" },
        { "id": "b", "text": "Cleanup code runs, the frame is popped, and the search repeats in the caller" },
        { "id": "c", "text": "The exception is silently ignored" },
        { "id": "d", "text": "The interpreter restarts the function" }
      ],
      "correct": "b",
      "explanation": "That repeated frame-by-frame search with cleanup is stack unwinding; the program only terminates if no frame handles the exception."
    }
  ]
}
```

## How CPython implements it: block stack vs zero-cost tables

Before Python 3.11, each frame kept a **block stack**: `SETUP_FINALLY`/`SETUP_WITH` bytecodes pushed an entry when entering a `try`, so even a `try` that never raised executed extra instructions. Errors propagated by C functions returning `NULL` while the exception sat in thread-local state (`PyErr_Occurred`).

Since 3.11 CPython uses **zero-cost exception tables**: the compiler records, per code object, which bytecode offset ranges map to which handler offsets. Entering a `try` emits no instructions. Only when an exception occurs does the interpreter look the offset up in the table.

You can see the table yourself:

```python
import dis

def f():
    try:
        return 1 / 0
    except ZeroDivisionError:
        return 0

dis.dis(f)  # the trailing "ExceptionTable:" section is the handler map (3.11+)
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-exceptions-q5",
      "type": "mcq",
      "prompt": "What changed in CPython 3.11 regarding try blocks?",
      "options": [
        { "id": "a", "text": "A try block now compiles to no setup instructions; handlers are found via an exception table only when an exception is raised" },
        { "id": "b", "text": "try blocks were removed in favor of match statements" },
        { "id": "c", "text": "Exceptions now use C++ frame-pointer unwinding" },
        { "id": "d", "text": "The block stack was made larger" }
      ],
      "correct": "a",
      "explanation": "Pre-3.11 used a per-frame block stack pushed by SETUP_FINALLY; 3.11 replaced it with zero-cost exception tables consulted lazily at raise time."
    }
  ]
}
```

## Why raising is costly but try is free

On the happy path a `try` costs nothing in 3.11+ (and little before), so wrapping code in `try` is not a performance concern. Raising, however, is real work: create the exception object, build a traceback entry per frame, look up tables, and unwind. That makes EAFP (`try: d[k] except KeyError`) great when failure is rare, but a poor choice when a key is missing most of the time, where `if k in d` or `d.get(k)` wins.

```python
import timeit

d = {}

def eafp():
    try:
        d["k"]
    except KeyError:
        pass

def lbyl():
    if "k" in d:
        d["k"]

print("raising is slower:", timeit.timeit(eafp, number=200_000) > timeit.timeit(lbyl, number=200_000))
```

```knowledge-check
{
  "questions": [
    {
      "id": "exceptions-oop-exceptions-q6",
      "type": "mcq",
      "prompt": "When is `if key in d` a better choice than `try: d[key] except KeyError`?",
      "options": [
        { "id": "a", "text": "When the key is usually missing, because each raise costs far more than a membership check" },
        { "id": "b", "text": "When the key is usually present, because try blocks are expensive" },
        { "id": "c", "text": "Never; EAFP is always faster" },
        { "id": "d", "text": "Only in Python versions before 3.11, where raising was free" }
      ],
      "correct": "a",
      "explanation": "Entering try is free, but raising and unwinding is expensive, so frequent failures favor an explicit check."
    },
    {
      "id": "exceptions-oop-exceptions-q7",
      "type": "mcq",
      "prompt": "Which statement about exception cost in CPython 3.11+ is correct?",
      "options": [
        { "id": "a", "text": "Cost is paid on every try entry, not on raise" },
        { "id": "b", "text": "Cost is near zero on the no-exception path and paid when an exception is raised" },
        { "id": "c", "text": "Both raising and entering try are free" },
        { "id": "d", "text": "Raising is cheap but entering try is expensive" }
      ],
      "correct": "b",
      "explanation": "Zero-cost tables move all the work (object creation, traceback, table lookup, unwinding) to the raise path."
    }
  ]
}
```
$md$, 14, $json$[{"id":"exceptions-oop-exceptions-q1","type":"mcq","correct":"a"},{"id":"exceptions-oop-exceptions-q2","type":"mcq","correct":"b"},{"id":"exceptions-oop-exceptions-q3","type":"mcq","correct":"a"},{"id":"exceptions-oop-exceptions-q4","type":"mcq","correct":"b"},{"id":"exceptions-oop-exceptions-q5","type":"mcq","correct":"a"},{"id":"exceptions-oop-exceptions-q6","type":"mcq","correct":"a"},{"id":"exceptions-oop-exceptions-q7","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('c7803662-3753-5c1c-80c3-f9d66f860c47', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', 'Unit Testing with unittest', 'notes', 1, $md$`unittest` ships with Python and is the model many other frameworks follow. In an interview you are expected to write a small test class from memory, explain the setup and teardown hooks, and describe what makes a test good.

## Structure of a test case

Subclass `unittest.TestCase`. Every method whose name starts with `test_` is a test. `setUp` runs before each test and `tearDown` after each one; `setUpClass` and `tearDownClass` (class methods) run once per class, which suits expensive shared resources.

```python
import unittest

def add(a, b):
    return a + b

class TestAdd(unittest.TestCase):
    def setUp(self):
        self.a = 10
        self.b = 5

    def test_add_positive(self):
        self.assertEqual(add(self.a, self.b), 15)

    def test_add_negative(self):
        self.assertEqual(add(-1, -1), -2)

    def test_add_zero(self):
        self.assertEqual(add(0, 5), 5)

suite = unittest.defaultTestLoader.loadTestsFromTestCase(TestAdd)
result = unittest.TextTestRunner(verbosity=0).run(suite)
print(result.testsRun, result.wasSuccessful())  # 3 True
```

In a real file you end with `if __name__ == "__main__": unittest.main()`. Run tests from the shell with `python -m unittest test_mymodule.py` for one file or `python -m unittest discover` to find all `test_*.py` files; `pytest` can run the same classes.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-unittest-basics-q1",
      "type": "mcq",
      "prompt": "Which hook runs once before all tests in a class rather than before each test?",
      "options": [
        { "id": "a", "text": "`setUp`" },
        { "id": "b", "text": "`setUpClass`" },
        { "id": "c", "text": "`tearDown`" },
        { "id": "d", "text": "`__init__`" }
      ],
      "correct": "b",
      "explanation": "`setUpClass` (a classmethod) runs once per class; `setUp` runs before every test method."
    },
    {
      "id": "performance-testing-unittest-basics-q2",
      "type": "mcq",
      "prompt": "A method in a TestCase is named `check_total`. What happens when the suite runs?",
      "options": [
        { "id": "a", "text": "It runs as a test" },
        { "id": "b", "text": "It is skipped because the name does not start with `test`" },
        { "id": "c", "text": "It raises an error" },
        { "id": "d", "text": "It runs only in `setUp`" }
      ],
      "correct": "b",
      "explanation": "The loader only collects methods whose names start with `test`."
    }
  ]
}
```

## Assertions and testing exceptions

Use the specific assertion that matches intent; failure messages then show both values. The common ones are `assertEqual`, `assertNotEqual`, `assertTrue`, `assertFalse`, `assertIsNone`, `assertIn` and `assertRaises`. For exceptions, prefer the context-manager form: it lets you run a block and inspect the exception afterwards.

```python
import unittest

def divide(a, b):
    return a / b

class TestDivide(unittest.TestCase):
    def test_basic(self):
        self.assertEqual(divide(10, 4), 2.5)
        self.assertIn(2, [1, 2, 3])
        self.assertIsNone(None)

    def test_divide_by_zero(self):
        with self.assertRaises(ZeroDivisionError) as ctx:
            divide(10, 0)
        self.assertIn("division", str(ctx.exception))

result = unittest.TextTestRunner(verbosity=0).run(
    unittest.defaultTestLoader.loadTestsFromTestCase(TestDivide)
)
print(result.wasSuccessful())  # True
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-unittest-basics-q3",
      "type": "mcq",
      "prompt": "How do you assert that `divide(10, 0)` raises `ZeroDivisionError`?",
      "options": [
        { "id": "a", "text": "`self.assertEqual(divide(10, 0), ZeroDivisionError)`" },
        { "id": "b", "text": "`with self.assertRaises(ZeroDivisionError): divide(10, 0)`" },
        { "id": "c", "text": "`self.assertIsNone(divide(10, 0))`" },
        { "id": "d", "text": "A bare `try` without any assertion" }
      ],
      "correct": "b",
      "explanation": "`assertRaises` as a context manager passes only if the block raises that exception, and it exposes the exception as `ctx.exception`."
    }
  ]
}
```

## Arrange, Act, Assert and good test habits

Structure each test in three steps: **Arrange** the inputs and objects, **Act** by calling the code under test, **Assert** on the outcome. Keep tests short and readable that way.

Habits interviewers listen for:

- Name files `test_*.py` and methods `test_<behavior>`.
- Aim for one logical assertion per test, so a failure points at one thing.
- Keep tests independent: no shared mutable state, no required order.
- Mock external systems (database, network) so tests are fast and deterministic.

```python
import unittest

class TestCart(unittest.TestCase):
    def test_total_sums_prices(self):
        # Arrange
        prices = [3, 4, 5]
        # Act
        total = sum(prices)
        # Assert
        self.assertEqual(total, 12)

result = unittest.TextTestRunner(verbosity=0).run(
    unittest.defaultTestLoader.loadTestsFromTestCase(TestCart)
)
print(result.wasSuccessful())  # True
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-unittest-basics-q4",
      "type": "mcq",
      "prompt": "What does the AAA pattern stand for?",
      "options": [
        { "id": "a", "text": "Assert, Answer, Approve" },
        { "id": "b", "text": "Arrange, Act, Assert" },
        { "id": "c", "text": "Async, Await, Assert" },
        { "id": "d", "text": "Authorize, Authenticate, Audit" }
      ],
      "correct": "b",
      "explanation": "Set up the data, run the code under test, then check the result."
    },
    {
      "id": "performance-testing-unittest-basics-q5",
      "type": "mcq",
      "prompt": "Why should unit tests be independent of each other?",
      "options": [
        { "id": "a", "text": "So they can run in any order, alone or in parallel, and a failure points at one cause" },
        { "id": "b", "text": "Because unittest forbids shared helper methods" },
        { "id": "c", "text": "To make them run slower and safer" },
        { "id": "d", "text": "Because each test needs its own file" }
      ],
      "correct": "a",
      "explanation": "Order-dependent tests are flaky and hard to debug; independence keeps them reliable."
    }
  ]
}
```
$md$, 11, $json$[{"id":"performance-testing-unittest-basics-q1","type":"mcq","correct":"b"},{"id":"performance-testing-unittest-basics-q2","type":"mcq","correct":"b"},{"id":"performance-testing-unittest-basics-q3","type":"mcq","correct":"b"},{"id":"performance-testing-unittest-basics-q4","type":"mcq","correct":"b"},{"id":"performance-testing-unittest-basics-q5","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('5fa2cd55-15cf-592a-a300-aaa03758e4eb', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', 'Mocking with unittest.mock', 'notes', 2, $md$Mocking replaces a real dependency (HTTP call, database, file, clock) with a controllable fake so a test exercises only the unit in question and has no side effects. The standard tool is `unittest.mock`.

## Mock and MagicMock

A `Mock` accepts any attribute access or call and records how it was used, so you can assert on it afterwards. `MagicMock` is a `Mock` that also supports magic methods such as `__len__`, `__iter__` and `__str__`; prefer it when the code under test uses them.

```python
from unittest.mock import Mock, MagicMock

m = Mock()
m.method(1, 2)
m.method.assert_called_once_with(1, 2)
print(m.method.call_count)  # 1

mm = MagicMock()
mm.__len__.return_value = 3
print(len(mm))  # 3
```

Common assertions: `assert_called_once_with(...)`, `assert_called_with(...)` (last call), `assert_not_called()`, plus the `call_count` and `call_args` attributes.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-mocking-q1",
      "type": "mcq",
      "prompt": "When is `MagicMock` preferable to `Mock`?",
      "options": [
        { "id": "a", "text": "When the code under test uses magic methods like `len()` or iteration on the object" },
        { "id": "b", "text": "When you want the mock to raise on any attribute access" },
        { "id": "c", "text": "When you need real network calls" },
        { "id": "d", "text": "Never; they are identical" }
      ],
      "correct": "a",
      "explanation": "MagicMock pre-configures dunder methods; plain Mock does not support them."
    }
  ]
}
```

## patch: replace where it is used

`patch` temporarily swaps a name for a mock and restores it when the test ends. Use it as a decorator (the mock is passed in as an argument) or as a context manager. The key rule: **patch the name where it is looked up, not where it is defined.** If `service.py` does `import requests` and calls `requests.get`, patch `service.requests.get`. If it does `from os.path import exists`, the name `exists` now lives in your module, so patch `service.exists`.

```python
import os
from unittest.mock import patch

def config_exists(path):
    return os.path.exists(path)

# Patch the name as this module looks it up: __main__.os.path.exists
with patch("__main__.os.path.exists") as mock_exists:
    mock_exists.return_value = True
    print(config_exists("/no/such/file"))  # True, the fake answered
    mock_exists.assert_called_once_with("/no/such/file")

print(config_exists("/no/such/file"))  # False, patch is undone
```

In a normal project the pattern is simply `@patch("mymodule.requests.get")` on a test method, or `with patch("mymodule.os.path.exists") as mock_exists:`.

```text
@patch("mymodule.requests.get")
def test_api_call(self, mock_get):
    mock_get.return_value.status_code = 200
    self.assertEqual(mymodule.fetch_data(), 200)
    mock_get.assert_called_once()
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-mocking-q2",
      "type": "mcq",
      "prompt": "`mymodule.py` has `import requests` and calls `requests.get(...)`. What should the test patch?",
      "options": [
        { "id": "a", "text": "`mymodule.requests.get`, the name as the module under test looks it up" },
        { "id": "b", "text": "Only the `requests` package source file" },
        { "id": "c", "text": "`unittest.requests.get`" },
        { "id": "d", "text": "Nothing; patch is not needed" }
      ],
      "correct": "a",
      "explanation": "Patch where the name is used. For `from x import y`, the name `y` lives in your module, so patch `yourmodule.y`."
    }
  ]
}
```

## return_value vs side_effect

`return_value` sets what a call returns every time. `side_effect` is more flexible: an exception instance makes the call raise, an iterable returns its items one per call, and a function computes the result from the arguments.

```python
from unittest.mock import Mock

m = Mock()
m.return_value = 42
print(m(), m())  # 42 42

m.side_effect = ValueError("fail")
try:
    m()
except ValueError as e:
    print("raised", e)  # raised fail

m.side_effect = [1, 2, 3]
print(m(), m(), m())  # 1 2 3
```

Use `side_effect = [...]` to simulate a retry (fail, fail, succeed) and an exception to test your error handling.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-mocking-q3",
      "type": "mcq",
      "prompt": "You set `mock.side_effect = [10, 20]` and call the mock three times. What happens on the third call?",
      "options": [
        { "id": "a", "text": "It returns 20 again" },
        { "id": "b", "text": "It returns None" },
        { "id": "c", "text": "It raises StopIteration because the sequence is exhausted" },
        { "id": "d", "text": "It returns 10 again" }
      ],
      "correct": "c",
      "explanation": "An iterable side_effect yields one value per call and raises StopIteration when it runs out."
    }
  ]
}
```

## patch.object and the overuse caveat

`patch.object(target, "attribute", ...)` patches an attribute on a specific object or class, which avoids string paths and typos.

```python
from unittest.mock import patch

class PaymentService:
    def charge(self):
        return "real charge"

with patch.object(PaymentService, "charge", return_value="success") as mock_charge:
    result = PaymentService().charge()
    print(result)  # success
    mock_charge.assert_called_once()

print(PaymentService().charge())  # real charge, patch is undone after the block
```

Mocking has a cost. A mock verifies that you *called* something, not that the real thing works, and tests tied to exact call patterns break on harmless refactors. Mock at the boundaries you do not own (network, database, clock) and use real objects for your own pure logic.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-mocking-q4",
      "type": "mcq",
      "prompt": "What is the main risk of mocking too much?",
      "options": [
        { "id": "a", "text": "Mocks are slower than real objects" },
        { "id": "b", "text": "Tests pass while real behavior is broken, and they become brittle against refactors" },
        { "id": "c", "text": "Python limits the number of mocks per file" },
        { "id": "d", "text": "Mocks cannot raise exceptions" }
      ],
      "correct": "b",
      "explanation": "Mocks only prove calls were made as expected; over-mocking hides integration bugs and couples tests to implementation."
    },
    {
      "id": "performance-testing-mocking-q5",
      "type": "mcq",
      "prompt": "After a `with patch.object(...)` block ends, what is the state of the patched attribute?",
      "options": [
        { "id": "a", "text": "It stays mocked for the rest of the process" },
        { "id": "b", "text": "It is restored to its original value" },
        { "id": "c", "text": "It is deleted" },
        { "id": "d", "text": "It becomes None" }
      ],
      "correct": "b",
      "explanation": "`patch` undoes itself on exit, whether the block succeeds or raises."
    }
  ]
}
```
$md$, 12, $json$[{"id":"performance-testing-mocking-q1","type":"mcq","correct":"a"},{"id":"performance-testing-mocking-q2","type":"mcq","correct":"a"},{"id":"performance-testing-mocking-q3","type":"mcq","correct":"c"},{"id":"performance-testing-mocking-q4","type":"mcq","correct":"b"},{"id":"performance-testing-mocking-q5","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('a915b846-e56e-50e8-b9e9-11462996d503', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', 'Dependency Injection', 'notes', 3, $md$Dependency Injection (DI) means a class receives the objects it depends on from the outside — usually through its constructor — instead of creating them itself internally. It sounds like a heavyweight framework concept (and in Java/Spring, it often is one), but in Python it's frequently just "pass the dependency as an argument."

## Without DI: the dependency is hardcoded inside

```python
class PayPalService:
    def process_payment(self, amount):
        print(f"Processing payment of ${amount} through PayPal.")

class PaymentProcessor:
    def __init__(self):
        self.payment_service = PayPalService()  # created internally — hardcoded

    def pay(self, amount):
        self.payment_service.process_payment(amount)

processor = PaymentProcessor()
processor.pay(100)
```

`PaymentProcessor` is permanently welded to `PayPalService`. Want to support Stripe? You have to edit `PaymentProcessor.__init__`. Want to unit-test `pay()` without making a real network call? You can't — every `PaymentProcessor` always constructs a real `PayPalService`.

## With DI: the dependency is passed in

```python
class PayPalService:
    def process_payment(self, amount):
        print(f"Processing payment of ${amount} through PayPal.")

class PaymentProcessor:
    def __init__(self, payment_service):
        self.payment_service = payment_service  # supplied by the caller

    def pay(self, amount):
        self.payment_service.process_payment(amount)

payment_service = PayPalService()
processor = PaymentProcessor(payment_service)
processor.pay(100)
```

`PaymentProcessor` no longer knows or cares which payment provider it's using — it just calls `.process_payment()` on whatever it was handed (this is the polymorphism/duck-typing lesson applied in practice). Swapping in `StripeService()` requires zero changes to `PaymentProcessor` itself.

## Why this is the whole point of testability

```python
class FakePaymentService:
    def __init__(self):
        self.calls = []

    def process_payment(self, amount):
        self.calls.append(amount)  # no real network call — just records the call

fake = FakePaymentService()
test_processor = PaymentProcessor(fake)
test_processor.pay(100)

assert fake.calls == [100]  # verify behavior without touching PayPal's real API
```

This is exactly how unit tests avoid hitting real external services: inject a fake/mock object that implements the same interface, and assert on what was called. Without constructor injection, there'd be no way to substitute `PayPalService` for `FakePaymentService` — the real dependency is baked in.

```knowledge-check
{
  "questions": [
    {
      "id": "iterators-testing-dependency-injection-q1",
      "type": "mcq",
      "prompt": "What is the key structural difference between the 'without DI' and 'with DI' versions of PaymentProcessor?",
      "options": [
        { "id": "a", "text": "The with-DI version doesn't have a pay() method" },
        { "id": "b", "text": "The with-DI version receives payment_service as a constructor argument instead of constructing PayPalService internally" },
        { "id": "c", "text": "The with-DI version uses async/await" },
        { "id": "d", "text": "There is no real difference; both behave identically in every context" }
      ],
      "correct": "b",
      "explanation": "Dependency injection moves object creation to the caller. PaymentProcessor stops constructing its own PayPalService and instead accepts any object with a compatible process_payment() method."
    },
    {
      "id": "iterators-testing-dependency-injection-q2",
      "type": "mcq",
      "prompt": "Why does constructor injection make PaymentProcessor easier to unit test?",
      "options": [
        { "id": "a", "text": "It doesn't — testing difficulty is unrelated to how dependencies are constructed" },
        { "id": "b", "text": "A test can pass in a fake/mock payment service instead of the real PayPalService, avoiding real network calls" },
        { "id": "c", "text": "Constructor injection automatically generates test cases" },
        { "id": "d", "text": "It removes the need for the pay() method to take an amount argument" }
      ],
      "correct": "b",
      "explanation": "Because the dependency is supplied externally, a test can substitute a fake object that records calls instead of performing real side effects, then assert on what was recorded."
    }
  ]
}
```
$md$, 15, $json$[{"id":"iterators-testing-dependency-injection-q1","type":"mcq","correct":"b"},{"id":"iterators-testing-dependency-injection-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('b29dfba0-d998-5454-948f-cdfaa34cc93d', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', 'Parameterized Testing', 'notes', 4, $md$Parameterized testing runs the *same* test logic against many different inputs, instead of copy-pasting a near-identical test function once per input. It's a testing-maturity signal interviewers look for because duplicated test functions are exactly as much of a maintenance liability as duplicated production code.

## The problem: one test function per input

Without parameterization, testing a function against six input cases means six separate test functions, all with the same body and a different literal value — any change to the assertion logic has to be copy-pasted into all six.

## `pytest.mark.parametrize`: one test body, many inputs

```text
import pytest

@pytest.mark.parametrize("user_id,expected_name", [
    (1, "Alice"),
    (2, "Bob"),
    (3, "Charlie"),
    (8, "Gary"),
    (99, "Unknown"),
])
def test_get_user_details(user_id, expected_name):
    def fetch_user_details(user_id):
        users = {1: "Alice", 2: "Bob", 3: "Charlie", 8: "Gary"}
        return {"id": user_id, "name": users.get(user_id, "Unknown")}

    response = fetch_user_details(user_id)
    assert response["name"] == expected_name
```

`pytest` runs `test_get_user_details` once per tuple in the list, reporting each one as its own pass/fail — a failure on input `(3, "Charlie")` is reported distinctly from a failure on `(99, "Unknown")`, even though it's the same function body. (This needs `pytest` installed and run via the `pytest` CLI — it isn't something a plain `python file.py` invocation executes, since pytest discovers and drives `test_*` functions itself.)

## The same idea, without a test framework

The mechanism `pytest.mark.parametrize` provides is really just "loop over cases and assert each one" — worth seeing explicitly, since it's exactly what you'd reach for in a quick script or a language without a parametrize decorator:

```python
def fetch_user_details(user_id):
    users = {1: "Alice", 2: "Bob", 3: "Charlie", 8: "Gary"}
    return {"id": user_id, "name": users.get(user_id, "Unknown")}

test_cases = [
    (1, "Alice"),
    (2, "Bob"),
    (3, "Charlie"),
    (8, "Gary"),
    (99, "Unknown"),
]

failures = []
for user_id, expected_name in test_cases:
    actual = fetch_user_details(user_id)["name"]
    if actual != expected_name:
        failures.append((user_id, expected_name, actual))

if failures:
    print(f"{len(failures)} case(s) failed: {failures}")
else:
    print(f"All {len(test_cases)} cases passed.")
```

What `pytest.mark.parametrize` adds on top of this manual loop: each case is reported as an independent test result (so a failure in case 3 doesn't stop cases 4 and 5 from running and reporting), readable test names/IDs per case in the output, and integration with the rest of pytest's fixture and reporting machinery.

```knowledge-check
{
  "questions": [
    {
      "id": "iterators-testing-parameterized-testing-q1",
      "type": "mcq",
      "prompt": "What problem does `@pytest.mark.parametrize` solve compared to writing one test function per input case?",
      "options": [
        { "id": "a", "text": "It makes tests run in a separate process for isolation" },
        { "id": "b", "text": "It lets one test body run against many inputs, each reported as an independent pass/fail, instead of duplicating the test function per case" },
        { "id": "c", "text": "It automatically generates random test inputs" },
        { "id": "d", "text": "It disables tests that are expected to fail" }
      ],
      "correct": "b",
      "explanation": "parametrize decouples the test logic (written once) from the input data (a list of cases), and pytest reports each case's result independently."
    },
    {
      "id": "iterators-testing-parameterized-testing-q2",
      "type": "mcq",
      "prompt": "Why can't the pytest-based test file be executed with a plain `python file.py` command?",
      "options": [
        { "id": "a", "text": "pytest syntax is not valid Python" },
        { "id": "b", "text": "pytest discovers and drives test_* functions itself via its own CLI/runner — a bare python invocation never calls them" },
        { "id": "c", "text": "parametrize requires an internet connection" },
        { "id": "d", "text": "Test functions can only run inside Docker containers" }
      ],
      "correct": "b",
      "explanation": "Running python file.py just defines the functions and decorators — nothing invokes test_get_user_details unless a test runner like pytest scans the file and calls it for each parametrized case."
    }
  ]
}
```
$md$, 12, $json$[{"id":"iterators-testing-parameterized-testing-q1","type":"mcq","correct":"b"},{"id":"iterators-testing-parameterized-testing-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('d1e7628a-a1a8-5795-90d4-c14ce1972a6b', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', 'Fixtures (Testing Setup & Teardown)', 'notes', 5, $md$A fixture provides a piece of test setup (a database connection, a temp file, an authenticated client) to any test that asks for it by name, and cleans it up afterward — without every test having to repeat that setup/teardown code itself.

## `@pytest.fixture`: setup, `yield`, teardown

```text
import pytest
import sqlite3

@pytest.fixture
def temp_db():
    # Setup: runs before the test that uses this fixture
    conn = sqlite3.connect(":memory:")
    conn.execute("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")
    conn.execute("INSERT INTO users (name) VALUES ('Alice')")
    yield conn
    # Teardown: runs after the test finishes, even if it failed
    conn.close()

def test_query_user(temp_db):
    cursor = temp_db.cursor()
    cursor.execute("SELECT name FROM users WHERE id=1")
    user = cursor.fetchone()
    assert user[0] == "Alice"
```

pytest sees that `test_query_user` takes a parameter named `temp_db`, matches it against the fixture of the same name, runs `temp_db()` up to its `yield`, passes the yielded value (`conn`) into the test as the `temp_db` argument, runs the test, and then resumes the fixture *after* the `yield` to run teardown — regardless of whether the test passed or raised. This needs pytest's collection/injection machinery to run; it isn't triggered by a plain `python file.py`.

## The same shape, without pytest: a context manager

The setup / `yield` / teardown structure of a fixture is exactly the same shape as a context manager's `__enter__` / `yield` / `__exit__` (covered later in this course) — worth seeing side by side, since it demonstrates the underlying pattern in code you can run directly:

```python
from contextlib import contextmanager
import sqlite3

@contextmanager
def temp_db():
    conn = sqlite3.connect(":memory:")
    conn.execute("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")
    conn.execute("INSERT INTO users (name) VALUES ('Alice')")
    try:
        yield conn          # setup done, hand the resource to the caller
    finally:
        conn.close()         # teardown, guaranteed even if the caller raises

with temp_db() as conn:
    cursor = conn.cursor()
    cursor.execute("SELECT name FROM users WHERE id=1")
    user = cursor.fetchone()
    assert user[0] == "Alice"
    print(f"Fetched user: {user[0]}")
```

`@pytest.fixture` is, structurally, a generator-based context manager wired into pytest's dependency-injection-by-parameter-name system: a test requests a fixture by naming a parameter, pytest runs setup, hands over the yielded value, runs the test, then runs teardown — the same setup/`yield`/teardown shape as `@contextmanager`, just triggered by pytest's test collection instead of a `with` block.

## Why fixtures matter beyond convenience

Repeating `sqlite3.connect(":memory:")` + table creation + seed data in every test function that needs a database means a schema change requires editing every test. A shared fixture means the schema and seed data live in exactly one place, and every test that needs a database just declares a `temp_db` parameter.

```knowledge-check
{
  "questions": [
    {
      "id": "iterators-testing-pytest-fixtures-q1",
      "type": "mcq",
      "prompt": "In a pytest fixture using `yield`, what happens to the code after the `yield` statement?",
      "options": [
        { "id": "a", "text": "It never runs" },
        { "id": "b", "text": "It runs as teardown, after the test that used the fixture finishes (pass or fail)" },
        { "id": "c", "text": "It runs before the yielded value is handed to the test" },
        { "id": "d", "text": "It only runs if the test raises an exception" }
      ],
      "correct": "b",
      "explanation": "Everything before yield is setup; the yielded value is injected into the test; everything after yield is teardown, run once the test completes regardless of outcome."
    },
    {
      "id": "iterators-testing-pytest-fixtures-q2",
      "type": "mcq",
      "prompt": "How does a test function access a fixture's value in pytest?",
      "options": [
        { "id": "a", "text": "By importing it explicitly with `import fixture`" },
        { "id": "b", "text": "By declaring a parameter with the same name as the fixture — pytest matches by name and injects the yielded value" },
        { "id": "c", "text": "By calling the fixture function directly inside the test body" },
        { "id": "d", "text": "Fixtures are global variables automatically available everywhere" }
      ],
      "correct": "b",
      "explanation": "pytest inspects each test function's parameter names, finds a fixture with a matching name, runs it, and passes the yielded value as that argument."
    }
  ]
}
```
$md$, 12, $json$[{"id":"iterators-testing-pytest-fixtures-q1","type":"mcq","correct":"b"},{"id":"iterators-testing-pytest-fixtures-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('1a495e16-8882-5bac-a2b8-1b84c6075368', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', 'Test Databases, API Tests & Fixture Scope', 'notes', 6, $md$The Fixtures lesson showed `yield` setup and teardown. This lesson covers what interviews ask next: how fixtures are shared and scoped, how to keep a test database isolated, and what a good API test suite checks.

## Fixture scope, `conftest.py`, `autouse` and params

A fixture is rebuilt for every test by default. `scope` changes how long it lives:

| Scope | Created once per |
|---|---|
| `function` (default) | test |
| `class` | test class |
| `module` | file |
| `session` | whole run |

```text
tests/
├── conftest.py      # fixtures here are visible to every test below, no import
├── test_users.py
└── test_orders.py
```

```text
# conftest.py
import pytest

@pytest.fixture(scope="session")
def app_config():            # expensive, read-only: build once per run
    return load_config()

@pytest.fixture(autouse=True)
def reset_db(db):            # runs around every test without being requested
    yield
    db.clear()

@pytest.fixture(params=["admin", "guest"])
def role(request):           # any test using `role` runs once per param
    return request.param
```

Rule of thumb: widen the scope only for fixtures that are expensive and not mutated by tests. A wide-scope fixture that tests modify leaks state between tests. Fixtures can depend on other fixtures by naming them as parameters, and a fixture may only depend on fixtures of equal or wider scope.

```knowledge-check
{
  "questions": [
    {
      "id": "errors-testing-scope-q1",
      "type": "mcq",
      "prompt": "Where do you put a fixture so every test file in a directory can use it without importing it?",
      "options": [
        { "id": "a", "text": "conftest.py in that directory" },
        { "id": "b", "text": "__init__.py" },
        { "id": "c", "text": "setup.cfg" },
        { "id": "d", "text": "Each test file must import it explicitly" }
      ],
      "correct": "a",
      "explanation": "pytest auto-discovers fixtures in conftest.py and makes them available to tests in that directory and below."
    },
    {
      "id": "errors-testing-scope-q2",
      "type": "mcq",
      "prompt": "A session-scoped fixture returns a mutable list that some tests append to. What goes wrong?",
      "options": [
        { "id": "a", "text": "Later tests see earlier tests' changes, so results depend on test order" },
        { "id": "b", "text": "pytest raises an error at collection" },
        { "id": "c", "text": "The list is copied for each test automatically" },
        { "id": "d", "text": "Nothing; session scope is always safe" }
      ],
      "correct": "a",
      "explanation": "Wide scope means one shared object. Mutations leak across tests, which breaks isolation. Keep wide-scope fixtures read-only or use function scope."
    }
  ]
}
```

## Keeping the test database isolated

Never point tests at production or a shared dev database. The usual options:

| Approach | Use when |
|---|---|
| In-memory SQLite | Fast unit tests that don't depend on engine-specific SQL |
| Dockerized real engine (e.g. Postgres) | Integration tests that must match production behaviour |
| Mocked data layer | Pure unit tests with no I/O at all |

The cleanest isolation inside one test run is a **transaction that is rolled back** after each test: no rebuilding tables, no leftover rows.

```python
import sqlite3
import unittest

class UserRepoTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.conn = sqlite3.connect(":memory:")                       # one DB per class
        cls.conn.execute("CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT UNIQUE)")
        cls.conn.commit()

    def setUp(self):
        self.conn.execute("BEGIN")                                    # each test starts a transaction

    def tearDown(self):
        self.conn.rollback()                                          # and undoes everything it did

    def test_insert_visible_inside_test(self):
        self.conn.execute("INSERT INTO users (email) VALUES ('a@test.com')")
        count = self.conn.execute("SELECT COUNT(*) FROM users").fetchone()[0]
        self.assertEqual(count, 1)

    def test_previous_test_left_nothing_behind(self):
        count = self.conn.execute("SELECT COUNT(*) FROM users").fetchone()[0]
        self.assertEqual(count, 0)

    def test_unique_constraint_enforced(self):
        self.conn.execute("INSERT INTO users (email) VALUES ('a@test.com')")
        with self.assertRaises(sqlite3.IntegrityError):
            self.conn.execute("INSERT INTO users (email) VALUES ('a@test.com')")

if __name__ == "__main__":
    unittest.main(argv=["ignored"], exit=False)
```

Best practices to state in an interview: run migrations against the test database so schema drift is caught, build data with factories (e.g. `factory_boy`) instead of hardcoded rows, and have CI create a fresh database on every run. Mocking the ORM (`patch("app.models.User.objects.get")`) is fine for a pure unit test, but it proves nothing about real queries.

```knowledge-check
{
  "questions": [
    {
      "id": "errors-testing-testdb-q1",
      "type": "mcq",
      "prompt": "Why wrap each test in a transaction and roll it back in tearDown?",
      "options": [
        { "id": "a", "text": "It undoes the test's writes quickly, so tests stay independent without recreating the schema" },
        { "id": "b", "text": "It makes the test pass even if assertions fail" },
        { "id": "c", "text": "It lets tests safely run against the production database" },
        { "id": "d", "text": "It replaces the need for a test database" }
      ],
      "correct": "a",
      "explanation": "Rollback restores the pre-test state cheaply, giving isolation and repeatability. It still needs a dedicated test database; it never makes production safe to test against."
    },
    {
      "id": "errors-testing-testdb-q2",
      "type": "mcq",
      "prompt": "Which test needs a real database engine (not a mock or in-memory SQLite)?",
      "options": [
        { "id": "a", "text": "One verifying a Postgres-specific JSONB query or locking behaviour" },
        { "id": "b", "text": "One verifying a pure function that adds two numbers" },
        { "id": "c", "text": "One verifying that a service calls repo.save once" },
        { "id": "d", "text": "One verifying string formatting" }
      ],
      "correct": "a",
      "explanation": "Engine-specific SQL only behaves like production on the same engine. Mocks and SQLite would hide real differences."
    }
  ]
}
```

## What an API test suite should check

For each endpoint, cover these dimensions rather than just the happy path:

1. **Functional**: valid input returns the right result for each supported method.
2. **Status codes**: `200` ok, `201` created, `400` bad request, `401` unauthenticated, `403` forbidden, `404` not found.
3. **Response body**: correct fields and types, nothing missing, nothing extra, and no secrets (passwords, tokens, hashes).
4. **Request validation**: missing required fields and wrong types return `400`; an empty body is handled.
5. **Authn/authz**: no token or a bad token is `401`; a valid token without permission is `403`.
6. **Boundaries and negatives**: empty strings, `null`, special characters, oversized payloads, duplicates (registering the same email twice).

Example matrix for a login endpoint:

| Case | Input | Expected |
|---|---|---|
| Valid login | correct email and password | `200`, token returned |
| Wrong password | valid email, wrong password | `401` |
| Missing email | no email field | `400` |
| Empty password | `""` | `400` |
| Injection attempt | `' OR 1=1 --` | `400` or `401`, no DB error |
| Unknown user | random email | `401` (same as wrong password, so you don't reveal which emails exist) |

Parametrize this matrix (see the parameterized-testing lesson) so each row is its own reported test, and always assert status code **and** body, and check the unauthenticated path alongside the authenticated one.

```knowledge-check
{
  "questions": [
    {
      "id": "errors-testing-apitests-q1",
      "type": "mcq",
      "prompt": "A request carries a valid token, but the user lacks permission for the resource. What status should the API return?",
      "options": [
        { "id": "a", "text": "403 Forbidden" },
        { "id": "b", "text": "401 Unauthorized" },
        { "id": "c", "text": "404 Not Found" },
        { "id": "d", "text": "200 with an empty body" }
      ],
      "correct": "a",
      "explanation": "401 means the caller isn't authenticated (missing or invalid token). 403 means they are authenticated but not allowed."
    },
    {
      "id": "errors-testing-apitests-q2",
      "type": "mcq",
      "prompt": "Why return the same error for \"wrong password\" and \"unknown user\" on login?",
      "options": [
        { "id": "a", "text": "Different errors would let an attacker discover which emails are registered" },
        { "id": "b", "text": "It is faster to implement" },
        { "id": "c", "text": "HTTP forbids different messages" },
        { "id": "d", "text": "It reduces response size" }
      ],
      "correct": "a",
      "explanation": "Distinct responses enable user enumeration. A uniform 401 hides whether the account exists."
    }
  ]
}
```

## Key takeaways

- Share fixtures through `conftest.py`; keep wide-scope fixtures read-only.
- Isolate the database per test with rollback, run migrations on it, never touch production.
- Pick the DB strategy by what the test must prove: logic (mock), SQL (real engine).
- Cover status, body, validation, auth and edge cases for every endpoint, not only the success path.
$md$, 20, $json$[{"id":"errors-testing-scope-q1","type":"mcq","correct":"a"},{"id":"errors-testing-scope-q2","type":"mcq","correct":"a"},{"id":"errors-testing-testdb-q1","type":"mcq","correct":"a"},{"id":"errors-testing-testdb-q2","type":"mcq","correct":"a"},{"id":"errors-testing-apitests-q1","type":"mcq","correct":"a"},{"id":"errors-testing-apitests-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Memory & the Interpreter
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('012c80ac-4e8f-5205-8f62-ce79738eaa79', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Memory & the Interpreter', 5, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('4967c051-0c4e-5e52-b3e3-7192d2a24a03', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '012c80ac-4e8f-5205-8f62-ce79738eaa79', 'CPython', 'notes', 0, $md$"Python" is a language specification; **CPython** is the reference implementation almost everyone actually runs (`python3` on your machine is CPython unless you deliberately installed PyPy, Jython, or GraalPy). Knowing the difference — and what CPython specifically does under the hood — is what separates "I write Python" from "I understand what my Python program is actually doing."

## The pipeline: source → bytecode → PVM

CPython never interprets your `.py` text directly. It compiles it to **bytecode** — a lower-level, portable instruction set — and then the **Python Virtual Machine (PVM)**, a stack-based interpreter loop written in C, executes that bytecode instruction by instruction. You can see the bytecode for any function with `dis`:

```python
import dis

def add(a, b):
    return a + b

dis.dis(add)
# 2           0 RESOURCE_ARG ...  (exact opcodes vary by version)
#             LOAD_FAST                a
#             LOAD_FAST                b
#             BINARY_OP                +
#             RETURN_VALUE
```

This is also why a `.pyc` file exists in `__pycache__` — it's the cached compiled bytecode, so re-running the same script skips recompilation when the source hasn't changed.

## What CPython specifically gives you (and costs you)

- **A huge standard library** and a stable C-API — this is *why* the PyPI ecosystem exists: NumPy, PyTorch, and most performance-critical packages are C extensions written directly against CPython's API, not portable across every Python implementation.
- **Reference counting** for memory management (see the garbage-collection lesson) — a direct consequence of being written in C, and the reason the GIL exists at all.
- **The GIL** — only one thread executes Python bytecode at a time, a direct consequence of reference counting needing to stay thread-safe cheaply (covered in depth in the next section).
- **Slower raw execution** than a compiled language, since every bytecode instruction still goes through the PVM's interpreter loop rather than running as native machine code.

Interviewers ask about CPython specifically to check whether you can reason about *why* Python behaves the way it does — why threads don't parallelize CPU work, why `id()` returns a memory address, why small integers are cached — rather than treating the language as a black box.

```knowledge-check
{
  "questions": [
    {
      "id": "internals-cpython-q1",
      "type": "mcq",
      "prompt": "What does CPython actually execute when you run a .py file?",
      "options": [
        { "id": "a", "text": "The raw source text, interpreted line by line" },
        { "id": "b", "text": "Bytecode compiled from the source, executed by the Python Virtual Machine" },
        { "id": "c", "text": "Native machine code, compiled ahead of time" },
        { "id": "d", "text": "A translation into C source, compiled on the fly" }
      ],
      "correct": "b",
      "explanation": "CPython compiles source to bytecode (visible via the dis module, cached in __pycache__/*.pyc) and the PVM, a C-based interpreter loop, executes that bytecode."
    },
    {
      "id": "internals-cpython-q2",
      "type": "mcq",
      "prompt": "Which of these is a direct consequence of CPython being written in C and using reference counting?",
      "options": [
        { "id": "a", "text": "The Global Interpreter Lock, which keeps refcount updates thread-safe without per-object locks" },
        { "id": "b", "text": "Python's dynamic typing" },
        { "id": "c", "text": "List comprehensions" },
        { "id": "d", "text": "The availability of type hints" }
      ],
      "correct": "a",
      "explanation": "The GIL exists specifically because CPython uses cheap, non-atomic reference counting for memory management — the GIL is what keeps concurrent refcount updates from racing, at the cost of true multi-core parallelism for threads."
    }
  ]
}
```
$md$, 12, $json$[{"id":"internals-cpython-q1","type":"mcq","correct":"b"},{"id":"internals-cpython-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('ed523ce6-bc16-5a2b-96c7-f9cb8690a0df', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '012c80ac-4e8f-5205-8f62-ce79738eaa79', 'Bytecode & the `dis` Module', 'notes', 1, $md$Python source code isn't executed directly — it's first compiled into **bytecode**, a low-level instruction set for the CPython virtual machine, then that bytecode is what actually runs. You don't need to read bytecode day to day, but knowing it exists (and how to look at it) explains a surprising amount of Python's runtime behavior, and it's a question that separates "knows Python syntax" from "understands how Python actually executes."

## Disassembling a function

The `dis` module turns a function's compiled bytecode into human-readable instructions:

```python
import dis

def count_to_ten():
    total = 0
    for i in range(10):
        total += i
    return total

dis.dis(count_to_ten)
```

Running this prints a table of opcodes — things like `LOAD_FAST`, `LOAD_GLOBAL`, `CALL`, `STORE_FAST`, `POP_JUMP_IF_FALSE` — each corresponding to one step the interpreter takes: loading a local variable onto the stack, calling a function, jumping to loop back, and so on. `range(10)` compiles to a `LOAD_GLOBAL`+`CALL`, and the `for` loop compiles to a `GET_ITER`/`FOR_ITER` pair with a jump back to the top on each iteration.

## Why senior engineers care

A few places this pays off:

- **Explaining "why is A faster than B"** — two pieces of code that look equally simple can compile to a different number of bytecode instructions. `dis.dis` is the tool that turns "I have a hunch" into "here's the extra `LOAD_ATTR` this version does that the other doesn't."
- **Understanding CPython internals questions** — "what does the GIL actually protect?" and "why is `x += 1` not atomic?" both become concrete once you can see that even a simple augmented assignment is multiple separate bytecode instructions (`LOAD_FAST`, `BINARY_ADD`, `STORE_FAST`), any of which the interpreter can be preempted between.
- **Spotting accidental global lookups** — a variable dis shows as `LOAD_GLOBAL` inside a hot loop (instead of `LOAD_FAST`) is a real, measurable slowdown, because global lookups go through a dict rather than a fixed local-variable slot.

## What it isn't

`dis` is a diagnostic tool, not something used in day-to-day application code, and bytecode is a CPython implementation detail — it isn't part of the language specification, changes between Python versions, and other implementations (PyPy, for instance) don't use the same instruction set at all. Knowing it exists, and being able to reach for it when a performance question needs a concrete answer, is the actual skill being tested.

```knowledge-check
{
  "questions": [
    {
      "id": "serialization-data-bytecode-dis-q1",
      "type": "mcq",
      "prompt": "What does dis.dis(some_function) show you?",
      "options": [
        { "id": "a", "text": "The function's docstring and type hints" },
        { "id": "b", "text": "The low-level bytecode instructions the CPython VM executes for that function" },
        { "id": "c", "text": "A performance benchmark of the function" },
        { "id": "d", "text": "The machine code generated for the CPU" }
      ],
      "correct": "b",
      "explanation": "dis.dis disassembles a function's compiled bytecode into readable opcodes (LOAD_FAST, CALL, etc.) — the actual instruction set the CPython interpreter executes, one level below Python source."
    },
    {
      "id": "serialization-data-bytecode-dis-q2",
      "type": "mcq",
      "prompt": "Why does seeing dis reveals that even x += 1 compiles to multiple separate bytecode instructions matter for understanding the GIL?",
      "options": [
        { "id": "a", "text": "It doesn't relate to the GIL at all" },
        { "id": "b", "text": "It shows the interpreter can be preempted between those instructions, which is why simple-looking operations like x += 1 aren't atomic across threads" },
        { "id": "c", "text": "It proves the GIL makes all operations atomic automatically" },
        { "id": "d", "text": "It means bytecode instructions always run in parallel" }
      ],
      "correct": "b",
      "explanation": "Since x += 1 is really LOAD_FAST, BINARY_ADD, STORE_FAST as separate steps, a thread switch can happen between any of them, which is exactly why augmented assignment isn't thread-safe without a lock."
    }
  ]
}
```
$md$, 15, $json$[{"id":"serialization-data-bytecode-dis-q1","type":"mcq","correct":"b"},{"id":"serialization-data-bytecode-dis-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('b56f5cd0-7e03-5c2b-b41f-83b550d4aeae', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '012c80ac-4e8f-5205-8f62-ce79738eaa79', 'Garbage Collection & Circular References', 'notes', 2, $md$CPython's primary memory-management strategy is **reference counting**: every object carries a count of how many things point to it, and the moment that count hits zero, the object is freed immediately — no separate "GC pause" required. `sys.getrefcount` lets you see this counter directly (it always reports one more than you'd expect, because passing the object into `getrefcount` itself creates a temporary reference).

```python
import sys

class Node:
    def __init__(self, name):
        self.name = name
        self.next = None

a = Node("A")
print(sys.getrefcount(a))  # 2: the 'a' variable + getrefcount's own argument
```

## Where reference counting breaks: cycles

Reference counting has exactly one blind spot — a **cycle**, where a group of objects reference each other but nothing outside the group references any of them. Their counts never reach zero, so pure refcounting would leak them forever.

```python
import gc

a = Node("A")
b = Node("B")

a.next = b   # a's refcount: 1 (from variable 'a')
b.next = a   # a's refcount: 2 (from variable 'a' AND b.next)
             # b's refcount: 2 (from variable 'b' AND a.next)

del a
del b
# Neither object's refcount reached 0 — each is still held by the other.
# Both are now unreachable from any variable, but reference counting alone
# can never notice that and would leak them.

collected = gc.collect()
print(f"garbage collector collected {collected} objects")  # frees the cycle
```

## The cyclic garbage collector

This is what `gc` (Python's *second*, supplementary collector) exists for: it periodically walks objects capable of participating in cycles — container types like your own classes, lists, dicts — looking for groups that are unreachable from any root (a global, a local variable, a stack frame) even though their internal refcounts are nonzero. It runs automatically, triggered by allocation thresholds, and you can also force a sweep with `gc.collect()`.

This matters most in long-running services: a web server that builds cyclic structures (parent objects holding children that hold a back-reference to the parent is the classic shape) and never restarts will accumulate garbage between GC passes. `weakref` (a later lesson) offers a way to break cycles deliberately, by holding a reference that doesn't count toward the refcount at all.

```knowledge-check
{
  "questions": [
    {
      "id": "internals-garbage-collection-q1",
      "type": "mcq",
      "prompt": "Why can't reference counting alone free two objects that only reference each other (a cycle)?",
      "options": [
        { "id": "a", "text": "Python disables refcounting for user-defined classes" },
        { "id": "b", "text": "Each object's refcount never reaches zero, since the other object in the cycle still holds a reference to it" },
        { "id": "c", "text": "Cycles are illegal in Python and raise an error" },
        { "id": "d", "text": "Refcounting only works on built-in types" }
      ],
      "correct": "b",
      "explanation": "In a cycle, deleting the external variables removes the only references reachable from outside — but the objects still reference each other, so their refcounts stay above zero forever without a separate cycle-detecting collector."
    },
    {
      "id": "internals-garbage-collection-q2",
      "type": "mcq",
      "prompt": "What does gc.collect() do that plain reference counting cannot?",
      "options": [
        { "id": "a", "text": "It increases the maximum recursion depth" },
        { "id": "b", "text": "It finds and frees groups of objects that are unreachable from any root but still reference each other in a cycle" },
        { "id": "c", "text": "It compacts the heap to defragment memory" },
        { "id": "d", "text": "It converts objects to weak references automatically" }
      ],
      "correct": "b",
      "explanation": "gc is a supplementary collector specifically for cycles — it walks container objects looking for unreachable groups that refcounting's local, per-object bookkeeping can't detect on its own."
    }
  ]
}
```
$md$, 15, $json$[{"id":"internals-garbage-collection-q1","type":"mcq","correct":"b"},{"id":"internals-garbage-collection-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('c32a7095-b38a-5f19-96fc-5fd87988b412', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '012c80ac-4e8f-5205-8f62-ce79738eaa79', 'Arrays (the `array` Module)', 'notes', 3, $md$A Python `list` can hold anything — an int, a string, another list — in the same container. That flexibility costs memory: each element is a separate Python object, and the list itself stores an array of *pointers* to those objects, not the raw values. When you need a large, homogeneous run of numbers, the standard library's `array` module stores the raw values directly, packed the way a C array would be.

## Type-specific arrays

`array.array` takes a **type code** as its first argument — a single character that fixes what every element must be — and refuses anything that doesn't fit.

```python
from array import array

numbers = array('i', [1, 2, 3, 4, 5])  # 'i' = signed int
numbers.append(6)
numbers.extend([7, 8])
numbers.insert(0, 0)

print(numbers)          # array('i', [0, 1, 2, 3, 4, 5, 6, 7, 8])
print(numbers.itemsize)  # 4 — bytes per element on this platform

try:
    numbers.append("nine")
except TypeError as e:
    print(f"rejected: {e}")  # array only holds ints once created with 'i'
```

`array` supports the same `.append`/`.extend`/`.insert` methods as `list`, so the API is familiar — the difference is entirely in storage. Common type codes: `'b'`/`'B'` (signed/unsigned byte), `'i'`/`'I'` (signed/unsigned int), `'f'`/`'d'` (float/double), `'u'` (unicode char, deprecated).

## Why this matters at the memory level

A `list` of a million ints stores a million separate `int` objects (each with its own refcount and type pointer) plus a million 8-byte pointers in the list's backing array. An `array('i', ...)` of a million ints stores exactly one contiguous block of 4-million bytes — no per-element object overhead at all. That's the trade you're making: `array` is dramatically more memory-efficient and cache-friendly for large runs of one numeric type, at the cost of losing per-element flexibility and Python-level dynamic typing.

In practice, `array` shows up under the hood of other tools (it backs parts of `struct`, and libraries like NumPy generalize the same idea to N dimensions) more often than it's reached for directly — but recognizing when a list's flexibility is pure overhead is the actual interview signal.

```knowledge-check
{
  "questions": [
    {
      "id": "internals-arrays-q1",
      "type": "mcq",
      "prompt": "What must you specify when creating a Python array.array that a list never requires?",
      "options": [
        { "id": "a", "text": "A fixed maximum length" },
        { "id": "b", "text": "A type code, fixing every element to the same type" },
        { "id": "c", "text": "A custom hash function" },
        { "id": "d", "text": "A thread-safety mode" }
      ],
      "correct": "b",
      "explanation": "array.array('i', ...) fixes the element type via a one-character type code; mixing types raises TypeError, unlike a list."
    },
    {
      "id": "internals-arrays-q2",
      "type": "mcq",
      "prompt": "Why is array more memory-efficient than list for a million integers?",
      "options": [
        { "id": "a", "text": "It stores raw values in one contiguous block instead of a million separate int objects plus pointers" },
        { "id": "b", "text": "It compresses the data automatically" },
        { "id": "c", "text": "It uses a different garbage collector" },
        { "id": "d", "text": "It stores values on disk instead of in RAM" }
      ],
      "correct": "a",
      "explanation": "A list holds pointers to individually-allocated int objects; array packs raw values contiguously like a C array, eliminating per-element object overhead."
    }
  ]
}
```
$md$, 12, $json$[{"id":"internals-arrays-q1","type":"mcq","correct":"b"},{"id":"internals-arrays-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('87a4c4d0-9798-584d-a931-c0159146e404', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '012c80ac-4e8f-5205-8f62-ce79738eaa79', '`bytes`', 'notes', 4, $md$A Python `str` is a sequence of Unicode characters — text, meant for humans to read. A `bytes` object is a sequence of raw integers in the range 0–255 — the actual binary data a file, a network socket, or an image format works with. Confusing the two (or forgetting to convert between them) is one of the most common sources of `UnicodeDecodeError`/`TypeError` bugs when working with files and network I/O.

## Writing and reading binary data

```python
# Write binary data to a file
with open("example.bin", "wb") as f:   # "wb" = write bytes
    f.write(b"Binary data")

# Read it back
with open("example.bin", "rb") as f:   # "rb" = read bytes
    data = f.read()
    print(data)        # b'Binary data'
    print(type(data))  # <class 'bytes'>
```

The `b"..."` prefix creates a `bytes` literal. Opening a file in `"wb"`/`"rb"` mode (instead of `"w"`/`"r"`) tells Python to hand back raw bytes instead of trying to decode them as text — mixing modes (writing bytes to a text-mode file, or vice versa) raises a `TypeError` immediately.

## Converting between `str` and `bytes`

Text becomes bytes via an explicit **encoding**, and bytes become text via the matching **decoding**:

```python
text = "Hello, world"
encoded = text.encode("utf-8")     # b'Hello, world'
decoded = encoded.decode("utf-8")  # 'Hello, world'

print(encoded, type(encoded))
print(decoded, type(decoded))
```

If the bytes don't actually represent valid text in the encoding you decode with, `.decode()` raises `UnicodeDecodeError` — this is why "just decode it" is unsafe without knowing (or being told, e.g. via a `Content-Type` header) which encoding produced the bytes in the first place.

## `bytearray`: the mutable sibling

`bytes` is immutable, like `str`. When binary data needs to be built up or modified in place — assembling a network packet piece by piece — `bytearray` is the mutable equivalent:

```python
buf = bytearray(b"Hello")
buf[0] = ord("J")   # mutate a single byte in place
buf.extend(b", world")
print(bytes(buf))   # b'Jello, world'
```

## Why this matters

`bytes` shows up anywhere Python talks to something that isn't Python: reading an image or audio file, parsing a binary network protocol, computing a hash (`hashlib` operates on bytes, not str), or streaming a large file without loading it fully as decoded text. Treating binary data as text — or text as binary — is a bug waiting for the first non-ASCII input.

## `memoryview`

Slicing a `bytes` or `bytearray` object copies the sliced data into a brand-new object. For a million-byte buffer, slicing out even a small chunk means allocating and copying that chunk — wasted work if all you needed was to *look at* part of the buffer. `memoryview` fixes this by exposing the same underlying memory through a view, with no copy at all.

### Copy vs. view

```python
import sys

data = bytearray(b"A" * 10**6)  # 1,000,000 bytes
mv = memoryview(data)

# Slicing a memoryview creates another view — no copy
mv_slice = mv[100:100000]

# Slicing the bytearray directly copies ~99,900 bytes into a new object
bytes_slice = data[100:100000]

print(f"memoryview slice: {sys.getsizeof(mv_slice):,} bytes")
print(f"bytearray slice:  {sys.getsizeof(bytes_slice):,} bytes")
```

`mv_slice` reports a small, roughly constant size — it's just a window (a pointer, an offset, and a length) into `data`'s existing memory. `bytes_slice` reports a size proportional to the ~99,900 bytes it actually copied. The bigger the buffer and the more slicing you do, the more this gap matters.

### Views can write back to the original

Because a `memoryview` shares memory with its source (when the source is mutable, like `bytearray`), writing through the view changes the original:

```python
buf = bytearray(b"Hello, World!")
mv = memoryview(buf)

mv[0:5] = b"HELLO"   # writes directly into buf's memory, no copy
print(buf)           # bytearray(b'HELLO, World!')
```

This cuts both ways — it's the whole point when you want in-place mutation of a large buffer, but it means a `memoryview` keeps its source object alive and mutable-through-the-view for as long as the view exists, which is worth remembering before handing a view out to code you don't control.

### Where this matters in practice

Anywhere large binary payloads move through a program without needing full copies at every step: reading network buffers, processing large files in chunks, or feeding data into C extensions (NumPy, `struct`, `array`) that understand the buffer protocol directly. A web server parsing a large multipart upload, or a protocol parser slicing a byte stream into fields, is exactly the kind of hot path where "avoid the copy" turns into a measurable memory and latency win.

```knowledge-check
{
  "questions": [
    {
      "id": "serialization-data-bytes-q1",
      "type": "mcq",
      "prompt": "What's the fundamental difference between str and bytes in Python?",
      "options": [
        {
          "id": "a",
          "text": "str is a sequence of Unicode characters for text; bytes is a sequence of raw 0-255 integers for binary data"
        },
        {
          "id": "b",
          "text": "bytes is just a faster version of str with no functional difference"
        },
        {
          "id": "c",
          "text": "str can only hold ASCII characters, bytes holds everything else"
        },
        {
          "id": "d",
          "text": "They are interchangeable and Python converts automatically"
        }
      ],
      "correct": "a",
      "explanation": "str represents human-readable Unicode text; bytes represents raw binary data as integers 0-255. Converting between them always requires an explicit encode()/decode() step and an encoding name."
    },
    {
      "id": "serialization-data-bytes-q2",
      "type": "mcq",
      "prompt": "What happens if you call .decode('utf-8') on bytes that don't represent valid UTF-8 text?",
      "options": [
        {
          "id": "a",
          "text": "Python silently returns an empty string"
        },
        {
          "id": "b",
          "text": "It raises a UnicodeDecodeError"
        },
        {
          "id": "c",
          "text": "It automatically detects and uses the correct encoding instead"
        },
        {
          "id": "d",
          "text": "It returns the raw bytes unchanged"
        }
      ],
      "correct": "b",
      "explanation": "decode() assumes the bytes were produced with the specified encoding; if the byte sequence isn't valid under that encoding, Python raises UnicodeDecodeError rather than guessing."
    },
    {
      "id": "serialization-data-memoryview-q1",
      "type": "mcq",
      "prompt": "Why does memoryview slicing use far less memory than slicing a bytearray directly?",
      "options": [
        {
          "id": "a",
          "text": "memoryview compresses the data automatically"
        },
        {
          "id": "b",
          "text": "A memoryview slice is a view (pointer + offset + length) into the existing memory, not a copy of the bytes"
        },
        {
          "id": "c",
          "text": "memoryview only supports small buffers"
        },
        {
          "id": "d",
          "text": "bytearray slicing is actually a bug that will be fixed"
        }
      ],
      "correct": "b",
      "explanation": "Slicing a memoryview creates another lightweight view referencing the same underlying memory; slicing a bytearray directly allocates a new object and copies the sliced bytes into it."
    },
    {
      "id": "serialization-data-memoryview-q2",
      "type": "mcq",
      "prompt": "In `buf = bytearray(...); mv = memoryview(buf); mv[0:5] = b\"HELLO\"`, what happens to buf?",
      "options": [
        {
          "id": "a",
          "text": "buf is unchanged — memoryview is always read-only"
        },
        {
          "id": "b",
          "text": "buf's first 5 bytes are modified in place, since mv shares memory with buf"
        },
        {
          "id": "c",
          "text": "A TypeError is raised because memoryview can't be assigned to"
        },
        {
          "id": "d",
          "text": "A new bytearray is created, leaving buf untouched"
        }
      ],
      "correct": "b",
      "explanation": "Because memoryview shares memory with its mutable source, writing through the view mutates buf directly — no copy is made in either direction."
    }
  ]
}
```
$md$, 24, $json$[{"id":"serialization-data-bytes-q1","type":"mcq","correct":"a"},{"id":"serialization-data-bytes-q2","type":"mcq","correct":"b"},{"id":"serialization-data-memoryview-q1","type":"mcq","correct":"b"},{"id":"serialization-data-memoryview-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('5aa6fe70-68dc-5dd4-a70f-55268966ca22', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '012c80ac-4e8f-5205-8f62-ce79738eaa79', 'Optimizing Slow Python Code', 'notes', 5, $md$"How would you speed up slow Python code?" is a staple. The strong answer has an order: measure first, fix the algorithm and data structure, then reach for caching, vectorised libraries, and finally parallelism or compilation.

## Profile before you optimize

Guessing where time goes is usually wrong. `cProfile` reports time per function; `line_profiler` (a third-party package) reports time per line of a function you decorate with `@profile`. Optimize only the hot spot, then measure again to confirm the change helped.

```python
import cProfile
import io
import pstats

def slow_sum(n):
    total = 0
    for i in range(n):
        total += i
    return total

def work():
    return slow_sum(200_000)

profiler = cProfile.Profile()
profiler.enable()
work()
profiler.disable()

stream = io.StringIO()
pstats.Stats(profiler, stream=stream).sort_stats("cumulative").print_stats(5)
print("slow_sum" in stream.getvalue())  # True: the report names the hot function
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-optimizing-slow-code-q1",
      "type": "mcq",
      "prompt": "What is the right first step when asked to speed up a slow Python program?",
      "options": [
        { "id": "a", "text": "Rewrite it in Cython" },
        { "id": "b", "text": "Add multiprocessing" },
        { "id": "c", "text": "Profile it to find the real bottleneck" },
        { "id": "d", "text": "Replace every list with a generator" }
      ],
      "correct": "c",
      "explanation": "Use cProfile (function level) or line_profiler (line level) so effort goes to the code that is actually slow."
    }
  ]
}
```

## Use builtins, the right data structure, and less work per iteration

Most wins are not clever. Built-ins and libraries such as NumPy run their loops in C. A set or dict turns a repeated O(n) scan into O(1). Work that does not change between iterations belongs before the loop.

```python
import math

data = list(range(2000))
lookups = list(range(0, 4000, 2))

# Slow: O(n) list scan per lookup
slow_hits = 0
for x in lookups:
    if x in data:
        slow_hits += 1

# Faster: set membership, builtin sum, invariant hoisted out of the loop
data_set = set(data)
fast_hits = sum(1 for x in lookups if x in data_set)

factor = math.sqrt(2)  # computed once, not per iteration
scaled = [x * factor for x in data]

assert slow_hits == fast_hits == 1000
print(fast_hits, len(scaled))  # 1000 2000
```

Use generator expressions instead of lists when you only iterate once, and `collections.deque` instead of a list when popping from the front.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-optimizing-slow-code-q2",
      "type": "mcq",
      "prompt": "Inside a loop you test `item in big_list` thousands of times. What is the best fix?",
      "options": [
        { "id": "a", "text": "Convert the list to a set once, before the loop" },
        { "id": "b", "text": "Sort the list on every iteration" },
        { "id": "c", "text": "Wrap the loop in a try/except" },
        { "id": "d", "text": "Use a global variable for the list" }
      ],
      "correct": "a",
      "explanation": "Set membership is O(1) on average versus O(n) for a list, and building the set once amortizes its cost."
    },
    {
      "id": "performance-testing-optimizing-slow-code-q3",
      "type": "mcq",
      "prompt": "Why is `sum(values)` generally faster than a manual `for` loop that adds the values?",
      "options": [
        { "id": "a", "text": "Built-ins run their loop in C instead of the Python bytecode loop" },
        { "id": "b", "text": "It skips type checks and may give wrong answers" },
        { "id": "c", "text": "It runs on multiple cores" },
        { "id": "d", "text": "It caches the result between calls" }
      ],
      "correct": "a",
      "explanation": "The iteration happens inside the interpreter's C code, avoiding per-iteration bytecode overhead."
    }
  ]
}
```

## Cache repeated work with lru_cache

If a pure function is called repeatedly with the same arguments, memoize it. `functools.lru_cache` stores results keyed by the arguments (which must be hashable). Always set `maxsize` deliberately so the cache cannot grow without bound.

```python
from functools import lru_cache

@lru_cache(maxsize=256)
def fib(n):
    return n if n < 2 else fib(n - 1) + fib(n - 2)

print(fib(80))             # 23416728348467685, instant instead of exponential
print(fib.cache_info())    # CacheInfo(hits=78, misses=81, maxsize=256, currsize=81)
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-optimizing-slow-code-q4",
      "type": "mcq",
      "prompt": "Which function is a good candidate for `@lru_cache`?",
      "options": [
        { "id": "a", "text": "One that returns the current time" },
        { "id": "b", "text": "A pure, expensive function called repeatedly with the same hashable arguments" },
        { "id": "c", "text": "One that writes to a database" },
        { "id": "d", "text": "One whose arguments are always unique lists" }
      ],
      "correct": "b",
      "explanation": "Caching only helps when results are deterministic and inputs repeat; arguments must be hashable, so list arguments fail."
    }
  ]
}
```

## CPU-bound vs I/O-bound

Diagnose which one you have before picking a tool. I/O-bound code (network, disk) waits, so `asyncio` or threads overlap the waiting. CPU-bound code needs real parallelism (`multiprocessing`) because of the GIL, or compilation: Numba JIT-compiles numeric functions, Cython lets you rewrite a hot section in C-like code. These come after algorithmic fixes, not before. See the concurrency section for the threading and multiprocessing details.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-optimizing-slow-code-q5",
      "type": "mcq",
      "prompt": "A service spends most of its time waiting on HTTP responses. Which tool fits best?",
      "options": [
        { "id": "a", "text": "asyncio (or threads) to overlap the waiting" },
        { "id": "b", "text": "Cython" },
        { "id": "c", "text": "A larger `lru_cache`" },
        { "id": "d", "text": "Numba" }
      ],
      "correct": "a",
      "explanation": "Waiting on I/O does not use the CPU, so overlapping the waits helps. Compilation tools speed up CPU-bound work."
    }
  ]
}
```

## Interning and pymalloc

CPython reuses some objects to save memory and time. **Interning**: small integers from -5 to 256 are preallocated singletons, and some strings (identifier-like ones) are shared. **pymalloc** is the allocator for objects of 512 bytes or less; it carves arenas into pools so small allocations avoid a system `malloc` call each time. Larger objects go to the system allocator.

Consequence: use `==` for value comparison, never `is`. Identity of equal ints or strings is an implementation detail.

```python
a = int("100")
b = int("100")
print(a is b)   # True: 100 is in the small-int cache

c = int("1000")
d = int("1000")
print(c is d)   # False: 1000 is outside the cache, separate objects
print(c == d)   # True
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-optimizing-slow-code-q6",
      "type": "mcq",
      "prompt": "Which range of integers does CPython preallocate and reuse?",
      "options": [
        { "id": "a", "text": "0 to 100" },
        { "id": "b", "text": "-5 to 256" },
        { "id": "c", "text": "-128 to 127" },
        { "id": "d", "text": "All integers below 1000" }
      ],
      "correct": "b",
      "explanation": "Integers from -5 through 256 are cached singletons, which is why `a is b` can be True for small ints only."
    },
    {
      "id": "performance-testing-optimizing-slow-code-q7",
      "type": "mcq",
      "prompt": "What does pymalloc handle?",
      "options": [
        { "id": "a", "text": "Allocations larger than 1 MB" },
        { "id": "b", "text": "Reference counting" },
        { "id": "c", "text": "Small object allocations up to 512 bytes, using pools and arenas" },
        { "id": "d", "text": "Cycle detection" }
      ],
      "correct": "c",
      "explanation": "pymalloc is a fast small-object allocator; larger requests fall through to the system allocator."
    }
  ]
}
```
$md$, 13, $json$[{"id":"performance-testing-optimizing-slow-code-q1","type":"mcq","correct":"c"},{"id":"performance-testing-optimizing-slow-code-q2","type":"mcq","correct":"a"},{"id":"performance-testing-optimizing-slow-code-q3","type":"mcq","correct":"a"},{"id":"performance-testing-optimizing-slow-code-q4","type":"mcq","correct":"b"},{"id":"performance-testing-optimizing-slow-code-q5","type":"mcq","correct":"a"},{"id":"performance-testing-optimizing-slow-code-q6","type":"mcq","correct":"b"},{"id":"performance-testing-optimizing-slow-code-q7","type":"mcq","correct":"c"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('c451aae8-f08e-5361-9eef-342f2ef5ed2b', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '012c80ac-4e8f-5205-8f62-ce79738eaa79', 'GC Tuning, __del__ and Leak Hunting', 'notes', 6, $md$Builds on the reference-counting and cycle-collection lessons in this section. This one covers the knobs (`gc` thresholds and generations), why `__del__` is not cleanup, and how to find and profile problems.

## Generations and `gc` thresholds

Reference counting frees most objects immediately. The cyclic collector handles the rest and is **generational**: new objects start in generation 0; survivors move to 1, then 2. Younger generations are collected more often because most objects die young. `gc.get_threshold()` returns the trigger counts; the classic defaults are `(700, 10, 10)`: collect gen 0 when allocations minus deallocations exceed 700, gen 1 after 10 gen-0 collections, gen 2 after 10 gen-1 collections. Recent CPython versions changed the collector internals, so treat the numbers as version-dependent and print them on your target interpreter.

```python
import gc

print(gc.get_threshold())      # e.g. (700, 10, 10) on classic CPython; check your version
print(gc.get_count())          # current counters per generation
print(gc.isenabled())          # True

gc.disable()                   # only if you manage cycles yourself (e.g. short batch job)
print(gc.isenabled())          # False
gc.enable()
print(gc.collect() >= 0)       # force a full collection; returns number of unreachable objects found
```

Disabling the collector is a deliberate trade for latency-sensitive or short-lived processes (no cycle pauses) that risks unbounded growth if cycles are created. Reference counting still works with the collector disabled.

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-internals-gc-tuning-generations-q1", "type": "mcq",
      "prompt": "Why are younger generations collected more often than older ones?",
      "options": [
        {"id": "a", "text": "Most objects die young, so scanning young objects frees the most memory per unit of work"},
        {"id": "b", "text": "Older objects cannot be freed"},
        {"id": "c", "text": "Young objects are larger"},
        {"id": "d", "text": "Reference counting only works on old objects"}
      ],
      "correct": "a",
      "explanation": "The generational hypothesis: collect the young generation often and cheaply, and promote survivors to rarely scanned older generations." },
    { "id": "advanced-python-interview-internals-gc-tuning-generations-q2", "type": "mcq",
      "prompt": "After gc.disable(), what still frees objects?",
      "options": [
        {"id": "a", "text": "Nothing, memory is never freed"},
        {"id": "b", "text": "Reference counting still frees objects whose count hits zero; only cyclic garbage is left uncollected"},
        {"id": "c", "text": "The OS reclaims objects immediately"},
        {"id": "d", "text": "Only gen 2 collection runs"}
      ],
      "correct": "b",
      "explanation": "gc controls the cycle detector; refcounting is independent and always active in CPython." }
] }
```

## `__del__`: not a destructor you can rely on

`__del__` runs when an object is about to be finalized. Pitfalls: it may run late or at interpreter shutdown (module globals may already be torn down), exceptions inside it are printed and ignored, and resurrecting `self` is possible. Since Python 3.4 (PEP 442) objects with `__del__` that sit in reference cycles **can** be collected (earlier they leaked in `gc.garbage`), but timing is still unspecified. Release resources with `with` / `try`-`finally` / `weakref.finalize`, not `__del__`.

```python
import weakref


class Resource:
    def __init__(self, name):
        self.name = name


def cleanup(name):
    print("cleaned", name)


r = Resource("db")
weakref.finalize(r, cleanup, r.name)   # runs when r is collected, not tied to __del__ quirks
del r                                  # cleaned db
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-internals-gc-tuning-del-q1", "type": "mcq",
      "prompt": "What changed for objects with __del__ in reference cycles in Python 3.4 (PEP 442)?",
      "options": [
        {"id": "a", "text": "They can now be collected instead of being stuck in gc.garbage"},
        {"id": "b", "text": "__del__ is guaranteed to run immediately"},
        {"id": "c", "text": "__del__ was removed"},
        {"id": "d", "text": "They are never freed"}
      ],
      "correct": "a",
      "explanation": "PEP 442 made finalization of cyclic garbage safe, but when __del__ runs is still not guaranteed." },
    { "id": "advanced-python-interview-internals-gc-tuning-del-q2", "type": "mcq",
      "prompt": "What is the recommended way to release a file or connection deterministically?",
      "options": [
        {"id": "a", "text": "Put the close call in __del__"},
        {"id": "b", "text": "A context manager (with) or try/finally"},
        {"id": "c", "text": "Call gc.collect() everywhere"},
        {"id": "d", "text": "Set the variable to None and hope"}
      ],
      "correct": "b",
      "explanation": "with/try-finally runs at a defined point; __del__ timing is unspecified." }
] }
```

## Finding leaks and profiling

A Python "leak" is almost always objects still referenced: a growing module-level list or dict, an unbounded cache, closures or callbacks holding big objects, or lingering exception tracebacks. Tools:

- `sys.getrefcount(obj)` shows the count (one higher than expected because the argument itself holds a reference).
- `gc.get_objects()` / `tracemalloc` show what is alive and where it was allocated.
- `objgraph` (third-party) answers "what is holding this object": `objgraph.show_growth()`, `objgraph.show_backrefs(obj)`.
- For CPU: `cProfile` (function level), `line_profiler` (line level, third-party), `py-spy` for a running process.
- To go faster: vectorize with NumPy, JIT with Numba (`@njit`), compile hot loops with Cython, use `multiprocessing` for CPU-bound work and `asyncio` for I/O-bound work.

```bash
pip install objgraph line_profiler
python -m cProfile -s cumtime app.py | head -20
kernprof -l -v app.py          # needs @profile on the functions to inspect
```

```python
import sys
import tracemalloc

x = []
print(sys.getrefcount(x))              # 2: the name x plus the argument

tracemalloc.start()
data = [bytes(1000) for _ in range(1000)]
current, peak = tracemalloc.get_traced_memory()
print(current > 900_000)               # True: about 1 MB tracked
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-internals-gc-tuning-leaks-q1", "type": "mcq",
      "prompt": "Why does sys.getrefcount(x) report one more than the number of names you hold?",
      "options": [
        {"id": "a", "text": "The function argument temporarily holds a reference"},
        {"id": "b", "text": "Python always counts objects twice"},
        {"id": "c", "text": "The garbage collector holds one"},
        {"id": "d", "text": "It is a bug"}
      ],
      "correct": "a",
      "explanation": "Passing x as an argument creates a temporary reference for the duration of the call." },
    { "id": "advanced-python-interview-internals-gc-tuning-leaks-q2", "type": "mcq",
      "prompt": "A long-running service's memory keeps growing. What is the most likely cause?",
      "options": [
        {"id": "a", "text": "A global list, dict or cache that keeps references to objects forever"},
        {"id": "b", "text": "Python never frees memory"},
        {"id": "c", "text": "Too many local variables"},
        {"id": "d", "text": "The GC is enabled"}
      ],
      "correct": "a",
      "explanation": "Reachable objects are never collected; look for unbounded containers and use objgraph or tracemalloc to find the holder." },
    { "id": "advanced-python-interview-internals-gc-tuning-leaks-q3", "type": "mcq",
      "prompt": "Which fits a CPU-bound numeric loop best?",
      "options": [
        {"id": "a", "text": "asyncio"},
        {"id": "b", "text": "NumPy vectorization, Numba, Cython or multiprocessing"},
        {"id": "c", "text": "More threads under the GIL"},
        {"id": "d", "text": "gc.disable()"}
      ],
      "correct": "b",
      "explanation": "asyncio and threads help I/O-bound work; CPU-bound work needs compiled/vectorized code or separate processes." }
] }
```

## Key takeaways

- `gc.get_threshold()` (classically `(700, 10, 10)`) controls generational collection; `gc.disable()` leaves refcounting intact but stops cycle collection.
- `__del__` timing is unspecified (PEP 442 only made cyclic finalization safe): use context managers or `weakref.finalize`.
- Leaks are lingering references: find holders with `objgraph`/`tracemalloc`; profile with `cProfile` and `line_profiler`.
- CPU-bound: vectorize, Numba/Cython, `multiprocessing`; I/O-bound: `asyncio`.
$md$, 15, $json$[{"id":"advanced-python-interview-internals-gc-tuning-generations-q1","type":"mcq","correct":"a"},{"id":"advanced-python-interview-internals-gc-tuning-generations-q2","type":"mcq","correct":"b"},{"id":"advanced-python-interview-internals-gc-tuning-del-q1","type":"mcq","correct":"a"},{"id":"advanced-python-interview-internals-gc-tuning-del-q2","type":"mcq","correct":"b"},{"id":"advanced-python-interview-internals-gc-tuning-leaks-q1","type":"mcq","correct":"a"},{"id":"advanced-python-interview-internals-gc-tuning-leaks-q2","type":"mcq","correct":"a"},{"id":"advanced-python-interview-internals-gc-tuning-leaks-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Memory Optimization
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('9611f948-d8bd-544b-ac64-8494c8344d6b', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Memory Optimization', 6, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('cde878ce-2df0-5eae-9306-5373b1cf8837', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '9611f948-d8bd-544b-ac64-8494c8344d6b', 'weakref', 'notes', 0, $md$CPython's primary garbage-collection mechanism is reference counting: every object tracks how many references point to it, and gets freed the instant that count hits zero. A **weak reference**, from the `weakref` module, is a reference that points to an object *without* increasing its reference count — which is exactly the tool for breaking the one case reference counting can't handle on its own: two objects that reference each other.

## The circular-reference problem

```python
class Node:
    def __init__(self, name):
        self.name = name
        self.next = None


a = Node("A")
b = Node("B")
a.next = b
b.next = a  # circular: a -> b -> a

del a
del b
# Neither Node's refcount ever hits zero from these two variables alone —
# each is still held by the other's .next. CPython's cyclic GC eventually
# reclaims this, but only on its own schedule, not immediately.
```

A plain reference count on `a` and `b` never reaches zero here, because each object keeps the other alive. CPython's separate cyclic garbage collector *does* eventually detect and clean up cycles like this — but only on its own generational schedule, not the instant the last external reference disappears. In long-running systems with many such objects, that delay is exactly the kind of thing senior interviews probe: not "will this ever leak" (it won't, permanently) but "do you understand why it isn't cleaned up immediately."

## Breaking the cycle with `weakref.ref`

```python
import weakref


class Node:
    def __init__(self, name):
        self.name = name
        self.next = None


a = Node("A")
b = Node("B")
a.next = weakref.ref(b)  # a weak reference — doesn't increase b's refcount
b.next = weakref.ref(a)  # same for a

# A weakref.ref is callable: call it to get the live object back
print(a.next().name)  # B
print(b.next().name)  # A
```

`a.next` no longer holds a strong reference to `b` — it holds a `weakref.ref` object, which you call like a function to get `b` back (`a.next()` returns `b`, or `None` if `b` has already been garbage collected). Now `a` and `b` only stay alive as long as something *else* holds a strong reference to them; deleting the last strong reference to either one lets ordinary reference counting free it immediately, cycle or not.

## Where this matters in practice

Weak references are the standard tool for caches, observer/listener registries, and parent-child object graphs (a child holding a weak reference back to its parent) — anywhere you want object A to be able to *reach* object B without object A being a reason B stays alive. The next lesson covers `WeakKeyDictionary`/`WeakValueDictionary`, which package this exact pattern into a dict-like container.

## WeakKeyDictionary & WeakValueDictionary

`weakref.ref` (from the previous lesson) is the low-level primitive. `WeakKeyDictionary` and `WeakValueDictionary`, from the same `weakref` module, package it into a dict-like container — the shape you'll actually reach for day to day when attaching extra data to objects you don't own the lifetime of.

### `WeakKeyDictionary`: metadata that disappears with its object

A `WeakKeyDictionary` holds its *keys* weakly. As soon as nothing else in the program references a key, that entry is dropped automatically — no manual cleanup required.

```python
from weakref import WeakKeyDictionary


class Widget:
    def __init__(self, name):
        self.name = name

    def __repr__(self):
        return f"Widget({self.name})"


widget_metadata = WeakKeyDictionary()

widget1 = Widget("Button1")
widget2 = Widget("Button2")

widget_metadata[widget1] = {"color": "blue", "size": "small"}
widget_metadata[widget2] = {"color": "red", "size": "large"}

print(list(widget_metadata.keys()))  # [Widget(Button1), Widget(Button2)]

del widget1  # the only strong reference to widget1 is gone

print(list(widget_metadata.keys()))  # [Widget(Button2)] -- widget1's entry vanished on its own
```

Compare this to a plain `dict`: `widget_metadata[widget1] = ...` in an ordinary dict would itself be a strong reference, keeping `widget1` alive forever even after `del widget1` — a classic accidental memory leak in any long-running cache. `WeakKeyDictionary` sidesteps that by design: the metadata's lifetime is tied *to* the object's lifetime, not the other way around.

### `WeakValueDictionary`: the mirror image

`WeakValueDictionary` does the same thing but on the *value* side — useful for registries where you look objects up by some stable key (an ID, a name) but don't want the registry itself to be the reason those objects stay alive:

```python
from weakref import WeakValueDictionary


class Connection:
    def __init__(self, conn_id):
        self.conn_id = conn_id


active_connections = WeakValueDictionary()

conn = Connection("conn-42")
active_connections["conn-42"] = conn

print("conn-42" in active_connections)  # True

del conn

print("conn-42" in active_connections)  # False -- entry gone once the Connection was freed
```

### Why "keys or values, not both" matters

Both variants only weaken *one* side of the mapping — the other side (the dict's values in `WeakKeyDictionary`, the dict's keys in `WeakValueDictionary`) is held strongly, as normal. This is a deliberate, useful asymmetry: in the widget example, the metadata dict `{"color": "blue", ...}` is a plain value held strongly — it just gets discarded, not weakened, once its weak key disappears. Reach for `WeakKeyDictionary` when you're attaching side-data to objects you don't control the lifetime of (framework objects, third-party instances), and `WeakValueDictionary` when you're building a lookup registry/cache and don't want membership in the cache to be a reason something stays alive.

```knowledge-check
{
  "questions": [
    {
      "id": "weakrefs-memory-weakref-q1",
      "type": "mcq",
      "prompt": "What is the key difference between weakref.ref(obj) and a normal reference to obj?",
      "options": [
        {
          "id": "a",
          "text": "A weak reference is read-only and can't be reassigned"
        },
        {
          "id": "b",
          "text": "A weak reference doesn't increase obj's reference count, so it doesn't keep obj alive by itself"
        },
        {
          "id": "c",
          "text": "A weak reference is faster to dereference than a normal reference"
        },
        {
          "id": "d",
          "text": "A weak reference only works on built-in types"
        }
      ],
      "correct": "b",
      "explanation": "weakref.ref points to an object without contributing to its reference count, so the object can still be garbage collected even while the weak reference exists."
    },
    {
      "id": "weakrefs-memory-weakref-q2",
      "type": "mcq",
      "prompt": "Two objects hold plain (strong) references to each other and nothing else references them. What happens to their reference counts alone (ignoring the cyclic GC)?",
      "options": [
        {
          "id": "a",
          "text": "Both counts immediately drop to zero and the objects are freed"
        },
        {
          "id": "b",
          "text": "Neither count reaches zero, because each object is kept alive by the other's reference"
        },
        {
          "id": "c",
          "text": "Python raises a RecursionError"
        },
        {
          "id": "d",
          "text": "Only one of the two objects is freed"
        }
      ],
      "correct": "b",
      "explanation": "A pure reference cycle never hits a zero refcount through the cycle alone — each object's count is propped up by the other. CPython's separate cyclic GC eventually cleans these up, but not through simple refcounting."
    },
    {
      "id": "weakrefs-memory-weakref-q3",
      "type": "mcq",
      "prompt": "How do you get the actual object back from a weakref.ref instance `r`?",
      "options": [
        {
          "id": "a",
          "text": "r.value"
        },
        {
          "id": "b",
          "text": "r.get()"
        },
        {
          "id": "c",
          "text": "Calling it: r() — returns the object, or None if it's been collected"
        },
        {
          "id": "d",
          "text": "Indexing it: r[0]"
        }
      ],
      "correct": "c",
      "explanation": "weakref.ref objects are callable — calling r() returns the referenced object if it's still alive, or None if it has already been garbage collected."
    },
    {
      "id": "weakrefs-memory-weak-key-dictionary-q1",
      "type": "mcq",
      "prompt": "In a WeakKeyDictionary, what happens to an entry when the last strong reference to its key object is deleted?",
      "options": [
        {
          "id": "a",
          "text": "The entry stays forever until explicitly deleted"
        },
        {
          "id": "b",
          "text": "The entry is automatically removed once the key object is garbage collected"
        },
        {
          "id": "c",
          "text": "A KeyError is raised on the next access"
        },
        {
          "id": "d",
          "text": "The key is replaced with None but the value remains"
        }
      ],
      "correct": "b",
      "explanation": "WeakKeyDictionary holds its keys weakly. Once nothing else references the key object, it's garbage collected and its entry disappears from the dict automatically."
    },
    {
      "id": "weakrefs-memory-weak-key-dictionary-q2",
      "type": "mcq",
      "prompt": "Why would storing widget -> metadata in a plain dict risk a memory leak that WeakKeyDictionary avoids?",
      "options": [
        {
          "id": "a",
          "text": "Plain dicts are slower to look up"
        },
        {
          "id": "b",
          "text": "A plain dict holds keys strongly, so the dict entry itself keeps the widget alive even after all other references to it are deleted"
        },
        {
          "id": "c",
          "text": "Plain dicts can't use custom objects as keys at all"
        },
        {
          "id": "d",
          "text": "Plain dicts automatically duplicate every key"
        }
      ],
      "correct": "b",
      "explanation": "A regular dict's key reference is a strong reference — the widget stays alive as long as it's a key in the dict, even if every other reference to it is gone, which is exactly the leak WeakKeyDictionary is designed to prevent."
    }
  ]
}
```
$md$, 24, $json$[{"id":"weakrefs-memory-weakref-q1","type":"mcq","correct":"b"},{"id":"weakrefs-memory-weakref-q2","type":"mcq","correct":"b"},{"id":"weakrefs-memory-weakref-q3","type":"mcq","correct":"c"},{"id":"weakrefs-memory-weak-key-dictionary-q1","type":"mcq","correct":"b"},{"id":"weakrefs-memory-weak-key-dictionary-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('c328f3b4-b903-5d25-8220-ba18de4584a2', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '9611f948-d8bd-544b-ac64-8494c8344d6b', 'Optimizing Memory with __slots__', 'notes', 1, $md$By default, every instance of a Python class carries its own `__dict__` — a full dictionary — to hold its attributes, even if every instance always has exactly the same fixed set of attribute names. `__slots__` lets you tell Python "this class only ever has these attributes," trading that flexibility for a meaningfully smaller memory footprint per instance.

## The default: every instance gets a `__dict__`

```python
class UserProfile:
    def __init__(self, username, email):
        self.username = username
        self.email = email


u = UserProfile("alice", "alice@mindforge.test")
print(u.__dict__)          # {'username': 'alice', 'email': 'alice@mindforge.test'}
u.extra = "anything goes"  # works fine -- __dict__ accepts new keys freely
print(u.__dict__)
```

That per-instance dict is flexible (you can bolt on `u.extra` at any time) but it isn't free: a dict has its own internal hash table overhead on top of the actual attribute values, and when you're creating millions of instances of a simple data-holding class, that overhead adds up.

## `__slots__`: a fixed, dict-free attribute set

```python
class SlotsUserProfile:
    __slots__ = ["username", "email"]

    def __init__(self, username, email):
        self.username = username
        self.email = email


s = SlotsUserProfile("bob", "bob@mindforge.test")
print(s.username, s.email)  # bob bob@mindforge.test
print(hasattr(s, "__dict__"))  # False -- there is no per-instance dict at all

try:
    s.extra = "not allowed"
except AttributeError as e:
    print(f"blocked: {e}")  # 'SlotsUserProfile' object has no attribute 'extra'
```

Declaring `__slots__ = ["username", "email"]` tells CPython to allocate fixed, fast slots for exactly those two attributes instead of a `__dict__` — and, as a side effect, blocks setting any attribute not named in the list. That restriction is the whole trade: you give up dynamic attribute assignment in exchange for a smaller, faster instance layout.

## Measuring the difference

`memory_profiler`'s `@profile` decorator (covered in the next lesson) is the tool for showing this at scale — but it needs the `mprof`/`python -m memory_profiler` runner, so it won't execute standalone here. The stdlib's own `sys.getsizeof` on a single instance already shows the shape of the difference, even though it only reports one object's shallow size, not the whole instance-plus-dict picture:

```python
import sys

regular = UserProfile("carol", "carol@mindforge.test")
slotted = SlotsUserProfile("carol", "carol@mindforge.test")

print("regular instance:", sys.getsizeof(regular))          # the instance itself
print("regular's __dict__:", sys.getsizeof(regular.__dict__))  # plus a whole dict
print("slotted instance:", sys.getsizeof(slotted))          # no separate dict at all
```

At one instance this looks like a rounding error; multiply it by a million rows loaded from a database or a CSV and the missing per-instance `__dict__` becomes real, measurable memory saved.

## The trade-off

`__slots__` is best reserved for classes you instantiate a lot — data-holding value objects, nodes in a large tree or graph, rows loaded in bulk — not for every class by default. It removes dynamic attribute assignment, it doesn't mix cleanly with multiple inheritance unless every base class also defines (compatible) slots, and a subclass that doesn't itself declare `__slots__` gets a `__dict__` anyway, silently undoing the savings.

```knowledge-check
{
  "questions": [
    {
      "id": "weakrefs-memory-slots-q1",
      "type": "mcq",
      "prompt": "What does declaring __slots__ = [\"username\", \"email\"] prevent?",
      "options": [
        { "id": "a", "text": "Reading the username or email attributes" },
        { "id": "b", "text": "Setting any attribute not named in __slots__, since there's no per-instance __dict__ to hold it" },
        { "id": "c", "text": "Subclassing the class at all" },
        { "id": "d", "text": "Calling __init__ more than once" }
      ],
      "correct": "b",
      "explanation": "__slots__ replaces the per-instance __dict__ with fixed slots for exactly the named attributes, so assigning any other attribute name raises AttributeError."
    },
    {
      "id": "weakrefs-memory-slots-q2",
      "type": "mcq",
      "prompt": "What kind of class benefits most from __slots__?",
      "options": [
        { "id": "a", "text": "A singleton class that's only ever instantiated once" },
        { "id": "b", "text": "A simple, fixed-attribute class instantiated in very large numbers (e.g. millions of rows/nodes)" },
        { "id": "c", "text": "A class that needs to support arbitrary dynamic attributes at runtime" },
        { "id": "d", "text": "An abstract base class that's never instantiated directly" }
      ],
      "correct": "b",
      "explanation": "The memory savings from skipping a per-instance __dict__ are negligible for one object but add up meaningfully at scale — the classic use case is a data-holding class created millions of times."
    },
    {
      "id": "weakrefs-memory-slots-q3",
      "type": "mcq",
      "prompt": "If a subclass of a __slots__ class doesn't declare its own __slots__, what happens?",
      "options": [
        { "id": "a", "text": "It inherits the parent's memory savings automatically with no changes needed" },
        { "id": "b", "text": "It silently gets a __dict__ of its own, undoing the memory savings for that subclass" },
        { "id": "c", "text": "Python raises a TypeError at class-definition time" },
        { "id": "d", "text": "The subclass can no longer be instantiated" }
      ],
      "correct": "b",
      "explanation": "A subclass without its own __slots__ declaration gets a normal __dict__, which quietly defeats the point of the parent's __slots__ for instances of that subclass."
    }
  ]
}
```
$md$, 12, $json$[{"id":"weakrefs-memory-slots-q1","type":"mcq","correct":"b"},{"id":"weakrefs-memory-slots-q2","type":"mcq","correct":"b"},{"id":"weakrefs-memory-slots-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('dfefbab7-94a2-5e64-baf4-fbcc1a57d5f4', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '9611f948-d8bd-544b-ac64-8494c8344d6b', 'memory_profiler', 'notes', 2, $md$Knowing *that* a program uses too much memory is easy — knowing *which line* is responsible is the actual debugging work. `memory_profiler` is a third-party package built for exactly that: line-by-line memory usage inside a specific function.

## The `@profile` decorator (needs its own runner)

```python
# requires: pip install memory-profiler, then run with `python -m memory_profiler script.py`
# (the @profile decorator only activates under that runner -- it can't run standalone)
from memory_profiler import profile


@profile
def my_function():
    a = [i for i in range(100_000)]   # allocates a list of 100k ints
    b = [i * 2 for i in a]            # allocates a second list
    return b


if __name__ == "__main__":
    my_function()
```

Running that under `python -m memory_profiler script.py` prints a line-by-line table: memory usage before and after each line, and how much that line added. That per-line increment is the whole value proposition — a regular profiler tells you which *function* is slow, `memory_profiler` tells you which *line inside* that function is the one allocating memory you didn't expect.

## Getting the same signal from the standard library

`memory_profiler` needs to be installed and run through its own entry point, so it can't execute inside a plain `python file.py` run. The stdlib's `tracemalloc` module covers a lot of the same ground without an extra dependency — it can't attribute cost to individual source lines inside one profiler run the way `memory_profiler` can, but it can snapshot allocations and tell you where they came from:

```python
import tracemalloc

tracemalloc.start()

snapshot_before = tracemalloc.take_snapshot()

a = [i for i in range(100_000)]
b = [i * 2 for i in a]

snapshot_after = tracemalloc.take_snapshot()

top_stats = snapshot_after.compare_to(snapshot_before, "lineno")
for stat in top_stats[:3]:
    print(stat)

tracemalloc.stop()
```

`compare_to` reports the size delta per allocation site (file + line number) between the two snapshots, which is the same "which line grew memory" question `memory_profiler` answers — `tracemalloc` just requires you to bracket the code with explicit snapshots instead of decorating a function.

## When to reach for this

Neither tool is something you run in production continuously — both add real overhead. Reach for line-level memory profiling when a specific function is suspected of a leak or excessive allocation and you've already narrowed the problem down that far (via `sys.getsizeof`, general monitoring, or just watching RSS climb); it's a targeted debugging tool, not a monitoring strategy.

```knowledge-check
{
  "questions": [
    {
      "id": "weakrefs-memory-memory-profiler-q1",
      "type": "mcq",
      "prompt": "What does memory_profiler's @profile decorator give you that a normal time-based profiler doesn't?",
      "options": [
        { "id": "a", "text": "Faster overall function execution" },
        { "id": "b", "text": "A line-by-line breakdown of memory usage inside the decorated function" },
        { "id": "c", "text": "Automatic memory leak fixes" },
        { "id": "d", "text": "CPU usage instead of memory usage" }
      ],
      "correct": "b",
      "explanation": "memory_profiler's @profile output shows memory before/after and the delta for each individual line in the function, pinpointing exactly which line is responsible for an allocation."
    },
    {
      "id": "weakrefs-memory-memory-profiler-q2",
      "type": "mcq",
      "prompt": "Why can't the @profile-decorated example run under plain `python script.py`?",
      "options": [
        { "id": "a", "text": "It's a syntax error in modern Python" },
        { "id": "b", "text": "@profile's line-by-line reporting only activates when run through the `python -m memory_profiler` entry point" },
        { "id": "c", "text": "memory_profiler only works on macOS" },
        { "id": "d", "text": "The function itself has a bug" }
      ],
      "correct": "b",
      "explanation": "memory_profiler's line-by-line output requires its own runner (`python -m memory_profiler` or the `mprof` CLI) to hook into and report per-line memory deltas -- the decorator alone under plain python won't produce that report."
    }
  ]
}
```
$md$, 12, $json$[{"id":"weakrefs-memory-memory-profiler-q1","type":"mcq","correct":"b"},{"id":"weakrefs-memory-memory-profiler-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('9bf76712-b21a-5949-8ea6-212611446507', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '9611f948-d8bd-544b-ac64-8494c8344d6b', 'sys.getsizeof()', 'notes', 3, $md$`sys.getsizeof(obj)` returns the number of bytes an object itself occupies in memory. It's the quickest way to compare the raw size of two objects — and the single most common mistake with it is assuming it accounts for more than it actually does.

## What it measures: shallow size only

```python
import sys

empty_list = []
list_of_ten_ints = [0] * 10
list_of_ten_big_objects = [object()] * 10

print(sys.getsizeof(empty_list))            # base overhead of an empty list
print(sys.getsizeof(list_of_ten_ints))      # bigger -- room for 10 pointers
print(sys.getsizeof(list_of_ten_big_objects))  # same as the ints list!
```

The last two lines report *the same size*, even though one list holds ten small integers and the other holds ten `object()` instances. That's because `getsizeof` on a list only measures the list's own internal array of pointers — not the objects those pointers point to. Ten pointers is ten pointers, regardless of what they point at.

## A concrete "gotcha": 10 million identical references

```python
import sys


class MyClass:
    my_var = "foo"


my_list = [MyClass()] * 10_000_000  # ONE instance, referenced 10 million times

print(len(my_list))               # 10000000
print(sys.getsizeof(my_list))     # roughly the size of 10 million pointers -- not 10 million objects
```

`[MyClass()] * 10_000_000` creates a *single* `MyClass` instance and repeats the same reference ten million times — it does not call `MyClass()` ten million times. `sys.getsizeof(my_list)` reports the size of the list's pointer array (large, but nowhere near "ten million object instances" large), because it never looks past the pointers to measure what they point to. If you actually wanted ten million distinct instances, you'd need `[MyClass() for _ in range(10_000_000)]` — and even then, `getsizeof` on the resulting list would *still* only report the list's own pointer array, not the total size of every instance it points to.

## Getting the deep size instead

When you need the *total* memory a nested structure occupies — a dict of lists, a tree of objects — `getsizeof` alone under-reports it, because it never recurses. You have to walk the structure yourself (or use a library like `pympler.asizeof`) and sum `getsizeof` at every level:

```python
import sys

def deep_size(obj, seen=None):
    """Recursively sum getsizeof over a nested dict/list/tuple structure."""
    seen = seen if seen is not None else set()
    obj_id = id(obj)
    if obj_id in seen:
        return 0
    seen.add(obj_id)

    size = sys.getsizeof(obj)
    if isinstance(obj, dict):
        size += sum(deep_size(k, seen) + deep_size(v, seen) for k, v in obj.items())
    elif isinstance(obj, (list, tuple, set)):
        size += sum(deep_size(item, seen) for item in obj)
    return size


nested = {"a": [1, 2, 3], "b": {"c": [4, 5]}}
print(sys.getsizeof(nested))   # shallow -- just the dict's own overhead
print(deep_size(nested))       # much larger -- recurses into every value
```

```knowledge-check
{
  "questions": [
    {
      "id": "weakrefs-memory-getsizeof-q1",
      "type": "mcq",
      "prompt": "sys.getsizeof([object()] * 10) and sys.getsizeof([0] * 10) report roughly the same size. Why?",
      "options": [
        { "id": "a", "text": "getsizeof always returns a fixed constant regardless of content" },
        { "id": "b", "text": "A list's getsizeof measures its own array of pointers, not the size of the objects those pointers reference" },
        { "id": "c", "text": "object() and 0 happen to be exactly the same size in Python" },
        { "id": "d", "text": "Python caches all small lists to the same memory address" }
      ],
      "correct": "b",
      "explanation": "getsizeof reports shallow size: for a list, that's the overhead of the list object plus its internal array of references, not the total size of whatever those references point to."
    },
    {
      "id": "weakrefs-memory-getsizeof-q2",
      "type": "mcq",
      "prompt": "What does [MyClass()] * 10_000_000 actually create?",
      "options": [
        { "id": "a", "text": "10 million separate MyClass instances" },
        { "id": "b", "text": "One MyClass instance, referenced 10 million times in the list" },
        { "id": "c", "text": "A generator that lazily creates instances on access" },
        { "id": "d", "text": "A MemoryError, since MyClass() can only be called once" }
      ],
      "correct": "b",
      "explanation": "The * operator on a list repeats the same object reference; MyClass() is called exactly once, and the resulting single instance is referenced 10 million times."
    },
    {
      "id": "weakrefs-memory-getsizeof-q3",
      "type": "mcq",
      "prompt": "How do you measure the total memory of a nested structure (e.g. a dict of lists), given that getsizeof doesn't recurse?",
      "options": [
        { "id": "a", "text": "sys.getsizeof always recurses automatically for dicts and lists" },
        { "id": "b", "text": "Walk the structure yourself, summing getsizeof at every level (or use a library like pympler.asizeof)" },
        { "id": "c", "text": "It's impossible to measure nested structures in Python" },
        { "id": "d", "text": "Call sys.getsizeof(obj, deep=True)" }
      ],
      "correct": "b",
      "explanation": "getsizeof only measures one object's shallow size. Getting a true total for a nested structure requires recursing through it yourself (tracking visited ids to avoid double-counting shared references) or using a dedicated deep-size library."
    }
  ]
}
```
$md$, 10, $json$[{"id":"weakrefs-memory-getsizeof-q1","type":"mcq","correct":"b"},{"id":"weakrefs-memory-getsizeof-q2","type":"mcq","correct":"b"},{"id":"weakrefs-memory-getsizeof-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('0938b850-0662-5f5c-8023-51295e46d69a', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '9611f948-d8bd-544b-ac64-8494c8344d6b', 'Memory & Resource Anti-Patterns in Async Services', 'notes', 4, $md$Long-running async services rarely fail from one big bug. They bloat from many small habits: too many copies alive at once, caches that never evict, tasks nobody tracks. This lesson condenses the common culprits into five themes you can name in an interview and check for in a code review.

## Allocation and lifetime

Memory peaks come from objects that live longer, or exist in more copies, than necessary.

- **Build expensive objects inside the concurrency gate.** If you create a large string or rendered prompt *before* acquiring a semaphore, N tasks hold N copies at once. Create it after, so at most `limit` copies exist.
- **`del` large objects after last use**, especially before an `await`; a local stays alive until the scope ends even if it is never read again.
- **Do not accumulate everything, then serialize.** Objects and their serialized bytes coexist at peak. Serialize incrementally and drop the source.
- **Avoid chains of string copies.** `s = s[:n]; s = s[:m]; s += tail` makes three objects; compute the cut position on the original (e.g. `end = s.rfind(pattern, 0, end)`) and slice once.
- **Buffer and copy coexist.** `buf.getvalue()` returns a copy while `buf` still holds the original. `del buf` right after (same for `StringIO`, `BytesIO`); `memoryview(buf.getbuffer())` reads the bytes without copying.
- **Render intermediates outlive the bytes.** A python-docx `Document` or a reportlab story list stays alive while you extract its bytes; `del` it (or end its scope) before reading the bytes out, so the object tree and the output are not both resident.

```python
import asyncio

async def render(i):
    return "x" * 1_000_000  # stand-in for an expensive rendered object

async def worker(i, gate, results):
    async with gate:                 # build inside the gate: at most 2 live at once
        payload = await render(i)
        results.append(len(payload))
        del payload                  # release before the slot is freed

async def main():
    gate = asyncio.Semaphore(2)
    results = []
    await asyncio.gather(*(worker(i, gate, results) for i in range(6)))
    print(results)

asyncio.run(main())  # [1000000, 1000000, 1000000, 1000000, 1000000, 1000000]
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-async-memory-antipatterns-q1",
      "type": "mcq",
      "prompt": "Why should an expensive object be built inside a semaphore block rather than before it?",
      "options": [
        { "id": "a", "text": "Otherwise every waiting task already holds its own copy, so peak memory scales with total tasks, not the limit" },
        { "id": "b", "text": "Semaphores free memory automatically on release" },
        { "id": "c", "text": "It makes the object immutable" },
        { "id": "d", "text": "Python forbids allocation outside async with" }
      ],
      "correct": "a",
      "explanation": "The gate bounds concurrency only for code inside it; anything built earlier exists once per task."
    },
    {
      "id": "performance-testing-async-memory-antipatterns-q2",
      "type": "mcq",
      "prompt": "After `data = buf.getvalue()`, what keeps peak memory high?",
      "options": [
        { "id": "a", "text": "`getvalue()` returns a view, not a copy" },
        { "id": "b", "text": "The buffer still holds the original while `data` is a second copy" },
        { "id": "c", "text": "Strings are always cached forever" },
        { "id": "d", "text": "The garbage collector is disabled in async code" }
      ],
      "correct": "b",
      "explanation": "Two copies coexist until you `del buf` (or let it leave scope)."
    }
  ]
}
```

## Caching without bounds

A cache is a deliberate memory leak unless it has a limit and a lifecycle.

- **Unbounded dict caches** grow forever; add a max size and eviction (or a TTL).
- **`@lru_cache` without a deliberate `maxsize`**: the default is 128, which hides intent. A zero-argument function only needs `maxsize=1`.
- **Module-level caches never cleared** accumulate every request's data. Scope the cache to the request or task, or clear it at the boundary.

```python
from functools import lru_cache

@lru_cache(maxsize=1)           # zero-arg config loader: one slot is enough
def load_config():
    return {"region": "ap-southeast-1"}

print(load_config() is load_config())  # True
print(load_config.cache_info().maxsize)  # 1
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-async-memory-antipatterns-q3",
      "type": "mcq",
      "prompt": "A module-level dict is filled on every request and never cleared. What is the problem?",
      "options": [
        { "id": "a", "text": "It makes requests slower only on the first call" },
        { "id": "b", "text": "It accumulates data from every request and grows without bound" },
        { "id": "c", "text": "Python deletes it automatically after each request" },
        { "id": "d", "text": "It is thread-unsafe but memory-neutral" }
      ],
      "correct": "b",
      "explanation": "Module globals live for the process lifetime, so unbounded growth is a leak. Clear it per task or bound it."
    }
  ]
}
```

## Concurrency mistakes in asyncio

- **Creating all coroutines up front and gating late.** `as_completed([f(x) for x in items])` creates every coroutine immediately; any setup before the semaphore runs N times in parallel. Move setup inside the gated section.
- **Fire-and-forget `asyncio.create_task`.** The event loop keeps only a weak reference to tasks, so an untracked task can be garbage-collected mid-flight and is dropped at shutdown. Await it, or hold a reference and discard it when done.
- **`asyncio.get_event_loop()`** is deprecated outside a running loop; inside async code use `asyncio.get_running_loop()`.
- **A new client or connection pool per request.** Under load that is N pools and N TCP connections alive together. Share one client for the process: less RAM and fewer TCP connections.

```python
import asyncio

background = set()

def spawn(coro):
    task = asyncio.create_task(coro)
    background.add(task)                    # strong reference keeps it alive
    task.add_done_callback(background.discard)
    return task

async def job():
    await asyncio.sleep(0)
    return "done"

async def main():
    task = spawn(job())
    print(await task)       # done
    print(len(background))  # 0

asyncio.run(main())
```

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-async-memory-antipatterns-q4",
      "type": "mcq",
      "prompt": "Why keep a reference to a task created with `asyncio.create_task`?",
      "options": [
        { "id": "a", "text": "Tasks only run when referenced by a variable name" },
        { "id": "b", "text": "The loop holds tasks weakly, so an unreferenced task can be garbage-collected before it finishes" },
        { "id": "c", "text": "It makes the task run on another thread" },
        { "id": "d", "text": "References are needed to cancel the event loop" }
      ],
      "correct": "b",
      "explanation": "Keep the task in a set (and discard on completion), or await it, so it is not collected mid-flight."
    },
    {
      "id": "performance-testing-async-memory-antipatterns-q5",
      "type": "mcq",
      "prompt": "Creating a new HTTP client for every request in a high-traffic service mainly causes what?",
      "options": [
        { "id": "a", "text": "Better isolation with no cost" },
        { "id": "b", "text": "Many clients and connections alive at peak concurrency, wasting RAM and sockets" },
        { "id": "c", "text": "Automatic connection reuse" },
        { "id": "d", "text": "A deprecation warning" }
      ],
      "correct": "b",
      "explanation": "Share one client or pool so connections are reused and memory stays flat."
    }
  ]
}
```

## I/O and loading

- **Open a file once per call**, pass the handle down, and close after the last use, instead of reopening it in each helper.
- **Do not read a whole file for metadata.** Use lazy or streaming reads (first page, header) when the format allows.
- **Do not define classes or run imports inside hot functions.** The body re-executes on every call. Move it to module level or a lazy singleton.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-async-memory-antipatterns-q6",
      "type": "mcq",
      "prompt": "You only need a PDF's page count. What is the resource-friendly approach?",
      "options": [
        { "id": "a", "text": "Read the entire file into memory, then count" },
        { "id": "b", "text": "Open it separately in every helper function" },
        { "id": "c", "text": "Use a lazy or streaming read that touches only the header or metadata" },
        { "id": "d", "text": "Convert it to a string first" }
      ],
      "correct": "c",
      "explanation": "Reading less data means lower peak memory and faster responses."
    }
  ]
}
```

## Process lifetime

CPython's allocator often keeps freed memory in its own pools, so the process footprint does not shrink after one huge task even though the objects are gone. Two practical consequences:

- **Recycle workers** after N tasks (for example Celery's `--max-tasks-per-child`) so the OS reclaims the bloated heap.
- **Never attach per-task data to long-lived service objects.** Parsed results or rendered bytes stored on a process-lifetime instance are a leak; keep them in local variables.

```knowledge-check
{
  "questions": [
    {
      "id": "performance-testing-async-memory-antipatterns-q7",
      "type": "mcq",
      "prompt": "A worker's memory stays high after a single huge task finishes and the objects are freed. What is a standard mitigation?",
      "options": [
        { "id": "a", "text": "Call `gc.collect()` after every line" },
        { "id": "b", "text": "Recycle the worker process after a set number of tasks" },
        { "id": "c", "text": "Switch to global variables" },
        { "id": "d", "text": "Increase the cache `maxsize`" }
      ],
      "correct": "b",
      "explanation": "Freed memory may stay in Python's allocator pools; restarting the worker returns it to the OS."
    }
  ]
}
```
$md$, 12, $json$[{"id":"performance-testing-async-memory-antipatterns-q1","type":"mcq","correct":"a"},{"id":"performance-testing-async-memory-antipatterns-q2","type":"mcq","correct":"b"},{"id":"performance-testing-async-memory-antipatterns-q3","type":"mcq","correct":"b"},{"id":"performance-testing-async-memory-antipatterns-q4","type":"mcq","correct":"b"},{"id":"performance-testing-async-memory-antipatterns-q5","type":"mcq","correct":"b"},{"id":"performance-testing-async-memory-antipatterns-q6","type":"mcq","correct":"c"},{"id":"performance-testing-async-memory-antipatterns-q7","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Concurrency & Parallelism
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Concurrency & Parallelism', 7, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('6733d008-be77-5a1a-82a0-4637f0918fe9', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'The Global Interpreter Lock (GIL)', 'notes', 0, $md$The **Global Interpreter Lock (GIL)** is a single mutex inside CPython that ensures only one thread executes Python bytecode at any instant — even on a machine with 16 cores, and even with 16 Python threads running. It exists because CPython's reference counting (every object's refcount incremented/decremented on almost every operation) is not thread-safe by default; wrapping every single refcount update in its own lock would be correct but brutally slow, so CPython instead takes one coarse lock around bytecode execution itself.

## Seeing it in action

```python
import threading
import time

def cpu_task():
    total = 0
    for _ in range(10**7):
        total += 1

threads = [threading.Thread(target=cpu_task) for _ in range(4)]

start = time.time()
for t in threads:
    t.start()
for t in threads:
    t.join()

print(f"4 threads, CPU-bound: {time.time() - start:.2f}s")
# Roughly the SAME as running cpu_task() four times sequentially —
# the GIL means only one thread's bytecode runs at a time.
```

Run that against a single-threaded loop of the same total work and the wall-clock time is nearly identical — the four threads never actually run in parallel on separate cores; they take turns holding the GIL, switching every so often (CPython's scheduler periodically forces a switch so no thread starves).

## What the GIL does and doesn't affect

- **CPU-bound work on threads: no speedup.** Pure computation (tight loops, number crunching) doesn't benefit from more `threading.Thread`s, because only one thread's bytecode ever runs at once. This is the single most common threading mistake: reaching for `threading` to parallelize CPU work and being confused why it isn't faster.
- **IO-bound work on threads: real speedup.** A thread blocked on a network call, disk read, or `time.sleep` **releases the GIL** while waiting, letting another thread run. This is why threads are still the right tool for concurrent downloads, database queries, or file I/O.
- **Not every runtime or library is bound.** NumPy and Pandas release the GIL inside their C code; Jython and IronPython have no GIL; PyPy has one (like CPython).
- **Multiprocessing is unaffected.** Each process gets its own Python interpreter, its own memory space, and its own GIL — the next lesson covers this as the actual way to get CPU-bound parallelism in Python.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-gil-q1",
      "type": "mcq",
      "prompt": "Why does CPython have a Global Interpreter Lock at all?",
      "options": [
        { "id": "a", "text": "To make Python syntax simpler" },
        { "id": "b", "text": "To keep reference counting (CPython's memory management) thread-safe without locking every individual object" },
        { "id": "c", "text": "To prevent developers from using multiprocessing" },
        { "id": "d", "text": "It's a historical accident with no technical reason" }
      ],
      "correct": "b",
      "explanation": "CPython uses reference counting for memory management. A single coarse lock around bytecode execution keeps refcount updates safe without the overhead of per-object locking."
    },
    {
      "id": "concurrency-gil-q2",
      "type": "mcq",
      "prompt": "Four Python threads run a tight CPU-bound loop on an 8-core machine. What speedup should you expect over one thread doing the same total work?",
      "options": [
        { "id": "a", "text": "Roughly 4x, since threads run independently" },
        { "id": "b", "text": "Roughly 8x, using all available cores" },
        { "id": "c", "text": "Essentially no speedup — only one thread executes Python bytecode at a time under the GIL" },
        { "id": "d", "text": "It depends only on available RAM, not cores" }
      ],
      "correct": "c",
      "explanation": "The GIL means CPU-bound Python threads take turns, not run in parallel — total wall-clock time for the same total work is roughly unchanged versus doing it in one thread."
    }
  ]
}
```
$md$, 18, $json$[{"id":"concurrency-gil-q1","type":"mcq","correct":"b"},{"id":"concurrency-gil-q2","type":"mcq","correct":"c"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('b02cb7da-aa42-57a2-8f82-3374e8ddef6a', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Concurrency vs Parallelism', 'notes', 1, $md$These two words get used interchangeably in casual conversation, but they describe different things, and Python gives you distinct tools for each.

## Concurrency: managing multiple tasks, not necessarily running them simultaneously

**Concurrency** is about *structure* — dealing with more than one task over the same time period, interleaving progress on each, without requiring them to literally execute at the same instant. A single CPU core running two Python threads is concurrent: it switches between them, making progress on both, but only ever runs one at any given nanosecond.

## Parallelism: actually running at the same time

**Parallelism** is about *execution* — tasks genuinely running simultaneously, which requires multiple independent execution units: multiple CPU cores, or multiple processes.

```python
# Concurrent (interleaved, single core, GIL-limited) — good for IO-bound work
import threading, time

def fetch(name):
    time.sleep(1)  # simulates waiting on a network call
    print(f"{name} done")

threads = [threading.Thread(target=fetch, args=(f"req-{i}",)) for i in range(3)]
for t in threads: t.start()
for t in threads: t.join()
# All 3 finish in ~1s total, not 3s — while one waits on I/O, another runs.
# This is concurrency: interleaved progress, not necessarily simultaneous execution.
```

```python
# Parallel (separate processes, separate GILs, separate cores) — good for CPU-bound work
from multiprocessing import Process

def crunch(n):
    total = sum(i * i for i in range(n))

if __name__ == "__main__":
    procs = [Process(target=crunch, args=(10**7,)) for _ in range(4)]
    for p in procs: p.start()
    for p in procs: p.join()
    # These 4 processes can genuinely run on 4 different cores at once —
    # this is parallelism.
```

## Python's tools, mapped to the right job

| Tool | Concurrent? | Parallel? | Best for |
|---|---|---|---|
| `threading` | Yes | No (GIL-limited) | IO-bound: network, disk, DB calls |
| `asyncio` | Yes | No | IO-bound, especially many thousands of connections |
| `multiprocessing` | Yes | Yes (separate GILs) | CPU-bound: computation, image/data processing |

The recurring interview trap is reaching for `threading` on CPU-bound work expecting parallelism, or reaching for `multiprocessing` on IO-bound work and paying process-startup overhead for no benefit. Matching the tool to whether the bottleneck is *waiting* (threads/asyncio) or *computing* (processes) is the actual skill being tested.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-concurrency-vs-parallelism-q1",
      "type": "mcq",
      "prompt": "Two threads interleave on a single core, each making progress but never executing at the exact same instant. Is this concurrent, parallel, both, or neither?",
      "options": [
        { "id": "a", "text": "Concurrent only — structured to handle multiple tasks over the same period, without simultaneous execution" },
        { "id": "b", "text": "Parallel only" },
        { "id": "c", "text": "Both concurrent and parallel" },
        { "id": "d", "text": "Neither — a single core can't do either" }
      ],
      "correct": "a",
      "explanation": "Concurrency is about structure/interleaving; parallelism specifically requires simultaneous execution, which needs multiple cores or processes. A single core with interleaved threads is concurrent but not parallel."
    },
    {
      "id": "concurrency-concurrency-vs-parallelism-q2",
      "type": "mcq",
      "prompt": "Which Python tool should you reach for to genuinely parallelize a CPU-bound computation across cores?",
      "options": [
        { "id": "a", "text": "threading, since threads are lightweight" },
        { "id": "b", "text": "asyncio, since it handles many tasks efficiently" },
        { "id": "c", "text": "multiprocessing, since each process gets its own interpreter, memory, and GIL, enabling true multi-core execution" },
        { "id": "d", "text": "None — Python cannot parallelize CPU-bound work" }
      ],
      "correct": "c",
      "explanation": "threading and asyncio are both limited to one core's worth of Python bytecode execution at a time due to the GIL. multiprocessing sidesteps this entirely by giving each process its own GIL."
    }
  ]
}
```
$md$, 12, $json$[{"id":"concurrency-concurrency-vs-parallelism-q1","type":"mcq","correct":"a"},{"id":"concurrency-concurrency-vs-parallelism-q2","type":"mcq","correct":"c"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('8b7f105c-26f2-523b-86eb-084c333b1f76', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Multithreading', 'notes', 2, $md$Threads share the same process memory space and are lightweight to create — and because a thread blocked on I/O releases the GIL, threading is Python's go-to tool for running many blocking operations (network requests, file reads, DB queries) concurrently.

## Manual threads

```python
import threading
import time

def download(url):
    print(f"Starting download: {url}")
    time.sleep(2)  # simulates network wait — GIL is released during this
    print(f"Finished download: {url}")

urls = ["url1", "url2", "url3"]

threads = []
for url in urls:
    t = threading.Thread(target=download, args=(url,))
    threads.append(t)
    t.start()

for t in threads:
    t.join()  # block until every thread finishes

print("All downloads completed")
# Total time: ~2s (all three overlap), not 6s (sequential)
```

`.start()` launches the thread; `.join()` blocks the calling thread until it finishes. Forgetting to `.join()` doesn't crash anything, but it means your program can exit (or move on) before background threads finish their work.

## The preferred pattern: `ThreadPoolExecutor`

Manually managing a list of `Thread` objects, starting them, and joining them is boilerplate that's easy to get subtly wrong (leaking threads, not propagating exceptions). `concurrent.futures.ThreadPoolExecutor` manages a fixed pool of worker threads for you:

```python
from concurrent.futures import ThreadPoolExecutor
import time

def download(url):
    print(f"Downloading: {url}")
    time.sleep(2)
    print(f"Finished: {url}")

urls = ["url1", "url2", "url3"]

with ThreadPoolExecutor() as executor:
    executor.map(download, urls)
# The pool is automatically joined and cleaned up when the `with` block exits
```

`ThreadPoolExecutor` also gives you `.submit()` for individual tasks with real `Future` objects (so you can catch exceptions raised inside a thread, which manual `Thread` objects silently swallow unless you check `.exception()` yourself), and it reuses a bounded number of worker threads instead of spawning one OS thread per task — important once you're launching hundreds of concurrent requests rather than three.

## When threading is (and isn't) the right call

Threading shines specifically when a task spends most of its time **waiting**, not computing — an HTTP request, a database round-trip, reading a large file from a slow disk. During that wait, the GIL is released and other threads run. The moment the work becomes CPU-bound (parsing, hashing, numeric computation), threading stops helping — see the GIL lesson — and `multiprocessing` becomes the right tool instead.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-multithreading-q1",
      "type": "mcq",
      "prompt": "Why does time.sleep(2) inside a thread allow other threads to make progress, despite the GIL?",
      "options": [
        { "id": "a", "text": "time.sleep() explicitly releases the GIL while the thread is blocked" },
        { "id": "b", "text": "sleep() runs outside the GIL's scope entirely by using a separate interpreter" },
        { "id": "c", "text": "The GIL doesn't apply to the first thread started" },
        { "id": "d", "text": "sleep() disables the GIL globally for the process" }
      ],
      "correct": "a",
      "explanation": "I/O and blocking calls like sleep() release the GIL while waiting, which is exactly why threading helps for I/O-bound work: other threads get to run Python bytecode during that wait."
    },
    {
      "id": "concurrency-multithreading-q2",
      "type": "mcq",
      "prompt": "What's the main practical advantage of ThreadPoolExecutor over manually creating and joining Thread objects?",
      "options": [
        { "id": "a", "text": "It bypasses the GIL entirely" },
        { "id": "b", "text": "It manages a bounded pool of reusable worker threads and handles cleanup/joining automatically, avoiding the boilerplate and pitfalls of manual thread management" },
        { "id": "c", "text": "It makes threads run in parallel on separate cores" },
        { "id": "d", "text": "It's required for any thread that uses time.sleep()" }
      ],
      "correct": "b",
      "explanation": "ThreadPoolExecutor manages a fixed-size pool, reuses threads across tasks, exposes Future objects for exception handling, and automatically joins on context-manager exit — none of which manual Thread management gives you for free."
    }
  ]
}
```
$md$, 18, $json$[{"id":"concurrency-multithreading-q1","type":"mcq","correct":"a"},{"id":"concurrency-multithreading-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('0d7b5537-0852-5349-9442-c4bc4acf79c8', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Multiprocessing', 'notes', 3, $md$Where threads share one interpreter and one GIL, `multiprocessing` launches separate **OS processes**, each running its own full Python interpreter with its own memory space and its own GIL. That's how Python achieves true parallelism: four processes on a four-core machine really can execute Python bytecode simultaneously, because there's no single lock shared between them.

## Basic process creation

```python
from multiprocessing import Process
import os

def worker(name):
    print(f"Process {name} is running in process ID: {os.getpid()}")

if __name__ == "__main__":
    p1 = Process(target=worker, args=("A",))
    p2 = Process(target=worker, args=("B",))

    p1.start()
    p2.start()

    p1.join()
    p2.join()

    print("Both processes finished")
```

Notice the `if __name__ == "__main__":` guard — this is **not optional** on Windows and macOS (which use the `spawn` start method): child processes re-import your script's module to set themselves up, and without the guard, each child would try to spawn its own children recursively. `os.getpid()` printed from each worker confirms they're genuinely separate OS processes, not threads inside one.

## The cost of true parallelism

Multiprocessing isn't free:

- **Startup overhead** — spawning a new process (and, with `spawn`, re-importing your module in it) is far slower than starting a thread.
- **No shared memory by default** — each process has its own address space, so a global variable set in the parent is invisible to a child; passing data in or out means serializing it (`pickle`, by default) across a pipe, or using the explicit shared-memory primitives covered in a later lesson.
- **Higher per-task memory** — each process carries its own copy of the interpreter and any imported modules.

## Where it wins

For CPU-bound work — numeric computation, image processing, parsing large amounts of data, anything where the bottleneck is the CPU actually crunching, not waiting — `multiprocessing` is the only standard-library tool that scales with core count. The trade-off is real, though: for lightweight, short-lived, or IO-bound tasks, the process-startup overhead alone can make `multiprocessing` slower than `threading` or plain sequential code. Choosing between them is a bottleneck question — profile first, don't guess.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-multiprocessing-q1",
      "type": "mcq",
      "prompt": "Why can multiprocessing achieve true parallelism on multiple cores when threading cannot?",
      "options": [
        { "id": "a", "text": "Each process has its own interpreter, memory space, and GIL — there's no single shared lock limiting them to one at a time" },
        { "id": "b", "text": "Processes don't use bytecode, they compile to machine code directly" },
        { "id": "c", "text": "multiprocessing disables the GIL globally for the whole program" },
        { "id": "d", "text": "Processes are just faster threads" }
      ],
      "correct": "a",
      "explanation": "Threads within one process share a single GIL. Each multiprocessing.Process is a separate OS process with its own interpreter and GIL, so multiple processes can genuinely execute Python bytecode simultaneously on separate cores."
    },
    {
      "id": "concurrency-multiprocessing-q2",
      "type": "mcq",
      "prompt": "Why is `if __name__ == \"__main__\":` required around Process creation on Windows/macOS?",
      "options": [
        { "id": "a", "text": "It's a style convention with no functional effect" },
        { "id": "b", "text": "Child processes re-import the script to set themselves up; without the guard, each child would try to spawn its own children recursively" },
        { "id": "c", "text": "It's required only when using more than 2 processes" },
        { "id": "d", "text": "It suppresses print statements in child processes" }
      ],
      "correct": "b",
      "explanation": "The 'spawn' start method (default on Windows/macOS) re-imports the launching module in each child process. Without the __main__ guard, top-level Process(...).start() calls would re-run on import, causing runaway recursive process creation."
    }
  ]
}
```
$md$, 18, $json$[{"id":"concurrency-multiprocessing-q1","type":"mcq","correct":"a"},{"id":"concurrency-multiprocessing-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('31ac7149-66ed-5b58-96ab-d0e37c4874cb', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Race Conditions (Multiprocessing & Multithreading)', 'notes', 4, $md$A **race condition** happens when two or more threads or processes read, modify, and write the same shared data at the same time, and the final result depends on the unpredictable order in which those steps happen to interleave. It's one of the most common sources of "works on my machine, fails in production once in a while" bugs, because the outcome isn't wrong every time — just non-deterministically wrong.

## Reproducing one

```python
import multiprocessing

def increment(n):
    for _ in range(100_000):
        n.value += 1   # NOT atomic: read, add 1, write back — three separate steps

if __name__ == "__main__":
    number = multiprocessing.Value("i", 0)
    p1 = multiprocessing.Process(target=increment, args=(number,))
    p2 = multiprocessing.Process(target=increment, args=(number,))

    p1.start()
    p2.start()
    p1.join()
    p2.join()

    print(number.value)  # Expected 200000 — actual result varies, usually LESS
```

`n.value += 1` looks like one operation but is really three: read the current value, add 1, write the result back. If process 1 reads `n.value` as `50`, then process 2 also reads it as `50` before process 1 has written `51` back, both processes compute `51` and one of the two increments is silently lost. Run this script multiple times and you'll get a different (and always ≤ 200,000) final value — that non-determinism is the defining symptom of a race condition.

## Fixing it with a lock

```python
import multiprocessing

def increment(n, lock):
    for _ in range(100_000):
        with lock:          # only one process executes this block at a time
            n.value += 1

if __name__ == "__main__":
    number = multiprocessing.Value("i", 0)
    lock = multiprocessing.Lock()

    p1 = multiprocessing.Process(target=increment, args=(number, lock))
    p2 = multiprocessing.Process(target=increment, args=(number, lock))

    p1.start()
    p2.start()
    p1.join()
    p2.join()

    print(number.value)  # Always exactly 200000
```

`multiprocessing.Lock()` (and `threading.Lock()` for the thread equivalent) turns the read-modify-write sequence into a **critical section**: only one process/thread can be inside the `with lock:` block at a time, so the interleaving that caused lost updates becomes impossible. The cost is serialization — the two processes are no longer actually running that increment loop concurrently, they're taking turns for that specific operation.

## The general shape of the fix

Locks are the most common tool, but the same idea shows up as semaphores (allow N concurrent holders instead of 1), `RLock` (a lock a single thread can acquire multiple times, for recursive code), and higher-level structures like queues that make sharing state explicit instead of implicit. The underlying principle is always the same: identify the smallest region of code that touches shared, mutable state, and make sure only one execution context is inside it at any instant.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-race-conditions-q1",
      "type": "mcq",
      "prompt": "Why does `n.value += 1` cause lost updates when two processes run it concurrently without a lock?",
      "options": [
        { "id": "a", "text": "It's really three separate steps (read, add, write) — another process can read the stale value between this process's read and write" },
        { "id": "b", "text": "multiprocessing.Value doesn't support integers" },
        { "id": "c", "text": "Python caches += operations and applies them out of order" },
        { "id": "d", "text": "It only fails when more than 2 processes are used" }
      ],
      "correct": "a",
      "explanation": "+= on a shared value is read-modify-write, not atomic. If two processes interleave between the read and the write, one process's update can be silently overwritten by the other's stale read."
    },
    {
      "id": "concurrency-race-conditions-q2",
      "type": "mcq",
      "prompt": "What does wrapping n.value += 1 in `with lock:` actually guarantee?",
      "options": [
        { "id": "a", "text": "That the increment runs faster" },
        { "id": "b", "text": "That only one process/thread can execute that block at a time, making the read-modify-write sequence atomic with respect to other holders of the same lock" },
        { "id": "c", "text": "That the value is backed up to disk" },
        { "id": "d", "text": "That both processes run the loop simultaneously without interference" }
      ],
      "correct": "b",
      "explanation": "A lock serializes access to the critical section — whichever process/thread acquires it first finishes its read-modify-write before the other can start, eliminating the interleaving that caused lost updates."
    }
  ]
}
```
$md$, 18, $json$[{"id":"concurrency-race-conditions-q1","type":"mcq","correct":"a"},{"id":"concurrency-race-conditions-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('00cb0ae3-f022-5533-932f-79f6ff7b7837', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Shared Memory in Multiprocessing', 'notes', 5, $md$Processes don't share memory by default — that isolation is exactly what makes multiprocessing safe from the GIL and gives each process its own interpreter. But isolation also means a plain module-level variable set in the parent process is simply invisible to a child: the child got its own independent copy (via `fork`) or none at all (via `spawn`), not a live view of the same memory. When processes genuinely need to share and update the same piece of state, that sharing has to be explicit.

## `multiprocessing.Value`: an explicitly shared primitive

```python
from multiprocessing import Process, Value

def increment(shared_value):
    with shared_value.get_lock():  # Value ships with its own built-in lock
        shared_value.value += 1

if __name__ == "__main__":
    shared_value = Value("i", 0)  # 'i' = signed int, backed by shared OS memory
    processes = [Process(target=increment, args=(shared_value,)) for _ in range(5)]

    for p in processes:
        p.start()
    for p in processes:
        p.join()

    print(shared_value.value)  # 5
```

`Value("i", 0)` allocates a block of memory in a shared-memory segment that every child process maps into its own address space — unlike a normal object, writes from one process are genuinely visible to the others. `.get_lock()` returns the `Value`'s own built-in lock (equivalent to creating a separate `Lock()` and passing it alongside, as in the race-conditions lesson), so `with shared_value.get_lock():` protects the read-modify-write the same way an explicit lock would.

## `multiprocessing.Array`: the same idea for sequences

`multiprocessing.Array("i", [0, 0, 0, 0, 0])` is `Value`'s sibling for fixed-size sequences of a single type — same type-code system as the `array` module, same shared-memory backing, same need for explicit locking around any read-modify-write sequence.

## Why this is always explicit in Python

Unlike languages where threads (or even processes, via certain OS mechanisms) share memory by default and you have to opt *out* with isolation, Python's `multiprocessing` defaults to isolation and makes sharing something you opt *into*, deliberately, through `Value`/`Array` (for simple types) or `Manager` objects (for shared dicts, lists, and more complex structures, at higher overhead since they proxy access through a server process). This is a design choice, not an accident: shared mutable state is exactly where race conditions live, so Python makes you name the shared thing explicitly and think about locking it, rather than making sharing the invisible default.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-shared-memory-q1",
      "type": "mcq",
      "prompt": "A parent process sets a plain module-level variable to 5 before starting a child Process. What does the child see?",
      "options": [
        { "id": "a", "text": "5 — child processes automatically inherit the parent's live memory" },
        { "id": "b", "text": "Not a live, shared view of that variable — processes don't share memory by default; only explicit constructs like Value/Array are actually shared" },
        { "id": "c", "text": "An error, since plain variables can't be accessed in child processes at all" },
        { "id": "d", "text": "0, always, regardless of what the parent set" }
      ],
      "correct": "b",
      "explanation": "Process isolation means ordinary variables aren't shared — only multiprocessing.Value, Array, or Manager-backed objects are backed by shared memory that every process can see updates to."
    },
    {
      "id": "concurrency-shared-memory-q2",
      "type": "mcq",
      "prompt": "Why does the example still call shared_value.get_lock() even though multiprocessing.Value is explicitly shared?",
      "options": [
        { "id": "a", "text": "Being shared only means the memory is visible across processes — it doesn't make read-modify-write sequences atomic, so a lock is still needed to prevent race conditions" },
        { "id": "b", "text": "get_lock() is required just to read the .value attribute" },
        { "id": "c", "text": "It's unnecessary boilerplate left over from older Python versions" },
        { "id": "d", "text": "Value objects require re-locking after every process starts" }
      ],
      "correct": "a",
      "explanation": "Shared visibility and atomicity are separate concerns. Multiple processes can still race on a shared Value's read-modify-write cycle exactly like the unshared example in the race-conditions lesson — get_lock() prevents that."
    }
  ]
}
```
$md$, 18, $json$[{"id":"concurrency-shared-memory-q1","type":"mcq","correct":"b"},{"id":"concurrency-shared-memory-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('343487da-2e28-5527-a8a6-4f53acaa0236', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Multiprocessing with `Queue`', 'notes', 6, $md$Each `multiprocessing.Process` has its own memory space — unlike threads, processes can't share plain Python objects directly. `multiprocessing.Queue` is the standard way to move data safely between them: it pickles objects on the sending side, ships them through an OS pipe, and unpickles them on the receiving side, so it works as inter-process communication without any manual locking on your part.

## A multi-stage processing pipeline

Chaining several processes through queues builds a pipeline: each stage reads from one queue and writes to the next.

```python
from multiprocessing import Process, Queue

def producer(q1):
    for x in [1, 2, 3]:
        print("Producer:", x)
        q1.put(x)
    q1.put(None)  # sentinel: tells the next stage there's no more input

def add_one(q1, q2):
    while True:
        x = q1.get()
        if x is None:
            q2.put(None)  # forward the sentinel downstream
            break
        y = x + 1
        print("Add one:", y)
        q2.put(y)

def multiply(q2):
    while True:
        x = q2.get()
        if x is None:
            break
        print("Multiply:", x * 5)

if __name__ == "__main__":
    q1 = Queue()
    q2 = Queue()

    p1 = Process(target=producer, args=(q1,))
    p2 = Process(target=add_one, args=(q1, q2))
    p3 = Process(target=multiply, args=(q2,))

    p1.start()
    p2.start()
    p3.start()

    p1.join()
    p2.join()
    p3.join()
```

Three independent processes, three separate memory spaces — `add_one` never touches `producer`'s local `x` directly, it only ever sees values that were `put()` on `q1` and `get()` off it. The exact print interleaving isn't guaranteed (these are genuinely parallel processes), but the *set* of nine lines printed and each value's transformation (1→2→10, 2→3→15, 3→4→20) always holds.

## Why the sentinel matters here too

Just like the `asyncio.Queue` producer/consumer pattern from the previous lesson, a worker looping on `while True: x = q.get()` has no way to know the stream has ended unless something tells it — `Queue.get()` blocks forever waiting for the next item otherwise. `None` (or any value that can't be a real data item) plays that role, and **each stage must forward it** to the next queue, or the downstream stage hangs waiting for its own sentinel that never arrives.

## `Queue` vs. shared memory

`Queue` is the right tool when processes are exchanging discrete *messages* — this is the message-passing model, and it avoids the GIL by using real OS-level processes instead of threads. When processes instead need to operate on the *same* large block of memory (a big NumPy array, for instance) without copying it through pickle on every exchange, `multiprocessing.shared_memory` (covered in an earlier lesson) is the better fit — `Queue` copies data on every `put`/`get`, which is fine for small messages but wasteful for large buffers.

```knowledge-check
{
  "questions": [
    {
      "id": "async-typing-multiprocessing-queue-q1",
      "type": "mcq",
      "prompt": "Why can't add_one directly read producer's local variable x, the way a thread could read another thread's local variable?",
      "options": [
        { "id": "a", "text": "It could — this is a limitation only of asyncio, not multiprocessing" },
        { "id": "b", "text": "Each Process has its own separate memory space; the only way data crosses between them is by being explicitly sent through a mechanism like Queue" },
        { "id": "c", "text": "Queue.put() automatically deletes the original variable from the sender" },
        { "id": "d", "text": "Processes share memory but not variable names" }
      ],
      "correct": "b",
      "explanation": "Unlike threads (which share one process's memory), each multiprocessing.Process gets its own separate memory space. Queue bridges that gap by pickling values, sending them through an OS pipe, and unpickling them on the other side."
    },
    {
      "id": "async-typing-multiprocessing-queue-q2",
      "type": "mcq",
      "prompt": "What would happen if add_one received the None sentinel from q1 but did NOT forward it to q2 before breaking?",
      "options": [
        { "id": "a", "text": "Nothing changes — multiply would still exit normally" },
        { "id": "b", "text": "multiply's while True: x = q2.get() loop would block forever, since it never receives its own stop signal" },
        { "id": "c", "text": "q2 would automatically close when add_one's process exits" },
        { "id": "d", "text": "Python would raise a QueueClosedError" }
      ],
      "correct": "b",
      "explanation": "Each stage's sentinel only ends that stage's own loop. multiply is watching q2, not q1 — if add_one doesn't explicitly q2.put(None), multiply's q2.get() blocks forever waiting for a sentinel that will never arrive, and p3.join() hangs."
    },
    {
      "id": "async-typing-multiprocessing-queue-q3",
      "type": "mcq",
      "prompt": "When is multiprocessing.shared_memory a better fit than Queue for inter-process data transfer?",
      "options": [
        { "id": "a", "text": "Never — Queue is always preferred regardless of data size" },
        { "id": "b", "text": "When processes need to operate on the same large block of memory (e.g. a big array) without the overhead of pickling/copying it on every message" },
        { "id": "c", "text": "Only when using threads instead of processes" },
        { "id": "d", "text": "shared_memory and Queue solve unrelated problems and are never compared" }
      ],
      "correct": "b",
      "explanation": "Queue copies data (via pickle) on every put/get, which is fine for small discrete messages but wasteful for large shared buffers. shared_memory avoids that copy by letting processes map the same underlying memory block directly."
    }
  ]
}
```
$md$, 15, $json$[{"id":"async-typing-multiprocessing-queue-q1","type":"mcq","correct":"b"},{"id":"async-typing-multiprocessing-queue-q2","type":"mcq","correct":"b"},{"id":"async-typing-multiprocessing-queue-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('bf8f5167-65ca-5076-b0a1-cbfce57e5f08', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', '`asyncio`', 'notes', 7, $md$Threads give you concurrency by having the OS preempt them; `asyncio` gives you concurrency by having your own code voluntarily yield control at `await` points, all on a single thread. No GIL contention, no locks needed for data that's never touched between `await`s — which makes it the standard choice for I/O-bound workloads (network calls, database queries, web scraping) where a thread would otherwise sit idle waiting on a socket.

## A single coroutine

`async def` defines a coroutine function — calling it doesn't run the body, it returns a coroutine object that has to be driven by an event loop. `asyncio.run()` is that driver for top-level code:

```python
import asyncio

async def greet():
    print("Hello!")
    await asyncio.sleep(1)  # yields control back to the event loop for 1 second
    print("World!")

asyncio.run(greet())
# Hello!
# (1 second pause)
# World!
```

`await asyncio.sleep(1)` is not `time.sleep(1)` — it doesn't block the thread, it tells the event loop "wake me up in 1 second, and run something else meanwhile." With only one coroutine there's nothing else to run, but that's the mechanism concurrency is built on.

## Running coroutines concurrently with `gather`

`asyncio.gather` schedules multiple coroutines on the same event loop and lets them interleave at their `await` points:

```python
import asyncio

async def task_1():
    print("Task 1: Start")
    await asyncio.sleep(0.2)
    print("Task 1: End")

async def task_2():
    print("Task 2: Start")
    await asyncio.sleep(0.1)
    print("Task 2: End")

async def main():
    await asyncio.gather(task_1(), task_2())

asyncio.run(main())
# Task 1: Start
# Task 2: Start
# Task 2: End   (0.1s sleep finishes first)
# Task 1: End   (0.2s sleep finishes second)
```

Both tasks start immediately — the "Start" prints happen back to back — then whichever one's `sleep` elapses first resumes first. Total wall-clock time is ~0.2s (the longer of the two), not ~0.3s (their sum), because they overlap instead of running sequentially.

## Producer/consumer with `asyncio.Queue`

`asyncio.Queue` coordinates coroutines the same way `queue.Queue` coordinates threads — but a consumer that loops forever must be given a way to know when to stop, or `gather` never returns. A sentinel value (`None`) signals "no more items":

```python
import asyncio

async def producer(queue):
    for i in range(3):
        await asyncio.sleep(0.1)
        await queue.put(f"item-{i}")
        print(f"produced item-{i}")
    await queue.put(None)  # sentinel: tells the consumer to stop

async def consumer(queue):
    while True:
        item = await queue.get()
        if item is None:
            break
        print(f"consumed {item}")

async def main():
    queue = asyncio.Queue()
    await asyncio.gather(producer(queue), consumer(queue))

asyncio.run(main())
```

Without that `await queue.put(None)` sentinel, `consumer`'s `while True: await queue.get()` would wait forever for an item that never arrives, and `gather` — which waits for *every* coroutine it was given — would hang indefinitely. This is the single most common bug in hand-written async producer/consumer code: always give the consumer an explicit stop signal.

```knowledge-check
{
  "questions": [
    {
      "id": "async-typing-asyncio-q1",
      "type": "mcq",
      "prompt": "What's the key difference between await asyncio.sleep(1) and time.sleep(1) inside a coroutine?",
      "options": [
        { "id": "a", "text": "There is no difference — they behave identically" },
        { "id": "b", "text": "asyncio.sleep yields control back to the event loop so other coroutines can run during the wait; time.sleep blocks the entire thread" },
        { "id": "c", "text": "time.sleep is faster because it doesn't involve the event loop" },
        { "id": "d", "text": "asyncio.sleep can only be used outside of async functions" }
      ],
      "correct": "b",
      "explanation": "await asyncio.sleep(1) suspends only the current coroutine and lets the event loop run other scheduled coroutines during that second. time.sleep(1) blocks the whole thread, starving every other coroutine too — a classic asyncio antipattern."
    },
    {
      "id": "async-typing-asyncio-q2",
      "type": "mcq",
      "prompt": "In the gather(task_1(), task_2()) example, why does Task 2 finish before Task 1 even though task_1 was listed first?",
      "options": [
        { "id": "a", "text": "gather always runs coroutines in reverse order" },
        { "id": "b", "text": "Both start immediately and interleave at their await points; task_2's shorter sleep(0.1) elapses before task_1's sleep(0.2), so it resumes and finishes first" },
        { "id": "c", "text": "task_1 raised an exception and was skipped" },
        { "id": "d", "text": "Order in gather() only affects print statements, not execution" }
      ],
      "correct": "b",
      "explanation": "gather starts every coroutine right away; they run cooperatively, and whichever one's await resolves first resumes first. task_2's 0.1s sleep finishes before task_1's 0.2s sleep, so it completes first regardless of argument order."
    },
    {
      "id": "async-typing-asyncio-q3",
      "type": "mcq",
      "prompt": "What happens if the producer never puts a None sentinel on the queue, given a consumer written as `while True: item = await queue.get(); if item is None: break`?",
      "options": [
        { "id": "a", "text": "The consumer exits automatically once the producer finishes" },
        { "id": "b", "text": "The consumer's await queue.get() blocks forever waiting for another item, and gather() never returns" },
        { "id": "c", "text": "asyncio.Queue raises a TimeoutError after a default timeout" },
        { "id": "d", "text": "The program exits cleanly since there's nothing left to consume" }
      ],
      "correct": "b",
      "explanation": "Without a sentinel, the consumer has no signal to stop looping — its await queue.get() call simply waits forever for an item that will never come, and gather() waits for every coroutine it was given, so the whole program hangs."
    }
  ]
}
```
$md$, 20, $json$[{"id":"async-typing-asyncio-q1","type":"mcq","correct":"b"},{"id":"async-typing-asyncio-q2","type":"mcq","correct":"b"},{"id":"async-typing-asyncio-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('4425e137-cdf5-5ba6-a9de-9d6014c94ee3', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Tasks & the Event Loop: Predicting Output', 'notes', 8, $md$The basic `asyncio` lesson shows *how* to write coroutines. Interviews test whether you can predict **what prints, and in what order**, which comes down to three rules about the event loop:

1. A coroutine object does nothing until something drives it (`await`, `create_task`, `gather`, `asyncio.run`).
2. The loop only switches tasks at an `await` that actually suspends. Code between two awaits runs to completion with no interruption.
3. `create_task` *schedules* the task; it starts running the next time the current task yields to the loop, not immediately.

## `create_task` schedules, it does not run

`await asyncio.sleep(0)` is the smallest possible yield: "let everything that is ready run, then resume me". Trace this program (a very common interview question):

```python
import asyncio

async def fire_and_forget():
    try:
        print("child running")
        await asyncio.sleep(1)
        print("child finished")
    except asyncio.CancelledError:
        print("child cancelled")
        raise

async def main():
    print("main start")
    asyncio.create_task(fire_and_forget())
    await asyncio.sleep(0)
    print("main end")

asyncio.run(main())
print("process complete")
```

Walk through it in order:

- `main start` prints. `create_task` queues `fire_and_forget` but does not run it yet.
- `await asyncio.sleep(0)` yields, so the loop starts the child: `child running` prints, then the child hits `sleep(1)` and suspends.
- Control returns to `main`: `main end` prints, and `main` returns.
- `asyncio.run` does not wait for leftover tasks. It **cancels** them, so `CancelledError` is raised inside the child at its `sleep(1)` and `child cancelled` prints. `child finished` never prints.
- Only after `asyncio.run` returns does `process complete` print.

```text
main start
child running
main end
child cancelled
process complete
```

Two lessons hide in there. A task nobody awaits is **not** guaranteed to finish; it dies with the loop. (The separate garbage-collection hazard of untracked tasks is covered in the memory-optimization asyncio lesson, so it is not repeated here.)

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-tasks-q1",
      "type": "mcq",
      "prompt": "In the fire_and_forget program, what happens if you delete the `await asyncio.sleep(0)` line in `main`?",
      "options": [
        {
          "id": "a",
          "text": "Output is unchanged"
        },
        {
          "id": "b",
          "text": "'child running' never prints: the task is cancelled before it ever got a turn, because main returns without yielding to the loop"
        },
        {
          "id": "c",
          "text": "'child finished' prints after 1 second"
        },
        {
          "id": "d",
          "text": "RuntimeError: task was never awaited"
        }
      ],
      "correct": "b",
      "explanation": "create_task only schedules the child. Without a yield point main prints 'main start', 'main end', returns, and asyncio.run cancels the still-pending task before its first line runs. A task cancelled before it starts never executes its body, so not even its except block runs."
    },
    {
      "id": "asyncio-tasks-q2",
      "type": "mcq",
      "prompt": "Where does 'process complete' appear relative to 'child cancelled', and why?",
      "options": [
        {
          "id": "a",
          "text": "Before it, because asyncio.run returns as soon as main ends"
        },
        {
          "id": "b",
          "text": "After it, because asyncio.run finishes cancelling and cleaning up pending tasks before it returns"
        },
        {
          "id": "c",
          "text": "It never prints because the child re-raised CancelledError"
        },
        {
          "id": "d",
          "text": "They print in random order"
        }
      ],
      "correct": "b",
      "explanation": "asyncio.run cancels leftover tasks and waits for them to finish unwinding before it returns. The child's except block therefore runs inside asyncio.run, and only then does the next line of the script execute. Re-raising CancelledError is correct and does not stop the script."
    }
  ]
}
```

## Order of interleaving

`await some_coroutine()` runs the callee *inline* (no switch happens just by awaiting a coroutine). A task is a separate unit the loop interleaves.

```python
import asyncio

async def job(name):
    print(f"{name} start")
    await asyncio.sleep(0)
    print(f"{name} end")

async def main():
    t = asyncio.create_task(job("A"))
    print("after create_task")
    await job("B")
    await t

asyncio.run(main())
```
```text
after create_task
B start
A start
B end
A end
```

`B` is awaited directly, so it starts right away inside `main`; `A` is only scheduled. When `B` hits `sleep(0)` the loop gives `A` its turn (`A start`), then resumes `B` (`B end`), then `A` (`A end`). The same pattern explains why `print` calls before the first real `await` always come out first.

## `call_soon`, tasks and the ready queue

Callbacks and tasks go through the same FIFO ready queue, in the order they were scheduled:

```python
import asyncio

async def main():
    loop = asyncio.get_running_loop()
    loop.call_soon(print, "call_soon")

    async def c():
        print("task")

    asyncio.create_task(c())
    print("sync")
    await asyncio.sleep(0)
    print("after sleep0")

asyncio.run(main())
```
```text
sync
call_soon
task
after sleep0
```

All the plain synchronous code runs first (`sync`), because nothing has yielded yet. Then the loop drains the queue in scheduling order: the `call_soon` callback, then the task's first step, and finally `main` resumes after `sleep(0)`.

## A coroutine is not a task

```python
import asyncio

async def f():
    return 1

async def main():
    x = f()
    print(type(x).__name__)
    print(await x)
    t = asyncio.create_task(f())
    print(t.done())
    await asyncio.sleep(0)
    print(t.done(), t.result())

asyncio.run(main())
```
```text
coroutine
1
False
True 1
```

Calling `f()` only builds a coroutine object. `create_task` wraps it in a `Task`, which has not started (`done()` is `False`) until the loop gets control. Forgetting to `await` a coroutine produces `RuntimeWarning: coroutine 'f' was never awaited`, and the body never runs.

## `gather` keeps argument order, `as_completed` does not

```python
import asyncio

async def work(n, delay):
    await asyncio.sleep(delay)
    return n

async def main():
    print(await asyncio.gather(work(1, 0.3), work(2, 0.1), work(3, 0.2)))
    done = []
    for fut in asyncio.as_completed([work(1, 0.3), work(2, 0.1), work(3, 0.2)]):
        done.append(await fut)
    print(done)

asyncio.run(main())
```
```text
[1, 2, 3]
[2, 3, 1]
```

`gather` returns results **in the order you passed the awaitables**, regardless of which finished first. `as_completed` yields in **completion order** (shortest delay first). Mixing these up is a classic wrong answer.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-tasks-q3",
      "type": "mcq",
      "prompt": "What does this print?\n\nasync def f():\n    print('f')\n\nasync def main():\n    asyncio.create_task(f())\n    print('main')\n    await asyncio.sleep(0)\n\nasyncio.run(main())",
      "options": [
        {
          "id": "a",
          "text": "f then main"
        },
        {
          "id": "b",
          "text": "main then f"
        },
        {
          "id": "c",
          "text": "main only"
        },
        {
          "id": "d",
          "text": "f only"
        }
      ],
      "correct": "b",
      "explanation": "create_task schedules f but does not run it. 'main' prints first (no yield yet); sleep(0) then lets f run and print 'f'."
    },
    {
      "id": "asyncio-tasks-q4",
      "type": "mcq",
      "prompt": "What does `print(await asyncio.gather(work(1, 0.3), work(2, 0.1), work(3, 0.2)))` print when work(n, d) sleeps d seconds then returns n?",
      "options": [
        {
          "id": "a",
          "text": "[2, 3, 1]"
        },
        {
          "id": "b",
          "text": "[1, 2, 3]"
        },
        {
          "id": "c",
          "text": "[3, 2, 1]"
        },
        {
          "id": "d",
          "text": "The order is unpredictable"
        }
      ],
      "correct": "b",
      "explanation": "gather returns results positionally, matching the order of the arguments, no matter which coroutine finishes first. Use as_completed if you want completion order."
    },
    {
      "id": "asyncio-tasks-q5",
      "type": "mcq",
      "prompt": "After `x = f()` where `async def f(): return 1`, what is true?",
      "options": [
        {
          "id": "a",
          "text": "x is 1"
        },
        {
          "id": "b",
          "text": "x is a coroutine object and f's body has not run yet"
        },
        {
          "id": "c",
          "text": "x is a Task that is already running"
        },
        {
          "id": "d",
          "text": "x is a Future with result 1"
        }
      ],
      "correct": "b",
      "explanation": "Calling an async function never runs its body; it returns a coroutine object. It only runs when awaited or wrapped in a task."
    }
  ]
}
```
$md$, 20, $json$[{"id":"asyncio-tasks-q1","type":"mcq","correct":"b"},{"id":"asyncio-tasks-q2","type":"mcq","correct":"b"},{"id":"asyncio-tasks-q3","type":"mcq","correct":"b"},{"id":"asyncio-tasks-q4","type":"mcq","correct":"b"},{"id":"asyncio-tasks-q5","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('c476ada9-6bbf-5281-a7d7-2a2018359a4e', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Cancellation, Timeouts & Error Handling', 'notes', 9, $md$Most async bugs in production are not about the happy path; they are about what happens when a task is cancelled, times out or raises while its siblings are still running. Every snippet below is runnable, and the output shown is what Python 3.12+ prints.

## How cancellation works

`task.cancel()` does not kill a task. It requests cancellation: at the task's next suspension point a `CancelledError` is raised **inside** it, so `try/finally` and `except` blocks run normally. A task can only be cancelled while it is suspended on an `await`.

```python
import asyncio

async def worker():
    try:
        await asyncio.sleep(10)
    except asyncio.CancelledError:
        print("cleanup")
        raise
    finally:
        print("finally")

async def main():
    t = asyncio.create_task(worker())
    await asyncio.sleep(0)
    t.cancel()
    try:
        await t
    except asyncio.CancelledError:
        print("main saw cancel")
    print(t.cancelled(), t.done())

asyncio.run(main())
```
```text
cleanup
finally
main saw cancel
True True
```

The worker's `except` runs first (`cleanup`), re-raises, then `finally` runs. Awaiting a cancelled task raises `CancelledError` in the awaiter too, which is why `main saw cancel` prints. The rule: **always re-raise `CancelledError`**. Swallowing it makes the task impossible to cancel, and breaks `timeout`, `TaskGroup` and `asyncio.run` shutdown.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-cancel-q1",
      "type": "mcq",
      "prompt": "Inside a task, `except asyncio.CancelledError: print('cancelled')` runs but does NOT re-raise. What is the consequence?",
      "options": [
        {
          "id": "a",
          "text": "Nothing, the task still ends as cancelled"
        },
        {
          "id": "b",
          "text": "The task finishes normally and `t.cancelled()` is False, so timeouts and TaskGroups cannot reliably stop it"
        },
        {
          "id": "c",
          "text": "A RuntimeError is raised"
        },
        {
          "id": "d",
          "text": "The event loop crashes"
        }
      ],
      "correct": "b",
      "explanation": "Swallowing CancelledError turns the cancellation into a normal return. The caller's cancel request is lost, which breaks asyncio.timeout, TaskGroup and orderly shutdown. Clean up, then re-raise."
    },
    {
      "id": "asyncio-cancel-q2",
      "type": "mcq",
      "prompt": "In the worker example, what are `t.cancelled()` and `t.done()` after `await t` raised CancelledError?",
      "options": [
        {
          "id": "a",
          "text": "False, True"
        },
        {
          "id": "b",
          "text": "True, True"
        },
        {
          "id": "c",
          "text": "True, False"
        },
        {
          "id": "d",
          "text": "False, False"
        }
      ],
      "correct": "b",
      "explanation": "A task that ended by cancellation is both done and cancelled."
    }
  ]
}
```

## Timeouts

```python
import asyncio

async def slow():
    await asyncio.sleep(5)

async def main():
    try:
        async with asyncio.timeout(0.1):
            await slow()
    except TimeoutError:
        print("timed out")
    try:
        await asyncio.wait_for(slow(), 0.1)
    except TimeoutError:
        print("wait_for timed out")

asyncio.run(main())
```
```text
timed out
wait_for timed out
```

Both cancel the inner work when time runs out and surface it as the builtin `TimeoutError` (3.11+; before that it was `asyncio.TimeoutError`). Prefer `asyncio.timeout()` (3.11+): it wraps a whole block, not just one awaitable. A timeout is just a cancellation delivered by the loop, so the same re-raise rule applies.

`asyncio.shield` protects an inner task from the *outer* cancellation:

```python
import asyncio

async def child():
    try:
        await asyncio.sleep(1)
        return "finished"
    except asyncio.CancelledError:
        print("child cancelled")
        raise

async def main():
    t = asyncio.create_task(child())
    await asyncio.sleep(0)
    try:
        await asyncio.wait_for(asyncio.shield(t), 0.1)
    except TimeoutError:
        print("timeout, cancelled?", t.cancelled())
    print(await t)

asyncio.run(main())
```
```text
timeout, cancelled? False
finished
```

`wait_for` timed out and cancelled the shield wrapper, but the inner `child` kept running: `t.cancelled()` is `False` and `child cancelled` never prints. The later `await t` simply waits out the remaining second and returns `"finished"`. Use `shield` for work that must complete, such as committing a transaction, even if the caller gives up waiting.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-cancel-q3",
      "type": "mcq",
      "prompt": "`await asyncio.wait_for(asyncio.shield(t), 0.1)` times out while `t` is still running. What happens to `t`?",
      "options": [
        {
          "id": "a",
          "text": "t is cancelled"
        },
        {
          "id": "b",
          "text": "t keeps running; only the wait on it was cancelled"
        },
        {
          "id": "c",
          "text": "t is paused until resumed"
        },
        {
          "id": "d",
          "text": "t raises TimeoutError"
        }
      ],
      "correct": "b",
      "explanation": "shield makes the outer await cancellable without propagating the cancellation to the inner task, so t continues. You can still await t later to get its result."
    }
  ]
}
```

## Errors in `gather`

By default the **first exception propagates to the awaiter, and the other awaitables keep running** (they are not cancelled):

```python
import asyncio

async def boom():
    await asyncio.sleep(0.1)
    raise ValueError("boom")

async def slow():
    try:
        await asyncio.sleep(1)
        print("slow done")
    except asyncio.CancelledError:
        print("slow cancelled")
        raise

async def main():
    try:
        await asyncio.gather(boom(), slow())
    except ValueError as e:
        print("caught", e)
    await asyncio.sleep(1.2)
    print("end")

asyncio.run(main())
```
```text
caught boom
slow done
end
```

`caught boom` prints at 0.1s, but `slow` was never cancelled and still prints `slow done` at 1s. If you want the opposite, collect everything instead:

```python
import asyncio

async def boom():
    raise ValueError("boom")

async def ok():
    return "ok"

async def main():
    print(await asyncio.gather(boom(), ok(), return_exceptions=True))

asyncio.run(main())
```
```text
[ValueError('boom'), 'ok']
```

With `return_exceptions=True`, exceptions are returned as values in argument order, so one failure cannot hide the other results.

## `TaskGroup`: structured concurrency (3.11+)

A `TaskGroup` guarantees that every task started inside the `async with` block is finished before the block exits. If one task fails, the **siblings are cancelled** and the errors are raised together as an `ExceptionGroup`, caught with `except*`.

```python
import asyncio

async def a():
    await asyncio.sleep(0.1)
    raise ValueError("a")

async def b():
    try:
        await asyncio.sleep(0.2)
        print("b finished")
    except asyncio.CancelledError:
        print("b cancelled")
        raise

async def main():
    try:
        async with asyncio.TaskGroup() as tg:
            tg.create_task(a())
            tg.create_task(b())
    except* ValueError as eg:
        print("group:", [str(e) for e in eg.exceptions])
    print("end")

asyncio.run(main())
```
```text
b cancelled
group: ['a']
end
```

Compare with `gather`: the failure cancels `b` (`b cancelled`; `b finished` never prints), the block waits for it to unwind, and only then does the `except*` handler run. That makes `TaskGroup` the right default for "all or nothing" fan-out.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-cancel-q4",
      "type": "mcq",
      "prompt": "With plain `await asyncio.gather(boom(), slow())` where boom raises after 0.1s and slow sleeps 1s, is slow cancelled?",
      "options": [
        {
          "id": "a",
          "text": "Yes, gather cancels all siblings on the first error"
        },
        {
          "id": "b",
          "text": "No, the exception propagates immediately but slow keeps running in the background"
        },
        {
          "id": "c",
          "text": "Only if return_exceptions=True"
        },
        {
          "id": "d",
          "text": "Only if slow is a Task"
        }
      ],
      "correct": "b",
      "explanation": "gather does not cancel the other awaitables when one fails (unlike TaskGroup). The awaiter gets the exception right away while the remaining work carries on."
    },
    {
      "id": "asyncio-cancel-q5",
      "type": "mcq",
      "prompt": "`await asyncio.gather(boom(), ok(), return_exceptions=True)` where boom raises ValueError('boom') and ok returns 'ok'. What is the result?",
      "options": [
        {
          "id": "a",
          "text": "Raises ValueError"
        },
        {
          "id": "b",
          "text": "[ValueError('boom'), 'ok']"
        },
        {
          "id": "c",
          "text": "['ok']"
        },
        {
          "id": "d",
          "text": "[None, 'ok']"
        }
      ],
      "correct": "b",
      "explanation": "With return_exceptions=True failures are returned in place, preserving argument order."
    },
    {
      "id": "asyncio-cancel-q6",
      "type": "mcq",
      "prompt": "Which statement about `TaskGroup` is correct?",
      "options": [
        {
          "id": "a",
          "text": "It collects results like gather"
        },
        {
          "id": "b",
          "text": "When one task fails, the others are cancelled and the errors surface as an ExceptionGroup"
        },
        {
          "id": "c",
          "text": "It ignores exceptions from tasks"
        },
        {
          "id": "d",
          "text": "It only works with return_exceptions=True"
        }
      ],
      "correct": "b",
      "explanation": "TaskGroup implements structured concurrency: no task outlives the block, a failure cancels siblings, and multiple errors are bundled in an ExceptionGroup handled with except*."
    }
  ]
}
```
$md$, 20, $json$[{"id":"asyncio-cancel-q1","type":"mcq","correct":"b"},{"id":"asyncio-cancel-q2","type":"mcq","correct":"b"},{"id":"asyncio-cancel-q3","type":"mcq","correct":"b"},{"id":"asyncio-cancel-q4","type":"mcq","correct":"b"},{"id":"asyncio-cancel-q5","type":"mcq","correct":"b"},{"id":"asyncio-cancel-q6","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('32fbf1cb-8072-57cc-8595-02a15ba169c5', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', 'Blocking Calls, Shared State & Async Iteration', 'notes', 10, $md$Because `asyncio` is cooperative, its bugs look different from thread bugs: nothing is preempted, so the damage comes from **blocking the loop** and from **yielding in the middle of a read-modify-write**.

## One blocking call freezes everything

The `asyncio` lesson above already covers `await asyncio.sleep` vs `time.sleep`; this adds the output and timing consequences. A coroutine only helps others when it `await`s something that suspends. A plain `time.sleep` (or a CPU loop, or a sync `requests.get`) holds the single thread and nothing else runs:

```python
import asyncio
import time

async def tick(name):
    for i in range(2):
        print(name, i)
        time.sleep(0.1)       # blocks the whole loop
        await asyncio.sleep(0)

async def main():
    await asyncio.gather(tick("A"), tick("B"))

asyncio.run(main())
```
```text
A 0
B 0
A 1
B 1
```

The interleaving still happens (at each `await asyncio.sleep(0)`), but each `time.sleep(0.1)` stalls the entire loop for 0.1s, so the total is about 0.4s, not the 0.1s you would get if both coroutines used `await asyncio.sleep(0.1)`. The *printed order* alone cannot tell you the loop was blocked; only timing can.

The fix for unavoidable blocking calls is to move them off the loop with `asyncio.to_thread` (I/O or C-extension code that releases the GIL) or `loop.run_in_executor` with a process pool (CPU-bound work):

```python
import asyncio
import time

def blocking():
    time.sleep(0.2)
    return "done"

async def main():
    t0 = time.perf_counter()
    r = await asyncio.gather(asyncio.to_thread(blocking), asyncio.to_thread(blocking))
    print(r, round(time.perf_counter() - t0, 1))

asyncio.run(main())
```
```text
['done', 'done'] 0.2
```

Two 0.2s blocking calls finish in ~0.2s in total because each runs on its own worker thread while the loop stays free.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-blocking-q1",
      "type": "mcq",
      "prompt": "Two coroutines each call `time.sleep(1)` (not await asyncio.sleep) and are run with asyncio.gather. About how long does it take?",
      "options": [
        {
          "id": "a",
          "text": "~1 second"
        },
        {
          "id": "b",
          "text": "~2 seconds"
        },
        {
          "id": "c",
          "text": "~0.5 seconds"
        },
        {
          "id": "d",
          "text": "It deadlocks"
        }
      ],
      "correct": "b",
      "explanation": "time.sleep blocks the only thread, so the coroutines run strictly one after the other: 2 seconds. With await asyncio.sleep(1) the sleeps would overlap and take ~1 second."
    },
    {
      "id": "asyncio-blocking-q2",
      "type": "mcq",
      "prompt": "Which is the right tool to run a blocking `requests.get` from inside a coroutine without freezing the loop?",
      "options": [
        {
          "id": "a",
          "text": "await requests.get(...)"
        },
        {
          "id": "b",
          "text": "await asyncio.to_thread(requests.get, url)"
        },
        {
          "id": "c",
          "text": "asyncio.sleep(0) before the call"
        },
        {
          "id": "d",
          "text": "Wrap it in async def; that makes it non-blocking"
        }
      ],
      "correct": "b",
      "explanation": "to_thread runs the sync function on a worker thread and gives you an awaitable. Marking a function async does not make the code inside it non-blocking."
    }
  ]
}
```

## Single-threaded does not mean race-free

Between two `await`s your code is atomic. But any `await` is a point where another task may run, so a read-modify-write that spans an `await` can lose updates:

```python
import asyncio

counter = 0

async def inc():
    global counter
    for _ in range(3):
        v = counter
        await asyncio.sleep(0)   # yield between read and write
        counter = v + 1

async def main():
    await asyncio.gather(inc(), inc())
    print(counter)

asyncio.run(main())
```
```text
3
```

Each `inc` reads `counter`, yields, then writes `v + 1`. Both tasks read the same value before either writes, so each round loses one update: 3 instead of 6. Removing the `await` between the read and the write makes it atomic again. When the `await` is unavoidable (an API call between check and update), guard the section with `asyncio.Lock`:

```python
import asyncio

counter = 0
lock = asyncio.Lock()

async def inc():
    global counter
    for _ in range(3):
        async with lock:
            v = counter
            await asyncio.sleep(0)
            counter = v + 1

async def main():
    await asyncio.gather(inc(), inc())
    print(counter)

asyncio.run(main())
```
```text
6
```

Note `asyncio.Lock` is **not** thread-safe and cannot be shared with threads; it only coordinates coroutines inside one loop.

## Limiting concurrency with `Semaphore`

Launching 10,000 requests at once will exhaust sockets or rate limits. (The memory-optimization asyncio lesson uses a semaphore to cap memory; here the focus is the concurrency count.) A `Semaphore(n)` lets at most `n` coroutines inside the `async with` block:

```python
import asyncio

sem = asyncio.Semaphore(2)
active = 0
peak = 0

async def job(i):
    global active, peak
    async with sem:
        active += 1
        peak = max(peak, active)
        await asyncio.sleep(0.1)
        active -= 1
    return i

async def main():
    print(await asyncio.gather(*(job(i) for i in range(5))))
    print("peak", peak)

asyncio.run(main())
```
```text
[0, 1, 2, 3, 4]
peak 2
```

All five tasks are created immediately, but only two are inside the block at any moment (`peak 2`). The result order is still argument order, because that is how `gather` works.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-blocking-q3",
      "type": "mcq",
      "prompt": "The lost-update example (two inc() coroutines, 3 iterations each, `await asyncio.sleep(0)` between read and write) prints:",
      "options": [
        {
          "id": "a",
          "text": "6"
        },
        {
          "id": "b",
          "text": "3"
        },
        {
          "id": "c",
          "text": "0"
        },
        {
          "id": "d",
          "text": "It varies run to run"
        }
      ],
      "correct": "b",
      "explanation": "Both tasks read the same counter before either writes, and the loop is deterministic here, so every round loses one increment: the output is reliably 3. Cooperative scheduling makes this reproducible, which is why it is easy to miss in tests and still wrong."
    },
    {
      "id": "asyncio-blocking-q4",
      "type": "mcq",
      "prompt": "With `Semaphore(2)` and five tasks that each hold the semaphore for 0.1s, roughly how long does the whole batch take?",
      "options": [
        {
          "id": "a",
          "text": "0.1s"
        },
        {
          "id": "b",
          "text": "0.3s"
        },
        {
          "id": "c",
          "text": "0.5s"
        },
        {
          "id": "d",
          "text": "0.2s"
        }
      ],
      "correct": "b",
      "explanation": "Tasks run in waves of two: 2 + 2 + 1 = three waves of 0.1s, so about 0.3s."
    }
  ]
}
```

## Async generators and `async for`

An `async def` containing `yield` is an **async generator**. Consume it with `async for` (or an async comprehension). Each step may `await` between items, which is how you stream paginated API results or rows from a DB cursor without loading everything:

```python
import asyncio

async def agen():
    for i in range(3):
        await asyncio.sleep(0)
        yield i

async def main():
    print([x async for x in agen()])
    async for x in agen():
        print(x)

asyncio.run(main())
```
```text
[0, 1, 2]
0
1
2
```

You cannot use a plain `for` on it (`TypeError: 'async_generator' object is not iterable`), and `async for` is only legal inside `async def`. The same split exists for context managers: `async with` calls `__aenter__`/`__aexit__`, which may themselves await (open a connection, flush, close). Write them with `@contextlib.asynccontextmanager`.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-blocking-q5",
      "type": "mcq",
      "prompt": "What does `for x in agen()` do when `agen` is an async generator function?",
      "options": [
        {
          "id": "a",
          "text": "Works like a normal generator"
        },
        {
          "id": "b",
          "text": "Raises TypeError because an async generator must be consumed with async for"
        },
        {
          "id": "c",
          "text": "Runs the generator in a thread"
        },
        {
          "id": "d",
          "text": "Returns a list"
        }
      ],
      "correct": "b",
      "explanation": "An async generator object implements __aiter__/__anext__, not __iter__. Use `async for` (or `[x async for x in agen()]`) inside a coroutine."
    },
    {
      "id": "asyncio-blocking-q6",
      "type": "mcq",
      "prompt": "A coroutine does `v = await get_balance(); await save(v + 10)` and two copies run concurrently. What is the risk?",
      "options": [
        {
          "id": "a",
          "text": "None, asyncio is single-threaded"
        },
        {
          "id": "b",
          "text": "Lost update: both can read the same balance before either saves, so guard the sequence with asyncio.Lock (or use an atomic DB update)"
        },
        {
          "id": "c",
          "text": "Deadlock"
        },
        {
          "id": "d",
          "text": "Python raises RuntimeError"
        }
      ],
      "correct": "b",
      "explanation": "Each await is a context-switch point, so check-then-act across awaits is a race even on one thread. Serialize it with a Lock, or better, push the increment into the database as a single atomic statement."
    }
  ]
}
```
$md$, 20, $json$[{"id":"asyncio-blocking-q1","type":"mcq","correct":"b"},{"id":"asyncio-blocking-q2","type":"mcq","correct":"b"},{"id":"asyncio-blocking-q3","type":"mcq","correct":"b"},{"id":"asyncio-blocking-q4","type":"mcq","correct":"b"},{"id":"asyncio-blocking-q5","type":"mcq","correct":"b"},{"id":"asyncio-blocking-q6","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('56f7c50a-a2a1-5de1-84c4-8b7a4a1b49cf', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', '`httpx`: Sync and Async HTTP Clients', 'notes', 11, $md$`httpx` is the HTTP client most async Python code reaches for: the same API as `requests`, plus `AsyncClient` for use with `asyncio`. It is a third-party package (`pip install httpx`), unlike `asyncio`. Every example here uses `httpx.MockTransport`, a built-in way to answer requests in-process, so the output is deterministic and no network is needed. That is also how you unit-test code that calls an API without patching anything.

## Requests, responses and `base_url`

A `Client` or `AsyncClient` holds a `base_url`, shared headers, timeouts and a connection pool. Relative paths are joined onto the base URL and `params` are encoded for you:

```python
import asyncio
import httpx

def handler(request: httpx.Request) -> httpx.Response:
    return httpx.Response(200, json={"path": request.url.path, "q": request.url.params.get("q")})

async def main():
    transport = httpx.MockTransport(handler)
    async with httpx.AsyncClient(transport=transport, base_url="https://api.test") as client:
        r = await client.get("/users", params={"q": "asha"})
        print(r.status_code, r.json())
        print(r.url)

asyncio.run(main())
```
```text
200 {'path': '/users', 'q': 'asha'}
https://api.test/users?q=asha
```

`r.json()` parses the body; `r.text` and `r.content` give the decoded string and raw bytes. Use `async with` so the pool is closed when the block ends. Without it connections leak and you get `ResourceWarning`s.

## Reuse the client

Creating a client per request throws away connection pooling and TLS reuse. Build **one** client for the lifetime of the app (or the batch job) and share it across tasks; `AsyncClient` is safe to use from many coroutines in the same loop. `httpx.get(...)` and `httpx.post(...)` shortcuts exist, but they create and close a client every call, so keep them for scripts.

## Concurrency is `gather` plus one client

`await client.get(...)` suspends only the calling task, so the `gather` rules from the earlier asyncio lessons apply directly. Five requests that each take 0.1s:

```python
import asyncio
import httpx

async def delay_handler(request: httpx.Request) -> httpx.Response:
    await asyncio.sleep(0.1)
    return httpx.Response(200, text=request.url.path)

async def main():
    async with httpx.AsyncClient(transport=httpx.MockTransport(delay_handler), base_url="https://api.test") as client:
        loop = asyncio.get_running_loop()
        t0 = loop.time()
        rs = await asyncio.gather(*(client.get(f"/{i}") for i in range(5)))
        print([r.text for r in rs], round(loop.time() - t0, 1))
        t0 = loop.time()
        for i in range(5):
            await client.get(f"/{i}")
        print(round(loop.time() - t0, 1))

asyncio.run(main())
```
```text
['/0', '/1', '/2', '/3', '/4'] 0.1
0.5
```

Concurrent: about 0.1s total, results in argument order. Sequential `await` in a loop: about 0.5s (the exact digits vary a little by machine). Same client, same requests, five times slower, which is the most common reason an "async" scraper is not faster than a sync one.

## Sync and async share one API

`httpx.Client` is the blocking twin (same methods, no `await`). Use it in scripts, Django/Flask views and anywhere there is no event loop. Never call the sync client inside a coroutine: it blocks the loop exactly like `time.sleep` (see the blocking-calls lesson).

```knowledge-check
{
  "questions": [
    {
      "id": "httpx-q1",
      "type": "mcq",
      "prompt": "Why is `async with httpx.AsyncClient() as client:` around the whole batch preferable to a new client per request?",
      "options": [
        {
          "id": "a",
          "text": "It is required for await to work"
        },
        {
          "id": "b",
          "text": "One client reuses pooled connections and is closed cleanly; a client per request wastes connections and leaks them if never closed"
        },
        {
          "id": "c",
          "text": "It makes requests run in parallel threads"
        },
        {
          "id": "d",
          "text": "It disables timeouts"
        }
      ],
      "correct": "b",
      "explanation": "The client owns the connection pool. Sharing one gives keep-alive and TLS reuse; creating one per call defeats that and can leak sockets."
    },
    {
      "id": "httpx-q2",
      "type": "mcq",
      "prompt": "Five `await client.get(...)` calls each take 0.1s. Done in a for-loop with await vs `await asyncio.gather(*(client.get(...) for ...))`, the totals are about:",
      "options": [
        {
          "id": "a",
          "text": "0.5s and 0.1s"
        },
        {
          "id": "b",
          "text": "0.1s and 0.5s"
        },
        {
          "id": "c",
          "text": "0.5s and 0.5s"
        },
        {
          "id": "d",
          "text": "0.1s and 0.1s"
        }
      ],
      "correct": "a",
      "explanation": "A loop awaits each request before starting the next (sequential). gather starts them all and lets the waits overlap, so total time is about the slowest single request."
    },
    {
      "id": "httpx-q3",
      "type": "mcq",
      "prompt": "What is `httpx.MockTransport` used for?",
      "options": [
        {
          "id": "a",
          "text": "Throttling real network traffic"
        },
        {
          "id": "b",
          "text": "Answering requests in-process from a handler function, which makes client code testable without network access or patching"
        },
        {
          "id": "c",
          "text": "Encrypting requests"
        },
        {
          "id": "d",
          "text": "Retrying failed requests"
        }
      ],
      "correct": "b",
      "explanation": "MockTransport takes a function (sync or async) that receives the Request and returns a Response, so the full client code path runs against fake responses."
    }
  ]
}
```
$md$, 20, $json$[{"id":"httpx-q1","type":"mcq","correct":"b"},{"id":"httpx-q2","type":"mcq","correct":"a"},{"id":"httpx-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('a54cca68-d371-5514-824d-52f649cb4c97', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', '`httpx`: Errors, Timeouts, Retries & Limits', 'notes', 12, $md$Network code fails in three different ways: the server answers with an error status, the request never completes (timeout, connection reset), or your code gives up. `httpx` keeps these separate, and interviews probe whether you do.

## Status codes do not raise by default

A `404` or `503` is a successful *HTTP exchange*, so `httpx` returns the response. You opt in to exceptions with `raise_for_status()`:

```python
import httpx

def handler(request):
    if request.url.path == "/missing":
        return httpx.Response(404, json={"error": "nope"})
    return httpx.Response(200, json={"ok": True})

with httpx.Client(transport=httpx.MockTransport(handler), base_url="https://api.test") as c:
    r = c.get("/missing")
    print(r.status_code, r.is_success)
    try:
        r.raise_for_status()
    except httpx.HTTPStatusError as e:
        print(type(e).__name__, e.response.status_code)
```
```text
404 False
HTTPStatusError 404
```

`r.is_success` is true for 2xx. `HTTPStatusError` carries the `response`, so the handler can read the error body.

## The exception hierarchy

```python
import asyncio
import httpx

def handler(request):
    raise httpx.ConnectTimeout("connect timed out", request=request)

async def main():
    async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as c:
        try:
            await c.get("https://api.test/x")
        except httpx.TimeoutException as e:
            print("timeout:", type(e).__name__)
        except httpx.HTTPError:
            print("other")

asyncio.run(main())
print(issubclass(httpx.ConnectTimeout, httpx.TimeoutException), issubclass(httpx.HTTPStatusError, httpx.HTTPError), issubclass(httpx.TimeoutException, httpx.TransportError))
```
```text
timeout: ConnectTimeout
True True True
```

All errors derive from `httpx.HTTPError`. Below it, `TransportError` (the request failed to complete: `TimeoutException` and its `ConnectTimeout`/`ReadTimeout`/`WriteTimeout`/`PoolTimeout`, `ConnectError`, ...) and `HTTPStatusError` (only raised by `raise_for_status`). Catch the narrowest class you can handle: retry on timeouts, surface 4xx to the caller.

## Timeouts: the default is 5 seconds, not forever

Unlike `requests`, `httpx` applies a default timeout of 5s to connect, read, write and pool acquisition separately. Set them per phase with `httpx.Timeout`:

```python
import httpx
r = httpx.Response(200, json={"a": 1})
print(r.headers["content-type"], r.text, r.content)
t = httpx.Timeout(5.0, connect=2.0)
print(t.connect, t.read, t.write, t.pool)
print(httpx.Client().timeout.read, httpx.Client(timeout=None).timeout.read)
```
```text
application/json {"a":1} b'{"a":1}'
2.0 5.0 5.0 5.0
5.0 None
```

`Timeout(5.0, connect=2.0)` sets 5s for everything but connect, which gets 2s. `timeout=None` disables them, which is almost always a bug in production: one hung server then hangs your task forever. Each timeout is *per phase*, not total; to cap a whole call use `asyncio.timeout()` around it.

## Retrying

`httpx` can retry connection failures (`httpx.HTTPTransport(retries=3)`) but not bad status codes. Retrying a 5xx is your logic, and only for requests that are safe to repeat (GET, or idempotent calls with an idempotency key):

```python
import asyncio
import httpx

calls = {"n": 0}

def handler(request):
    calls["n"] += 1
    if calls["n"] < 3:
        return httpx.Response(503)
    return httpx.Response(200, json={"attempt": calls["n"]})

async def fetch_with_retry(client, url, attempts=3):
    for attempt in range(1, attempts + 1):
        r = await client.get(url)
        if r.status_code < 500:
            return r
        print("retry", attempt, r.status_code)
        await asyncio.sleep(0)
    r.raise_for_status()

async def main():
    async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as c:
        r = await fetch_with_retry(c, "https://api.test/x")
        print(r.json())

asyncio.run(main())
```
```text
retry 1 503
retry 2 503
{'attempt': 3}
```

Real code should also back off between attempts (`await asyncio.sleep(2 ** attempt)` plus jitter) and cap attempts; the `sleep(0)` above only keeps the demo instant.

## Capping concurrency

`gather` over 10,000 URLs opens a connection per request. Combine one client with an `asyncio.Semaphore` (covered in the shared-state lesson) so at most N requests are in flight:

```python
import asyncio
import httpx

active = peak = 0

async def handler(request):
    global active, peak
    active += 1
    peak = max(peak, active)
    await asyncio.sleep(0.05)
    active -= 1
    return httpx.Response(200, text="x")

async def main():
    sem = asyncio.Semaphore(3)
    async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as c:
        async def get(i):
            async with sem:
                return (await c.get(f"https://api.test/{i}")).status_code
        print(await asyncio.gather(*(get(i) for i in range(8))))
    print("peak", peak)

asyncio.run(main())
```
```text
[200, 200, 200, 200, 200, 200, 200, 200]
peak 3
```

Eight tasks, never more than three requests in the handler at once. The client's own `limits=httpx.Limits(max_connections=...)` bounds the pool too, but tasks beyond it queue and can hit `PoolTimeout`, so the semaphore is the clearer control.

```knowledge-check
{
  "questions": [
    {
      "id": "httpx-q4",
      "type": "mcq",
      "prompt": "`r = await client.get('/missing')` and the server returns 404. What happens?",
      "options": [
        {
          "id": "a",
          "text": "httpx.HTTPStatusError is raised immediately"
        },
        {
          "id": "b",
          "text": "Nothing is raised; r.status_code is 404 until you call r.raise_for_status()"
        },
        {
          "id": "c",
          "text": "The request is retried automatically"
        },
        {
          "id": "d",
          "text": "r is None"
        }
      ],
      "correct": "b",
      "explanation": "HTTP error statuses are valid responses. Only raise_for_status() turns them into HTTPStatusError."
    },
    {
      "id": "httpx-q5",
      "type": "mcq",
      "prompt": "What does this print?\n\ntry:\n    raise httpx.ConnectTimeout('x', request=req)\nexcept httpx.TimeoutException:\n    print('timeout')\nexcept httpx.HTTPError:\n    print('other')",
      "options": [
        {
          "id": "a",
          "text": "other"
        },
        {
          "id": "b",
          "text": "timeout"
        },
        {
          "id": "c",
          "text": "Nothing, it propagates"
        },
        {
          "id": "d",
          "text": "TypeError"
        }
      ],
      "correct": "b",
      "explanation": "ConnectTimeout is a subclass of TimeoutException, which is a TransportError and therefore an HTTPError. The first matching except clause wins, so 'timeout' prints."
    },
    {
      "id": "httpx-q6",
      "type": "mcq",
      "prompt": "What is httpx's default timeout if you pass nothing?",
      "options": [
        {
          "id": "a",
          "text": "No timeout"
        },
        {
          "id": "b",
          "text": "5 seconds for each of connect, read, write and pool"
        },
        {
          "id": "c",
          "text": "30 seconds total"
        },
        {
          "id": "d",
          "text": "1 second"
        }
      ],
      "correct": "b",
      "explanation": "httpx defaults to a 5s timeout per phase. Passing timeout=None disables it, which risks hanging forever on an unresponsive server."
    },
    {
      "id": "httpx-q7",
      "type": "mcq",
      "prompt": "Eight tasks call `async with sem: await client.get(...)` with `Semaphore(3)`. What is the maximum number of requests in flight?",
      "options": [
        {
          "id": "a",
          "text": "8"
        },
        {
          "id": "b",
          "text": "3"
        },
        {
          "id": "c",
          "text": "1"
        },
        {
          "id": "d",
          "text": "5"
        }
      ],
      "correct": "b",
      "explanation": "The semaphore admits three tasks at a time into the block; the other five wait their turn."
    }
  ]
}
```
$md$, 20, $json$[{"id":"httpx-q4","type":"mcq","correct":"b"},{"id":"httpx-q5","type":"mcq","correct":"b"},{"id":"httpx-q6","type":"mcq","correct":"b"},{"id":"httpx-q7","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('944185df-acc8-5c5c-9143-d5aaa023d166', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', '`concurrent.futures`: One Pool API for Threads and Processes', 'notes', 13, $md$The Multithreading lesson introduced `ThreadPoolExecutor`. Its sibling `ProcessPoolExecutor` has the identical API, so moving from I/O-bound to CPU-bound work is a one-word change. This lesson shows the swap, how to collect results and errors, and the rule for choosing a tool.

## Same API, different workers

```python
from concurrent.futures import ThreadPoolExecutor, ProcessPoolExecutor
import time

def fetch(url):
    time.sleep(0.5)            # stands in for a network wait: the GIL is released
    return f"fetched {url}"

def crunch(n):
    return sum(i * i for i in range(n))   # pure computation: holds the GIL

if __name__ == "__main__":     # required for process pools on spawn platforms (Windows/macOS)
    urls = ["a", "b", "c", "d"]

    with ThreadPoolExecutor(max_workers=4) as ex:      # I/O-bound -> threads
        print(list(ex.map(fetch, urls)))

    with ProcessPoolExecutor(max_workers=2) as ex:     # CPU-bound -> processes
        print(list(ex.map(crunch, [10**6, 10**6, 10**6, 10**6])))
```

`map` returns results in **input order**, not completion order. Both executors are context managers: leaving the `with` block waits for all work and shuts the workers down.

Processes bypass the GIL because each worker has its own interpreter, but arguments and return values must be picklable, and starting workers costs far more than starting threads. For tiny tasks the process pool can be slower than a plain loop.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-executors-same-api-q1",
      "type": "mcq",
      "prompt": "You have a ThreadPoolExecutor job that is now CPU-bound (hashing large files). What is the smallest correct change?",
      "options": [
        { "id": "a", "text": "Swap ThreadPoolExecutor for ProcessPoolExecutor; the rest of the code stays the same" },
        { "id": "b", "text": "Increase max_workers on the thread pool until it is fast enough" },
        { "id": "c", "text": "Wrap the work in asyncio.gather" },
        { "id": "d", "text": "Call time.sleep(0) inside the function to release the GIL" }
      ],
      "correct": "a",
      "explanation": "CPU-bound Python code holds the GIL, so more threads don't help. ProcessPoolExecutor shares the API but runs workers in separate interpreters, giving real parallelism."
    },
    {
      "id": "concurrency-executors-same-api-q2",
      "type": "mcq",
      "prompt": "Why is `if __name__ == \"__main__\":` needed around a ProcessPoolExecutor on Windows/macOS?",
      "options": [
        { "id": "a", "text": "Workers re-import the main module (spawn), so unguarded pool creation would recursively start new pools" },
        { "id": "b", "text": "It makes the pool use more CPU cores" },
        { "id": "c", "text": "It is only a style convention with no runtime effect" },
        { "id": "d", "text": "It stops the GIL from being acquired" }
      ],
      "correct": "a",
      "explanation": "With the spawn start method each worker imports the main module. Without the guard, that import would create another pool, which fails or recurses."
    }
  ]
}
```

## `submit`, `Future` and `as_completed`

Use `submit` when you want results as they finish or per-task error handling:

```python
from concurrent.futures import ThreadPoolExecutor, as_completed
import time

def job(n):
    time.sleep(0.3 * (3 - n))   # later jobs finish first
    if n == 1:
        raise ValueError("bad input 1")
    return n * 10

with ThreadPoolExecutor(max_workers=3) as ex:
    futures = {ex.submit(job, n): n for n in range(3)}
    for fut in as_completed(futures):          # completion order, not submit order
        n = futures[fut]
        try:
            print(n, "->", fut.result())       # re-raises the worker's exception here
        except ValueError as e:
            print(n, "failed:", e)
```

An exception inside a worker is stored on the `Future` and only surfaces when you call `.result()` (or `.exception()`). With `ex.map`, it is raised when you iterate to that item. Dropping the futures without reading them silently loses the error.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-executors-submit-q1",
      "type": "mcq",
      "prompt": "Where does an exception raised inside a worker submitted with ex.submit(...) surface?",
      "options": [
        { "id": "a", "text": "When you call .result() on the returned Future" },
        { "id": "b", "text": "Immediately in the main thread at submit time" },
        { "id": "c", "text": "Nowhere; worker exceptions are always swallowed" },
        { "id": "d", "text": "Only when the executor is garbage collected" }
      ],
      "correct": "a",
      "explanation": "The exception is stored on the Future and re-raised by .result(). If you never read the Future, the error is lost."
    }
  ]
}
```

## Choosing the tool

| Workload | Best tool | Why |
|---|---|---|
| I/O-bound, blocking libraries | `ThreadPoolExecutor` / `threading` | The GIL is released while waiting |
| I/O-bound, many thousands of connections | `asyncio` | One thread, no per-task OS thread cost |
| CPU-bound | `ProcessPoolExecutor` / `multiprocessing` | Separate interpreters, no shared GIL |
| "Just run this function over an iterable" | `concurrent.futures` | Handles worker lifecycle and result collection |

Inside async code, push blocking or CPU work off the event loop with `asyncio.to_thread` or `loop.run_in_executor(process_pool, ...)` (see the blocking-calls lesson).

## Key takeaways

- `ThreadPoolExecutor` and `ProcessPoolExecutor` share one API; pick by workload, not by habit.
- `map` keeps input order; `as_completed` gives completion order.
- Errors live on the `Future` until you read the result.
- Process pools need picklable arguments, a `__main__` guard, and tasks big enough to repay the startup cost.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-executors-choose-q1",
      "type": "mcq",
      "prompt": "Which workload is the best fit for ProcessPoolExecutor?",
      "options": [
        { "id": "a", "text": "Resizing 500 large images" },
        { "id": "b", "text": "Calling 500 REST endpoints" },
        { "id": "c", "text": "Reading 500 rows one at a time from a remote database" },
        { "id": "d", "text": "Waiting on 500 websocket messages" }
      ],
      "correct": "a",
      "explanation": "Image resizing is CPU-bound, so separate processes give real parallelism. The other options are I/O waits where threads or asyncio are cheaper."
    }
  ]
}
```
$md$, 15, $json$[{"id":"concurrency-executors-same-api-q1","type":"mcq","correct":"a"},{"id":"concurrency-executors-same-api-q2","type":"mcq","correct":"a"},{"id":"concurrency-executors-submit-q1","type":"mcq","correct":"a"},{"id":"concurrency-executors-choose-q1","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Iterators & Generators
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('98b68cee-490d-5b44-a0f5-50f1333a1d8f', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Iterators & Generators', 8, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('9ca8601e-3dd5-5468-a643-88bdc1e7a3af', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '98b68cee-490d-5b44-a0f5-50f1333a1d8f', 'Iterators', 'notes', 0, $md$Every `for x in obj:` loop in Python is powered by the **iterator protocol** — two dunder methods, `__iter__` and `__next__`. Understanding this protocol is what lets you explain *why* a `for` loop works on a list, a file, a dict, and a generator, all through the same syntax.

## The protocol: `__iter__` + `__next__`

- `__iter__(self)` returns an **iterator** — an object that knows how to produce the next value. For an object that's already an iterator, this is conventionally `return self`.
- `__next__(self)` returns the next value, or raises `StopIteration` when there's nothing left.

```python
class MyIterator:
    def __init__(self, start, end):
        self.current = start
        self.end = end

    def __iter__(self):
        return self  # an iterator returns itself here

    def __next__(self):
        if self.current >= self.end:
            raise StopIteration
        value = self.current
        self.current += 1
        return value

iterator = MyIterator(1, 5)
for num in iterator:
    print(num)  # 1, 2, 3, 4
```

`for num in iterator:` is doing this under the hood: call `iter(iterator)` once (returns `self`), then call `next(iterator)` repeatedly, catching `StopIteration` to know when to stop.

## Iterators are stateful and consumed once

```python
iterator = MyIterator(1, 5)
print(list(iterator))  # [1, 2, 3, 4]
print(list(iterator))  # [] — already exhausted; current is now stuck at 5
```

This is the gotcha that separates iterators from collections like `list`: a `list` can be looped over any number of times because each `for` loop calls `__iter__` and gets a *fresh* iterator over the same data. `MyIterator.__iter__` returns `self` — the *same* stateful object — so once its internal `current` reaches `end`, every future iteration attempt starts already exhausted.

## Iterable vs. iterator — a distinction interviewers probe

- **Iterable**: any object with `__iter__` (a `list`, `dict`, `str`, or a custom class like `MyIterator`) — something you *can* call `iter()` on.
- **Iterator**: the object `__iter__` returns — something with `__next__` that tracks position and can be *consumed*.

Every iterator is iterable (its `__iter__` returns itself), but not every iterable is an iterator — a `list` is iterable but is not itself an iterator (calling `next()` directly on a list raises `TypeError`; you must first call `iter(my_list)`).

```knowledge-check
{
  "questions": [
    {
      "id": "iterators-testing-iterators-q1",
      "type": "mcq",
      "prompt": "What must `__next__` do once there are no more values to produce?",
      "options": [
        { "id": "a", "text": "Return None" },
        { "id": "b", "text": "Raise StopIteration" },
        { "id": "c", "text": "Return an empty list" },
        { "id": "d", "text": "Silently loop forever" }
      ],
      "correct": "b",
      "explanation": "StopIteration is the signal the for loop (and iter()/next() machinery generally) listens for to know iteration is complete."
    },
    {
      "id": "iterators-testing-iterators-q2",
      "type": "mcq",
      "prompt": "Why does looping over the same `MyIterator` instance twice produce results the second time but not the first — i.e. why is the second loop empty?",
      "options": [
        { "id": "a", "text": "It isn't empty — this is a trick question" },
        { "id": "b", "text": "__iter__ returns self, so both loops share the same stateful `current` counter, which the first loop already advanced to `end`" },
        { "id": "c", "text": "Python automatically resets custom iterators between loops" },
        { "id": "d", "text": "MyIterator can only be looped over inside a with block" }
      ],
      "correct": "b",
      "explanation": "Because __iter__ returns self instead of a fresh object, both for loops operate on the exact same current/end state — the first loop exhausts it, so the second loop's first __next__ call immediately raises StopIteration."
    }
  ]
}
```
$md$, 15, $json$[{"id":"iterators-testing-iterators-q1","type":"mcq","correct":"b"},{"id":"iterators-testing-iterators-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('6a496224-0762-5fc9-9479-7ba522e96442', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '98b68cee-490d-5b44-a0f5-50f1333a1d8f', 'Generators', 'notes', 1, $md$A generator is the easy way to build something that satisfies the iterator protocol from the previous lesson, without hand-writing `__iter__`/`__next__`/`StopIteration` yourself. Any function containing `yield` becomes a **generator function** — calling it doesn't run its body; it returns a generator object that runs the body lazily, one `yield` at a time.

## Calling a generator function doesn't execute it

```python
def my_generator():
    yield 1
    yield 2
    yield 3

gen = my_generator()   # nothing has printed yet — no code inside has run
print(next(gen))       # 1 — runs up to the first yield, pauses there
print(next(gen))       # 2 — resumes, runs to the second yield
print(next(gen))       # 3
print(next(gen))       # raises StopIteration — body has run to completion
```

This is the detail interviewers probe most: `my_generator()` returns immediately with a generator object — none of the function body has executed. Execution only happens as `next()` is called, and each call resumes exactly where the previous one left off (all local variables preserved), rather than starting the function over.

## `send()`: passing a value *into* a paused generator

`yield` isn't just an output — it can also be an expression that receives a value:

```python
def generator_with_send():
    value = yield "Start"       # pauses here, yielding "Start"
    yield f"Received: {value}"  # resumes here when send() is called

gen = generator_with_send()
print(next(gen))          # Start — runs to the first yield
print(gen.send("Data"))   # Received: Data — "Data" becomes `value`, runs to the next yield
```

`gen.send("Data")` does two things atomically: it resumes the paused generator with `"Data"` as the *result* of the `yield "Start"` expression, and it runs until the next `yield` (or `StopIteration`). The first `next(gen)` call is required before `send()` can pass a real value in — there's no paused `yield` expression to receive it until the generator has started.

## Why generators exist: laziness and memory

```python
def squares_list(n):
    return [i * i for i in range(n)]   # builds the entire list in memory up front

def squares_gen(n):
    for i in range(n):
        yield i * i                     # produces one value at a time, on demand

# squares_list(10_000_000) allocates ~10 million ints immediately.
# squares_gen(10_000_000) allocates nothing until you actually iterate it.
total = sum(squares_gen(10_000_000))
```

`squares_gen` never holds more than one value in memory at a time — this is why generators are the standard tool for streaming large datasets, reading huge files line by line, or building infinite sequences that would be impossible to materialize as a list.

```knowledge-check
{
  "questions": [
    {
      "id": "iterators-testing-generators-q1",
      "type": "mcq",
      "prompt": "What happens when you call `gen = my_generator()` on a function containing `yield`?",
      "options": [
        { "id": "a", "text": "The entire function body runs immediately and gen holds the final return value" },
        { "id": "b", "text": "Nothing in the function body executes yet — gen is a generator object, and execution starts on the first next(gen) call" },
        { "id": "c", "text": "It raises a SyntaxError because generator functions can't be called directly" },
        { "id": "d", "text": "It runs until the first yield and then returns None" }
      ],
      "correct": "b",
      "explanation": "Calling a generator function only constructs the generator object. No code in the function body runs until next() is called on it."
    },
    {
      "id": "iterators-testing-generators-q2",
      "type": "mcq",
      "prompt": "Why is a generator preferred over building a full list for processing a very large dataset?",
      "options": [
        { "id": "a", "text": "Generators run faster per-element than list comprehensions in every case" },
        { "id": "b", "text": "Generators produce one value at a time on demand, so memory usage stays constant instead of scaling with dataset size" },
        { "id": "c", "text": "Lists cannot hold more than a few thousand elements" },
        { "id": "d", "text": "Generators automatically parallelize the work across CPU cores" }
      ],
      "correct": "b",
      "explanation": "A list comprehension materializes every element in memory before you can use any of them. A generator yields one value at a time, so memory usage stays flat regardless of how many items are eventually produced."
    }
  ]
}
```
$md$, 15, $json$[{"id":"iterators-testing-generators-q1","type":"mcq","correct":"b"},{"id":"iterators-testing-generators-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Data Model & Descriptors
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('a1f87708-c87d-52ce-97b0-2349db4da084', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Data Model & Descriptors', 9, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('0518f441-7052-525d-b58a-33edabd41fbf', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'a1f87708-c87d-52ce-97b0-2349db4da084', 'The Python Data Model (Magic / Dunder Methods)', 'notes', 0, $md$The Python data model is the set of special (`__dunder__`) methods that define how your objects interact with the language's own built-in operators and functions: `+`, `len()`, `print()`, `for ... in`, `with`, `==`, and more. Implementing the right dunder methods makes a custom class behave like a built-in type instead of a second-class citizen that needs its own bespoke API.

## Without the data model: everything needs its own method name

```python
class Vector:
    def __init__(self, x, y):
        self.x = x
        self.y = y

    def add(self, other):
        return Vector(self.x + other.x, self.y + other.y)

    def to_string(self):
        return f"Vector({self.x}, {self.y})"

v1 = Vector(1, 2)
v2 = Vector(3, 4)
v3 = v1.add(v2)
print(v3.to_string())  # Vector(4, 6)
```

This works, but `v1.add(v2)` and `v3.to_string()` are bespoke APIs — nobody who hasn't read this class's source knows to call `.add()` instead of `+`, or `.to_string()` instead of `print()`.

## With the data model: it behaves like a built-in

```python
class Vector:
    def __init__(self, x, y):
        self.x = x
        self.y = y

    def __add__(self, other):
        return Vector(self.x + other.x, self.y + other.y)

    def __eq__(self, other):
        return self.x == other.x and self.y == other.y

    def __repr__(self):
        return f"Vector({self.x}, {self.y})"

v1 = Vector(1, 2)
v2 = Vector(3, 4)

print(v1 + v2)          # Vector(4, 6) — __add__ backs the + operator
print(v1 == Vector(1, 2))  # True — __eq__ backs ==
print(v1)                # Vector(1, 2) — __repr__ backs print()/the REPL
```

`v1 + v2` now works because `+` on any object first looks for `__add__`. `print(v1)` works because `print()` calls `repr()` on objects without a friendlier `__str__`, and `repr()` calls `__repr__`. None of this is special-cased for `Vector` — it's the exact same protocol every built-in type (`int`, `str`, `list`) already implements.

## The dunders that come up most in interviews

- `__init__` — construction (not actually "the constructor" — `__new__` is, but `__init__` is what almost everyone means)
- `__repr__` / `__str__` — unambiguous debug representation vs. readable display representation
- `__len__` — backs `len(obj)`
- `__eq__` / `__hash__` — backs `==` and whether an object can be a dict key / set member (defining `__eq__` without `__hash__` makes instances unhashable by default)
- `__enter__` / `__exit__` — backs the `with` statement (context managers, covered later in this course)
- `__iter__` / `__next__` — backs `for x in obj` (iterators, covered later in this course)

```knowledge-check
{
  "questions": [
    {
      "id": "oop-collections-data-model-q1",
      "type": "mcq",
      "prompt": "Why does `v1 + v2` work for a custom Vector class with no operator overloading library involved?",
      "options": [
        { "id": "a", "text": "Python guesses what + should do based on the attribute names" },
        { "id": "b", "text": "The + operator looks for a __add__ method on the left operand and calls it" },
        { "id": "c", "text": "+ only works on numbers; this would actually raise a TypeError" },
        { "id": "d", "text": "Vector must inherit from a special Addable base class" }
      ],
      "correct": "b",
      "explanation": "Every operator in Python is backed by a dunder method. + calls __add__ (falling back to __radd__ on the right operand if needed) — defining __add__ is how a class opts into the + operator."
    },
    {
      "id": "oop-collections-data-model-q2",
      "type": "mcq",
      "prompt": "What's a practical consequence of defining `__eq__` on a class without also defining `__hash__`?",
      "options": [
        { "id": "a", "text": "Nothing — hashing is unrelated to equality" },
        { "id": "b", "text": "Instances become unhashable by default, so they can't be used as dict keys or put in a set" },
        { "id": "c", "text": "Python automatically writes a correct __hash__ for you" },
        { "id": "d", "text": "== stops working entirely" }
      ],
      "correct": "b",
      "explanation": "Python's default __hash__ is based on object identity, which would be inconsistent with a custom __eq__ based on value. To prevent that inconsistency, defining __eq__ sets __hash__ to None unless you also define it explicitly."
    }
  ]
}
```
$md$, 15, $json$[{"id":"oop-collections-data-model-q1","type":"mcq","correct":"b"},{"id":"oop-collections-data-model-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('af5ce63e-3c3a-5f41-af28-d8d5952d9c0f', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'a1f87708-c87d-52ce-97b0-2349db4da084', 'Method Resolution Order (MRO)', 'notes', 1, $md$When a class inherits from multiple parents, and more than one of those parents defines the same method, which one wins? Python answers this with the **Method Resolution Order (MRO)** — a single, deterministic list of classes, computed once per class, that attribute and method lookup walks in order, stopping at the first match.

## The simple case: left-to-right

```python
class A:
    def greet(self):
        print("Hello from A")

class B:
    def greet(self):
        print("Hello from B")

class C(A, B):
    pass

c = C()
c.greet()          # Hello from A — A is listed first in C(A, B)
print(C.__mro__)   # (C, A, B, object)
```

With no shared ancestor between `A` and `B`, the MRO is exactly the declaration order: `C`, then `A`, then `B`, then `object`. `c.greet()` finds `A.greet` first and stops.

## The diamond problem

The MRO gets interesting when the parents share a common ancestor — the classic **diamond**: `B` and `C` both inherit from `A`, and `D` inherits from both `B` and `C`.

```python
class A:
    def greet(self):
        print("Hello from A")

class B(A):
    pass

class C(A):
    def greet(self):
        print("Hello from C")

class D(B, C):
    pass

d = D()
d.greet()          # Hello from C
print(D.__mro__)   # (D, B, C, A, object)
```

Naive left-to-right depth-first search would check `D` → `B` → `A` (finds `greet` here) and stop, silently ignoring `C`'s more specific override. CPython instead uses **C3 linearization**, an algorithm that guarantees two properties: a class always appears before its parents, and the declared order of a class's own bases is preserved. Under C3, `A` is pushed all the way to the end — past both `B` and `C` — because `A` is an ancestor of both and must be resolved *after* anything more specific. That's why `D.__mro__` puts `C` before `A`: `B` has no `greet` of its own, so the search falls through to `C`, which does — not to `A`, which would bypass `C`'s override entirely.

## Why this matters

MRO is the mechanism `super()` actually uses — `super().__init__()` doesn't call "the parent class," it calls "the next class in the current instance's MRO," which is exactly why cooperative multiple inheritance (every class in a chain calling `super()`) works correctly even in diamond shapes. Getting a class hierarchy wrong here doesn't raise an error — it silently calls the wrong method, which is what makes MRO bugs painful to track down in large codebases with deep or wide inheritance.

```knowledge-check
{
  "questions": [
    {
      "id": "internals-mro-q1",
      "type": "mcq",
      "prompt": "class C(A, B): pass, where both A and B define greet(). Which one does c.greet() call?",
      "options": [
        { "id": "a", "text": "B's, because it's evaluated last" },
        { "id": "b", "text": "A's, because A is listed first in C(A, B) and the MRO checks bases left to right" },
        { "id": "c", "text": "Both are called, in order" },
        { "id": "d", "text": "It raises a TypeError for ambiguous inheritance" }
      ],
      "correct": "b",
      "explanation": "With no shared ancestor, the MRO is simply the declaration order: C, A, B, object. Lookup stops at the first match, which is A."
    },
    {
      "id": "internals-mro-q2",
      "type": "mcq",
      "prompt": "In the diamond D(B, C) where B(A) and C(A) both descend from A, and only C overrides greet(), why does d.greet() call C's version and not A's?",
      "options": [
        { "id": "a", "text": "C3 linearization places shared ancestor A after all of its more specific descendants (B and C), so the search reaches C's override before falling back to A" },
        { "id": "b", "text": "Python always prefers the second base class in a diamond" },
        { "id": "c", "text": "A's method is deleted automatically once subclassed twice" },
        { "id": "d", "text": "It's undefined behavior and differs by Python version" }
      ],
      "correct": "a",
      "explanation": "C3 linearization guarantees a class appears before its ancestors in the MRO. D's MRO is (D, B, C, A, object) — B has no greet of its own, so lookup falls through to C's override before ever reaching A."
    }
  ]
}
```
$md$, 15, $json$[{"id":"internals-mro-q1","type":"mcq","correct":"b"},{"id":"internals-mro-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('f75685cf-ea22-5da3-96ea-78efee05b98e', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'a1f87708-c87d-52ce-97b0-2349db4da084', 'Callable Objects (`__call__`)', 'notes', 2, $md$Defining `__call__` on a class makes its instances callable with `()`, exactly like a function. This matters when you need a function-like object that also carries persistent state — cleaner than a closure once that state needs to be inspected, updated, or shared after creation.

## A callable instance

```python
class Multiplier:
    def __init__(self, factor):
        self.factor = factor

    def __call__(self, value):
        return self.factor * value

doubler = Multiplier(2)
tripler = Multiplier(3)

print(doubler(5))  # 10 — calling the instance invokes __call__
print(tripler(5))  # 15

print(callable(doubler))  # True — instances of a class defining __call__ are callable
```

`doubler(5)` is syntactic sugar for `doubler.__call__(5)`, the same way `len(x)` is sugar for `x.__len__()`. `doubler` and `tripler` are two independent objects, each holding its own `factor` — a closure could capture `factor` too, but couldn't offer `doubler.factor = 4` to reconfigure it after creation the way an attribute can.

## Closures vs. callable objects

A closure works fine for one piece of hidden state:

```python
def make_multiplier(factor):
    def multiply(value):
        return factor * value
    return multiply

doubler = make_multiplier(2)
print(doubler(5))  # 10
```

But once you need *multiple* pieces of state, methods that manipulate that state, or the ability to inspect/mutate it from outside, a callable class scales better than a closure with more and more captured variables:

```python
class RateLimiter:
    def __init__(self, max_calls):
        self.max_calls = max_calls
        self.calls_made = 0

    def __call__(self, *args, **kwargs):
        if self.calls_made >= self.max_calls:
            raise RuntimeError("rate limit exceeded")
        self.calls_made += 1
        return f"call #{self.calls_made} allowed"

limiter = RateLimiter(max_calls=2)
print(limiter())              # call #1 allowed
print(limiter())              # call #2 allowed
print(limiter.calls_made)     # 2 — state is directly inspectable
try:
    limiter()
except RuntimeError as e:
    print("blocked:", e)
```

## Where this shows up in real code

Strategy-pattern implementations (swap in different callable "strategy" objects that share an interface), scikit-learn-style transformers, and any decorator implemented as a class instead of a nested function all rely on `__call__`. A class-based decorator is a common real-world example:

```python
class CountCalls:
    def __init__(self, func):
        self.func = func
        self.count = 0

    def __call__(self, *args, **kwargs):
        self.count += 1
        return self.func(*args, **kwargs)

@CountCalls
def greet(name):
    return f"Hello, {name}"

print(greet("Ana"))   # Hello, Ana
print(greet("Kim"))   # Hello, Kim
print(greet.count)    # 2
```

`@CountCalls` here replaces `greet` with a `CountCalls` *instance* — `greet(...)` then works because that instance is callable.

```knowledge-check
{
  "questions": [
    {
      "id": "async-typing-callable-objects-q1",
      "type": "mcq",
      "prompt": "What does doubler(5) actually invoke when doubler is an instance of a class defining __call__?",
      "options": [
        { "id": "a", "text": "doubler.__init__(5)" },
        { "id": "b", "text": "doubler.__call__(5)" },
        { "id": "c", "text": "A new instance is created and its constructor is called" },
        { "id": "d", "text": "It raises a TypeError — instances aren't callable in Python" }
      ],
      "correct": "b",
      "explanation": "Using () on an object calls its __call__ method — obj(5) is sugar for obj.__call__(5), the same relationship len(x) has to x.__len__()."
    },
    {
      "id": "async-typing-callable-objects-q2",
      "type": "mcq",
      "prompt": "When does a callable class start to scale better than a closure for holding state?",
      "options": [
        { "id": "a", "text": "Never — closures are always the better choice" },
        { "id": "b", "text": "Once you need multiple pieces of state, methods that operate on it, or the ability to inspect/mutate it from outside the callable" },
        { "id": "c", "text": "Only when performance is critical, since closures are always slower" },
        { "id": "d", "text": "Only in multithreaded code" }
      ],
      "correct": "b",
      "explanation": "A closure works fine for one hidden variable. Once state grows (multiple fields, methods, external inspection like limiter.calls_made), a class with __call__ organizes that far better than a growing set of captured closure variables."
    },
    {
      "id": "async-typing-callable-objects-q3",
      "type": "mcq",
      "prompt": "In `@CountCalls` applied to greet, what does greet refer to after decoration?",
      "options": [
        { "id": "a", "text": "The original greet function, unchanged" },
        { "id": "b", "text": "A CountCalls instance wrapping the original function — callable because CountCalls defines __call__" },
        { "id": "c", "text": "The CountCalls class itself" },
        { "id": "d", "text": "None — class-based decorators aren't valid syntax" }
      ],
      "correct": "b",
      "explanation": "@CountCalls calls CountCalls(greet), producing an instance. greet is rebound to that instance; greet(\"Ana\") works because CountCalls.__call__ makes instances callable, forwarding to the wrapped function."
    }
  ]
}
```
$md$, 10, $json$[{"id":"async-typing-callable-objects-q1","type":"mcq","correct":"b"},{"id":"async-typing-callable-objects-q2","type":"mcq","correct":"b"},{"id":"async-typing-callable-objects-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('79723416-8c0d-54d9-ac46-a56ab7accfc4', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'a1f87708-c87d-52ce-97b0-2349db4da084', 'Descriptors (Typed + CachedProperty)', 'notes', 3, $md$`@property` is the descriptor you already know — descriptors are the general mechanism behind it. A descriptor is any object defining `__get__`/`__set__` (or just `__get__`) and assigned as a *class* attribute; Python routes attribute access on instances through those methods instead of a plain `__dict__` lookup. This is how validated attributes, cached properties, and ORM fields are all built under the hood.

## Data descriptors: `__get__` and `__set__`

A descriptor defining both `__get__` and `__set__` is a **data descriptor** — it takes priority over the instance's own `__dict__` for every access, which is what lets it enforce rules on every read and write:

```python
from typing import Any

class Typed:
    """Enforces a type on every assignment to the attribute it manages."""

    def __init__(self, name: str, expected_type: type) -> None:
        self.name = name
        self.expected_type = expected_type

    def __get__(self, instance: Any, owner: type = None) -> Any:
        if instance is None:
            return self  # accessed on the class itself, e.g. Point.x
        return instance.__dict__.get(self.name)

    def __set__(self, instance: Any, value: Any) -> None:
        if not isinstance(value, self.expected_type):
            raise TypeError(f"{self.name} must be {self.expected_type.__name__}")
        instance.__dict__[self.name] = value

class Point:
    x = Typed("x", int)  # descriptors are declared at the CLASS level
    y = Typed("y", int)

    def __init__(self, x: int, y: int) -> None:
        self.x = x  # routed through Typed.__set__
        self.y = y

p = Point(3, 4)
print(p.x, p.y)  # 3 4 — routed through Typed.__get__

try:
    p.x = 2.5
except TypeError as e:
    print("blocked:", e)  # x must be int
```

`Point.x` and `Point.y` are the *same* `Typed` instance shared by every `Point` — the actual per-instance value lives in `instance.__dict__["x"]`, not on the descriptor itself. That's why `__set__` writes to `instance.__dict__[self.name]` rather than `self.value = value`: storing it on `self` would make every `Point` share one `x`.

## Non-data descriptors: caching with just `__get__`

A descriptor defining only `__get__` (no `__set__`) is a **non-data descriptor** — and the instance's own `__dict__` takes priority over it once something is stored there under the same name. That asymmetry is exactly what makes a cheap cached-property pattern possible: compute once, then let the plain instance attribute shadow the descriptor on every later access:

```python
class CachedProperty:
    def __init__(self, func):
        self.func = func
        self.__doc__ = func.__doc__

    def __get__(self, instance, owner=None):
        if instance is None:
            return self
        value = self.func(instance)
        instance.__dict__[self.func.__name__] = value  # shadows this descriptor from now on
        return value

class Point:
    x = Typed("x", int)
    y = Typed("y", int)

    def __init__(self, x: int, y: int) -> None:
        self.x = x
        self.y = y

    @CachedProperty
    def hypot(self):
        print("computing hypot")
        from math import hypot
        return hypot(self.x, self.y)

p = Point(3, 4)
print(p.hypot)  # "computing hypot" printed, then 5.0
print(p.hypot)  # 5.0 — no "computing hypot" print; instance.__dict__["hypot"] now shadows the descriptor
```

The first `p.hypot` access finds nothing under `"hypot"` in `p.__dict__`, so Python falls back to the class-level `CachedProperty` descriptor's `__get__`, which computes the value *and* stores it directly on the instance. The second access finds `"hypot"` already in `p.__dict__` and returns that directly — the descriptor's `__get__` never even runs again, because a non-data descriptor loses to an instance attribute of the same name.

## Why `Typed` doesn't have this problem

`Typed` defines `__set__`, making it a *data* descriptor — data descriptors always win over `instance.__dict__`, even after a value has been assigned. That's the difference that matters: use a data descriptor when every access must be validated (there's no safe point to "stop checking"), and a non-data descriptor when the first computation should permanently short-circuit future lookups.

```knowledge-check
{
  "questions": [
    {
      "id": "async-typing-descriptors-q1",
      "type": "mcq",
      "prompt": "Why does Typed.__set__ store the value in instance.__dict__[self.name] instead of on self (the descriptor)?",
      "options": [
        { "id": "a", "text": "It's just a style preference with no functional effect" },
        { "id": "b", "text": "The Typed instance (e.g. Point.x) is shared by every Point instance — storing the value on self would make all Points share one x" },
        { "id": "c", "text": "instance.__dict__ is faster to write to than a plain attribute" },
        { "id": "d", "text": "Python requires descriptors to never store any state" }
      ],
      "correct": "b",
      "explanation": "Point.x is one Typed object shared across every Point instance. Storing per-instance data on that shared descriptor would leak state between unrelated instances — instance.__dict__ keeps each Point's x separate."
    },
    {
      "id": "async-typing-descriptors-q2",
      "type": "mcq",
      "prompt": "Why does the second access to p.hypot NOT print \"computing hypot\" again?",
      "options": [
        { "id": "a", "text": "CachedProperty.__get__ has internal logic that skips computation on even-numbered calls" },
        { "id": "b", "text": "The first access stored the result directly in instance.__dict__[\"hypot\"], which — since CachedProperty is a non-data descriptor (no __set__) — now takes priority over the descriptor on every later lookup" },
        { "id": "c", "text": "Python automatically caches all @property-style decorators" },
        { "id": "d", "text": "hypot becomes a class attribute after the first call" }
      ],
      "correct": "b",
      "explanation": "A non-data descriptor (only __get__, no __set__) loses to an instance attribute of the same name. Once p.__dict__[\"hypot\"] exists, Python finds it before ever consulting the CachedProperty descriptor again."
    },
    {
      "id": "async-typing-descriptors-q3",
      "type": "mcq",
      "prompt": "Why does Typed keep enforcing type checks on every write, while CachedProperty stops running after the first read?",
      "options": [
        { "id": "a", "text": "Typed defines __set__ (a data descriptor, which always overrides instance.__dict__); CachedProperty only defines __get__ (a non-data descriptor, which instance.__dict__ overrides once populated)" },
        { "id": "b", "text": "Typed is simply written with a while loop and CachedProperty isn't" },
        { "id": "c", "text": "There is no real difference — both behave identically" },
        { "id": "d", "text": "CachedProperty is deprecated in favor of Typed" }
      ],
      "correct": "a",
      "explanation": "Data descriptors (with __set__) always take priority over instance.__dict__, so every p.x = value keeps going through Typed.__set__. Non-data descriptors (only __get__) lose to instance.__dict__ once a same-named entry exists there, which is exactly the mechanism CachedProperty uses to short-circuit future computation."
    }
  ]
}
```
$md$, 15, $json$[{"id":"async-typing-descriptors-q1","type":"mcq","correct":"b"},{"id":"async-typing-descriptors-q2","type":"mcq","correct":"b"},{"id":"async-typing-descriptors-q3","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('21acad42-005b-5552-8ffa-110ec776bdf7', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'a1f87708-c87d-52ce-97b0-2349db4da084', '`operator.attrgetter`', 'notes', 4, $md$Sorting a list of objects by an attribute is usually written with a lambda: `sorted(people, key=lambda p: p.age)`. `operator.attrgetter` does the same job, implemented in C instead of as a Python-level closure — and, more importantly, it can reach into **nested** attributes using a dotted string, which a lambda can do too but only by hardcoding the path.

## Basic use

```python
from operator import attrgetter

class Address:
    def __init__(self, city, state):
        self.city = city
        self.state = state

class Person:
    def __init__(self, name, address):
        self.name = name
        self.address = address

people = [
    Person("Alice", Address("New York", "NY")),
    Person("Bob", Address("Chicago", "IL")),
    Person("Charlie", Address("Los Angeles", "CA")),
]

sorted_people = sorted(people, key=attrgetter("address.city"))
print([p.name for p in sorted_people])  # ['Bob', 'Charlie', 'Alice']
```

`attrgetter("address.city")` returns a callable equivalent to `lambda p: p.address.city` — but it accepts the attribute path as a **string**, which a lambda cannot without an `eval` or a chain of `getattr` calls.

## Why the string form matters

```python
# A sort key chosen at runtime — e.g. from a query parameter or config file
sort_key = "address.city"   # could just as easily be "name" or "address.state"
sorted_people = sorted(people, key=attrgetter(sort_key))
```

This is the actual reason to reach for `attrgetter` over a lambda: when the attribute to sort by isn't known until runtime (a user-selected column, a config-driven report), a lambda would need to build the path dynamically with `getattr` chains itself — `attrgetter` already does exactly that, and does it in C. `attrgetter` also accepts multiple attributes at once (`attrgetter("last_name", "first_name")` sorts by last name, then first name, as a tiebreak) and is a direct sibling of `operator.itemgetter` (the same idea for `obj[key]` access instead of `obj.attr`).

```knowledge-check
{
  "questions": [
    {
      "id": "internals-operator-attrgetter-q1",
      "type": "mcq",
      "prompt": "What can attrgetter(\"address.city\") do that a lambda p: p.address.city cannot?",
      "options": [
        { "id": "a", "text": "Accept the attribute path as a runtime string, so the sort key can be chosen dynamically (e.g. from config) without writing new code" },
        { "id": "b", "text": "Sort in descending order automatically" },
        { "id": "c", "text": "Handle attributes that don't exist without raising an error" },
        { "id": "d", "text": "Work on dictionaries as well as objects" }
      ],
      "correct": "a",
      "explanation": "Both express the same lookup, but attrgetter takes the path as a string, so it can be built at runtime from a variable — a lambda would need to hardcode the attribute chain or fall back to getattr/eval itself."
    },
    {
      "id": "internals-operator-attrgetter-q2",
      "type": "mcq",
      "prompt": "Besides accepting a dynamic string path, what's another practical advantage of attrgetter over an equivalent lambda?",
      "options": [
        { "id": "a", "text": "It's implemented in C, making it faster than an equivalent Python-level lambda closure" },
        { "id": "b", "text": "It automatically caches sort results" },
        { "id": "c", "text": "It changes the objects it sorts" },
        { "id": "d", "text": "It only works with tuples" }
      ],
      "correct": "a",
      "explanation": "attrgetter is implemented as a C-level callable in the operator module, which is measurably faster than an equivalent Python lambda for hot sort/key paths."
    }
  ]
}
```
$md$, 10, $json$[{"id":"internals-operator-attrgetter-q1","type":"mcq","correct":"a"},{"id":"internals-operator-attrgetter-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('48f32fc5-b2ed-59f6-89a2-3ce40db61897', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'a1f87708-c87d-52ce-97b0-2349db4da084', 'Dunder Catalog, Attribute Access & Class State', 'notes', 5, $md$The first data-model lesson covered the dunders interviewers ask about most. This one is the rest of the catalog (reflected and in-place operators, truthiness, containers, formatting, `__new__`/`__del__`), the attribute-access hooks and their recursion trap, `functools.total_ordering`, and the class-versus-instance state questions that always sit next to them.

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
$md$, 20, $json$[{"id":"advanced-python-interview-data-model-dunder-catalog-operators-q1","type":"mcq","correct":"a"},{"id":"advanced-python-interview-data-model-dunder-catalog-operators-q2","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-truthiness-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-truthiness-q2","type":"mcq","correct":"c"},{"id":"advanced-python-interview-data-model-dunder-catalog-containers-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-repr-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-repr-q2","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-attr-access-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-attr-access-q2","type":"mcq","correct":"a"},{"id":"advanced-python-interview-data-model-dunder-catalog-total-ordering-q1","type":"mcq","correct":"a"},{"id":"advanced-python-interview-data-model-dunder-catalog-lifecycle-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-meta-hooks-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-class-state-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-data-model-dunder-catalog-class-state-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Decorators, Dataclasses & Metaprogramming
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Decorators, Dataclasses & Metaprogramming', 10, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('1488a14d-359f-5da5-acd9-e3f9dc41e0e4', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', 'Advanced Decorators', 'notes', 0, $md$A basic decorator wraps a function to add one piece of behavior — logging, say. Senior interviews probe further: can a decorator carry its own state across calls? Can several stack together? Can it take arguments? Can it modify a *class* instead of a function? All four come up constantly in real codebases (caching, auth, rate limiting, ORMs), so being fluent with them is a strong signal.

## Attaching state to the wrapper

A decorator's inner `wrapper` function is a closure — it can hang extra data directly off itself as an attribute, which callers can then read:

```python
def call_counter(func):
    def wrapper(*args, **kwargs):
        wrapper.calls += 1
        print(f"Call {wrapper.calls} to {func.__name__}")
        return func(*args, **kwargs)
    wrapper.calls = 0
    return wrapper

@call_counter
def greet(name):
    print(f"Hello, {name}!")

greet("Alice")  # Call 1 to greet
greet("Bob")    # Call 2 to greet
print("Total calls:", greet.calls)  # Total calls: 2
```

The counter lives on `wrapper`, not on `greet` — after decoration, `greet` *is* `wrapper`, so `greet.calls` works fine.

## Caching results

The same closure trick builds a memoizing decorator: keep a dict alive across calls, keyed by the arguments:

```python
def cache(func):
    stored_results = {}
    def wrapper(*args):
        if args not in stored_results:
            stored_results[args] = func(*args)
        return stored_results[args]
    return wrapper

@cache
def fib(n):
    if n < 2:
        return n
    return fib(n - 1) + fib(n - 2)

print(fib(30))  # instant — without caching this would be exponential
```

This is exactly what `functools.lru_cache` does for you (covered in a later lesson) — knowing how to hand-roll it shows you understand *why* the built-in one works, not just how to import it.

## Stacking decorators

Decorators apply bottom-up but *run* outside-in, like nested function calls:

```python
def authenticate(func):
    def wrapper(*args, **kwargs):
        print("Authenticating...")
        return func(*args, **kwargs)
    return wrapper

def log(func):
    def wrapper(*args, **kwargs):
        print(f"Logging call to {func.__name__}")
        return func(*args, **kwargs)
    return wrapper

@authenticate
@log
def access_data():
    print("Accessing sensitive data")

access_data()
# Authenticating...
# Logging call to access_data
# Accessing sensitive data
```

`access_data` is first wrapped by `log`, then that result is wrapped by `authenticate` — so `authenticate`'s "Authenticating..." print runs first, then it calls into the `log`-wrapped function.

## Decorators that take arguments

A decorator factory is a function that *returns* a decorator, letting you parameterize the behavior:

```python
import time

def timer(unit="seconds"):
    def decorator(func):
        def wrapper(*args, **kwargs):
            start = time.perf_counter()
            result = func(*args, **kwargs)
            duration = time.perf_counter() - start
            if unit == "milliseconds":
                duration *= 1000
            print(f"{func.__name__} took {duration:.2f} {unit}")
            return result
        return wrapper
    return decorator

@timer(unit="milliseconds")
def slow_function():
    time.sleep(0.05)

slow_function()  # slow_function took ~50.00 milliseconds
```

`@timer(unit="milliseconds")` first calls `timer(unit="milliseconds")`, which returns `decorator` — *that* is what actually wraps `slow_function`. Three layers deep, but each layer is just an ordinary closure.

## Class decorators

A decorator doesn't have to wrap a function — applied to a class, it receives the class object itself and can mutate or replace it:

```python
def add_method(cls):
    def new_method(self):
        return "I am a new method!"
    cls.new_method = new_method
    return cls

@add_method
class MyClass:
    pass

obj = MyClass()
print(obj.new_method())  # I am a new method!
```

Frameworks use this pattern to inject methods, register classes in a lookup table, or wrap every method with instrumentation — without the class author having to write that plumbing themselves.

```knowledge-check
{
  "questions": [
    {
      "id": "decorators-dataclasses-advanced-decorators-q1",
      "type": "mcq",
      "prompt": "In the call_counter example, why does greet.calls work after decoration?",
      "options": [
        { "id": "a", "text": "Python automatically copies attributes from the original function" },
        { "id": "b", "text": "greet is rebound to wrapper, and calls is an attribute set directly on wrapper" },
        { "id": "c", "text": "calls is a global variable shared by all decorated functions" },
        { "id": "d", "text": "It doesn't work — this would raise an AttributeError" }
      ],
      "correct": "b",
      "explanation": "@call_counter replaces greet with wrapper. wrapper.calls = 0 attaches an attribute directly to that function object, so greet.calls reads it fine after decoration."
    },
    {
      "id": "decorators-dataclasses-advanced-decorators-q2",
      "type": "mcq",
      "prompt": "For `@authenticate` stacked above `@log` on the same function, what runs first when the function is called?",
      "options": [
        { "id": "a", "text": "log's wrapper code, then authenticate's wrapper code" },
        { "id": "b", "text": "authenticate's wrapper code, then log's wrapper code" },
        { "id": "c", "text": "They run simultaneously" },
        { "id": "d", "text": "Only the topmost decorator (authenticate) ever runs" }
      ],
      "correct": "b",
      "explanation": "Decorators apply bottom-up (log wraps the function first, then authenticate wraps that result) but execute outside-in: calling the final object runs authenticate's wrapper first, which calls into log's wrapper."
    },
    {
      "id": "decorators-dataclasses-advanced-decorators-q3",
      "type": "mcq",
      "prompt": "Why does @timer(unit=\"milliseconds\") need three nested functions (timer, decorator, wrapper) instead of the usual two?",
      "options": [
        { "id": "a", "text": "It's a Python syntax requirement for all decorators" },
        { "id": "b", "text": "timer(unit=...) must first execute and return the actual decorator, since @ can only apply a single callable directly to the function" },
        { "id": "c", "text": "Extra nesting is only for readability and has no functional purpose" },
        { "id": "d", "text": "wrapper needs its own wrapper to handle *args" }
      ],
      "correct": "b",
      "explanation": "@timer(unit=\"milliseconds\") first calls timer(...), which must return something that @ can apply to slow_function — that something is decorator. decorator then returns wrapper, the function that actually runs at call time."
    }
  ]
}
```
$md$, 15, $json$[{"id":"decorators-dataclasses-advanced-decorators-q1","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-advanced-decorators-q2","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-advanced-decorators-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('9d1d56cf-d50f-553e-b700-ba9df3bb2658', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', '`functools`', 'notes', 1, $md$`functools` is the standard-library toolbox for working with functions themselves. Three tools from it come up constantly in senior interviews: `wraps` (fixes a subtle bug every hand-written decorator has), `lru_cache` (the built-in version of the memoization decorator from the previous section), and `reduce` (cumulative/fold operations).

## `wraps`: preserving a decorated function's identity

Every decorator written in the previous lesson has a hidden bug: once wrapped, the function's `__name__`, `__doc__`, and other metadata are replaced by the *wrapper's* — which breaks introspection, debuggers, and documentation tools.

```python
def my_decorator(func):
    def wrapper(*args, **kwargs):
        return func(*args, **kwargs)
    return wrapper

@my_decorator
def greet(name):
    """Say hello to name."""
    return f"Hello, {name}"

print(greet.__name__)  # 'wrapper' — wrong! should be 'greet'
print(greet.__doc__)   # None — the docstring is gone
```

`functools.wraps` fixes this by copying the original function's metadata onto the wrapper:

```python
from functools import wraps

def my_decorator(func):
    @wraps(func)
    def wrapper(*args, **kwargs):
        return func(*args, **kwargs)
    return wrapper

@my_decorator
def greet(name):
    """Say hello to name."""
    return f"Hello, {name}"

print(greet.__name__)  # 'greet' — correct
print(greet.__doc__)   # 'Say hello to name.'
```

Any decorator you write for real code should apply `@wraps(func)` to its inner wrapper — it costs one line and prevents a class of confusing bugs downstream.

## `lru_cache`: memoization without hand-rolling it

The `cache` decorator from the previous lesson (a dict keyed by arguments) is exactly what `lru_cache` gives you for free, plus an eviction policy (Least Recently Used) so the cache doesn't grow unbounded:

```python
from functools import lru_cache

@lru_cache(maxsize=3)
def expensive_computation(x):
    print(f"Computing {x}")
    return x * x

print(expensive_computation(2))  # Computing 2 -> 4
print(expensive_computation(2))  # 4 (served from cache, no "Computing 2" print)
print(expensive_computation(3))  # Computing 3 -> 9
```

`maxsize=3` caps the cache at 3 distinct argument combinations; once full, the least-recently-used entry is evicted to make room. `maxsize=None` makes it unbounded. Arguments must be hashable (this is a dict under the hood).

## `reduce`: cumulative operations

`reduce(function, iterable)` folds an iterable down to a single value by repeatedly applying a two-argument function — `reduce(f, [a, b, c])` computes `f(f(a, b), c)`:

```python
from functools import reduce

numbers = [1, 2, 3, 4]
product = reduce(lambda x, y: x * y, numbers)
print(product)  # 24

total = reduce(lambda x, y: x + y, numbers, 0)  # 0 is the starting value
print(total)  # 10
```

`sum()` already covers the addition case — `reduce` earns its place for anything without a dedicated built-in: running max with custom comparison, merging dicts, composing a chain of functions.

```knowledge-check
{
  "questions": [
    {
      "id": "decorators-dataclasses-functools-q1",
      "type": "mcq",
      "prompt": "What bug does functools.wraps fix?",
      "options": [
        { "id": "a", "text": "It makes decorated functions run faster" },
        { "id": "b", "text": "Without it, the wrapped function's __name__, __doc__, and other metadata get replaced by the wrapper function's own metadata" },
        { "id": "c", "text": "It prevents decorators from being stacked" },
        { "id": "d", "text": "It adds automatic error handling to every decorator" }
      ],
      "correct": "b",
      "explanation": "A plain wrapper function shadows the original's __name__ and __doc__. @wraps(func) copies that metadata onto the wrapper so introspection and debugging still show the original function's identity."
    },
    {
      "id": "decorators-dataclasses-functools-q2",
      "type": "mcq",
      "prompt": "What does maxsize=3 do on @lru_cache(maxsize=3)?",
      "options": [
        { "id": "a", "text": "Limits the function to being called 3 times total" },
        { "id": "b", "text": "Caps the cache at 3 distinct argument combinations, evicting the least-recently-used entry once full" },
        { "id": "c", "text": "Runs the function on up to 3 threads in parallel" },
        { "id": "d", "text": "Limits the result value to 3 bytes" }
      ],
      "correct": "b",
      "explanation": "lru_cache keeps at most maxsize cached results, keyed by call arguments; the Least Recently Used entry is evicted first when the cache is full and a new argument combination arrives."
    },
    {
      "id": "decorators-dataclasses-functools-q3",
      "type": "mcq",
      "prompt": "What does reduce(lambda x, y: x * y, [1, 2, 3, 4]) compute?",
      "options": [
        { "id": "a", "text": "[1, 2, 3, 4] unchanged" },
        { "id": "b", "text": "((1 * 2) * 3) * 4 = 24" },
        { "id": "c", "text": "1 + 2 + 3 + 4 = 10" },
        { "id": "d", "text": "A generator that hasn't been consumed yet" }
      ],
      "correct": "b",
      "explanation": "reduce folds the iterable left to right, repeatedly applying the two-argument function: ((1*2)*3)*4 = 24."
    }
  ]
}
```
$md$, 15, $json$[{"id":"decorators-dataclasses-functools-q1","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-functools-q2","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-functools-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('e19573e1-5baf-5b54-b4dd-1b4dbc6c72b6', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', 'Metaprogramming', 'notes', 2, $md$Metaprogramming is code that writes, inspects, or modifies other code — at runtime, in Python's case, rather than at compile time. It's not a single feature; it's a category that decorators, metaclasses, dynamic attribute creation, and runtime introspection all belong to. Every ORM, dependency-injection container, and test framework you've used leans on it heavily, so recognizing the pattern (and its readability cost) is a senior-level skill in its own right.

## The three levers Python gives you

**1. Decorators** — wrap or rewrite a function/class definition at the moment it's created (covered in the previous lesson). This is metaprogramming at the *function/class* level.

**2. Metaclasses** — a metaclass controls how a *class itself* is built, the same way a class controls how its instances are built. `type` is the default metaclass for every class in Python; a custom metaclass hooks into that process (covered in a later lesson).

**3. Dynamic attribute creation & inspection** — building or reading attributes at runtime instead of writing them out in source. `type()` called with three arguments creates a class on the fly:

```python
def greet(self):
    return f"Hi, I'm {self.name}"

Person = type("Person", (), {"greet": greet, "species": "human"})

p = Person()
p.name = "Ana"
print(p.greet())     # Hi, I'm Ana
print(p.species)     # human
print(type(Person))  # <class 'type'>
```

`class Person: ...` is sugar for exactly this call — the interpreter builds the class body into a namespace dict and calls `type(name, bases, namespace)` on it. Writing that call directly is how frameworks generate classes from data they don't know about until runtime (an ORM building a model class from a database schema, for instance).

## Runtime inspection: `getattr`/`setattr`/`hasattr`

The introspection half of metaprogramming — reading or writing attributes by *name*, computed at runtime rather than known at write time:

```python
class Config:
    debug = False
    timeout = 30

settings = {"debug": True, "retries": 3}
cfg = Config()
for key, value in settings.items():
    setattr(cfg, key, value)   # cfg.debug = True; cfg.retries = 3

print(cfg.debug, cfg.timeout, cfg.retries)  # True 30 3
print(getattr(cfg, "missing", "default"))   # "default" — no AttributeError
```

This is how a config loader can populate arbitrary settings from a JSON file, or a serializer can round-trip arbitrary fields, without a hardcoded `if key == "debug": self.debug = value` branch per field.

## Where the industry uses this

- **ORMs** (Django, SQLAlchemy): a metaclass turns class-level attribute declarations (`name = CharField()`) into database column mappings.
- **Dependency injection containers**: inspect a function's parameter names/annotations at runtime and auto-supply matching registered objects.
- **Test frameworks** (pytest): discover functions named `test_*` via introspection, then wrap them with fixtures via decorators.

## The cost

Every lever above makes code *dynamic* — which also makes it harder to trace with a plain text search, harder for static type checkers to verify, and harder to debug because the "definition" of behavior isn't sitting in one readable place. The senior-level judgment call isn't "can I do this with metaprogramming" (usually yes) but "does the flexibility this buys pay for the readability it costs" — reach for it when you're building a reusable framework surface, not for one-off application code.

```knowledge-check
{
  "questions": [
    {
      "id": "decorators-dataclasses-metaprogramming-q1",
      "type": "mcq",
      "prompt": "Which of these is NOT one of Python's core metaprogramming mechanisms?",
      "options": [
        { "id": "a", "text": "Decorators" },
        { "id": "b", "text": "Metaclasses" },
        { "id": "c", "text": "List comprehensions" },
        { "id": "d", "text": "Dynamic attribute creation with setattr/type()" }
      ],
      "correct": "c",
      "explanation": "List comprehensions are ordinary syntax for building a list — they don't modify or generate code at runtime. Decorators, metaclasses, and dynamic attribute creation all do."
    },
    {
      "id": "decorators-dataclasses-metaprogramming-q2",
      "type": "mcq",
      "prompt": "What does `type(\"Person\", (), {\"species\": \"human\"})` do?",
      "options": [
        { "id": "a", "text": "Returns the string \"Person\"" },
        { "id": "b", "text": "Creates a new class named Person with no bases and a species class attribute — equivalent to a `class Person:` statement" },
        { "id": "c", "text": "Raises a TypeError because type() only takes one argument" },
        { "id": "d", "text": "Creates an instance of an existing Person class" }
      ],
      "correct": "b",
      "explanation": "type() called with three arguments (name, bases tuple, namespace dict) builds a new class object — exactly what a `class` statement compiles down to internally."
    },
    {
      "id": "decorators-dataclasses-metaprogramming-q3",
      "type": "mcq",
      "prompt": "What's the main tradeoff to weigh before reaching for metaprogramming in application code?",
      "options": [
        { "id": "a", "text": "Metaprogramming always makes code run slower, so it should be avoided for performance" },
        { "id": "b", "text": "It buys flexibility at the cost of readability and traceability — harder to grep, harder for type checkers, harder to debug" },
        { "id": "c", "text": "Python forbids metaprogramming outside of the standard library" },
        { "id": "d", "text": "It only works inside classes, never with plain functions" }
      ],
      "correct": "b",
      "explanation": "Dynamic behavior (metaclasses, runtime attribute creation, etc.) is harder to trace statically. It's the right tool when building a reusable framework surface, not a default for one-off code."
    }
  ]
}
```
$md$, 15, $json$[{"id":"decorators-dataclasses-metaprogramming-q1","type":"mcq","correct":"c"},{"id":"decorators-dataclasses-metaprogramming-q2","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-metaprogramming-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('68278478-0018-59f8-85bc-d81d5d7478a1', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', '`dataclasses`', 'notes', 3, $md$Plain data-holding classes (DTOs, config objects, domain models) need `__init__`, `__repr__`, and usually `__eq__` — and writing them by hand is repetitive, error-prone boilerplate. `@dataclass` generates all three from a single class body of type-annotated fields.

## By hand vs. `@dataclass`

Written manually, a simple `Point` class looks like this:

```python
class Point:
    def __init__(self, x: int, y: int):
        self.x = x
        self.y = y

    def __repr__(self):
        return f"Point(x={self.x}, y={self.y})"

    def __eq__(self, other):
        if not isinstance(other, Point):
            return NotImplemented
        return (self.x, self.y) == (other.x, other.y)

point1 = Point(1, 2)
point2 = Point(1, 2)
print(point1)             # Point(x=1, y=2)
print(point1 == point2)   # True
```

`@dataclass` generates exactly this — `__init__`, `__repr__`, `__eq__` — from the annotated fields alone:

```python
from dataclasses import dataclass

@dataclass
class Point:
    x: int
    y: int

point1 = Point(1, 2)
point2 = Point(1, 2)
print(point1)             # Point(x=1, y=2)
print(point1 == point2)   # True
```

Twelve lines become five, and there's no `__init__`/`__repr__`/`__eq__` logic to get subtly wrong or forget to update when a field is added.

## Default values

Fields can carry defaults, exactly like a normal function signature — and just like function defaults, every field with one must come after every field without one:

```python
from dataclasses import dataclass

@dataclass
class Person:
    name: str
    age: int = 30
    city: str = "Unknown"

person = Person(name="Alice")
print(person)  # Person(name='Alice', age=30, city='Unknown')
```

## Immutability with `frozen=True`

Passing `frozen=True` makes every field write-once: any attempt to reassign an attribute after construction raises `FrozenInstanceError`, which is exactly what you want for a value object that should never be mutated after creation (a coordinate, a money amount, a cache key):

```python
from dataclasses import dataclass, FrozenInstanceError

@dataclass(frozen=True)
class Point:
    x: int
    y: int

point = Point(1, 2)
try:
    point.x = 3
except FrozenInstanceError as e:
    print("blocked:", e)
```

Frozen dataclasses are also hashable by default (as long as every field is hashable), so they can be used as dict keys or set members — a plain, mutable `@dataclass` is not hashable unless you opt in explicitly.

## Advanced Dataclass Features

Beyond generating `__init__`/`__repr__`/`__eq__`, dataclasses support validation after construction, inheritance between dataclasses, and fine-grained per-field control — the features that turn a plain data holder into a properly encapsulated domain model.

### `__post_init__` for validation

`@dataclass`'s generated `__init__` just assigns fields — it can't validate them. `__post_init__`, if defined, runs automatically right after that assignment, giving you one place to enforce invariants:

```python
from dataclasses import dataclass

@dataclass
class Person:
    name: str
    age: int

    def __post_init__(self):
        if self.age < 0:
            raise ValueError("Age cannot be negative")

Person("Alice", 30)   # fine
Person("Bob", -5)     # raises ValueError: Age cannot be negative
```

### Inheritance between dataclasses

A dataclass subclassing another dataclass gets the parent's fields first, then its own — the generated `__init__` reflects that combined, ordered field list:

```python
from dataclasses import dataclass

@dataclass
class Person:
    name: str
    age: int

@dataclass
class Employee(Person):
    employee_id: int

emp = Employee(name="Alice", age=30, employee_id=1234)
print(emp)  # Employee(name='Alice', age=30, employee_id=1234)
```

Because inherited fields come first, a subclass can only add fields with defaults if the parent's fields all already have defaults too (the "no required field after a default" rule from the previous lesson applies across the whole hierarchy, not just within one class body).

### `field()` for fine-grained control

A bare `completed: bool = False` looks like a normal default — but it's still a real constructor parameter, so callers can pass in a completed task from day one, which may not be the intended API:

```python
from dataclasses import dataclass

@dataclass
class TaskWithoutField:
    description: str
    completed: bool = False

# Nothing stops this — the caller controls "completed" directly:
task = TaskWithoutField("Do laundry", completed=True)
```

`field(init=False)` removes a field from the generated `__init__` entirely, forcing it to be set some other way — typically inside `__post_init__`, which always runs regardless of what's passed to `__init__`:

```python
from dataclasses import dataclass, field

@dataclass
class TaskWithField:
    description: str
    completed: bool = field(init=False, default=False)

    def __post_init__(self):
        self.completed = False

task = TaskWithField("Do laundry")
print(task)  # TaskWithField(description='Do laundry', completed=False)
# TaskWithField("Do laundry", completed=True) would raise TypeError —
# completed is no longer an __init__ parameter at all.
```

`field()` also supports `default_factory` for mutable defaults (a bare `items: list = []` is a `ValueError` on a dataclass — shared mutable defaults are exactly the bug this guards against — use `field(default_factory=list)` instead), `repr=False` to hide a field from `__repr__`, and `compare=False` to exclude it from `__eq__`.

```knowledge-check
{
  "questions": [
    {
      "id": "decorators-dataclasses-dataclasses-q1",
      "type": "mcq",
      "prompt": "What does @dataclass generate from a class body of annotated fields?",
      "options": [
        {
          "id": "a",
          "text": "Only __init__"
        },
        {
          "id": "b",
          "text": "__init__, __repr__, and __eq__ (by default)"
        },
        {
          "id": "c",
          "text": "A full ORM mapping to a database table"
        },
        {
          "id": "d",
          "text": "Nothing — @dataclass is purely a type-checking hint"
        }
      ],
      "correct": "b",
      "explanation": "By default @dataclass generates __init__, __repr__, and __eq__ based on the declared fields, eliminating the most common boilerplate for data-holding classes."
    },
    {
      "id": "decorators-dataclasses-dataclasses-q2",
      "type": "mcq",
      "prompt": "In `class Person: name: str; age: int = 30; city: str = \"Unknown\"`, why must age and city come after name?",
      "options": [
        {
          "id": "a",
          "text": "Alphabetical ordering is required by dataclasses"
        },
        {
          "id": "b",
          "text": "The generated __init__ behaves like a normal function signature — required parameters can't follow ones with defaults"
        },
        {
          "id": "c",
          "text": "It's a stylistic convention only, not enforced"
        },
        {
          "id": "d",
          "text": "Fields with defaults must always be declared first"
        }
      ],
      "correct": "b",
      "explanation": "@dataclass builds __init__(self, name, age=30, city='Unknown') — an ordinary Python function signature, where a parameter without a default can't follow one that has one."
    },
    {
      "id": "decorators-dataclasses-dataclasses-q3",
      "type": "mcq",
      "prompt": "What does frozen=True add to a dataclass?",
      "options": [
        {
          "id": "a",
          "text": "It makes field access slower but otherwise changes nothing"
        },
        {
          "id": "b",
          "text": "It blocks attribute reassignment after construction (raising FrozenInstanceError) and makes instances hashable"
        },
        {
          "id": "c",
          "text": "It prevents the class from being subclassed"
        },
        {
          "id": "d",
          "text": "It automatically deep-copies the instance on every read"
        }
      ],
      "correct": "b",
      "explanation": "frozen=True raises FrozenInstanceError on any post-init attribute write, and makes the class hashable by default (assuming all fields are hashable) — useful for value objects used as dict keys."
    },
    {
      "id": "decorators-dataclasses-advanced-dataclass-features-q1",
      "type": "mcq",
      "prompt": "When does __post_init__ run, and why is it useful for validation?",
      "options": [
        {
          "id": "a",
          "text": "Before __init__ assigns fields, so it can reject bad input before storage"
        },
        {
          "id": "b",
          "text": "Automatically, right after the generated __init__ assigns all fields — giving one place to enforce invariants across them"
        },
        {
          "id": "c",
          "text": "Only when explicitly called by the user after construction"
        },
        {
          "id": "d",
          "text": "Only on frozen dataclasses"
        }
      ],
      "correct": "b",
      "explanation": "@dataclass's generated __init__ calls __post_init__ (if defined) automatically after assigning all fields, making it the natural hook for validation logic that needs the fully-populated instance."
    },
    {
      "id": "decorators-dataclasses-advanced-dataclass-features-q2",
      "type": "mcq",
      "prompt": "In `class Employee(Person): employee_id: int` where Person has name and age, what order do fields appear in Employee's generated __init__?",
      "options": [
        {
          "id": "a",
          "text": "employee_id, name, age"
        },
        {
          "id": "b",
          "text": "name, age, employee_id — parent fields first, then the subclass's own fields"
        },
        {
          "id": "c",
          "text": "Alphabetical: age, employee_id, name"
        },
        {
          "id": "d",
          "text": "Employee doesn't inherit Person's fields at all"
        }
      ],
      "correct": "b",
      "explanation": "Dataclass inheritance concatenates fields in MRO order — parent fields come first, then the subclass's own fields, in declaration order."
    },
    {
      "id": "decorators-dataclasses-advanced-dataclass-features-q3",
      "type": "mcq",
      "prompt": "What does field(init=False) accomplish that a plain default value doesn't?",
      "options": [
        {
          "id": "a",
          "text": "It makes the field required instead of optional"
        },
        {
          "id": "b",
          "text": "It removes the field from the generated __init__ signature entirely, so callers can't set it directly — it must be set elsewhere, like __post_init__"
        },
        {
          "id": "c",
          "text": "It's purely cosmetic and has no effect on behavior"
        },
        {
          "id": "d",
          "text": "It makes the field immutable after construction"
        }
      ],
      "correct": "b",
      "explanation": "field(init=False) excludes the field from __init__'s parameter list. TaskWithField(\"x\", completed=True) then raises TypeError, since completed is no longer a constructor parameter at all — it can only be set inside the class (e.g. __post_init__)."
    }
  ]
}
```
$md$, 24, $json$[{"id":"decorators-dataclasses-dataclasses-q1","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-dataclasses-q2","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-dataclasses-q3","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-advanced-dataclass-features-q1","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-advanced-dataclass-features-q2","type":"mcq","correct":"b"},{"id":"decorators-dataclasses-advanced-dataclass-features-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('057c09cb-7260-58b9-802e-4ea6c35c72cd', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', 'Metaclasses', 'notes', 4, $md$Every class you write in Python is itself an object — and like every object, it has a type. The type of a class is its **metaclass**. By default that metaclass is the built-in `type`, which means every `class Dog: ...` statement you've ever written was secretly a call to `type(...)`.

## `class` is sugar for calling `type`

```python
class Dog:
    pass

# The class statement above is equivalent to calling type() directly:
# type(name, bases, namespace) -> a new class
Dog2 = type("Dog2", (), {})

print(type(Dog))    # <class 'type'>
print(type(Dog2))   # <class 'type'>
print(Dog2().__class__.__name__)  # Dog2
```

`type` takes three arguments: the class's name, a tuple of base classes, and a dict of the class body's attributes and methods. The `class` keyword is just readable syntax for building that same call.

## Writing your own metaclass

A **metaclass** is a class that inherits from `type` and overrides `__new__` (or `__init__`) to hook into class *creation itself* — not instance creation. This lets you inspect, validate, or rewrite a class's attributes the moment the class is defined, before anyone ever instantiates it.

```python
class UpperAttrMeta(type):
    def __new__(mcs, name, bases, namespace):
        # Rewrite every non-dunder attribute name to uppercase
        uppercase_namespace = {
            (key.upper() if not key.startswith("__") else key): value
            for key, value in namespace.items()
        }
        return super().__new__(mcs, name, bases, uppercase_namespace)


class Config(metaclass=UpperAttrMeta):
    timeout = 30
    retries = 3


print(Config.TIMEOUT)  # 30
print(Config.RETRIES)  # 3
print(hasattr(Config, "timeout"))  # False — it was rewritten at class-creation time
```

`UpperAttrMeta.__new__` runs once, when the `Config` class body finishes executing — not once per instance. Every `Config()` you create afterward already has uppercase attributes; the metaclass did its work at class-definition time.

## When to actually reach for one

Metaclasses are the most powerful hook Python gives you into the language itself, and that power is exactly why the common advice is "metaclasses are solutions in search of a problem" for application code. They're the right tool when you need to enforce a rule across *every subclass* automatically — registering every subclass in a registry, validating that required class attributes are present, or generating boilerplate methods — the kind of thing frameworks do (see the next lesson for how Django's ORM uses this). For everyday code, a class decorator, `__init_subclass__`, or a plain base class usually solves the same problem with far less indirection.

## Metaclasses in Frameworks (Django Example)

Django models look like magic the first time you see them:

```python
class Article(models.Model):
    title = models.CharField(max_length=200)
    views = models.IntegerField()
```

`title` and `views` are just class attributes assigned instances of `CharField`/`IntegerField` — yet Django somehow turns them into database columns, gives the class a `.objects` manager, and lets you call `Article.objects.filter(views__gt=100)`. None of that is written anywhere in the `Article` class body. This is the previous lesson's metaclass hook, applied at framework scale.

### What actually happens at class-definition time

`models.Model`'s metaclass (`ModelBase`, a subclass of `type`) intercepts every subclass's creation. When `class Article(models.Model): ...` executes, Python calls `ModelBase.__new__`, which walks the class's namespace, pulls out every attribute that's an instance of `Field`, and rewrites the class before it's ever used.

```python
class Field:
    """Toy stand-in for django.db.models.CharField/IntegerField."""
    def __init__(self, kind):
        self.kind = kind


class DatabaseManager:
    def filter(self, **kwargs):
        print(f"SELECT * FROM table WHERE {kwargs}")


class ModelMeta(type):
    def __new__(mcs, name, bases, namespace):
        # Collect every attribute that's a Field instance
        fields = {
            key: value for key, value in namespace.items()
            if isinstance(value, Field)
        }
        namespace["_meta"] = {"fields": fields}
        namespace["objects"] = DatabaseManager()
        return super().__new__(mcs, name, bases, namespace)


class Model(metaclass=ModelMeta):
    pass


class Article(Model):
    title = Field("char")
    views = Field("int")


print(Article._meta["fields"])   # {'title': <Field ...>, 'views': <Field ...>}
Article.objects.filter(views__gt=100)  # SELECT * FROM table WHERE {'views__gt': 100}
```

`Article` never defines `_meta` or `objects` itself — `ModelMeta.__new__` injects both while the class is being built, before the module finishes importing. By the time your code runs `Article.objects`, the attribute has existed since class-definition time.

### Why this explains framework "magic"

This is the general pattern behind most "magic" class-based frameworks: a metaclass (or `__init_subclass__`) inspects the class body's declarative attributes — fields, routes, schema definitions — and generates the runtime machinery (database mappings, serializers, registries) automatically. Recognizing this pattern is what lets you read *any* unfamiliar framework's model/schema classes and know where to go looking for the code that's actually doing the work: the metaclass, not the subclass you're reading.

```knowledge-check
{
  "questions": [
    {
      "id": "metaclasses-context-managers-metaclasses-q1",
      "type": "mcq",
      "prompt": "What is the default metaclass of every Python class unless you specify otherwise?",
      "options": [
        {
          "id": "a",
          "text": "object"
        },
        {
          "id": "b",
          "text": "type"
        },
        {
          "id": "c",
          "text": "class"
        },
        {
          "id": "d",
          "text": "meta"
        }
      ],
      "correct": "b",
      "explanation": "Every class's type is `type` by default — the `class` statement is syntactic sugar for calling `type(name, bases, namespace)`."
    },
    {
      "id": "metaclasses-context-managers-metaclasses-q2",
      "type": "mcq",
      "prompt": "When does a metaclass's __new__ method run?",
      "options": [
        {
          "id": "a",
          "text": "Every time an instance of the class is created"
        },
        {
          "id": "b",
          "text": "Once, when the class itself is defined"
        },
        {
          "id": "c",
          "text": "Only when the class is subclassed"
        },
        {
          "id": "d",
          "text": "Every time an attribute on the class is accessed"
        }
      ],
      "correct": "b",
      "explanation": "A metaclass's __new__/__init__ hook into class creation, not instance creation — they run once when the `class` statement executes, not per-instance."
    },
    {
      "id": "metaclasses-context-managers-metaclasses-q3",
      "type": "mcq",
      "prompt": "What's the generally recommended alternative to a custom metaclass for everyday application code?",
      "options": [
        {
          "id": "a",
          "text": "There is no alternative — metaclasses are always required for class customization"
        },
        {
          "id": "b",
          "text": "A class decorator, __init_subclass__, or a plain base class, which solve most problems with less indirection"
        },
        {
          "id": "c",
          "text": "Rewriting the class as a set of module-level functions"
        },
        {
          "id": "d",
          "text": "Using multiple inheritance instead"
        }
      ],
      "correct": "b",
      "explanation": "Metaclasses are powerful but heavy machinery; simpler hooks like __init_subclass__ or class decorators cover most real-world needs with far less indirection."
    },
    {
      "id": "metaclasses-context-managers-metaclasses-in-frameworks-q1",
      "type": "mcq",
      "prompt": "In the toy ModelMeta example, why does Article.objects exist even though Article never defines it?",
      "options": [
        {
          "id": "a",
          "text": "Python automatically adds an `objects` attribute to every class"
        },
        {
          "id": "b",
          "text": "ModelMeta.__new__ injects `objects` into the namespace while the Article class is being built"
        },
        {
          "id": "c",
          "text": "It's inherited from the built-in `object` class"
        },
        {
          "id": "d",
          "text": "It's added lazily the first time Article() is instantiated"
        }
      ],
      "correct": "b",
      "explanation": "The metaclass's __new__ runs once at class-creation time and rewrites the namespace dict before the class object is finalized — that's where `objects` and `_meta` come from."
    },
    {
      "id": "metaclasses-context-managers-metaclasses-in-frameworks-q2",
      "type": "mcq",
      "prompt": "What general pattern does Django's ModelBase metaclass demonstrate?",
      "options": [
        {
          "id": "a",
          "text": "Inspecting a class's declarative attributes at definition time to auto-generate runtime machinery"
        },
        {
          "id": "b",
          "text": "Encrypting class attributes for security"
        },
        {
          "id": "c",
          "text": "Replacing all instance methods with static methods"
        },
        {
          "id": "d",
          "text": "Preventing the class from ever being subclassed"
        }
      ],
      "correct": "a",
      "explanation": "This is the general shape of most 'magic' class-based frameworks: a metaclass reads declarative class-body attributes (fields, routes, schemas) and generates supporting machinery automatically."
    }
  ]
}
```
$md$, 30, $json$[{"id":"metaclasses-context-managers-metaclasses-q1","type":"mcq","correct":"b"},{"id":"metaclasses-context-managers-metaclasses-q2","type":"mcq","correct":"b"},{"id":"metaclasses-context-managers-metaclasses-q3","type":"mcq","correct":"b"},{"id":"metaclasses-context-managers-metaclasses-in-frameworks-q1","type":"mcq","correct":"b"},{"id":"metaclasses-context-managers-metaclasses-in-frameworks-q2","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('2b40d943-484f-5ccb-aad9-1343d7a35fa1', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', 'Dataclass order=True, eq=False and field options', 'notes', 5, $md$Adds the dataclass options the earlier dataclass lesson did not cover: ordering, turning off generated equality, and hiding a field from `repr`.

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
$md$, 10, $json$[{"id":"advanced-python-interview-decorators-dataclasses-order-q1","type":"mcq","correct":"a"},{"id":"advanced-python-interview-decorators-dataclasses-eq-q1","type":"mcq","correct":"b"},{"id":"advanced-python-interview-decorators-dataclasses-eq-q2","type":"mcq","correct":"a"},{"id":"advanced-python-interview-decorators-dataclasses-eq-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Context Managers
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('aa8e2103-5171-536c-8e60-276955af7a4d', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Context Managers', 11, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('19fcbb96-7247-5931-ba34-e8323decf1a9', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'aa8e2103-5171-536c-8e60-276955af7a4d', 'Nesting & Combining Context Managers', 'notes', 0, $md$A single `with` statement can manage more than one resource at once — and when the *number* of resources isn't known until runtime, `contextlib.ExitStack` lets you manage a dynamic pile of them with the same guaranteed cleanup a plain `with` gives you.

## Multiple context managers on one `with` line

```python
with open("file1.txt", "w") as file1, open("file2.txt", "w") as file2:
    file1.write("first")
    file2.write("second")

print("both files written and closed")
```

`file1` and `file2` are entered left to right and exited right to left, and — critically — if `file2`'s `open()` fails, `file1` is still closed correctly. This is exactly equivalent to nesting two separate `with` blocks; the comma-separated form is just flatter to read.

## `ExitStack`: when you don't know how many resources up front

The two-file example above only works because you know at *write time* that there are exactly two files. If the list of files comes from a variable — a config file, a directory listing, an API response — you can't write a fixed number of `with` clauses. `ExitStack` solves this by letting you push an arbitrary number of context managers onto a stack programmatically, and unwinds all of them (in reverse order) when the `with` block exits, exception or not.

```python
from contextlib import ExitStack

filenames = ["file1.txt", "file2.txt", "file3.txt"]

with ExitStack() as stack:
    files = [stack.enter_context(open(name, "w")) for name in filenames]
    for file_obj in files:
        file_obj.write("Hello, World!")

print(f"wrote and closed {len(filenames)} files")
```

`stack.enter_context(cm)` calls `cm.__enter__()` immediately and registers `cm.__exit__()` to run when the `ExitStack` itself exits — so `files` ends up holding three already-open file objects, and all three get closed automatically no matter how many there turn out to be or whether an exception happens partway through the loop.

## Where this shows up in real code

Database connection pools, batches of temp files, and groups of related locks are the classic uses: any time "how many resources" is a runtime value rather than something you can spell out as a fixed number of `with` clauses. `ExitStack` also has `callback()` for registering plain cleanup functions (not just context managers) onto the same unwind-on-exit stack, which is handy for mixing "close this file" with "delete this temp directory" in one guaranteed-to-run teardown sequence.

```knowledge-check
{
  "questions": [
    {
      "id": "metaclasses-context-managers-nesting-context-managers-q1",
      "type": "mcq",
      "prompt": "In `with open(a) as f1, open(b) as f2:`, in what order are the context managers exited?",
      "options": [
        { "id": "a", "text": "Left to right, same as entry order" },
        { "id": "b", "text": "Right to left — reverse of entry order" },
        { "id": "c", "text": "Simultaneously, order is undefined" },
        { "id": "d", "text": "Whichever finishes writing first" }
      ],
      "correct": "b",
      "explanation": "Context managers on one with-statement (or nested with-statements) are entered in order and exited in reverse order, like a stack."
    },
    {
      "id": "metaclasses-context-managers-nesting-context-managers-q2",
      "type": "mcq",
      "prompt": "Why would you reach for contextlib.ExitStack instead of a fixed `with a, b, c:` line?",
      "options": [
        { "id": "a", "text": "ExitStack is faster at opening files" },
        { "id": "b", "text": "When the number of context managers to manage isn't known until runtime" },
        { "id": "c", "text": "ExitStack is required for any context manager involving files" },
        { "id": "d", "text": "It removes the need for try/finally entirely, even outside context managers" }
      ],
      "correct": "b",
      "explanation": "A `with a, b, c:` line requires a fixed, known-at-write-time number of context managers. ExitStack lets you push a runtime-determined number of them via enter_context() and still get guaranteed reverse-order cleanup."
    }
  ]
}
```
$md$, 15, $json$[{"id":"metaclasses-context-managers-nesting-context-managers-q1","type":"mcq","correct":"b"},{"id":"metaclasses-context-managers-nesting-context-managers-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('0cf7e9b3-11c9-5dc2-8824-655a38ed5420', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'aa8e2103-5171-536c-8e60-276955af7a4d', 'Custom Context Managers', 'notes', 1, $md$`with` isn't magic reserved for `open()` — any object that implements `__enter__`/`__exit__` (or any generator function wrapped in `@contextmanager`) can be used after `with`. Writing your own is one of the highest-leverage patterns for guaranteed cleanup in senior-level Python code.

## The class-based form: `__enter__` and `__exit__`

```python
class Timer:
    def __enter__(self):
        import time
        self._start = time.perf_counter()
        return self

    def __exit__(self, exc_type, exc_val, exc_tb):
        import time
        elapsed = time.perf_counter() - self._start
        print(f"elapsed: {elapsed:.4f}s")
        return False  # False (or None) means: don't suppress exceptions


with Timer():
    total = sum(i * i for i in range(1_000_000))
```

`__enter__`'s return value becomes the `as` target. `__exit__` receives the exception type/value/traceback if the block raised (all `None` if it didn't) — returning a truthy value from `__exit__` swallows the exception, which is almost never what you want, so `return False`/`None` explicitly.

## The generator form: `@contextmanager`

Writing a class for every context manager is boilerplate for simple cases. `contextlib.contextmanager` turns a single generator function — one `yield` splitting "setup" from "teardown" — into the same protocol:

```python
import sqlite3
from contextlib import contextmanager


@contextmanager
def database_connection(db_name):
    """Everything before yield is __enter__; everything after (in finally) is __exit__."""
    conn = sqlite3.connect(db_name)
    try:
        print("connection opened")
        yield conn
    finally:
        conn.close()
        print("connection closed")


with database_connection(":memory:") as conn:
    cursor = conn.cursor()
    cursor.execute("CREATE TABLE users (id INTEGER, name TEXT)")
    cursor.execute("INSERT INTO users VALUES (?, ?)", (1, "Alice"))
    conn.commit()
    print("row inserted")
```

The code before `yield conn` runs on `__enter__`; whatever's passed to `yield` becomes the `as` target; the code after `yield` — wrapped in `try/finally` — runs on `__exit__`, whether the `with` block succeeded or raised. This is the far more common style in production code: it reads top-to-bottom like a script instead of splitting setup/teardown across two separate methods.

## Class-based vs. generator-based: when to pick which

Reach for `@contextmanager` by default — it's shorter and the setup/teardown logic stays visually adjacent. Drop to a full class when the context manager needs to hold reusable state across multiple `__enter__`/`__exit__` cycles (the same instance used in several separate `with` blocks), or needs to inspect the exception details in `__exit__` beyond "did one happen" (deciding whether to log, retry, or suppress based on `exc_type`).

```knowledge-check
{
  "questions": [
    {
      "id": "metaclasses-context-managers-custom-context-managers-q1",
      "type": "mcq",
      "prompt": "In the @contextmanager generator style, what does the code *after* `yield` correspond to?",
      "options": [
        { "id": "a", "text": "__enter__" },
        { "id": "b", "text": "__exit__, running whether the with-block succeeded or raised (when wrapped in try/finally)" },
        { "id": "c", "text": "It never runs unless an exception occurs" },
        { "id": "d", "text": "The __init__ of the generator function" }
      ],
      "correct": "b",
      "explanation": "Everything before yield is entry logic; everything after yield (typically in a finally block) is exit/teardown logic, running regardless of whether the with-block raised."
    },
    {
      "id": "metaclasses-context-managers-custom-context-managers-q2",
      "type": "mcq",
      "prompt": "What happens if a class-based context manager's __exit__ method returns True?",
      "options": [
        { "id": "a", "text": "Nothing different from returning False" },
        { "id": "b", "text": "Any exception raised inside the with-block is suppressed instead of propagating" },
        { "id": "c", "text": "The with-block is re-executed" },
        { "id": "d", "text": "It raises a TypeError, since __exit__ must return None" }
      ],
      "correct": "b",
      "explanation": "A truthy return from __exit__ tells Python to swallow the exception rather than let it propagate — which is why __exit__ should return False/None unless you specifically intend to suppress errors."
    }
  ]
}
```
$md$, 15, $json$[{"id":"metaclasses-context-managers-custom-context-managers-q1","type":"mcq","correct":"b"},{"id":"metaclasses-context-managers-custom-context-managers-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Serialization & Typing
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('28d98742-f3ee-57d2-b776-3a92dbf0cd4c', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Serialization & Typing', 12, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('ce39a83b-ee0e-5789-b144-43eac9c9601b', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '28d98742-f3ee-57d2-b776-3a92dbf0cd4c', 'Serialization & Deserialization', 'notes', 0, $md$Serialization turns a live Python object into a stream of bytes you can write to disk, send over a socket, or stash in a cache. Deserialization reverses it, rebuilding the object from those bytes. Anywhere state needs to outlive the process that created it — saved ML models, cached query results, session data — serialization is the mechanism underneath.

## `pickle`: Python-native, full object graphs

`pickle` can serialize almost any Python object — including custom classes, nested structures, and cyclic references — without you writing any conversion code.

```python
import pickle

class Person:
    def __init__(self, name, age):
        self.name = name
        self.age = age

    def greet(self):
        return f"Hello, my name is {self.name} and I am {self.age} years old."

person = Person("Alice", 30)

# Serialize to bytes, then to disk
serialized = pickle.dumps(person)
with open("person.pkl", "wb") as f:
    f.write(serialized)

# Deserialize back into a live object
with open("person.pkl", "rb") as f:
    loaded_person = pickle.loads(f.read())

print(loaded_person.greet())
```

`pickle.loads` doesn't just restore data — it reconstructs a real `Person` instance, methods and all, because pickle stores enough information to re-import the class and rebuild `__dict__`.

## The security trap: never unpickle untrusted data

That same power is pickle's biggest danger. Unpickling reconstructs objects by *executing* instructions embedded in the byte stream — a malicious pickle can call arbitrary code during `pickle.loads()`, not just build harmless data. Treat pickle as an internal, trusted-source format only (your own cache, your own job queue), never as a way to accept data from a client, a webhook, or any other outside system.

## JSON: safe, interoperable, but limited

When data needs to leave the Python world — an HTTP API, a config file another team's Go service reads — JSON is the right tool. `json.dumps`/`json.loads` only handle a fixed set of types (dicts, lists, strings, numbers, booleans, `None`), so arbitrary class instances need a manual `to_dict`/`from_dict` step, but in exchange you get a format that can't execute code on load and that every language can read.

```python
import json

class Person:
    def __init__(self, name, age):
        self.name = name
        self.age = age

    def to_dict(self):
        return {"name": self.name, "age": self.age}

    @classmethod
    def from_dict(cls, data):
        return cls(data["name"], data["age"])

person = Person("Alice", 30)
payload = json.dumps(person.to_dict())
print(payload)  # '{"name": "Alice", "age": 30}'

restored = Person.from_dict(json.loads(payload))
print(restored.name, restored.age)
```

Picking between them is a trust-and-interoperability question, not a performance one: pickle for objects that stay inside your own Python process boundary, JSON for anything crossing a language or trust boundary.

```knowledge-check
{
  "questions": [
    {
      "id": "serialization-data-serialization-q1",
      "type": "mcq",
      "prompt": "Why is unpickling data from an untrusted source dangerous?",
      "options": [
        { "id": "a", "text": "pickle.loads() can execute arbitrary code embedded in the byte stream" },
        { "id": "b", "text": "Pickled files are always larger than JSON files" },
        { "id": "c", "text": "pickle cannot represent nested objects" },
        { "id": "d", "text": "Pickle only works with strings and numbers" }
      ],
      "correct": "a",
      "explanation": "Deserializing a pickle stream reconstructs objects by executing instructions in the stream itself, so a crafted pickle can run arbitrary code — never unpickle data from outside your trust boundary."
    },
    {
      "id": "serialization-data-serialization-q2",
      "type": "mcq",
      "prompt": "Why would a team choose JSON over pickle for an HTTP API response?",
      "options": [
        { "id": "a", "text": "JSON preserves Python class methods, pickle doesn't" },
        { "id": "b", "text": "JSON is a language-neutral, safe-to-parse text format any client can read" },
        { "id": "c", "text": "JSON can serialize any Python object automatically, exactly like pickle" },
        { "id": "d", "text": "pickle cannot be written to a file" }
      ],
      "correct": "b",
      "explanation": "JSON only encodes basic data types and can't execute code on load, making it safe to accept from and send to any client regardless of language — the tradeoff is manual to_dict/from_dict conversion for custom classes."
    }
  ]
}
```
$md$, 15, $json$[{"id":"serialization-data-serialization-q1","type":"mcq","correct":"a"},{"id":"serialization-data-serialization-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('09f3cdff-5f4f-5301-abe9-8a106c73a4f0', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '28d98742-f3ee-57d2-b776-3a92dbf0cd4c', '`__getstate__` and `__setstate__`', 'notes', 1, $md$Not everything can be pickled. Open file handles, sockets, database connections, and thread locks all wrap operating-system resources that don't make sense as bytes — there is no way to serialize "an open file descriptor" and later reopen the exact same one. Pickling an object that holds one of these directly raises `TypeError: cannot pickle '_io.TextIOWrapper' object`.

## The problem: unpicklable attributes

```python
class FileHandler:
    def __init__(self, filename):
        self.filename = filename
        self.file = open(filename, "w")  # an open file object — not picklable

    def write(self, data):
        self.file.write(data)
```

`pickle.dumps(FileHandler("example.txt"))` fails outright, because `self.file` is a live OS resource, not data.

## `__getstate__`: control what gets pickled

Defining `__getstate__` lets an object hand pickle a *substitute* dict instead of its real `__dict__` — typically the real dict, minus the fields that can't survive serialization.

```python
import pickle

class FileHandler:
    def __init__(self, filename):
        self.filename = filename
        self.file = open(filename, "w")

    def write(self, data):
        self.file.write(data)

    def __getstate__(self):
        state = self.__dict__.copy()
        del state["file"]  # drop the unpicklable file object
        return state

    def __setstate__(self, state):
        self.__dict__.update(state)
        self.file = open(self.filename, "w")  # reopen it fresh

handler = FileHandler("example.txt")
handler.write("Hello, World!")

serialized = pickle.dumps(handler)
restored = pickle.loads(serialized)
restored.write("Restored and still writable")
print(restored.filename)
```

## `__setstate__`: rebuild what was dropped

`__setstate__` is the mirror image, called during `pickle.loads()` with whatever `__getstate__` returned. It restores `self.__dict__` from the plain data, then reconstructs anything that was deliberately excluded — here, reopening the file using the `filename` that *was* preserved.

The pattern is always the same: **keep the data that describes the resource (a filename, a host/port pair, a connection string), drop the live handle, and recreate the handle on the other side.** This is the exact mechanism that lets frameworks pickle objects holding database connections or open sockets — strip the connection in `__getstate__`, reconnect in `__setstate__`.

```knowledge-check
{
  "questions": [
    {
      "id": "serialization-data-getstate-setstate-q1",
      "type": "mcq",
      "prompt": "Why can't an open file object be pickled directly?",
      "options": [
        { "id": "a", "text": "Python forbids pickling any object with more than one attribute" },
        { "id": "b", "text": "An open file wraps a live OS resource that has no meaningful byte representation to restore later" },
        { "id": "c", "text": "File objects are too large to serialize efficiently" },
        { "id": "d", "text": "pickle only supports built-in types like int and str" }
      ],
      "correct": "b",
      "explanation": "An open file descriptor is tied to the running OS process; there's no way to serialize 'this exact open handle' and reconstruct it byte-for-byte on load, so pickle raises TypeError instead."
    },
    {
      "id": "serialization-data-getstate-setstate-q2",
      "type": "mcq",
      "prompt": "In the FileHandler example, what does __setstate__ do that __getstate__ doesn't?",
      "options": [
        { "id": "a", "text": "It deletes the filename attribute" },
        { "id": "b", "text": "It re-opens the file handle using the filename that was preserved in the pickled state" },
        { "id": "c", "text": "It converts the object to JSON instead of pickle format" },
        { "id": "d", "text": "It runs before pickling instead of after" }
      ],
      "correct": "b",
      "explanation": "__getstate__ strips the unpicklable file object but keeps filename; __setstate__ restores __dict__ from that data and then recreates the file handle by reopening filename."
    }
  ]
}
```
$md$, 12, $json$[{"id":"serialization-data-getstate-setstate-q1","type":"mcq","correct":"b"},{"id":"serialization-data-getstate-setstate-q2","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('a567104f-0265-54ed-a5a8-8d0a3fb41665', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '28d98742-f3ee-57d2-b776-3a92dbf0cd4c', 'Typing: Protocols & Generics', 'notes', 2, $md$Python's type hints don't just annotate — `typing.Protocol` and `typing.Generic` let you express duck typing and reusable containers in a way static checkers (mypy, pyright) can actually verify, without forcing every caller into an inheritance hierarchy.

## `Protocol`: structural typing

Traditional typed interfaces (`abc.ABC` from an earlier lesson) require explicit inheritance — a class must `class Socket(SupportsClose):` to count as a `SupportsClose`. A `Protocol` instead checks *structure*: any object with a matching method signature satisfies it, inheritance or not — this is "duck typing," formalized for the type checker.

```python
from typing import Protocol, runtime_checkable

@runtime_checkable
class SupportsClose(Protocol):
    def close(self) -> None: ...

class Socket:
    def __init__(self, name: str) -> None:
        self.name = name

    def close(self) -> None:
        print(f"Socket {self.name} closed")

def close_if_supported(obj: SupportsClose) -> None:
    obj.close()

s = Socket("A")
close_if_supported(s)  # works — Socket was never declared to inherit SupportsClose
print(isinstance(s, SupportsClose))  # True, because @runtime_checkable enables isinstance() checks
```

`Socket` never mentions `SupportsClose` anywhere — it just happens to define a `close()` method with a compatible signature, which is enough. `@runtime_checkable` is opt-in and only checks method *names* exist at runtime (not their exact signatures) — the real, full signature verification happens statically, in your type checker.

## `Generic`: containers that remember their element type

A `Generic[T]` class is parameterized by a type variable — the same idea covered for other languages elsewhere in this course, available in Python via `typing`:

```python
from typing import TypeVar, Generic

T = TypeVar("T")

class Box(Generic[T]):
    def __init__(self, value: T) -> None:
        self._v = value

    def get(self) -> T:
        return self._v

bi = Box[int](10)
bs = Box[str]("ok")
print(type(bi.get()), bi.get())  # <class 'int'> 10
print(type(bs.get()), bs.get())  # <class 'str'> ok
```

At runtime, `Box[int]` and `Box[str]` behave identically — Python doesn't enforce the type parameter, it's erased by runtime (same as most generic systems built on top of a dynamically-typed core). The value is entirely for your type checker: it can now catch `Box[int](10).get() + "oops"` as a type error before the code ever runs.

## `ParamSpec`: preserving a wrapped function's exact signature

A generic decorator (the kind covered two lessons ago) normally loses the wrapped function's specific parameter types in its type signature — `Callable[..., R]` accepts *anything*. `ParamSpec` fixes that, letting a type checker verify calls against the *original* function's exact signature even through a decorator:

```python
from typing import Callable, ParamSpec, TypeVar

P = ParamSpec("P")
R = TypeVar("R")

def make_logged(func: Callable[P, R]) -> Callable[P, R]:
    def wrapper(*args: P.args, **kwargs: P.kwargs) -> R:
        print(f"[log] {func.__name__} args={args} kwargs={kwargs}")
        result = func(*args, **kwargs)
        print(f"[log] {func.__name__} -> {result}")
        return result
    return wrapper

@make_logged
def greet(name: str, excited: bool = False) -> str:
    return "Hello, " + name + ("!!!" if excited else ".")

print(greet("World"))
print(greet("Lin", excited=True))
```

A type checker sees `greet` as still having the signature `(name: str, excited: bool = False) -> str` after decoration — `greet(excited="yes")` would be flagged as wrong, even though `wrapper` itself is written generically with `*args`/`**kwargs`.

```knowledge-check
{
  "questions": [
    {
      "id": "async-typing-typing-protocols-generics-q1",
      "type": "mcq",
      "prompt": "Why does Socket satisfy the SupportsClose Protocol even though it never inherits from it?",
      "options": [
        { "id": "a", "text": "Protocol subclassing is implicit and automatic for every class" },
        { "id": "b", "text": "Protocol checks structure (does it have a matching close() method), not inheritance — this is structural/duck typing" },
        { "id": "c", "text": "It doesn't actually satisfy it — the example would fail at runtime" },
        { "id": "d", "text": "@runtime_checkable rewrites Socket's class hierarchy at import time" }
      ],
      "correct": "b",
      "explanation": "A Protocol describes required structure (method names/signatures), not a base class to inherit from. Any object with a matching close() method satisfies SupportsClose, regardless of its actual class hierarchy."
    },
    {
      "id": "async-typing-typing-protocols-generics-q2",
      "type": "mcq",
      "prompt": "At runtime, what's actually different between Box[int](10) and Box[str](\"ok\")?",
      "options": [
        { "id": "a", "text": "Box[int] runs faster because int operations are optimized" },
        { "id": "b", "text": "Nothing at runtime — the type parameter is erased; it exists purely for static type checkers to catch mismatches before the code runs" },
        { "id": "c", "text": "Box[str] raises a TypeError if given a non-string value" },
        { "id": "d", "text": "They are compiled into entirely separate classes" }
      ],
      "correct": "b",
      "explanation": "Generic type parameters in Python are erased at runtime — Box[int] and Box[str] behave identically when run. The value of Generic is purely in enabling static type checkers to catch type errors before execution."
    },
    {
      "id": "async-typing-typing-protocols-generics-q3",
      "type": "mcq",
      "prompt": "What problem does ParamSpec solve for a generic decorator like make_logged?",
      "options": [
        { "id": "a", "text": "It makes the wrapper function execute faster" },
        { "id": "b", "text": "It preserves the original function's exact parameter signature in the type system, so a type checker can still validate calls to the decorated function correctly" },
        { "id": "c", "text": "It automatically adds logging without needing a wrapper function" },
        { "id": "d", "text": "It converts *args/**kwargs into required positional parameters at runtime" }
      ],
      "correct": "b",
      "explanation": "Without ParamSpec, a generic decorator's return type is typically Callable[..., R], losing the original signature for type-checking purposes. P = ParamSpec(\"P\") lets Callable[P, R] carry that exact signature through the decorator."
    }
  ]
}
```
$md$, 15, $json$[{"id":"async-typing-typing-protocols-generics-q1","type":"mcq","correct":"b"},{"id":"async-typing-typing-protocols-generics-q2","type":"mcq","correct":"b"},{"id":"async-typing-typing-protocols-generics-q3","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('e5612890-3fb2-5084-9b75-ce8946a78270', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '28d98742-f3ee-57d2-b776-3a92dbf0cd4c', 'The `json` Module', 'notes', 3, $md$`json` is the standard-library bridge between Python objects and the text format every API, config file and message queue speaks. It only understands a small fixed set of types, so most real-world work is about the edges: what silently changes on the round trip, how to teach it your own types, and how to fail cleanly on bad input.

## `dumps`/`loads` vs `dump`/`load`

The `s` means *string*: `dumps`/`loads` work on `str`, while `dump`/`load` stream to and from a file object. Each Python type maps to exactly one JSON type, and the mapping is not symmetric on the way back.

```python
import json

data = {"name": "Asha", "scores": (90, 85), "active": True, "manager": None}

text = json.dumps(data)
print(text)                      # tuple became a JSON array, None became null
print(json.loads(text))          # ...and it comes back as a list, not a tuple

with open("/tmp/user.json", "w", encoding="utf-8") as f:
    json.dump(data, f)
with open("/tmp/user.json", encoding="utf-8") as f:
    print(json.load(f) == data)  # False: (90, 85) != [90, 85]
```

```knowledge-check
{
  "questions": [
    {
      "id": "python-json-roundtrip-q1",
      "type": "mcq",
      "prompt": "You run json.loads(json.dumps({'point': (1, 2)})). What is the value of 'point'?",
      "options": [
        { "id": "a", "text": "[1, 2], a list, because JSON has no tuple type" },
        { "id": "b", "text": "(1, 2), JSON remembers the original type" },
        { "id": "c", "text": "'(1, 2)', a string" },
        { "id": "d", "text": "It raises TypeError, tuples are not serializable" }
      ],
      "correct": "a",
      "explanation": "Tuples are written as JSON arrays and arrays always load back as lists, so a round trip is lossy for tuples (and for sets, which json refuses outright)."
    }
  ]
}
```

## Formatting output

`dumps` takes presentation options. `indent` pretty-prints, `sort_keys` gives deterministic output (handy for diffs, hashing and caching), `separators` removes the padding for the smallest payload, and `ensure_ascii=False` keeps non-ASCII characters readable instead of escaping them to `\uXXXX`.

```python
import json

doc = {"city": "Pune", "greeting": "नमस्ते", "b": 2, "a": 1}

print(json.dumps(doc, indent=2, sort_keys=True, ensure_ascii=False))
print(json.dumps(doc, separators=(",", ":"), ensure_ascii=False))  # compact wire format
```

```knowledge-check
{
  "questions": [
    {
      "id": "python-json-format-q1",
      "type": "mcq",
      "prompt": "You need the same dict to always serialize to the exact same string (for example to hash it). Which option do you need?",
      "options": [
        { "id": "a", "text": "sort_keys=True" },
        { "id": "b", "text": "indent=2" },
        { "id": "c", "text": "ensure_ascii=False" },
        { "id": "d", "text": "skipkeys=True" }
      ],
      "correct": "a",
      "explanation": "Dicts keep insertion order, so two equal dicts built in a different order dump differently. sort_keys=True fixes the key order (use a fixed separators value too if the string is hashed)."
    }
  ]
}
```

## Custom types: `default=` and `object_hook=`

`json` raises `TypeError` for anything it does not know (`datetime`, `Decimal`, `set`, your own classes). Pass `default=` a function that converts the unknown object into something serializable. For the reverse direction, `object_hook=` receives every decoded JSON object (as a dict) and may return a richer Python object.

```python
import json
from datetime import datetime


def encode(obj):
    if isinstance(obj, datetime):
        return {"__datetime__": obj.isoformat()}
    if isinstance(obj, set):
        return sorted(obj)
    raise TypeError(f"{type(obj).__name__} is not JSON serializable")


def decode(d):
    if "__datetime__" in d:
        return datetime.fromisoformat(d["__datetime__"])
    return d


event = {"at": datetime(2026, 1, 15, 9, 30), "tags": {"b", "a"}}
text = json.dumps(event, default=encode)
print(text)
print(json.loads(text, object_hook=decode))
```

```knowledge-check
{
  "questions": [
    {
      "id": "python-json-custom-q1",
      "type": "mcq",
      "prompt": "What must the function passed as default= do for a value it cannot handle?",
      "options": [
        { "id": "a", "text": "Raise TypeError, so unsupported types still fail loudly instead of being silently dropped" },
        { "id": "b", "text": "Return None" },
        { "id": "c", "text": "Return str(obj)" },
        { "id": "d", "text": "Nothing, json skips unknown values" }
      ],
      "correct": "a",
      "explanation": "default is only called for objects json cannot serialize. Raising TypeError for the rest keeps the standard failure mode; returning None or str(obj) would hide data loss."
    }
  ]
}
```

## Silent surprises on the round trip

Three behaviours catch people out. JSON object keys must be strings, so `int` keys are converted and come back as `str`. `float('nan')` and `inf` are emitted as `NaN`/`Infinity`, which is **not valid JSON** and breaks strict parsers (pass `allow_nan=False` to fail early). And duplicate keys in the input are not an error: the last one wins.

```python
import json

print(json.loads(json.dumps({1: "one", 2: "two"})))     # keys are now '1' and '2'
print(json.dumps({"x": float("nan")}))                   # NaN is not valid JSON
print(json.loads('{"a": 1, "a": 2}'))                    # the last duplicate wins

try:
    json.dumps({"x": float("nan")}, allow_nan=False)
except ValueError as e:
    print("strict:", e)
```

```knowledge-check
{
  "questions": [
    {
      "id": "python-json-surprises-q1",
      "type": "mcq",
      "prompt": "What does json.loads(json.dumps({1: 'a'})) return?",
      "options": [
        { "id": "a", "text": "{'1': 'a'}" },
        { "id": "b", "text": "{1: 'a'}" },
        { "id": "c", "text": "['a']" },
        { "id": "d", "text": "It raises TypeError, keys must be strings already" }
      ],
      "correct": "a",
      "explanation": "json accepts int, float, bool and None keys when writing but always emits them as strings, so the key comes back as '1'."
    }
  ]
}
```

## Handling bad input

`json.loads` raises `json.JSONDecodeError` (a subclass of `ValueError`) with the line, column and position of the problem. Catch it at the boundary where untrusted text enters, and validate the shape of the result yourself, since a syntactically valid document can still be the wrong type.

```python
import json


def parse_config(text):
    try:
        cfg = json.loads(text)
    except json.JSONDecodeError as e:
        raise ValueError(f"invalid JSON at line {e.lineno} col {e.colno}: {e.msg}") from e
    if not isinstance(cfg, dict):
        raise ValueError("config must be a JSON object")
    return cfg


print(parse_config('{"retries": 3}'))
for bad in ('{"retries": 3,}', "[1, 2]"):
    try:
        parse_config(bad)
    except ValueError as e:
        print(e)
```

```knowledge-check
{
  "questions": [
    {
      "id": "python-json-errors-q1",
      "type": "mcq",
      "prompt": "json.loads('[1, 2]') succeeds. Why is `cfg = json.loads(text); cfg['retries']` still unsafe for a config file?",
      "options": [
        { "id": "a", "text": "Valid JSON can be a list, number or string, so you must check the top-level type yourself" },
        { "id": "b", "text": "json.loads always returns None for lists" },
        { "id": "c", "text": "JSONDecodeError is raised for every list" },
        { "id": "d", "text": "Keys are lost during parsing" }
      ],
      "correct": "a",
      "explanation": "The parser only checks syntax. Whether the document has the shape your code expects is a separate validation step."
    }
  ]
}
```
$md$, 15, $json$[{"id":"python-json-roundtrip-q1","type":"mcq","correct":"a"},{"id":"python-json-format-q1","type":"mcq","correct":"a"},{"id":"python-json-custom-q1","type":"mcq","correct":"a"},{"id":"python-json-surprises-q1","type":"mcq","correct":"a"},{"id":"python-json-errors-q1","type":"mcq","correct":"a"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

-- Section: Coding Challenges
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('17b37b3f-2a88-5247-be6b-9816add91da8', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Coding Challenges', 13, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO questions (id, org_id, type, title, difficulty, default_points, tags, current_version, created_by)
VALUES ('bd8164c7-7cd8-5e39-9c9b-9e7be744a8f6', '00000000-0000-0000-0000-000000000001', 'coding', '**Easy: Collect Question Keys.**
An assessment stores questions in `items` ar...', 'beginner', 2, ARRAY['python','interview-prep','concurrency','memory-management','fundamentals','advanced'], 1, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET type=EXCLUDED.type, title=EXCLUDED.title, difficulty=EXCLUDED.difficulty, default_points=EXCLUDED.default_points, tags=EXCLUDED.tags, updated_at=now();

INSERT INTO question_versions (id, question_id, version, content, created_by)
VALUES ('595fb9fa-453a-5de0-90f9-39eecf0d2ec5', 'bd8164c7-7cd8-5e39-9c9b-9e7be744a8f6', 1, $json${"prompt":"**Easy: Collect Question Keys.**\nAn assessment stores questions in `items` arrays inside `blocks`, inside `parts`: `{\"parts\": [{\"id\": \"p1\", \"blocks\": [{\"id\": \"b1\", \"items\": [{\"key\": \"name\", \"type\": \"text\"}]}]}]}`.\nBlocks do not nest at this level. Read the assessment JSON from stdin and print the **distinct** question keys, in the order they first appear (parts, then blocks, then items), as a JSON list on one line (`json.dumps`). A missing `parts`, `blocks` or `items` array counts as empty; with no questions print `[]`.","languages":["python"],"starter_code":{"python":"import json\nimport sys\n\nassessment = json.loads(sys.stdin.read())\n\n# Print the distinct question keys as a JSON list (json.dumps).\n"},"time_limit_ms":2000,"memory_limit_kb":262144,"test_cases":[{"id":"t1","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"name\",\"type\":\"text\"},{\"key\":\"email\",\"type\":\"text\"}]}]}]}","expected":"[\"name\", \"email\"]","hidden":false,"weight":1},{"id":"t2","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"a\",\"type\":\"text\"},{\"key\":\"b\",\"type\":\"text\"}]},{\"id\":\"b2\",\"items\":[{\"key\":\"b\",\"type\":\"text\"},{\"key\":\"c\",\"type\":\"text\"}]}]},{\"id\":\"p2\",\"blocks\":[{\"id\":\"b3\",\"items\":[{\"key\":\"a\",\"type\":\"text\"},{\"key\":\"d\",\"type\":\"text\"}]}]}]}","expected":"[\"a\", \"b\", \"c\", \"d\"]","hidden":false,"weight":1},{"id":"t3","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"empty\"},{\"id\":\"b2\",\"items\":[{\"key\":\"only\",\"type\":\"text\"}]}]},{\"id\":\"p2\"}]}","expected":"[\"only\"]","hidden":true,"weight":1},{"id":"t4","stdin":"{}","expected":"[]","hidden":true,"weight":1}]}$json$::jsonb, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET content=EXCLUDED.content;

INSERT INTO questions (id, org_id, type, title, difficulty, default_points, tags, current_version, created_by)
VALUES ('5b40866f-2a8d-52a2-869f-5b1173df1467', '00000000-0000-0000-0000-000000000001', 'coding', '**Medium: Nested Blocks and Follow-ups.**
A block can now hold more `blocks` ...', 'intermediate', 3, ARRAY['python','interview-prep','concurrency','memory-management','fundamentals','advanced'], 1, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET type=EXCLUDED.type, title=EXCLUDED.title, difficulty=EXCLUDED.difficulty, default_points=EXCLUDED.default_points, tags=EXCLUDED.tags, updated_at=now();

INSERT INTO question_versions (id, question_id, version, content, created_by)
VALUES ('2b5b25c2-326b-579a-91e8-68284f55df8a', '5b40866f-2a8d-52a2-869f-5b1173df1467', 1, $json${"prompt":"**Medium: Nested Blocks and Follow-ups.**\nA block can now hold more `blocks` to any depth, and an item can hold a `follow_ups` array of child items (which can have follow-ups of their own). Read the assessment from stdin and print one line per question in depth-first order (an item, then its follow-ups, then the next item; all items of a block before its nested blocks), formatted `\u003ckey\u003e \u003cpath\u003e`.\nThe `path` is the part `id`, then every block `id` down to the question's block, joined by `.`. A follow-up appends its parent item's `key` to the parent's path, so `p1.b1.has_mfa` is the path of a follow-up of `has_mfa` in block `b1` of part `p1`. Print every occurrence of a duplicate key. Missing arrays count as empty.","languages":["python"],"starter_code":{"python":"import json\nimport sys\n\nassessment = json.loads(sys.stdin.read())\n\n# Print one line per question: \"\u003ckey\u003e \u003cpath\u003e\".\n"},"time_limit_ms":2000,"memory_limit_kb":262144,"test_cases":[{"id":"t1","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"name\",\"type\":\"text\"}]}]}]}","expected":"name p1.b1","hidden":false,"weight":1},{"id":"t2","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\",\"follow_ups\":[{\"key\":\"mfa_methods\",\"type\":\"text\"},{\"key\":\"mfa_note\",\"type\":\"text\"}]}],\"blocks\":[{\"id\":\"b2\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\"}]}]}]}]}","expected":"has_mfa p1.b1\nmfa_methods p1.b1.has_mfa\nmfa_note p1.b1.has_mfa\nhas_mfa p1.b1.b2","hidden":false,"weight":1},{"id":"t3","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"a\",\"type\":\"text\",\"follow_ups\":[{\"key\":\"b\",\"type\":\"text\",\"follow_ups\":[{\"key\":\"c\",\"type\":\"text\"}]}]}],\"blocks\":[{\"id\":\"b2\",\"blocks\":[{\"id\":\"b3\",\"items\":[{\"key\":\"d\",\"type\":\"text\"}]}]},{\"id\":\"b4\",\"items\":[{\"key\":\"e\",\"type\":\"text\"}]}]},{\"id\":\"b5\",\"items\":[{\"key\":\"f\",\"type\":\"text\"}]}]},{\"id\":\"p2\",\"blocks\":[{\"id\":\"b6\",\"items\":[{\"key\":\"g\",\"type\":\"text\"}]}]}]}","expected":"a p1.b1\nb p1.b1.a\nc p1.b1.a.b\nd p1.b1.b2.b3\ne p1.b1.b4\nf p1.b5\ng p2.b6","hidden":true,"weight":1},{"id":"t4","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"a\",\"type\":\"text\"}],\"blocks\":[]},{\"id\":\"b2\",\"blocks\":[{\"id\":\"b3\",\"items\":[{\"key\":\"z\",\"type\":\"text\"}]}]}]}]}","expected":"a p1.b1\nz p1.b2.b3","hidden":true,"weight":1}]}$json$::jsonb, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET content=EXCLUDED.content;

INSERT INTO questions (id, org_id, type, title, difficulty, default_points, tags, current_version, created_by)
VALUES ('2cb019df-9d29-5ea9-8d41-b1b9f1888e1a', '00000000-0000-0000-0000-000000000001', 'coding', '**Hard: Options, Matrix Rows and Unique Keys.**
The full structure. Besides `...', 'advanced', 5, ARRAY['python','interview-prep','concurrency','memory-management','fundamentals','advanced'], 1, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET type=EXCLUDED.type, title=EXCLUDED.title, difficulty=EXCLUDED.difficulty, default_points=EXCLUDED.default_points, tags=EXCLUDED.tags, updated_at=now();

INSERT INTO question_versions (id, question_id, version, content, created_by)
VALUES ('481e7877-87e9-59f5-b3e3-358303e4b5df', '2cb019df-9d29-5ea9-8d41-b1b9f1888e1a', 1, $json${"prompt":"**Hard: Options, Matrix Rows and Unique Keys.**\nThe full structure. Besides `follow_ups`, a choice item has `options`, each either a string (`\"yes\"`) or an object `{\"value\": \"never\", \"follow_ups\": [...]}`; a `matrix` item has `rows` (`{\"key\": ..., \"label\": ...}`) and every row is a question too.\nPer item, collect in this order: the item, its `follow_ups`, the follow-ups of each object option (in option order), then its matrix rows. Paths work as before; a follow-up of an option adds the item key **and** the option `value` (`part.blk.access_review.never`); a matrix row's path is its item's path plus the matrix key.\nPrint one line of `json.dumps({\"questions\": [{\"key\": ..., \"path\": ...}, ...], \"unique_keys\": [...]})`. A key reused in two blocks appears in `questions` every time but once in `unique_keys` (first-appearance order). Missing or `null` arrays count as empty; do not modify the input.","languages":["python"],"starter_code":{"python":"import json\nimport sys\n\nassessment = json.loads(sys.stdin.read())\n\n# Print json.dumps({\"questions\": [{\"key\": ..., \"path\": ...}], \"unique_keys\": [...]}).\n"},"time_limit_ms":2000,"memory_limit_kb":262144,"test_cases":[{"id":"t1","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"review\",\"type\":\"single_choice\",\"options\":[{\"value\":\"monthly\"},{\"value\":\"never\",\"follow_ups\":[{\"key\":\"reason\",\"type\":\"textarea\"}]}]}]}]}]}","expected":"{\"questions\": [{\"key\": \"review\", \"path\": \"p1.b1\"}, {\"key\": \"reason\", \"path\": \"p1.b1.review.never\"}], \"unique_keys\": [\"review\", \"reason\"]}","hidden":false,"weight":1},{"id":"t2","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"yn\",\"type\":\"single_choice\",\"options\":[\"yes\",\"no\"]}]}]}]}","expected":"{\"questions\": [{\"key\": \"yn\", \"path\": \"p1.b1\"}], \"unique_keys\": [\"yn\"]}","hidden":false,"weight":1},{"id":"t3","stdin":"{\"parts\":[{\"id\":\"part_security\",\"blocks\":[{\"id\":\"blk_access\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\",\"follow_ups\":[{\"key\":\"mfa_methods\",\"type\":\"multi_choice\",\"options\":[\"totp\",\"sms\",\"hardware\"]}]},{\"key\":\"access_review\",\"type\":\"single_choice\",\"options\":[{\"value\":\"monthly\"},{\"value\":\"never\",\"follow_ups\":[{\"key\":\"never_reason\",\"type\":\"textarea\"}]}]}]},{\"id\":\"blk_maturity\",\"items\":[{\"key\":\"control_matrix\",\"type\":\"matrix\",\"rows\":[{\"key\":\"ctrl_encryption\",\"label\":\"Encryption\"},{\"key\":\"ctrl_backup\",\"label\":\"Backup\"}]}]}]}]}","expected":"{\"questions\": [{\"key\": \"has_mfa\", \"path\": \"part_security.blk_access\"}, {\"key\": \"mfa_methods\", \"path\": \"part_security.blk_access.has_mfa\"}, {\"key\": \"access_review\", \"path\": \"part_security.blk_access\"}, {\"key\": \"never_reason\", \"path\": \"part_security.blk_access.access_review.never\"}, {\"key\": \"control_matrix\", \"path\": \"part_security.blk_maturity\"}, {\"key\": \"ctrl_encryption\", \"path\": \"part_security.blk_maturity.control_matrix\"}, {\"key\": \"ctrl_backup\", \"path\": \"part_security.blk_maturity.control_matrix\"}], \"unique_keys\": [\"has_mfa\", \"mfa_methods\", \"access_review\", \"never_reason\", \"control_matrix\", \"ctrl_encryption\", \"ctrl_backup\"]}","hidden":true,"weight":1},{"id":"t4","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\",\"follow_ups\":[{\"key\":\"mfa_methods\",\"type\":\"multi_choice\"}]},{\"key\":\"review\",\"type\":\"single_choice\",\"options\":[{\"value\":\"monthly\"},{\"value\":\"never\",\"follow_ups\":[{\"key\":\"reason\",\"type\":\"textarea\"}]}]}],\"blocks\":[{\"id\":\"b2\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\"}]}]}]}]}","expected":"{\"questions\": [{\"key\": \"has_mfa\", \"path\": \"p1.b1\"}, {\"key\": \"mfa_methods\", \"path\": \"p1.b1.has_mfa\"}, {\"key\": \"review\", \"path\": \"p1.b1\"}, {\"key\": \"reason\", \"path\": \"p1.b1.review.never\"}, {\"key\": \"has_mfa\", \"path\": \"p1.b1.b2\"}], \"unique_keys\": [\"has_mfa\", \"mfa_methods\", \"review\", \"reason\"]}","hidden":true,"weight":1},{"id":"t5","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"m\",\"type\":\"matrix\",\"rows\":[{\"key\":\"r1\"},{\"key\":\"r2\"}],\"follow_ups\":[{\"key\":\"why\",\"type\":\"text\",\"options\":[{\"value\":\"x\",\"follow_ups\":[{\"key\":\"deep\",\"type\":\"text\",\"follow_ups\":[{\"key\":\"deeper\",\"type\":\"text\"}]}]}]}]}]}]}]}","expected":"{\"questions\": [{\"key\": \"m\", \"path\": \"p1.b1\"}, {\"key\": \"why\", \"path\": \"p1.b1.m\"}, {\"key\": \"deep\", \"path\": \"p1.b1.m.why.x\"}, {\"key\": \"deeper\", \"path\": \"p1.b1.m.why.x.deep\"}, {\"key\": \"r1\", \"path\": \"p1.b1.m\"}, {\"key\": \"r2\", \"path\": \"p1.b1.m\"}], \"unique_keys\": [\"m\", \"why\", \"deep\", \"deeper\", \"r1\", \"r2\"]}","hidden":true,"weight":1},{"id":"t6","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"bare\",\"type\":\"text\",\"follow_ups\":null,\"options\":null,\"rows\":null}]}]}]}","expected":"{\"questions\": [{\"key\": \"bare\", \"path\": \"p1.b1\"}], \"unique_keys\": [\"bare\"]}","hidden":true,"weight":1}]}$json$::jsonb, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET content=EXCLUDED.content;

INSERT INTO questions (id, org_id, type, title, difficulty, default_points, tags, current_version, created_by)
VALUES ('a912cc4a-aae5-5654-a325-c5c75b511eb8', '00000000-0000-0000-0000-000000000001', 'coding', '**Expert: Assessment Audit.**
Use the same traversal as the Hard version (up ...', 'expert', 8, ARRAY['python','interview-prep','concurrency','memory-management','fundamentals','advanced'], 1, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET type=EXCLUDED.type, title=EXCLUDED.title, difficulty=EXCLUDED.difficulty, default_points=EXCLUDED.default_points, tags=EXCLUDED.tags, updated_at=now();

INSERT INTO question_versions (id, question_id, version, content, created_by)
VALUES ('9e4e2ee3-876c-596b-998b-c0fb46ec4abc', 'a912cc4a-aae5-5654-a325-c5c75b511eb8', 1, $json${"prompt":"**Expert: Assessment Audit.**\nUse the same traversal as the Hard version (up to 50 levels of nesting, follow-ups, option follow-ups, matrix rows with type `matrix_row`). Print one line of `json.dumps({\"duplicates\": ..., \"type_counts\": ..., \"required\": ...})`:\n- `duplicates`: every key that occurs more than once, mapped to the list of **all** its paths in traversal order. Keys ordered by first appearance.\n- `type_counts`: number of questions per `type` (`\"unknown\"` when `type` is missing), ordered by first appearance.\n- `required`: distinct keys of questions where `required` is exactly `true`, ordered by first appearance (a key counts if any occurrence is `true`).\nMissing or `null` arrays count as empty. Do it in one traversal.","languages":["python"],"starter_code":{"python":"import json\nimport sys\n\nassessment = json.loads(sys.stdin.read())\n\n# Print json.dumps({\"duplicates\": ..., \"type_counts\": ..., \"required\": ...}).\n"},"time_limit_ms":2000,"memory_limit_kb":262144,"test_cases":[{"id":"t1","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"a\",\"type\":\"text\",\"required\":true},{\"key\":\"b\",\"type\":\"boolean\"},{\"key\":\"c\",\"type\":\"text\"}]}]}]}","expected":"{\"duplicates\": {}, \"type_counts\": {\"text\": 2, \"boolean\": 1}, \"required\": [\"a\"]}","hidden":false,"weight":1},{"id":"t2","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\",\"required\":true,\"follow_ups\":[{\"key\":\"mfa_methods\",\"type\":\"multi_choice\"}]}],\"blocks\":[{\"id\":\"b2\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\",\"required\":false}]}]}]}]}","expected":"{\"duplicates\": {\"has_mfa\": [\"p1.b1\", \"p1.b1.b2\"]}, \"type_counts\": {\"boolean\": 2, \"multi_choice\": 1}, \"required\": [\"has_mfa\"]}","hidden":false,"weight":1},{"id":"t3","stdin":"{\"parts\":[{\"id\":\"part_security\",\"blocks\":[{\"id\":\"blk_access\",\"items\":[{\"key\":\"has_mfa\",\"type\":\"boolean\",\"follow_ups\":[{\"key\":\"mfa_methods\",\"type\":\"multi_choice\",\"options\":[\"totp\",\"sms\",\"hardware\"]}]},{\"key\":\"access_review\",\"type\":\"single_choice\",\"options\":[{\"value\":\"monthly\"},{\"value\":\"never\",\"follow_ups\":[{\"key\":\"never_reason\",\"type\":\"textarea\"}]}]}]},{\"id\":\"blk_maturity\",\"items\":[{\"key\":\"control_matrix\",\"type\":\"matrix\",\"rows\":[{\"key\":\"ctrl_encryption\",\"label\":\"Encryption\"},{\"key\":\"ctrl_backup\",\"label\":\"Backup\"}]}]}]}]}","expected":"{\"duplicates\": {}, \"type_counts\": {\"boolean\": 1, \"multi_choice\": 1, \"single_choice\": 1, \"textarea\": 1, \"matrix\": 1, \"matrix_row\": 2}, \"required\": []}","hidden":false,"weight":1},{"id":"t4","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"x\",\"type\":\"text\",\"required\":true},{\"key\":\"y\",\"type\":\"text\",\"required\":false},{\"key\":\"z\",\"type\":\"text\",\"required\":\"yes\"}],\"blocks\":[{\"id\":\"b2\",\"items\":[{\"key\":\"x\",\"type\":\"text\",\"required\":true},{\"key\":\"y\",\"type\":\"text\"}]}]}]}]}","expected":"{\"duplicates\": {\"x\": [\"p1.b1\", \"p1.b1.b2\"], \"y\": [\"p1.b1\", \"p1.b1.b2\"]}, \"type_counts\": {\"text\": 5}, \"required\": [\"x\"]}","hidden":true,"weight":1},{"id":"t5","stdin":"{\"parts\":[{\"id\":\"p1\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"t1\"},{\"key\":\"t1\",\"type\":\"text\"}]}]}]}","expected":"{\"duplicates\": {\"t1\": [\"p1.b1\", \"p1.b1\"]}, \"type_counts\": {\"unknown\": 1, \"text\": 1}, \"required\": []}","hidden":true,"weight":1},{"id":"t6","stdin":"{\"parts\":[{\"id\":\"p\",\"blocks\":[{\"id\":\"b1\",\"items\":[{\"key\":\"q1\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b2\",\"items\":[{\"key\":\"q2\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b3\",\"items\":[{\"key\":\"q3\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b4\",\"items\":[{\"key\":\"q4\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b5\",\"items\":[{\"key\":\"q5\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b6\",\"items\":[{\"key\":\"q6\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b7\",\"items\":[{\"key\":\"q7\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b8\",\"items\":[{\"key\":\"q8\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b9\",\"items\":[{\"key\":\"q9\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b10\",\"items\":[{\"key\":\"q10\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b11\",\"items\":[{\"key\":\"q11\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b12\",\"items\":[{\"key\":\"q12\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b13\",\"items\":[{\"key\":\"q13\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b14\",\"items\":[{\"key\":\"q14\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b15\",\"items\":[{\"key\":\"q15\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b16\",\"items\":[{\"key\":\"q16\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b17\",\"items\":[{\"key\":\"q17\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b18\",\"items\":[{\"key\":\"q18\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b19\",\"items\":[{\"key\":\"q19\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b20\",\"items\":[{\"key\":\"q20\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b21\",\"items\":[{\"key\":\"q21\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b22\",\"items\":[{\"key\":\"q22\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b23\",\"items\":[{\"key\":\"q23\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b24\",\"items\":[{\"key\":\"q24\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b25\",\"items\":[{\"key\":\"q25\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b26\",\"items\":[{\"key\":\"q26\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b27\",\"items\":[{\"key\":\"q27\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b28\",\"items\":[{\"key\":\"q28\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b29\",\"items\":[{\"key\":\"q29\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b30\",\"items\":[{\"key\":\"q30\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b31\",\"items\":[{\"key\":\"q31\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b32\",\"items\":[{\"key\":\"q32\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b33\",\"items\":[{\"key\":\"q33\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b34\",\"items\":[{\"key\":\"q34\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b35\",\"items\":[{\"key\":\"q35\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b36\",\"items\":[{\"key\":\"q36\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b37\",\"items\":[{\"key\":\"q37\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b38\",\"items\":[{\"key\":\"q38\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b39\",\"items\":[{\"key\":\"q39\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b40\",\"items\":[{\"key\":\"q40\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b41\",\"items\":[{\"key\":\"q41\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b42\",\"items\":[{\"key\":\"q42\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b43\",\"items\":[{\"key\":\"q43\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b44\",\"items\":[{\"key\":\"q44\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b45\",\"items\":[{\"key\":\"q45\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b46\",\"items\":[{\"key\":\"q46\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b47\",\"items\":[{\"key\":\"q47\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b48\",\"items\":[{\"key\":\"q48\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b49\",\"items\":[{\"key\":\"q49\",\"type\":\"text\"}],\"blocks\":[{\"id\":\"b50\",\"items\":[{\"key\":\"leaf\",\"type\":\"text\",\"required\":true}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}","expected":"{\"duplicates\": {}, \"type_counts\": {\"text\": 50}, \"required\": [\"leaf\"]}","hidden":true,"weight":1}]}$json$::jsonb, '00000000-0000-0000-0000-000000000012')
ON CONFLICT (id) DO UPDATE SET content=EXCLUDED.content;

INSERT INTO assessments (id, org_id, title, slug, description, type, status, parent_type, parent_id, duration_minutes, pass_percentage, max_attempts, total_points, shuffle_questions, shuffle_options, allow_backtrack, show_results, created_by, published_at)
VALUES ('2862cf1a-c8b8-5d26-9332-a83e2745afd5', '00000000-0000-0000-0000-000000000001', 'Challenge: Flatten a Nested Assessment', 'advanced-python-interview-coding-challenges-flatten-assessment', 'Quiz covering Coding Challenges.', 'coding', 'published', 'module', '4b06d65f-e368-5740-96f7-9b7dccf8beee', 45, 70, 5, 18, true, true, true, true, '00000000-0000-0000-0000-000000000012', now())
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, description=EXCLUDED.description, type=EXCLUDED.type, duration_minutes=EXCLUDED.duration_minutes, pass_percentage=EXCLUDED.pass_percentage, total_points=EXCLUDED.total_points, updated_at=now();

DELETE FROM assessment_questions WHERE assessment_id = '2862cf1a-c8b8-5d26-9332-a83e2745afd5' AND question_id NOT IN ('bd8164c7-7cd8-5e39-9c9b-9e7be744a8f6', '5b40866f-2a8d-52a2-869f-5b1173df1467', '2cb019df-9d29-5ea9-8d41-b1b9f1888e1a', 'a912cc4a-aae5-5654-a325-c5c75b511eb8');

INSERT INTO assessment_questions (id, assessment_id, question_id, version_id, position, points)
VALUES
('0d493ea9-1888-502e-9a1e-c8bb0450818b', '2862cf1a-c8b8-5d26-9332-a83e2745afd5', 'bd8164c7-7cd8-5e39-9c9b-9e7be744a8f6', '595fb9fa-453a-5de0-90f9-39eecf0d2ec5', 0, 2),
('ec2c6cdc-7743-55fa-9756-129ee7d5455d', '2862cf1a-c8b8-5d26-9332-a83e2745afd5', '5b40866f-2a8d-52a2-869f-5b1173df1467', '2b5b25c2-326b-579a-91e8-68284f55df8a', 1, 3),
('7a52d535-def7-5c0f-8b8c-21e92108448e', '2862cf1a-c8b8-5d26-9332-a83e2745afd5', '2cb019df-9d29-5ea9-8d41-b1b9f1888e1a', '481e7877-87e9-59f5-b3e3-358303e4b5df', 2, 5),
('e5e4d019-82b2-5b60-a129-79f74fa2a170', '2862cf1a-c8b8-5d26-9332-a83e2745afd5', 'a912cc4a-aae5-5654-a325-c5c75b511eb8', '9e4e2ee3-876c-596b-998b-c0fb46ec4abc', 3, 8)
ON CONFLICT (assessment_id, question_id) DO UPDATE SET version_id=EXCLUDED.version_id, position=EXCLUDED.position, points=EXCLUDED.points;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, estimated_minutes, assessment_id)
VALUES ('4b06d65f-e368-5740-96f7-9b7dccf8beee', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '17b37b3f-2a88-5247-be6b-9816add91da8', 'Challenge: Flatten a Nested Assessment', 'assessment', 1, 45, '2862cf1a-c8b8-5d26-9332-a83e2745afd5')
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, assessment_id=EXCLUDED.assessment_id, updated_at=now();

-- Section: Integrations
INSERT INTO course_sections (id, course_id, title, position, group_title)
VALUES ('2f34dbb2-5f0f-5efb-8484-f28b71d19b9d', 'a575d044-3374-561b-9cf6-d44aa7b0f855', 'Integrations', 14, 'Advanced')
ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, position=EXCLUDED.position, group_title=EXCLUDED.group_title;

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('bcb355f8-0618-5e62-99ac-561a603bbf7c', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '2f34dbb2-5f0f-5efb-8484-f28b71d19b9d', 'S3 with `boto3`: Objects, Listing, Errors & Presigned URLs', 'notes', 0, $md$Almost every backend ends up storing files (uploads, reports, exports) in S3 or an S3-compatible store. This lesson is the integration guide: how to talk to S3 from Python with `boto3`, what the common calls return, how to handle errors, and how to let browsers upload and download directly with presigned URLs.

`boto3` is third-party (`pip install boto3`). The examples run offline against `moto`'s in-memory S3 (`pip install "moto[s3]"`), so the outputs are exact and you can try them with no AWS account. Fake `test` credentials are set in code only because `moto` needs some; in real code credentials come from the environment, an IAM role or a profile, never from source files.

## Client setup

`boto3.client("s3")` resolves credentials and region itself, in this order: explicit arguments, environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION`), shared config files, then the instance or task role. On AWS, prefer the role and pass nothing. Create the client **once** per process: it is thread-safe and builds its connection pool on first use.

## Put, get and list

```python
import os
import boto3
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    s3.put_object(Bucket="demo", Key="reports/a.txt", Body=b"hello", ContentType="text/plain")
    s3.put_object(Bucket="demo", Key="reports/b.txt", Body=b"world!")
    s3.put_object(Bucket="demo", Key="other/c.txt", Body=b"x")

    body = s3.get_object(Bucket="demo", Key="reports/a.txt")["Body"].read()
    print(body)

    resp = s3.list_objects_v2(Bucket="demo", Prefix="reports/")
    print([(o["Key"], o["Size"]) for o in resp["Contents"]])

    resp = s3.list_objects_v2(Bucket="demo", Delimiter="/")
    print([p["Prefix"] for p in resp["CommonPrefixes"]])
```
```text
b'hello'
[('reports/a.txt', 5), ('reports/b.txt', 6)]
['other/', 'reports/']
```

- S3 has no folders. A key such as `reports/a.txt` is one flat string; `Prefix` filters by that string and `Delimiter="/"` groups keys into `CommonPrefixes`, which is how a "directory listing" is faked.
- `get_object` returns a streaming `Body`. `.read()` loads everything into memory, so for large objects iterate `Body.iter_chunks()` or use `download_fileobj`.
- `list_objects_v2` returns at most **1000 keys per call**. For more, loop on `NextContinuationToken` or use `s3.get_paginator("list_objects_v2")`. Forgetting this is the classic "my bucket only shows 1000 files" bug.

## Errors: `ClientError` and its code

Every service error is a `botocore.exceptions.ClientError`. Branch on `e.response["Error"]["Code"]`, never on the message text:

```python
import os
import boto3
from botocore.exceptions import ClientError
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")


def exists(s3, bucket, key):
    try:
        s3.head_object(Bucket=bucket, Key=key)
        return True
    except ClientError as e:
        if e.response["Error"]["Code"] in ("404", "NoSuchKey", "NotFound"):
            return False
        raise


with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    s3.put_object(Bucket="demo", Key="k", Body=b"1")
    print(exists(s3, "demo", "k"), exists(s3, "demo", "missing"))

    try:
        s3.get_object(Bucket="demo", Key="missing")
    except ClientError as e:
        print(e.response["Error"]["Code"], e.response["ResponseMetadata"]["HTTPStatusCode"])

    try:
        s3.head_object(Bucket="no-such-bucket", Key="k")
    except ClientError as e:
        print(e.response["Error"]["Code"])
```
```text
True False
NoSuchKey 404
NoSuchBucket
```

`head_object` is the cheap existence check, but it has no response body, so a missing key comes back as the code `"404"` rather than `NoSuchKey`. Accept both, and re-raise everything else (permissions, throttling, a missing bucket must not be reported as "does not exist").

## Presigned URLs: let the client talk to S3

Streaming every upload through your API wastes bandwidth and worker time. Instead the API signs a short-lived URL and the browser transfers the bytes straight to S3:

```python
import os
from urllib.parse import urlparse, parse_qs
import boto3
from botocore.config import Config
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

with mock_aws():
    s3 = boto3.client("s3", config=Config(signature_version="s3v4"))
    url = s3.generate_presigned_url(
        "get_object",
        Params={"Bucket": "demo", "Key": "reports/a.txt"},
        ExpiresIn=300,
    )
    u = urlparse(url)
    q = parse_qs(u.query)
    print(u.netloc, u.path)
    print(q["X-Amz-Expires"], sorted(k for k in q if k != "X-Amz-Expires"))

    post = s3.generate_presigned_post(
        "demo", "uploads/${filename}",
        Conditions=[["content-length-range", 1, 5_000_000]],
        ExpiresIn=300,
    )
    print(post["url"], sorted(post["fields"]))
```
```text
demo.s3.amazonaws.com /reports/a.txt
['300'] ['X-Amz-Algorithm', 'X-Amz-Credential', 'X-Amz-Date', 'X-Amz-Signature', 'X-Amz-SignedHeaders']
https://demo.s3.amazonaws.com/ ['key', 'policy', 'x-amz-algorithm', 'x-amz-credential', 'x-amz-date', 'x-amz-signature']
```

- Force `signature_version="s3v4"` (as above). It is the only scheme that works in newer regions and the one that carries `X-Amz-Expires`.
- A presigned GET/PUT URL is a bearer token: anyone holding it can use it until it expires. Keep `ExpiresIn` short (minutes) and generate it **after** your own authorization check.
- `generate_presigned_post` returns a URL plus form fields and a signed `policy`. Use it for uploads: the `content-length-range` condition makes S3 reject oversize files, which a plain presigned PUT cannot enforce.
- Signing is local (no network call), so it is fast, but it uses your credentials: a URL signed with temporary role credentials stops working when those credentials expire, even if `ExpiresIn` has not.

```knowledge-check
{
  "questions": [
    {
      "id": "s3-q1",
      "type": "mcq",
      "prompt": "Why does `list_objects_v2(Bucket=b)` appear to show only 1000 objects in a large bucket?",
      "options": [
        {
          "id": "a",
          "text": "The bucket is capped at 1000 objects"
        },
        {
          "id": "b",
          "text": "Each call returns at most 1000 keys; you must paginate with the continuation token or a paginator"
        },
        {
          "id": "c",
          "text": "It only lists the newest keys"
        },
        {
          "id": "d",
          "text": "Presigned URLs limit it"
        }
      ],
      "correct": "b",
      "explanation": "S3 lists at most 1000 keys per response. Use get_paginator('list_objects_v2') or loop on NextContinuationToken."
    },
    {
      "id": "s3-q2",
      "type": "mcq",
      "prompt": "A missing object makes `get_object` raise `ClientError`. How should you detect it?",
      "options": [
        {
          "id": "a",
          "text": "Compare str(e) with 'not found'"
        },
        {
          "id": "b",
          "text": "Check e.response['Error']['Code'] (NoSuchKey; '404' for head_object) and re-raise other codes"
        },
        {
          "id": "c",
          "text": "Catch Exception and return None"
        },
        {
          "id": "d",
          "text": "Check e.errno"
        }
      ],
      "correct": "b",
      "explanation": "Codes are the stable contract. Swallowing every error would hide permission and throttling problems as 'missing'."
    },
    {
      "id": "s3-q3",
      "type": "mcq",
      "prompt": "Why prefer a presigned POST over a presigned PUT for user uploads?",
      "options": [
        {
          "id": "a",
          "text": "It is faster"
        },
        {
          "id": "b",
          "text": "Its signed policy can enforce conditions such as content-length-range, so S3 rejects oversize files"
        },
        {
          "id": "c",
          "text": "It does not expire"
        },
        {
          "id": "d",
          "text": "It needs no credentials"
        }
      ],
      "correct": "b",
      "explanation": "The policy document is signed and enforced by S3. A presigned PUT only authorises one exact request."
    },
    {
      "id": "s3-q4",
      "type": "mcq",
      "prompt": "Who should be able to use a presigned URL you hand out, and for how long?",
      "options": [
        {
          "id": "a",
          "text": "Only the authenticated user; it is tied to their session"
        },
        {
          "id": "b",
          "text": "Anyone who has the URL, until it expires, so authorise first and keep ExpiresIn short"
        },
        {
          "id": "c",
          "text": "Only the same IP address"
        },
        {
          "id": "d",
          "text": "Nobody until it is activated"
        }
      ],
      "correct": "b",
      "explanation": "A presigned URL is a bearer token. S3 checks only the signature and expiry, not who is holding it."
    }
  ]
}
```
$md$, 20, $json$[{"id":"s3-q1","type":"mcq","correct":"b"},{"id":"s3-q2","type":"mcq","correct":"b"},{"id":"s3-q3","type":"mcq","correct":"b"},{"id":"s3-q4","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('3fc664eb-66e4-5bac-98a7-a1a6631c5046', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '2f34dbb2-5f0f-5efb-8484-f28b71d19b9d', 'S3 in Production: Large Uploads, Testing & MinIO', 'notes', 1, $md$The basics work on small objects. This lesson covers what changes in real services: large files, sync-vs-async, keeping the same code working across AWS, MinIO and tests, and encryption.

## Large uploads: multipart

`put_object` sends the body in one request (limit 5 GB). The managed helpers `upload_file` / `upload_fileobj` switch to **multipart upload** automatically above a threshold, split the data into parts, and upload them in parallel threads. You tune that with `TransferConfig`:

```python
import io
import os
import boto3
from boto3.s3.transfer import TransferConfig
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    cfg = TransferConfig(multipart_threshold=5 * 1024 * 1024, multipart_chunksize=5 * 1024 * 1024)
    data = io.BytesIO(b"a" * (12 * 1024 * 1024))
    s3.upload_fileobj(data, "demo", "big.bin", Config=cfg, ExtraArgs={"ContentType": "application/octet-stream"})
    head = s3.head_object(Bucket="demo", Key="big.bin")
    print(head["ContentLength"], head["ContentType"], "-" in head["ETag"])
```
```text
12582912 application/octet-stream True
```

12 MiB with 5 MiB parts becomes three parts (5 + 5 + 2). The trailing `True` shows a dash in the `ETag`: multipart ETags look like `<hash>-3`, so they are **not** the MD5 of the file. Never use an ETag as a checksum for multipart objects; request `ChecksumAlgorithm="SHA256"` if you need integrity. Every part but the last must be at least 5 MiB, and abandoned multipart uploads keep costing storage until you add a lifecycle rule to abort incomplete uploads.

## `boto3` is blocking

All `boto3` calls are synchronous. Called directly inside a coroutine they freeze the event loop exactly like `time.sleep` (see the blocking-calls lesson in Concurrency). In `asyncio` code wrap them: `await asyncio.to_thread(s3.put_object, ...)`. The client is thread-safe, so one shared client is fine. For heavy async use there is the separate `aioboto3` package, but `to_thread` is usually enough.

## One code path for AWS, MinIO and tests

The portable pattern is to put the only environment-specific value, the endpoint, in configuration and keep the calling code identical:

```python
import os
import boto3
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")


def make_client():
    """Same code path for AWS, MinIO and tests: only env vars change."""
    return boto3.client("s3", endpoint_url=os.environ.get("S3_ENDPOINT_URL") or None)


def save_report(s3, bucket, name, text):
    key = f"reports/{name}.txt"
    s3.put_object(Bucket=bucket, Key=key, Body=text.encode(), ServerSideEncryption="AES256")
    return key


with mock_aws():
    s3 = make_client()
    s3.create_bucket(Bucket="demo")
    key = save_report(s3, "demo", "q1", "ok")
    obj = s3.get_object(Bucket="demo", Key=key)
    print(key, obj["Body"].read(), obj["ServerSideEncryption"])
```
```text
reports/q1.txt b'ok' AES256
```

`endpoint_url=None` means real AWS; set `S3_ENDPOINT_URL` to point at MinIO or any S3-compatible service. `ServerSideEncryption="AES256"` asks S3 to encrypt the object at rest (S3 now encrypts new objects by default, but being explicit documents intent and matters for `aws:kms` with your own key).

<details>
<summary>MinIO: the same client against a self-hosted S3</summary>

[MinIO](https://min.io) is an S3-compatible object store you can run locally or in your cluster. It is the usual stand-in for S3 in development and a real option in production. `boto3` talks to it unchanged; three settings differ:

```python
import os
import boto3
from botocore.config import Config

s3 = boto3.client(
    "s3",
    endpoint_url="http://localhost:9000",
    aws_access_key_id=os.environ["MINIO_ROOT_USER"],
    aws_secret_access_key=os.environ["MINIO_ROOT_PASSWORD"],
    region_name="us-east-1",
    config=Config(s3={"addressing_style": "path"}, signature_version="s3v4"),
)
print(s3.meta.endpoint_url)
print(s3.generate_presigned_url("get_object", Params={"Bucket": "demo", "Key": "a.txt"}).split("?")[0])
```
```text
http://localhost:9000
http://localhost:9000/demo/a.txt
```

- `endpoint_url`: where MinIO listens (API on port `9000`, console on `9001`).
- `addressing_style="path"`: AWS uses virtual-host URLs (`demo.s3.amazonaws.com/key`), but a local hostname such as `localhost` cannot have a bucket subdomain, so MinIO needs `host/bucket/key`. Note the printed presigned URL: bucket in the path.
- Credentials: the MinIO root user/password (`MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD`), or better, a service account scoped to one bucket. Read them from environment variables like any secret.

Start one for development:

```bash
docker run -p 9000:9000 -p 9001:9001 \
  -e MINIO_ROOT_USER -e MINIO_ROOT_PASSWORD \
  minio/minio server /data --console-address ":9001"
```

Presigned URLs are signed for the **endpoint host you configured**. If your app talks to `http://minio:9000` inside Docker but the browser must reach `http://localhost:9000`, a URL signed for `minio` will fail with `SignatureDoesNotMatch` in the browser. Sign with a client whose `endpoint_url` is the public address.
</details>

## Testing without a network

The first-lesson examples all use `moto`'s `mock_aws()`: it intercepts `boto3` calls and serves an in-memory S3, so a test exercises your real code (keys, encryption flag, error handling) with no AWS account, no Docker and no cleanup. Use MinIO instead for an integration test of presigned URLs or very large objects, which an in-process fake cannot fully reproduce.

```knowledge-check
{
  "questions": [
    {
      "id": "s3-q5",
      "type": "mcq",
      "prompt": "Why must you not treat the ETag of a multipart-uploaded object as its MD5?",
      "options": [
        {
          "id": "a",
          "text": "ETags are random"
        },
        {
          "id": "b",
          "text": "Multipart ETags are a hash of part hashes with a '-<parts>' suffix, not the MD5 of the whole body"
        },
        {
          "id": "c",
          "text": "S3 does not return ETags for large objects"
        },
        {
          "id": "d",
          "text": "The ETag is the file name"
        }
      ],
      "correct": "b",
      "explanation": "For multipart objects the ETag is derived from the parts. Use an explicit checksum algorithm when you need integrity."
    },
    {
      "id": "s3-q6",
      "type": "mcq",
      "prompt": "You call `s3.put_object(...)` (boto3) directly inside an `async def` FastAPI handler. What is the problem?",
      "options": [
        {
          "id": "a",
          "text": "Nothing, boto3 is async"
        },
        {
          "id": "b",
          "text": "It is a blocking call: it stalls the event loop for every request; use asyncio.to_thread or an async client"
        },
        {
          "id": "c",
          "text": "boto3 cannot be used with threads"
        },
        {
          "id": "d",
          "text": "It raises RuntimeError"
        }
      ],
      "correct": "b",
      "explanation": "boto3 does synchronous network I/O. Offload with asyncio.to_thread (the client is thread-safe) or use aioboto3."
    },
    {
      "id": "s3-q7",
      "type": "mcq",
      "prompt": "Why does MinIO usually need `addressing_style='path'` when reached at `localhost:9000`?",
      "options": [
        {
          "id": "a",
          "text": "MinIO has no buckets"
        },
        {
          "id": "b",
          "text": "Virtual-host style needs a bucket subdomain (bucket.localhost), which a plain local hostname does not provide"
        },
        {
          "id": "c",
          "text": "It is faster"
        },
        {
          "id": "d",
          "text": "AWS requires it"
        }
      ],
      "correct": "b",
      "explanation": "Virtual-host addressing puts the bucket in the hostname. With path style the bucket is the first path segment."
    },
    {
      "id": "s3-q8",
      "type": "mcq",
      "prompt": "The app signs a presigned URL using `endpoint_url='http://minio:9000'` (Docker-internal) and the browser gets `SignatureDoesNotMatch`. Why?",
      "options": [
        {
          "id": "a",
          "text": "The URL expired instantly"
        },
        {
          "id": "b",
          "text": "The signature covers the host; the browser reaches a different host, so it must be signed for the public endpoint"
        },
        {
          "id": "c",
          "text": "MinIO does not support presigned URLs"
        },
        {
          "id": "d",
          "text": "Path style is disabled"
        }
      ],
      "correct": "b",
      "explanation": "SigV4 includes the Host header. A URL signed for one hostname is invalid when requested through another."
    }
  ]
}
```
$md$, 20, $json$[{"id":"s3-q5","type":"mcq","correct":"b"},{"id":"s3-q6","type":"mcq","correct":"b"},{"id":"s3-q7","type":"mcq","correct":"b"},{"id":"s3-q8","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO course_modules (id, course_id, section_id, title, type, position, content_body, estimated_minutes, knowledge_check)
VALUES ('6a4ce952-5f1b-5bf7-b89f-8b692f5f7b58', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '2f34dbb2-5f0f-5efb-8484-f28b71d19b9d', 'S3 Batch Uploads & Input Sanitization', 'notes', 2, $md$One presigned URL uploads exactly one object. S3 has no "upload 20 files in one request", so a batch is a **plan** request followed by many independent uploads and one **confirm** request. The client is untrusted throughout, so every name, type and size it sends must be validated or replaced on the server.

## The batch flow

1. `POST /uploads/plan` with `[{name, size, content_type}, ...]`. The API checks the count, sizes and types, authorizes once, and returns one signed POST per file.
2. The browser uploads each file straight to S3, a few at a time (3 to 5 in parallel), with per-file progress and per-file retry.
3. `POST /uploads/confirm` with the keys. The API checks each object really exists and is what it claims, then records it in the database.

Step 1 on the server:

```python
import os
import uuid
import boto3
from botocore.config import Config
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

MAX_FILES = 20
MAX_BYTES = 10 * 1024 * 1024
ALLOWED = {"application/pdf": ".pdf"}


def plan_uploads(s3, bucket, user_id, files):
    """files: [{"name", "size", "content_type"}]. One request in, one signed POST per file out."""
    if not 1 <= len(files) <= MAX_FILES:
        raise ValueError(f"send 1-{MAX_FILES} files")
    plans = []
    for f in files:
        if f["content_type"] not in ALLOWED:
            raise ValueError(f"{f['name']}: type not allowed")
        if not 1 <= f["size"] <= MAX_BYTES:
            raise ValueError(f"{f['name']}: size out of range")
        key = f"uploads/{user_id}/{uuid.uuid4()}{ALLOWED[f['content_type']]}"   # server-generated
        post = s3.generate_presigned_post(
            bucket, key,
            Fields={"Content-Type": f["content_type"]},
            Conditions=[{"Content-Type": f["content_type"]}, ["content-length-range", 1, MAX_BYTES]],
            ExpiresIn=300,
        )
        plans.append({"name": f["name"], "key": key, **post})
    return plans


with mock_aws():
    s3 = boto3.client("s3", config=Config(signature_version="s3v4"))
    files = [{"name": f"doc{i}.pdf", "size": 1000 * (i + 1), "content_type": "application/pdf"} for i in range(12)]
    plans = plan_uploads(s3, "demo", "u42", files)
    print(len(plans), plans[0]["key"].startswith("uploads/u42/"), plans[0]["key"].endswith(".pdf"))
    print(len({p["key"] for p in plans}), sorted(plans[0]["fields"])[:3])
    for bad in ([], files * 2, [{"name": "x.exe", "size": 5, "content_type": "application/x-msdownload"}]):
        try:
            plan_uploads(s3, "demo", "u42", bad)
        except ValueError as e:
            print("rejected:", e)
```
```text
12 True True
12 ['Content-Type', 'key', 'policy']
rejected: send 1-20 files
rejected: send 1-20 files
rejected: x.exe: type not allowed
```

- Validation runs **before** anything is signed, and the whole batch is rejected on a bad request (an empty list, 24 files, or a disallowed type). Rule 3 of the project: validate at the boundary, before calling the external service.
- Keys are generated on the server: `uploads/<user>/<uuid>.pdf`. They are unique, unguessable, and contain no client text, so two users uploading `cv.pdf` can never overwrite each other and nobody can write outside their own prefix.
- The signed policy pins `Content-Type` and `content-length-range`. S3 itself refuses a file of another type or over 10 MiB, even if the client lies in step 1 or modifies the form.
- Signing 20 URLs is local CPU work (microseconds), so one plan request is cheap.

## Sanitize every client-controlled string

The original filename is useful for display and download, never for the key or a filesystem path. Keep it as metadata in your database, after cleaning it:

```python
import re
import unicodedata
from pathlib import PurePosixPath, PureWindowsPath

MAX_NAME = 100


def safe_filename(raw: str) -> str:
    """Display name only. It is never used as the S3 key."""
    name = PureWindowsPath(PurePosixPath(raw).name).name      # drop any directory part, / or \
    name = unicodedata.normalize("NFKC", name)
    name = re.sub(r"[^\w.\- ]", "_", name)                    # keep letters, digits, _ . - space
    name = re.sub(r"\s+", " ", name).strip(" .")              # no leading/trailing dots or spaces
    stem, dot, ext = name.rpartition(".")
    if not dot:
        stem, ext = name, ""
    return (stem[: MAX_NAME] or "file") + (f".{ext.lower()}" if ext else "")


for raw in ["../../etc/passwd", r"C:\Users\a\cv.PDF", "report\u202Efdp.exe", "  .hidden. ", "a/b/inv oice (1).pdf", ""]:
    print(repr(raw), "->", repr(safe_filename(raw)))
```
```text
'../../etc/passwd' -> 'passwd'
'C:\\Users\\a\\cv.PDF' -> 'cv.pdf'
'report\u202efdp.exe' -> 'report_fdp.exe'
'  .hidden. ' -> 'hidden'
'a/b/inv oice (1).pdf' -> 'inv oice _1_.pdf'
'' -> 'file'
```

What each step defeats:

- **Path traversal** (`../../etc/passwd`, `C:\Users\a\cv.PDF`): keep only the last path component, treating both `/` and `\` as separators.
- **Unicode tricks**: `\u202e` is the right-to-left override. It makes `report` + `fdp.exe` *display* as `reportexe.pdf`. `NFKC` normalization plus an allow-list (`\w`, dot, dash, space) replaces it and any control character.
- **Hidden files and odd edges**: strip leading and trailing dots and spaces; fall back to `file` for empty names; cap the length.
- **Do not trust the extension either.** The extension is only a hint. It tells nothing about the bytes.

An allow-list (keep what is known safe) is always safer than a block-list (remove known-bad characters), because you cannot enumerate every bad character.

## Confirm: never trust "I uploaded it"

A client can skip step 2, upload something else, or send a different `Content-Type`. The confirm step checks the stored object itself:

```python
import os
import boto3
from botocore.exceptions import ClientError
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")


def confirm(s3, bucket, keys):
    """Verify each uploaded object. Independent results: one bad file never blocks the others."""
    results = {}
    for key in keys:
        try:
            head = s3.head_object(Bucket=bucket, Key=key)
            first = s3.get_object(Bucket=bucket, Key=key, Range="bytes=0-4")["Body"].read()
        except ClientError as e:
            results[key] = "missing" if e.response["Error"]["Code"] in ("404", "NoSuchKey") else "error"
            continue
        if head["ContentType"] != "application/pdf" or first != b"%PDF-":
            results[key] = "not a pdf"
        else:
            results[key] = "ok"
    return results


with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    s3.put_object(Bucket="demo", Key="good", Body=b"%PDF-1.7 ...", ContentType="application/pdf")
    s3.put_object(Bucket="demo", Key="liar", Body=b"MZ\x90\x00 exe", ContentType="application/pdf")
    print(confirm(s3, "demo", ["good", "liar", "never-uploaded"]))

    url = s3.generate_presigned_url(
        "get_object",
        Params={"Bucket": "demo", "Key": "good", "ResponseContentDisposition": 'attachment; filename="cv.pdf"',
                "ResponseContentType": "application/pdf"},
        ExpiresIn=60,
    )
    print("response-content-disposition" in url, "response-content-type" in url)
```
```text
{'good': 'ok', 'liar': 'not a pdf', 'never-uploaded': 'missing'}
True True
```

- `head_object` gives the real size and content type. A ranged `get_object` reads only the first five bytes, enough to check the PDF magic number `%PDF-` without downloading the file. The `liar` object claimed `application/pdf` but starts with `MZ`, the header of a Windows executable.
- Results are **per key**. One bad or missing file does not fail the batch: save the `ok` ones, return the rest so the user can retry them. S3 has no cross-object transaction, so all-or-nothing is not on offer for the uploads themselves. The database write that records the confirmed files, however, is one transaction.
- Magic bytes catch honest mistakes and lazy attacks, not a crafted file. For untrusted documents that other people will open, scan with an antivirus service (for example ClamAV in a worker triggered by an S3 event notification) and mark the file `pending` until it passes.

## Serving files back safely

Uploaded files are untrusted content. The last two lines of the output show the defence: presign the download with `ResponseContentDisposition='attachment; filename="cv.pdf"'` and a fixed `ResponseContentType`. The browser then downloads the file instead of rendering it, so an uploaded HTML or SVG cannot run script on your domain. Put user content in its own bucket with no public access, and serve it through presigned URLs only; if you must use a CDN domain, use a different registrable domain from your app.

## Checklist

- Count, size and type limits enforced in the plan step and again by the signed policy.
- Keys generated server-side; the original name stored as sanitized metadata.
- Short `ExpiresIn`, authorization before signing.
- Confirm step verifies existence, size, type and magic bytes per file.
- Lifecycle rule to expire unconfirmed objects under the upload prefix.
- Downloads: `attachment` disposition, private bucket, presigned URLs.

```knowledge-check
{
  "questions": [
    {
      "id": "s3-q9",
      "type": "mcq",
      "prompt": "A user must upload 20 PDFs. Which design matches how S3 works?",
      "options": [
        {
          "id": "a",
          "text": "One presigned URL that accepts 20 files"
        },
        {
          "id": "b",
          "text": "One plan request returning 20 signed POSTs, independent uploads, then one confirm request"
        },
        {
          "id": "c",
          "text": "Upload a zip through the API and unzip it on the server only"
        },
        {
          "id": "d",
          "text": "Make the bucket public so any number of files can be sent"
        }
      ],
      "correct": "b",
      "explanation": "A presigned URL or POST authorises a single object. The batch is a plan request, independent uploads, and a confirm request."
    },
    {
      "id": "s3-q10",
      "type": "mcq",
      "prompt": "Why generate the S3 key on the server instead of using the uploaded filename?",
      "options": [
        {
          "id": "a",
          "text": "Shorter keys are cheaper"
        },
        {
          "id": "b",
          "text": "A client-supplied name can collide with or overwrite other users' files and may contain traversal or control characters"
        },
        {
          "id": "c",
          "text": "S3 rejects non-ASCII keys"
        },
        {
          "id": "d",
          "text": "Filenames are always unique"
        }
      ],
      "correct": "b",
      "explanation": "A server-generated key (user prefix plus uuid) is unique and contains no client text. The original name is kept as sanitized metadata."
    },
    {
      "id": "s3-q11",
      "type": "mcq",
      "prompt": "What does `safe_filename('../../etc/passwd')` return in the lesson's implementation?",
      "options": [
        {
          "id": "a",
          "text": "'../../etc/passwd'"
        },
        {
          "id": "b",
          "text": "'passwd'"
        },
        {
          "id": "c",
          "text": "'etc_passwd'"
        },
        {
          "id": "d",
          "text": "'file'"
        }
      ],
      "correct": "b",
      "explanation": "Only the last path component is kept, then it is cleaned and lower-cased on the extension. Directory parts are dropped."
    },
    {
      "id": "s3-q12",
      "type": "mcq",
      "prompt": "An uploaded object has `ContentType: application/pdf` but its first bytes are `MZ`. What should the confirm step do?",
      "options": [
        {
          "id": "a",
          "text": "Accept it, the content type says PDF"
        },
        {
          "id": "b",
          "text": "Reject it: the stored bytes do not match the claim; check magic bytes, not just headers"
        },
        {
          "id": "c",
          "text": "Rename the extension to .exe"
        },
        {
          "id": "d",
          "text": "Retry the upload automatically"
        }
      ],
      "correct": "b",
      "explanation": "Content-Type is chosen by the uploader. Reading the first bytes (%PDF-) verifies the file without downloading all of it."
    },
    {
      "id": "s3-q13",
      "type": "mcq",
      "prompt": "Why serve user uploads with `ResponseContentDisposition: attachment`?",
      "options": [
        {
          "id": "a",
          "text": "It compresses the file"
        },
        {
          "id": "b",
          "text": "The browser downloads instead of rendering, so uploaded HTML or SVG cannot run script on your origin"
        },
        {
          "id": "c",
          "text": "It makes the URL permanent"
        },
        {
          "id": "d",
          "text": "It skips authorization"
        }
      ],
      "correct": "b",
      "explanation": "Rendering untrusted HTML or SVG inline from your origin enables XSS. attachment forces a download."
    }
  ]
}
```
$md$, 25, $json$[{"id":"s3-q9","type":"mcq","correct":"b"},{"id":"s3-q10","type":"mcq","correct":"b"},{"id":"s3-q11","type":"mcq","correct":"b"},{"id":"s3-q12","type":"mcq","correct":"b"},{"id":"s3-q13","type":"mcq","correct":"b"}]$json$::jsonb)
ON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, type=EXCLUDED.type, content_body=EXCLUDED.content_body, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, knowledge_check=EXCLUDED.knowledge_check, updated_at=now();

INSERT INTO enrollments (id, user_id, course_id, enrolled_by)
VALUES ('cf30244b-cfe3-5e06-a244-290e1945e6e1', '00000000-0000-0000-0000-000000000014', 'a575d044-3374-561b-9cf6-d44aa7b0f855', '00000000-0000-0000-0000-000000000012')
ON CONFLICT (user_id, course_id) DO NOTHING;

UPDATE course_modules SET type = 'notes', lab_id = NULL WHERE course_id = 'a575d044-3374-561b-9cf6-d44aa7b0f855' AND id NOT IN ('02cafbdd-120a-5fe5-8160-ade3ea6d4b0b', 'f1133c07-28d5-5d55-aebe-7d44d092a06f', 'f4aabe1c-871f-576a-b409-d2c19a36d868', 'cff72f5f-5902-55d4-9054-4837cf39da4c', 'a13be90d-a670-59f6-b4a4-2d81243c2b43', '2e2f5ef2-cd25-5b63-9cfa-48dd6df53cf7', '8cdceb2d-5918-54c9-999d-8bfd80dbaa6f', '053dda60-8533-5328-894c-fe7282671bef', 'de0f27d6-5b70-55f1-a0bf-9dbcd220b8a2', '005337ef-748c-5ca7-a12a-0ae521338a72', 'a274a895-f337-5b50-bebd-0bb6998b6922', 'f2bc1121-1b22-595f-abf2-528d7c2f2f59', '1643be0a-43e1-5005-85e6-02e8e24b5337', 'd9629e09-6597-5db2-a59b-f18e7bc136e2', '625b6756-3411-5780-9654-3580edac40d1', '59de5905-92d5-5f7f-9371-28753755e3f0', 'e09ee0d5-fed8-5122-bf21-a7e8dbe6dad3', '377cc8cf-f45e-505f-a13d-9e2ba01efcf3', '0f12c51a-0720-5715-b0aa-0222af498111', '3b4b225b-88a2-5fd7-9d54-ff6d8e9e7c79', '6bee287b-e3df-58d1-b78c-e20c80ccbc29', '027353fc-0de4-52c8-a442-b0fc1832463c', 'bc8e48a1-61ea-539f-9b40-c9f844ab6038', 'c7803662-3753-5c1c-80c3-f9d66f860c47', '5fa2cd55-15cf-592a-a300-aaa03758e4eb', 'a915b846-e56e-50e8-b9e9-11462996d503', 'b29dfba0-d998-5454-948f-cdfaa34cc93d', 'd1e7628a-a1a8-5795-90d4-c14ce1972a6b', '1a495e16-8882-5bac-a2b8-1b84c6075368', '4967c051-0c4e-5e52-b3e3-7192d2a24a03', 'ed523ce6-bc16-5a2b-96c7-f9cb8690a0df', 'b56f5cd0-7e03-5c2b-b41f-83b550d4aeae', 'c32a7095-b38a-5f19-96fc-5fd87988b412', '87a4c4d0-9798-584d-a931-c0159146e404', '5aa6fe70-68dc-5dd4-a70f-55268966ca22', 'c451aae8-f08e-5361-9eef-342f2ef5ed2b', 'cde878ce-2df0-5eae-9306-5373b1cf8837', 'c328f3b4-b903-5d25-8220-ba18de4584a2', 'dfefbab7-94a2-5e64-baf4-fbcc1a57d5f4', '9bf76712-b21a-5949-8ea6-212611446507', '0938b850-0662-5f5c-8023-51295e46d69a', '6733d008-be77-5a1a-82a0-4637f0918fe9', 'b02cb7da-aa42-57a2-8f82-3374e8ddef6a', '8b7f105c-26f2-523b-86eb-084c333b1f76', '0d7b5537-0852-5349-9442-c4bc4acf79c8', '31ac7149-66ed-5b58-96ab-d0e37c4874cb', '00cb0ae3-f022-5533-932f-79f6ff7b7837', '343487da-2e28-5527-a8a6-4f53acaa0236', 'bf8f5167-65ca-5076-b0a1-cbfce57e5f08', '4425e137-cdf5-5ba6-a9de-9d6014c94ee3', 'c476ada9-6bbf-5281-a7d7-2a2018359a4e', '32fbf1cb-8072-57cc-8595-02a15ba169c5', '56f7c50a-a2a1-5de1-84c4-8b7a4a1b49cf', 'a54cca68-d371-5514-824d-52f649cb4c97', '944185df-acc8-5c5c-9143-d5aaa023d166', '9ca8601e-3dd5-5468-a643-88bdc1e7a3af', '6a496224-0762-5fc9-9479-7ba522e96442', '0518f441-7052-525d-b58a-33edabd41fbf', 'af5ce63e-3c3a-5f41-af28-d8d5952d9c0f', 'f75685cf-ea22-5da3-96ea-78efee05b98e', '79723416-8c0d-54d9-ac46-a56ab7accfc4', '21acad42-005b-5552-8ffa-110ec776bdf7', '48f32fc5-b2ed-59f6-89a2-3ce40db61897', '1488a14d-359f-5da5-acd9-e3f9dc41e0e4', '9d1d56cf-d50f-553e-b700-ba9df3bb2658', 'e19573e1-5baf-5b54-b4dd-1b4dbc6c72b6', '68278478-0018-59f8-85bc-d81d5d7478a1', '057c09cb-7260-58b9-802e-4ea6c35c72cd', '2b40d943-484f-5ccb-aad9-1343d7a35fa1', '19fcbb96-7247-5931-ba34-e8323decf1a9', '0cf7e9b3-11c9-5dc2-8824-655a38ed5420', 'ce39a83b-ee0e-5789-b144-43eac9c9601b', '09f3cdff-5f4f-5301-abe9-8a106c73a4f0', 'a567104f-0265-54ed-a5a8-8d0a3fb41665', 'e5612890-3fb2-5084-9b75-ce8946a78270', '4b06d65f-e368-5740-96f7-9b7dccf8beee', 'bcb355f8-0618-5e62-99ac-561a603bbf7c', '3fc664eb-66e4-5bac-98a7-a1a6631c5046', '6a4ce952-5f1b-5bf7-b89f-8b692f5f7b58') AND lab_id IS NOT NULL;
DELETE FROM lab_definitions WHERE module_id IN (SELECT id FROM course_modules WHERE course_id = 'a575d044-3374-561b-9cf6-d44aa7b0f855' AND id NOT IN ('02cafbdd-120a-5fe5-8160-ade3ea6d4b0b', 'f1133c07-28d5-5d55-aebe-7d44d092a06f', 'f4aabe1c-871f-576a-b409-d2c19a36d868', 'cff72f5f-5902-55d4-9054-4837cf39da4c', 'a13be90d-a670-59f6-b4a4-2d81243c2b43', '2e2f5ef2-cd25-5b63-9cfa-48dd6df53cf7', '8cdceb2d-5918-54c9-999d-8bfd80dbaa6f', '053dda60-8533-5328-894c-fe7282671bef', 'de0f27d6-5b70-55f1-a0bf-9dbcd220b8a2', '005337ef-748c-5ca7-a12a-0ae521338a72', 'a274a895-f337-5b50-bebd-0bb6998b6922', 'f2bc1121-1b22-595f-abf2-528d7c2f2f59', '1643be0a-43e1-5005-85e6-02e8e24b5337', 'd9629e09-6597-5db2-a59b-f18e7bc136e2', '625b6756-3411-5780-9654-3580edac40d1', '59de5905-92d5-5f7f-9371-28753755e3f0', 'e09ee0d5-fed8-5122-bf21-a7e8dbe6dad3', '377cc8cf-f45e-505f-a13d-9e2ba01efcf3', '0f12c51a-0720-5715-b0aa-0222af498111', '3b4b225b-88a2-5fd7-9d54-ff6d8e9e7c79', '6bee287b-e3df-58d1-b78c-e20c80ccbc29', '027353fc-0de4-52c8-a442-b0fc1832463c', 'bc8e48a1-61ea-539f-9b40-c9f844ab6038', 'c7803662-3753-5c1c-80c3-f9d66f860c47', '5fa2cd55-15cf-592a-a300-aaa03758e4eb', 'a915b846-e56e-50e8-b9e9-11462996d503', 'b29dfba0-d998-5454-948f-cdfaa34cc93d', 'd1e7628a-a1a8-5795-90d4-c14ce1972a6b', '1a495e16-8882-5bac-a2b8-1b84c6075368', '4967c051-0c4e-5e52-b3e3-7192d2a24a03', 'ed523ce6-bc16-5a2b-96c7-f9cb8690a0df', 'b56f5cd0-7e03-5c2b-b41f-83b550d4aeae', 'c32a7095-b38a-5f19-96fc-5fd87988b412', '87a4c4d0-9798-584d-a931-c0159146e404', '5aa6fe70-68dc-5dd4-a70f-55268966ca22', 'c451aae8-f08e-5361-9eef-342f2ef5ed2b', 'cde878ce-2df0-5eae-9306-5373b1cf8837', 'c328f3b4-b903-5d25-8220-ba18de4584a2', 'dfefbab7-94a2-5e64-baf4-fbcc1a57d5f4', '9bf76712-b21a-5949-8ea6-212611446507', '0938b850-0662-5f5c-8023-51295e46d69a', '6733d008-be77-5a1a-82a0-4637f0918fe9', 'b02cb7da-aa42-57a2-8f82-3374e8ddef6a', '8b7f105c-26f2-523b-86eb-084c333b1f76', '0d7b5537-0852-5349-9442-c4bc4acf79c8', '31ac7149-66ed-5b58-96ab-d0e37c4874cb', '00cb0ae3-f022-5533-932f-79f6ff7b7837', '343487da-2e28-5527-a8a6-4f53acaa0236', 'bf8f5167-65ca-5076-b0a1-cbfce57e5f08', '4425e137-cdf5-5ba6-a9de-9d6014c94ee3', 'c476ada9-6bbf-5281-a7d7-2a2018359a4e', '32fbf1cb-8072-57cc-8595-02a15ba169c5', '56f7c50a-a2a1-5de1-84c4-8b7a4a1b49cf', 'a54cca68-d371-5514-824d-52f649cb4c97', '944185df-acc8-5c5c-9143-d5aaa023d166', '9ca8601e-3dd5-5468-a643-88bdc1e7a3af', '6a496224-0762-5fc9-9479-7ba522e96442', '0518f441-7052-525d-b58a-33edabd41fbf', 'af5ce63e-3c3a-5f41-af28-d8d5952d9c0f', 'f75685cf-ea22-5da3-96ea-78efee05b98e', '79723416-8c0d-54d9-ac46-a56ab7accfc4', '21acad42-005b-5552-8ffa-110ec776bdf7', '48f32fc5-b2ed-59f6-89a2-3ce40db61897', '1488a14d-359f-5da5-acd9-e3f9dc41e0e4', '9d1d56cf-d50f-553e-b700-ba9df3bb2658', 'e19573e1-5baf-5b54-b4dd-1b4dbc6c72b6', '68278478-0018-59f8-85bc-d81d5d7478a1', '057c09cb-7260-58b9-802e-4ea6c35c72cd', '2b40d943-484f-5ccb-aad9-1343d7a35fa1', '19fcbb96-7247-5931-ba34-e8323decf1a9', '0cf7e9b3-11c9-5dc2-8824-655a38ed5420', 'ce39a83b-ee0e-5789-b144-43eac9c9601b', '09f3cdff-5f4f-5301-abe9-8a106c73a4f0', 'a567104f-0265-54ed-a5a8-8d0a3fb41665', 'e5612890-3fb2-5084-9b75-ce8946a78270', '4b06d65f-e368-5740-96f7-9b7dccf8beee', 'bcb355f8-0618-5e62-99ac-561a603bbf7c', '3fc664eb-66e4-5bac-98a7-a1a6631c5046', '6a4ce952-5f1b-5bf7-b89f-8b692f5f7b58')) AND NOT EXISTS (SELECT 1 FROM lab_sessions s WHERE s.lab_id = lab_definitions.id);
DELETE FROM course_modules WHERE course_id = 'a575d044-3374-561b-9cf6-d44aa7b0f855' AND id NOT IN ('02cafbdd-120a-5fe5-8160-ade3ea6d4b0b', 'f1133c07-28d5-5d55-aebe-7d44d092a06f', 'f4aabe1c-871f-576a-b409-d2c19a36d868', 'cff72f5f-5902-55d4-9054-4837cf39da4c', 'a13be90d-a670-59f6-b4a4-2d81243c2b43', '2e2f5ef2-cd25-5b63-9cfa-48dd6df53cf7', '8cdceb2d-5918-54c9-999d-8bfd80dbaa6f', '053dda60-8533-5328-894c-fe7282671bef', 'de0f27d6-5b70-55f1-a0bf-9dbcd220b8a2', '005337ef-748c-5ca7-a12a-0ae521338a72', 'a274a895-f337-5b50-bebd-0bb6998b6922', 'f2bc1121-1b22-595f-abf2-528d7c2f2f59', '1643be0a-43e1-5005-85e6-02e8e24b5337', 'd9629e09-6597-5db2-a59b-f18e7bc136e2', '625b6756-3411-5780-9654-3580edac40d1', '59de5905-92d5-5f7f-9371-28753755e3f0', 'e09ee0d5-fed8-5122-bf21-a7e8dbe6dad3', '377cc8cf-f45e-505f-a13d-9e2ba01efcf3', '0f12c51a-0720-5715-b0aa-0222af498111', '3b4b225b-88a2-5fd7-9d54-ff6d8e9e7c79', '6bee287b-e3df-58d1-b78c-e20c80ccbc29', '027353fc-0de4-52c8-a442-b0fc1832463c', 'bc8e48a1-61ea-539f-9b40-c9f844ab6038', 'c7803662-3753-5c1c-80c3-f9d66f860c47', '5fa2cd55-15cf-592a-a300-aaa03758e4eb', 'a915b846-e56e-50e8-b9e9-11462996d503', 'b29dfba0-d998-5454-948f-cdfaa34cc93d', 'd1e7628a-a1a8-5795-90d4-c14ce1972a6b', '1a495e16-8882-5bac-a2b8-1b84c6075368', '4967c051-0c4e-5e52-b3e3-7192d2a24a03', 'ed523ce6-bc16-5a2b-96c7-f9cb8690a0df', 'b56f5cd0-7e03-5c2b-b41f-83b550d4aeae', 'c32a7095-b38a-5f19-96fc-5fd87988b412', '87a4c4d0-9798-584d-a931-c0159146e404', '5aa6fe70-68dc-5dd4-a70f-55268966ca22', 'c451aae8-f08e-5361-9eef-342f2ef5ed2b', 'cde878ce-2df0-5eae-9306-5373b1cf8837', 'c328f3b4-b903-5d25-8220-ba18de4584a2', 'dfefbab7-94a2-5e64-baf4-fbcc1a57d5f4', '9bf76712-b21a-5949-8ea6-212611446507', '0938b850-0662-5f5c-8023-51295e46d69a', '6733d008-be77-5a1a-82a0-4637f0918fe9', 'b02cb7da-aa42-57a2-8f82-3374e8ddef6a', '8b7f105c-26f2-523b-86eb-084c333b1f76', '0d7b5537-0852-5349-9442-c4bc4acf79c8', '31ac7149-66ed-5b58-96ab-d0e37c4874cb', '00cb0ae3-f022-5533-932f-79f6ff7b7837', '343487da-2e28-5527-a8a6-4f53acaa0236', 'bf8f5167-65ca-5076-b0a1-cbfce57e5f08', '4425e137-cdf5-5ba6-a9de-9d6014c94ee3', 'c476ada9-6bbf-5281-a7d7-2a2018359a4e', '32fbf1cb-8072-57cc-8595-02a15ba169c5', '56f7c50a-a2a1-5de1-84c4-8b7a4a1b49cf', 'a54cca68-d371-5514-824d-52f649cb4c97', '944185df-acc8-5c5c-9143-d5aaa023d166', '9ca8601e-3dd5-5468-a643-88bdc1e7a3af', '6a496224-0762-5fc9-9479-7ba522e96442', '0518f441-7052-525d-b58a-33edabd41fbf', 'af5ce63e-3c3a-5f41-af28-d8d5952d9c0f', 'f75685cf-ea22-5da3-96ea-78efee05b98e', '79723416-8c0d-54d9-ac46-a56ab7accfc4', '21acad42-005b-5552-8ffa-110ec776bdf7', '48f32fc5-b2ed-59f6-89a2-3ce40db61897', '1488a14d-359f-5da5-acd9-e3f9dc41e0e4', '9d1d56cf-d50f-553e-b700-ba9df3bb2658', 'e19573e1-5baf-5b54-b4dd-1b4dbc6c72b6', '68278478-0018-59f8-85bc-d81d5d7478a1', '057c09cb-7260-58b9-802e-4ea6c35c72cd', '2b40d943-484f-5ccb-aad9-1343d7a35fa1', '19fcbb96-7247-5931-ba34-e8323decf1a9', '0cf7e9b3-11c9-5dc2-8824-655a38ed5420', 'ce39a83b-ee0e-5789-b144-43eac9c9601b', '09f3cdff-5f4f-5301-abe9-8a106c73a4f0', 'a567104f-0265-54ed-a5a8-8d0a3fb41665', 'e5612890-3fb2-5084-9b75-ce8946a78270', '4b06d65f-e368-5740-96f7-9b7dccf8beee', 'bcb355f8-0618-5e62-99ac-561a603bbf7c', '3fc664eb-66e4-5bac-98a7-a1a6631c5046', '6a4ce952-5f1b-5bf7-b89f-8b692f5f7b58');
DELETE FROM course_sections WHERE course_id = 'a575d044-3374-561b-9cf6-d44aa7b0f855' AND id NOT IN ('ddde0231-8e2c-52dd-a516-cb2c457edee3', '6e2b8cd1-14ce-5765-bcfb-849fc644bafa', 'd5c56687-63d6-5979-9b71-094dbc193781', '7250ad7d-5dbf-51ef-a021-a3bc1a7a977d', 'b37c1248-560c-58a0-9553-a6f97e67bdc1', '012c80ac-4e8f-5205-8f62-ce79738eaa79', '9611f948-d8bd-544b-ac64-8494c8344d6b', 'b27ee0eb-7aa7-5cd9-bb97-93c1544a7ef4', '98b68cee-490d-5b44-a0f5-50f1333a1d8f', 'a1f87708-c87d-52ce-97b0-2349db4da084', '6ff93f4a-2837-5cbd-9213-c1c70cc0ba4d', 'aa8e2103-5171-536c-8e60-276955af7a4d', '28d98742-f3ee-57d2-b776-3a92dbf0cd4c', '17b37b3f-2a88-5247-be6b-9816add91da8', '2f34dbb2-5f0f-5efb-8484-f28b71d19b9d');

COMMIT;
