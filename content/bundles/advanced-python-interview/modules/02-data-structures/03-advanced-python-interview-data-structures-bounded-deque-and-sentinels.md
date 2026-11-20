---
kind: lesson
stable_key: advanced-python-interview/data-structures/bounded-deque-and-sentinels
course: advanced-python-interview
section: data-structures
section_title: Data Structures & Complexity
section_position: 2
section_group: Fundamentals
title: Bounded deque, Sentinels and Number Formatting
position: 3
estimated_minutes: 10
source:
  - knowledge/backend/python/python-collections-complexity.md
---

Small collection tools that come up as follow-ups once `deque` O(1) ends are known.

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
