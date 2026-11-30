---
kind: lesson
stable_key: advanced-python-interview/core-language/note-tuple-dict-key-traps
course: advanced-python-interview
section: core-language
section_title: Core Language
section_group: Fundamentals
title: 'Notes: Tuple and Dict Key Traps'
position: 4
estimated_minutes: 10
source:
  - pasted interview notes (tuple and dict key traps)
---

Three short "what does this print?" traps that interviewers like. Predict each output before you run it.

## `(1)` vs `(1,)`

The **comma** makes a tuple, not the parentheses. `(1)` is just the int `1` in grouping parentheses. The one exception is the empty tuple `()`.

```python
print(type((1)))   # <class 'int'>
print(type((1,)))  # <class 'tuple'>

t = 1, 2
print(t)           # (1, 2)

x = 5,             # a stray trailing comma silently builds a tuple
print(x)           # (5,)
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-singleton-tuple-q1",
      "type": "mcq",
      "prompt": "Which expression creates a tuple?",
      "options": [
        { "id": "a", "text": "(1)" },
        { "id": "b", "text": "1," },
        { "id": "c", "text": "int((1))" },
        { "id": "d", "text": "((1))" }
      ],
      "correct": "b",
      "explanation": "The trailing comma creates the tuple. Parentheses alone only group, so (1) and ((1)) are the int 1."
    }
  ]
}
```

## `True`, `1` and `1.0` are one dict key

A dict treats two keys as the same when they compare equal (`==`) and therefore have the same hash. `True == 1 == 1.0`, so all three hit one slot. The **first key object stays**, and the **last value wins**.

```python
d = {True: "bool", 1: "int", 1.0: "float"}
print(d)       # {True: 'float'}
print(len(d))  # 1

d[(1)] = "parens"  # (1) is the int 1: same key again
print(d)           # {True: 'parens'}

d[(1,)] = "tuple"  # a real tuple: a different key
print(d)           # {True: 'parens', (1,): 'tuple'}

print(hash(True), hash(1), hash(1.0))  # 1 1 1
print({1, True, 1.0})                  # {1}
print("1" in d)                        # False: "1" != 1
```

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-equal-keys-q1",
      "type": "mcq",
      "prompt": "What is `{1: 'a', True: 'b', 1.0: 'c'}`?",
      "options": [
        { "id": "a", "text": "{1: 'c'}" },
        { "id": "b", "text": "{1.0: 'c'}" },
        { "id": "c", "text": "{1: 'a', True: 'b', 1.0: 'c'}" },
        { "id": "d", "text": "{True: 'c'}" }
      ],
      "correct": "a",
      "explanation": "All three keys are equal, so there is one entry. It keeps the first key object (1) and takes the last value ('c')."
    }
  ]
}
```

## `+=` on a list inside a tuple

`t[0] += [3]` does two steps: it calls `t[0].__iadd__([3])`, which extends the list in place, then assigns the result back to `t[0]`. The first step succeeds and the second fails, so you get a `TypeError` **and** the list has changed.

```python
t = ([1, 2], "x")
try:
    t[0] += [3]
except TypeError as e:
    print(e)       # 'tuple' object does not support item assignment
print(t)           # ([1, 2, 3], 'x')

t[0].extend([4])   # no assignment back into the tuple, so no error
t[0][0] = 99       # assigns into the list, not the tuple
print(t)           # ([99, 2, 3, 4], 'x')
```

With deeper nesting, only the **innermost container being assigned into** matters: a list accepts item assignment, a tuple does not.

```python
t = ([(1, [2])],)

t[0][0][1].append(3)       # mutates the innermost list
print(t)                   # ([(1, [2, 3])],)

t[0][0] = (5, [6])         # target container is a list: allowed
print(t)                   # ([(5, [6])],)

try:
    t[0][0][1] += [7]      # target container is a tuple: extends, then raises
except TypeError as e:
    print(e)
print(t)                   # ([(5, [6, 7])],)
```

A tuple that holds a list is also unhashable, so it cannot be a dict key.

```knowledge-check
{
  "questions": [
    {
      "id": "core-language-tuple-iadd-q1",
      "type": "mcq",
      "prompt": "After `t = ([1],)`, what happens on `t[0] += [2]`?",
      "options": [
        { "id": "a", "text": "TypeError is raised and t stays ([1],)" },
        { "id": "b", "text": "It succeeds and t becomes ([1, 2],)" },
        { "id": "c", "text": "TypeError is raised and t is now ([1, 2],)" },
        { "id": "d", "text": "t is rebound to a new tuple ([1, 2],)" }
      ],
      "correct": "c",
      "explanation": "The list is extended in place first, then storing the result back into the tuple raises TypeError."
    }
  ]
}
```

## Key takeaways

- The comma makes the tuple: `(1)` is an int, `(1,)` is a tuple.
- `True`, `1` and `1.0` are one dict key and one set member: first key kept, last value wins.
- `t[0] += [...]` on a list inside a tuple raises **and** still mutates the list. Use `.extend()`.
