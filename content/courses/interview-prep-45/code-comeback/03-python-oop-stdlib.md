---
kind: quiz
id_key: interview-prep-45/code-comeback/python-oop-stdlib
course: interview-prep-45
section: code-comeback
section_title: "100-Day Code Comeback"
section_position: 100
section_group: Personal practice
title: "Code Comeback — Python OOP and Stdlib"
position: 3
estimated_minutes: 180
source:
  - "100-Day Coding Comeback Plan (user supplied)"
pass_percentage: 70
duration_minutes: 180
questions:
  - id_key: d08-bank-account
    type: coding
    difficulty: intermediate
    points: 4
    prompt: "**Day 8 \u2014 BankAccount.** Write class `BankAccount` with: `__init__(owner, balance=0)` (a negative balance raises `ValueError(\"initial balance cannot be negative\")`); `owner` attribute; a read-only `balance` **property** (assigning to it must raise `AttributeError`); `deposit(amount)` and `withdraw(amount)`; a `@classmethod from_dict(data)` that builds an account from `{\"owner\": ..., \"balance\": ...}` (balance optional, default 0); and a `@staticmethod is_valid_amount(x)` that is true only for a number (int or float, not bool) greater than 0. `deposit`/`withdraw` raise `ValueError(\"amount must be positive\")` for an invalid amount; `withdraw` raises `ValueError(\"insufficient funds\")` when the amount exceeds the balance. The harness reads `{\"account\": {...}, \"commands\": [[name, arg], ...]}` and prints one `{\"ok\": value}` or `{\"error\": ...}` per command."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys

        # Write BankAccount here.
        class BankAccount:
            pass


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        try:
            acct = BankAccount.from_dict(cfg["account"])
        except ValueError as exc:
            print(json.dumps([{"error": f"ValueError: {exc}"}]))
            sys.exit()
        out = []
        for name, *arg in cfg["commands"]:
            try:
                if name == "deposit":
                    acct.deposit(arg[0])
                    out.append({"ok": acct.balance})
                elif name == "withdraw":
                    acct.withdraw(arg[0])
                    out.append({"ok": acct.balance})
                elif name == "balance":
                    out.append({"ok": acct.balance})
                elif name == "set_balance":
                    acct.balance = arg[0]
                    out.append({"ok": acct.balance})
                elif name == "valid":
                    out.append({"ok": BankAccount.is_valid_amount(arg[0])})
                elif name == "owner":
                    out.append({"ok": acct.owner})
            except ValueError as exc:
                out.append({"error": f"ValueError: {exc}"})
            except AttributeError:
                out.append({"error": "AttributeError"})
        print(json.dumps(out))
    test_cases:
    - stdin: '{"account": {"owner": "Ava", "balance": 100}, "commands": [["deposit", 50], ["withdraw", 30], ["withdraw", 500], ["deposit", -5], ["set_balance", 1], ["balance"], ["valid", 5], ["valid", "5"], ["valid", 0], ["owner"]]}'
      expected: '[{"ok": 150}, {"ok": 120}, {"error": "ValueError: insufficient funds"}, {"error": "ValueError: amount must be positive"}, {"error": "AttributeError"}, {"ok": 120}, {"ok": true}, {"ok": false}, {"ok": false}, {"ok": "Ava"}]'
      hidden: false
      weight: 1
    - stdin: '{"account": {"owner": "Ben"}, "commands": [["balance"], ["deposit", 0.5], ["withdraw", 0.5], ["withdraw", 1]]}'
      expected: '[{"ok": 0}, {"ok": 0.5}, {"ok": 0.0}, {"error": "ValueError: insufficient funds"}]'
      hidden: false
      weight: 1
    - stdin: '{"account": {"owner": "Cy", "balance": -1}, "commands": [["balance"]]}'
      expected: '[{"error": "ValueError: initial balance cannot be negative"}]'
      hidden: true
      weight: 1
    - stdin: '{"account": {"owner": "Di", "balance": 10}, "commands": [["valid", true], ["deposit", true], ["withdraw", 10], ["balance"]]}'
      expected: '[{"ok": false}, {"error": "ValueError: amount must be positive"}, {"ok": 0}, {"ok": 0}]'
      hidden: true
      weight: 1
    explanation: The property exposes balance read-only so every change goes through validated methods. `from_dict` is a classmethod because it builds an instance; `is_valid_amount` needs no instance or class, so it is a staticmethod.
  - id_key: d08-classmethod-vs-staticmethod
    type: mcq
    difficulty: beginner
    points: 1
    prompt: "**Day 8 \u2014 Which decorator?** `Account.from_csv_row(\"Ava,100\")` must build and return an `Account`, and it must keep working when a subclass `SavingsAccount` calls `SavingsAccount.from_csv_row(...)`, returning a `SavingsAccount`. Which definition achieves that?"
    multiple: false
    options:
    - text: '`@classmethod` with a `cls` first parameter that calls `cls(...)`'
      correct: true
    - text: '`@staticmethod` that calls `Account(...)`'
      correct: false
    - text: A normal method with `self`, called on the class
      correct: false
    - text: '`@property` returning the new instance'
      correct: false
    explanation: A classmethod receives the class it was called on, so `cls(...)` builds the subclass. A staticmethod hard-codes `Account` and always returns the base type.
  - id_key: d09-mro-diamond
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: "**Day 9 \u2014 Predict the MRO.**\n\n```python\nclass A: pass\nclass B(A): pass\nclass C(A): pass\nclass D(B, C): pass\n```\n\nWhat does `[c.__name__ for c in D.__mro__]` give?"
    multiple: false
    options:
    - text: '`[''D'', ''B'', ''C'', ''A'', ''object'']`'
      correct: true
    - text: '`[''D'', ''B'', ''A'', ''C'', ''object'']`'
      correct: false
    - text: '`[''D'', ''C'', ''B'', ''A'', ''object'']`'
      correct: false
    - text: '`[''D'', ''A'', ''B'', ''C'', ''object'']`'
      correct: false
    explanation: C3 linearization keeps each class's own parent order and never puts a class before any of its subclasses, so A (shared parent) comes after both B and C.
  - id_key: d09-super-chain
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: "**Day 9 \u2014 Cooperative super().**\n\n```python\nclass A:\n    def who(self): return \"A\"\nclass B(A):\n    def who(self): return \"B\" + super().who()\nclass C(A):\n    def who(self): return \"C\" + super().who()\nclass D(B, C):\n    def who(self): return \"D\" + super().who()\n\nprint(D().who())\n```\n\nWhat is printed?"
    multiple: false
    options:
    - text: '`DBCA`'
      correct: true
    - text: '`DBA`'
      correct: false
    - text: '`DCBA`'
      correct: false
    - text: '`DA`'
      correct: false
    explanation: '`super()` follows the MRO of the instance''s class (D, B, C, A), not the parent of the class where it is written. B''s super() therefore reaches C, not A.'
  - id_key: d09-shape-hierarchy
    type: coding
    difficulty: intermediate
    points: 4
    prompt: "**Day 9 \u2014 Shape hierarchy.** Build `Shape` as an abstract base class (`abc.ABC`) with an abstract method `area()`, so `Shape()` raises `TypeError`. Add `Circle(r)`, `Rect(w, h)` (both `Shape`) and `Square(side)` which **subclasses `Rect`** and calls `super().__init__(side, side)`. Use `math.pi`. The harness reads a JSON list of shapes, builds them and prints the rounded areas, the rounded total, whether `Shape()` was blocked, and the MRO of `Square` (so you can see `ABC` in it)."
    languages:
    - python
    starter_code:
      python: |
        import json
        import math
        import sys
        from abc import ABC, abstractmethod

        # Write Shape, Circle, Rect and Square here.
        class Shape:
            pass


        # ===== harness (do not edit) =====
        FACTORY = {
            "circle": lambda s: Circle(s["r"]),
            "rect": lambda s: Rect(s["w"], s["h"]),
            "square": lambda s: Square(s["side"]),
        }
        shapes = [FACTORY[s["type"]](s) for s in json.loads(sys.stdin.read())]
        try:
            Shape()
            blocked = False
        except TypeError:
            blocked = True
        print(json.dumps({
            "areas": [round(s.area(), 2) for s in shapes],
            "total": round(sum(s.area() for s in shapes), 2),
            "abstract_blocked": blocked,
            "square_mro": [c.__name__ for c in Square.__mro__],
        }))
    test_cases:
    - stdin: '[{"type": "circle", "r": 1}, {"type": "rect", "w": 2, "h": 3}, {"type": "square", "side": 2}]'
      expected: '{"areas": [3.14, 6, 4], "total": 13.14, "abstract_blocked": true, "square_mro": ["Square", "Rect", "Shape", "ABC", "object"]}'
      hidden: false
      weight: 1
    - stdin: '[{"type": "square", "side": 5}]'
      expected: '{"areas": [25], "total": 25, "abstract_blocked": true, "square_mro": ["Square", "Rect", "Shape", "ABC", "object"]}'
      hidden: false
      weight: 1
    - stdin: '[]'
      expected: '{"areas": [], "total": 0, "abstract_blocked": true, "square_mro": ["Square", "Rect", "Shape", "ABC", "object"]}'
      hidden: true
      weight: 1
    - stdin: '[{"type": "circle", "r": 2.5}, {"type": "rect", "w": 0.5, "h": 4}]'
      expected: '{"areas": [19.63, 2.0], "total": 21.63, "abstract_blocked": true, "square_mro": ["Square", "Rect", "Shape", "ABC", "object"]}'
      hidden: true
      weight: 1
    explanation: An abstract method makes the base class uninstantiable and forces subclasses to implement `area`. Square reuses Rect through `super().__init__`, and `Square.__mro__` shows `Square, Rect, Shape, ABC, object`.
  - id_key: d10-vector-money
    type: coding
    difficulty: intermediate
    points: 4
    prompt: "**Day 10 \u2014 Vector and Money dunders.** Write `Vector(*components)` with `__add__` (component-wise; return `NotImplemented` for non-Vectors), `__eq__` (`NotImplemented` for non-Vectors, so `Vector(1, 2) == 5` is `False`), `__repr__` giving `Vector(1, 2)`, `__len__` and `__getitem__` (negative indexes must work, and iteration must work through `__getitem__`). Write `Money(cents)` holding an integer number of cents, with `__lt__` only (so `sorted` and `max` work) and `__repr__` such as `Money($10.50)` (two digits for cents, no thousands separator). Input is `{\"vectors\": [[...], ...], \"money\": [cents, ...]}` with at least two vectors; the harness prints the derived values as JSON."
    languages:
    - python
    starter_code:
      python: |
        import functools
        import json
        import sys

        # Write Vector and Money here.
        class Vector:
            pass


        class Money:
            pass


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        vecs = [Vector(*v) for v in cfg["vectors"]]
        total = functools.reduce(lambda a, b: a + b, vecs)
        money = [Money(c) for c in cfg["money"]]
        print(json.dumps({
            "sum": repr(total),
            "len": len(vecs[0]),
            "first": vecs[0][0],
            "last": vecs[0][-1],
            "iter": list(vecs[0]),
            "equal": vecs[0] == vecs[1],
            "eq_other": vecs[0] == 5,
            "sorted": [repr(m) for m in sorted(money)],
            "max": repr(max(money)),
        }))
    test_cases:
    - stdin: '{"vectors": [[1, 2], [3, 4]], "money": [1050, 199, 500]}'
      expected: '{"sum": "Vector(4, 6)", "len": 2, "first": 1, "last": 2, "iter": [1, 2], "equal": false, "eq_other": false, "sorted": ["Money($1.99)", "Money($5.00)", "Money($10.50)"], "max": "Money($10.50)"}'
      hidden: false
      weight: 1
    - stdin: '{"vectors": [[1, 2, 3], [1, 2, 3], [10, 20, 30]], "money": [5]}'
      expected: '{"sum": "Vector(12, 24, 36)", "len": 3, "first": 1, "last": 3, "iter": [1, 2, 3], "equal": true, "eq_other": false, "sorted": ["Money($0.05)"], "max": "Money($0.05)"}'
      hidden: false
      weight: 1
    - stdin: '{"vectors": [[0], [0]], "money": [100000, 7, 99, 100]}'
      expected: '{"sum": "Vector(0)", "len": 1, "first": 0, "last": 0, "iter": [0], "equal": true, "eq_other": false, "sorted": ["Money($0.07)", "Money($0.99)", "Money($1.00)", "Money($1000.00)"], "max": "Money($1000.00)"}'
      hidden: true
      weight: 1
    - stdin: '{"vectors": [[-1, 5], [1, -5], [2, 2]], "money": [300, 300, 301]}'
      expected: '{"sum": "Vector(2, 2)", "len": 2, "first": -1, "last": 5, "iter": [-1, 5], "equal": false, "eq_other": false, "sorted": ["Money($3.00)", "Money($3.00)", "Money($3.01)"], "max": "Money($3.01)"}'
      hidden: true
      weight: 1
    explanation: Returning `NotImplemented` lets Python try the reflected operation or fall back to identity instead of raising early. Defining only `__lt__` is enough for `sorted` and `max`; `__getitem__` gives indexing and iteration for free.
  - id_key: d10-eq-hash
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: "**Day 10 \u2014 Predict the result.**\n\n```python\nclass P:\n    def __init__(self, x): self.x = x\n    def __eq__(self, other): return self.x == other.x\n\ntry:\n    print(len({P(1), P(1)}))\nexcept TypeError:\n    print(\"unhashable\")\n```\n\nWhat is printed?"
    multiple: false
    options:
    - text: '`unhashable`'
      correct: true
    - text: '`1`'
      correct: false
    - text: '`2`'
      correct: false
    - text: It raises `AttributeError`
      correct: false
    explanation: Defining `__eq__` without `__hash__` sets `__hash__` to `None`, so instances cannot go in a set or be dict keys. Define `__hash__` consistently with `__eq__` (or use a frozen dataclass).
  - id_key: d11-order-dataclass
    type: coding
    difficulty: intermediate
    points: 4
    prompt: "**Day 11 \u2014 Order, OrderItem and Status.** Using `dataclasses`, `enum` and full type hints, write `Status(Enum)` with values `\"new\"`, `\"paid\"`, `\"shipped\"`, `\"delivered\"`, `\"cancelled\"` (members `NEW`, `PAID`, `SHIPPED`, `DELIVERED`, `CANCELLED`); `@dataclass OrderItem(sku: str, price_cents: int, qty: int = 1)` with `total()`; and `@dataclass Order(items: list[OrderItem] = [], status: Status = Status.NEW)` (use `field(default_factory=list)`) with `total()` (sum of item totals) and `apply(action)`. Valid transitions: `pay` from new -> paid, `ship` from paid -> shipped, `deliver` from shipped -> delivered, `cancel` from new or paid -> cancelled. Anything else raises `ValueError(f\"cannot {action} from {status.value}\")` and leaves the status unchanged. The harness applies a JSON list of actions and prints the log, the final status, the total and whether two default orders share an items list."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys
        from dataclasses import dataclass, field
        from enum import Enum

        # Write Status, OrderItem and Order here.


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        order = Order([OrderItem(i["sku"], i["price_cents"], i.get("qty", 1)) for i in cfg["items"]])
        log = []
        for action in cfg["actions"]:
            try:
                order.apply(action)
                log.append("ok")
            except ValueError as exc:
                log.append(str(exc))
        first, second = Order(), Order()
        first.items.append(OrderItem("x", 1))
        print(json.dumps({
            "total_cents": order.total(),
            "status": order.status.value,
            "log": log,
            "items_isolated": second.items == [],
        }))
    test_cases:
    - stdin: '{"items": [{"sku": "a", "price_cents": 250, "qty": 2}, {"sku": "b", "price_cents": 99}], "actions": ["pay", "ship", "deliver"]}'
      expected: '{"total_cents": 599, "status": "delivered", "log": ["ok", "ok", "ok"], "items_isolated": true}'
      hidden: false
      weight: 1
    - stdin: '{"items": [{"sku": "a", "price_cents": 100}], "actions": ["ship", "pay", "cancel", "pay"]}'
      expected: '{"total_cents": 100, "status": "cancelled", "log": ["cannot ship from new", "ok", "ok", "cannot pay from cancelled"], "items_isolated": true}'
      hidden: false
      weight: 1
    - stdin: '{"items": [], "actions": []}'
      expected: '{"total_cents": 0, "status": "new", "log": [], "items_isolated": true}'
      hidden: true
      weight: 1
    - stdin: '{"items": [{"sku": "z", "price_cents": 5, "qty": 10}], "actions": ["pay", "ship", "cancel", "deliver", "deliver"]}'
      expected: '{"total_cents": 50, "status": "delivered", "log": ["ok", "ok", "cannot cancel from shipped", "ok", "cannot deliver from delivered"], "items_isolated": true}'
      hidden: true
      weight: 1
    explanation: A transition table keeps the state machine data-driven and easy to test. `field(default_factory=list)` gives each Order its own list; a bare `[]` default is rejected by dataclasses for exactly this reason.
  - id_key: d11-dataclass-mutable-default
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: "**Day 11 \u2014 Spot the bug.**\n\n```python\n@dataclass\nclass Cart:\n    items: list[str] = []\n```\n\nWhat happens when this class body is executed?"
    multiple: false
    options:
    - text: 'It raises `ValueError: mutable default <class ''list''> for field items is not allowed`'
      correct: true
    - text: It works and every Cart gets its own empty list
      correct: false
    - text: It works but all Carts silently share one list
      correct: false
    - text: It raises `TypeError` only when the first Cart is created
      correct: false
    explanation: dataclasses refuse list, dict and set defaults at class-definition time. Use `field(default_factory=list)` so each instance builds its own.
  - id_key: d12-expenses-csv
    type: coding
    difficulty: advanced
    points: 5
    prompt: "**Day 12 \u2014 Expenses summary.** Write `summarize(text)` for CSV text with the header `date,category,amount,note`. Parse with `csv.DictReader` (notes may be quoted and contain commas), parse dates with `datetime.date.fromisoformat` and amounts with `decimal.Decimal`. Trim and lower-case the category. Rows with an invalid date or amount are skipped and counted. Return a dict `{\"by_category\": {category: total}, \"by_month\": {\"YYYY-MM\": total}, \"skipped\": n}` where every total is a string with exactly two decimals (`f\"{total:.2f}\"`). The harness prints it as JSON with sorted keys. In your own environment, also write that JSON to a file with `pathlib.Path.write_text`."
    languages:
    - python
    starter_code:
      python: |
        import csv
        import io
        import json
        import sys
        from datetime import date
        from decimal import Decimal, InvalidOperation

        # Write summarize(text) here.
        def summarize(text):
            pass


        # ===== harness (do not edit) =====
        print(json.dumps(summarize(sys.stdin.read()), sort_keys=True))
    test_cases:
    - stdin: |-
        date,category,amount,note
        2024-01-05,Food,12.50,lunch
        2024-01-20,food,7.25,"snacks, chips"
        2024-02-01,Rent,900,
        2024-02-30,Food,3.00,bad date
        2024-02-10,Travel,abc,bad amount
        2024-02-11,  Travel ,40.1,train
      expected: '{"by_category": {"food": "19.75", "rent": "900.00", "travel": "40.10"}, "by_month": {"2024-01": "19.75", "2024-02": "940.10"}, "skipped": 2}'
      hidden: false
      weight: 1
    - stdin: |-
        date,category,amount,note
        2023-12-31,Gifts,0.1,a
        2023-12-31,Gifts,0.2,b
      expected: '{"by_category": {"gifts": "0.30"}, "by_month": {"2023-12": "0.30"}, "skipped": 0}'
      hidden: false
      weight: 1
    - stdin: date,category,amount,note
      expected: '{"by_category": {}, "by_month": {}, "skipped": 0}'
      hidden: true
      weight: 1
    - stdin: |-
        date,category,amount,note
        not-a-date,x,1,
        2024-03-01,x,1e2,sci
      expected: '{"by_category": {"x": "100.00"}, "by_month": {"2024-03": "100.00"}, "skipped": 1}'
      hidden: true
      weight: 1
    explanation: Decimal avoids float drift (0.1 + 0.2). `fromisoformat` rejects impossible dates such as 2024-02-30, and `csv` handles quoted commas that `split(',')` would break.
  - id_key: d12-pathlib-datetime
    type: coding
    difficulty: intermediate
    points: 3
    prompt: "**Day 12 \u2014 Report files by month.** Write `monthly_reports(paths)` for a list of POSIX path strings. Keep only paths whose suffix is `.csv` (case-insensitive) and whose stem looks like `<anything>_YYYY-MM` (parse the part after the last underscore with `datetime.strptime(..., \"%Y-%m\")`); drop everything else. Return a list of `{\"file\": <file name>, \"month\": \"<Full month name> <year>\"}` (for example `March 2024`) sorted chronologically, ties by file name. Use `pathlib.PurePosixPath`, not string splitting."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys
        from datetime import datetime
        from pathlib import PurePosixPath

        # Write monthly_reports(paths) here.
        def monthly_reports(paths):
            pass


        # ===== harness (do not edit) =====
        print(json.dumps(monthly_reports(json.loads(sys.stdin.read()))))
    test_cases:
    - stdin: '["data/expenses_2024-03.csv", "backup/expenses_2023-12.CSV", "notes.txt", "data/expenses_2024-13.csv"]'
      expected: '[{"file": "expenses_2023-12.CSV", "month": "December 2023"}, {"file": "expenses_2024-03.csv", "month": "March 2024"}]'
      hidden: false
      weight: 1
    - stdin: '["a/b/report_2024-01.csv", "z_2024-01.csv", "readme"]'
      expected: '[{"file": "report_2024-01.csv", "month": "January 2024"}, {"file": "z_2024-01.csv", "month": "January 2024"}]'
      hidden: false
      weight: 1
    - stdin: '[]'
      expected: '[]'
      hidden: true
      weight: 1
    - stdin: '["x_2025-11.csv", "x_2025-02.csv", "x_2025-02.csv.bak", "noscore.csv"]'
      expected: '[{"file": "x_2025-02.csv", "month": "February 2025"}, {"file": "x_2025-11.csv", "month": "November 2025"}]'
      hidden: true
      weight: 1
    explanation: '`PurePosixPath` gives `.name`, `.stem` and `.suffix` without manual slicing. Sorting `(datetime, name)` tuples handles chronological order and tie-breaking in one call.'
  - id_key: d12-float-money
    type: mcq
    difficulty: beginner
    points: 1
    prompt: "**Day 12 \u2014 Why Decimal?** What does `0.1 + 0.2 == 0.3` evaluate to in Python, and what is the right way to total money?"
    multiple: false
    options:
    - text: '`False`; use `Decimal` (or integer cents) for money'
      correct: true
    - text: '`True`; floats are exact for two decimals'
      correct: false
    - text: '`False`; use `round(x, 1)` after every addition'
      correct: false
    - text: '`True`; but only on 64-bit machines'
      correct: false
    explanation: Binary floats cannot represent 0.1 or 0.2 exactly, so the sum is 0.30000000000000004. Money belongs in `Decimal` or integer minor units.
  - id_key: d13-collections
    type: coding
    difficulty: intermediate
    points: 4
    prompt: "**Day 13 \u2014 Counter, defaultdict, deque.** Redo your Day 1-2 style tasks with the right collection. Write `top_words(words, n)` returning the `n` most common lower-cased words as `[word, count]` pairs (ties in first-seen order, which is what `Counter.most_common` gives); `group_anagrams(words)` returning a list of groups (each group keeps input order and original spelling; groups are ordered by first appearance; two words are anagrams if their lower-cased sorted letters match) built with `defaultdict(list)`; and `last_n(items, n)` returning the last `n` items using `deque(maxlen=n)` (an empty list when `n` is 0). Input: `{\"words\": [...], \"n\": N, \"nums\": [...], \"k\": K}`."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys
        from collections import Counter, defaultdict, deque

        # Write top_words, group_anagrams and last_n here.
        def top_words(words, n):
            pass


        def group_anagrams(words):
            pass


        def last_n(items, n):
            pass


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        print(json.dumps({
            "top": top_words(cfg["words"], cfg["n"]),
            "anagrams": group_anagrams(cfg["words"]),
            "last": last_n(cfg["nums"], cfg["k"]),
        }))
    test_cases:
    - stdin: '{"words": ["Eat", "tea", "tan", "ate", "nat", "bat", "eat"], "n": 2, "nums": [1, 2, 3, 4, 5], "k": 3}'
      expected: '{"top": [["eat", 2], ["tea", 1]], "anagrams": [["Eat", "tea", "ate", "eat"], ["tan", "nat"], ["bat"]], "last": [3, 4, 5]}'
      hidden: false
      weight: 1
    - stdin: '{"words": ["a", "A", "b"], "n": 5, "nums": [9], "k": 4}'
      expected: '{"top": [["a", 2], ["b", 1]], "anagrams": [["a", "A"], ["b"]], "last": [9]}'
      hidden: false
      weight: 1
    - stdin: '{"words": [], "n": 3, "nums": [1, 2], "k": 0}'
      expected: '{"top": [], "anagrams": [], "last": []}'
      hidden: true
      weight: 1
    - stdin: '{"words": ["Listen", "Silent", "enlist", "google", "gogole"], "n": 1, "nums": [], "k": 2}'
      expected: '{"top": [["listen", 1]], "anagrams": [["Listen", "Silent", "enlist"], ["google", "gogole"]], "last": []}'
      hidden: true
      weight: 1
    explanation: 'Each stdlib type removes a manual loop: Counter counts, defaultdict removes the `if key not in d` branch, and a bounded deque drops old items automatically.'
  - id_key: d13-itertools-functools
    type: coding
    difficulty: intermediate
    points: 4
    prompt: "**Day 13 \u2014 groupby, lru_cache, partial.** `power(base, exp)` is already defined. Write `rle(s)` using `itertools.groupby` returning run-length pairs, e.g. `\"aaabcc\"` gives `[[\"a\", 3], [\"b\", 1], [\"c\", 2]]`; a **recursive** `fib(n)` (`fib(0)=0`, `fib(1)=1`, `fib(n)=fib(n-1)+fib(n-2)`) decorated with `functools.lru_cache(maxsize=None)`; and `make_power(exp)` returning `functools.partial(power, exp=exp)`. The harness clears the cache, calls `fib(n)` twice and prints `cache_info()` figures (misses, hits after the first call, hits after the second) with the other results. Input: `{\"s\": ..., \"n\": ..., \"exp\": ..., \"bases\": [...]}`."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys
        from functools import lru_cache, partial
        from itertools import groupby


        def power(base, exp):
            return base ** exp


        # Write rle, fib and make_power here.
        def rle(s):
            pass


        def fib(n):
            pass


        def make_power(exp):
            pass


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        fib.cache_clear()
        value = fib(cfg["n"])
        first = fib.cache_info()
        fib(cfg["n"])
        second = fib.cache_info()
        square_like = make_power(cfg["exp"])
        print(json.dumps({
            "rle": rle(cfg["s"]),
            "fib": value,
            "misses": first.misses,
            "hits_first": first.hits,
            "hits_second": second.hits,
            "powers": [square_like(b) for b in cfg["bases"]],
        }))
    test_cases:
    - stdin: '{"s": "aaabcc", "n": 10, "exp": 2, "bases": [1, 2, 3]}'
      expected: '{"rle": [["a", 3], ["b", 1], ["c", 2]], "fib": 55, "misses": 11, "hits_first": 8, "hits_second": 9, "powers": [1, 4, 9]}'
      hidden: false
      weight: 1
    - stdin: '{"s": "", "n": 1, "exp": 3, "bases": []}'
      expected: '{"rle": [], "fib": 1, "misses": 1, "hits_first": 0, "hits_second": 1, "powers": []}'
      hidden: false
      weight: 1
    - stdin: '{"s": "abab", "n": 30, "exp": 0, "bases": [7]}'
      expected: '{"rle": [["a", 1], ["b", 1], ["a", 1], ["b", 1]], "fib": 832040, "misses": 31, "hits_first": 28, "hits_second": 29, "powers": [1]}'
      hidden: true
      weight: 1
    - stdin: '{"s": "zzzzzzzzzz", "n": 0, "exp": 10, "bases": [2, 10]}'
      expected: '{"rle": [["z", 10]], "fib": 0, "misses": 1, "hits_first": 0, "hits_second": 1, "powers": [1024, 10000000000]}'
      hidden: true
      weight: 1
    explanation: groupby groups only consecutive equal items, which is exactly run-length encoding. The cache turns exponential recursion into n+1 misses, and the second call is a single hit. partial pre-fills `exp` without writing a lambda.
  - id_key: d13-groupby-sorted
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: "**Day 13 \u2014 Predict the output.**\n\n```python\nfrom itertools import groupby\nprint(len(list(groupby(\"aabaa\"))))\n```\n\nWhat is printed?"
    multiple: false
    options:
    - text: '`3`'
      correct: true
    - text: '`2`'
      correct: false
    - text: '`5`'
      correct: false
    - text: '`1`'
      correct: false
    explanation: groupby only merges adjacent equal keys, giving runs aa, b, aa. To group all equal items, sort by the key first (or use a defaultdict).
  - id_key: d14-todo-store
    type: coding
    difficulty: advanced
    points: 6
    prompt: "**Day 14 \u2014 CLI todo app core.** Write `TodoStore`, the storage engine of a JSON-backed todo CLI. State is `{\"next_id\": N, \"tasks\": [{\"id\", \"title\", \"done\"}, ...]}`. Provide: `@classmethod from_json(text)` (empty string means a new store with `next_id` 1 and no tasks); `add(title)` returning the new id (strip the title; blank raises `ValueError(\"title is empty\")`; ids come from `next_id` and are never reused, even after removals); `done(id)` and `remove(id)` (unknown id raises `LookupError(f\"no task {id}\")`); `lines()` returning one string per task formatted `\"<id> [x] <title>\"` or `\"<id> [ ] <title>\"`; and `to_json()` returning `json.dumps(state)` with keys in the order shown above. The harness reads `{\"storage\": <file text>, \"commands\": [[\"add\", title], [\"done\", id], [\"remove\", id], [\"list\"]]}`, prints one line (or block) per command, then prints the final JSON that would be saved to disk."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys

        # Write TodoStore here.
        class TodoStore:
            pass


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        store = TodoStore.from_json(cfg["storage"])
        for cmd, *args in cfg["commands"]:
            try:
                if cmd == "add":
                    print("added", store.add(args[0]))
                elif cmd == "done":
                    store.done(args[0])
                    print("done", args[0])
                elif cmd == "remove":
                    store.remove(args[0])
                    print("removed", args[0])
                elif cmd == "list":
                    print("\n".join(store.lines()) or "(empty)")
                else:
                    print("error: unknown command", cmd)
            except (LookupError, ValueError) as exc:
                print("error:", exc)
        print(store.to_json())
    test_cases:
    - stdin: '{"storage": "", "commands": [["add", "buy milk"], ["add", "  write code "], ["done", 1], ["list"], ["remove", 2], ["add", "ship"], ["list"]]}'
      expected: |-
        added 1
        added 2
        done 1
        1 [x] buy milk
        2 [ ] write code
        removed 2
        added 3
        1 [x] buy milk
        3 [ ] ship
        {"next_id": 4, "tasks": [{"id": 1, "title": "buy milk", "done": true}, {"id": 3, "title": "ship", "done": false}]}
      hidden: false
      weight: 1
    - stdin: '{"storage": "{\"next_id\": 3, \"tasks\": [{\"id\": 2, \"title\": \"old task\", \"done\": true}]}", "commands": [["list"], ["add", "new"], ["done", 7], ["remove", 9], ["frob"], ["add", "   "]]}'
      expected: |-
        2 [x] old task
        added 3
        error: no task 7
        error: no task 9
        error: unknown command frob
        error: title is empty
        {"next_id": 4, "tasks": [{"id": 2, "title": "old task", "done": true}, {"id": 3, "title": "new", "done": false}]}
      hidden: false
      weight: 1
    - stdin: '{"storage": "", "commands": [["list"]]}'
      expected: |-
        (empty)
        {"next_id": 1, "tasks": []}
      hidden: true
      weight: 1
    - stdin: '{"storage": "", "commands": [["add", "a"], ["remove", 1], ["add", "b"], ["list"]]}'
      expected: |-
        added 1
        removed 1
        added 2
        2 [ ] b
        {"next_id": 3, "tasks": [{"id": 2, "title": "b", "done": false}]}
      hidden: true
      weight: 1
    explanation: Persisting `next_id` (not `len(tasks) + 1`) keeps ids unique after removals. Keeping the store free of I/O and driving it from commands makes it testable; the real CLI only adds argparse and file read/write around it.
  - id_key: d14-next-id
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: "**Day 14 \u2014 Design trade-off.** A todo store has tasks with ids 1, 2, 3. Task 3 is removed, then a new task is added. Why does the store keep a separate persisted `next_id` instead of using `len(tasks) + 1`?"
    multiple: false
    options:
    - text: '`len(tasks) + 1` would reuse a removed id (or collide with an existing one after other removals), so ids could point to different tasks over time'
      correct: true
    - text: '`len(tasks)` is slower than a stored counter for large lists'
      correct: false
    - text: JSON cannot store the length of a list
      correct: false
    - text: A separate counter is required by `json.dumps`
      correct: false
    explanation: Ids are identities. After removing id 2 from [1, 2, 3], `len + 1` would produce 3 and collide with the live task 3. A monotonically increasing counter never repeats.
---

# Days 8–14: Python OOP and the standard library

Every coding task gives you a harness that reads JSON (or CSV text) from stdin and prints JSON or lines; you fill in the marked area. Run checks the visible cases, Submit adds the hidden ones. Output is compared exactly, so follow the stated formats.

## Day 8: classes, @property, classmethod/staticmethod
- BankAccount with a read-only `balance` property, validation, `from_dict` classmethod and `is_valid_amount` staticmethod. Checked by a command list covering errors and edge cases.
- Concept check: when a classmethod is the right tool.

## Day 9: inheritance, super(), MRO, ABCs
- Shape hierarchy with an abstract `area()`, Square built on Rect. Checked by areas, totals, `TypeError` on `Shape()` and the printed MRO.
- Two predict-the-output questions on the diamond MRO and cooperative `super()`.

## Day 10: dunder methods
- Vector (`__add__`, `__eq__`, `__repr__`, `__len__`, `__getitem__`) and Money (`__lt__`) checked through sums, indexing, equality, sorting and max.
- Concept check: why defining `__eq__` removes hashability.

## Day 11: dataclasses, typing, Enum
- Order and OrderItem dataclasses plus a Status enum state machine with full type hints. Checked by totals, transition logs and a default-list isolation test.
- Spot-the-bug question on mutable dataclass defaults.

## Day 12: file I/O, JSON, CSV, pathlib, datetime
- Expenses CSV summarised by category and month into JSON using `csv`, `Decimal` and `date.fromisoformat`; a pathlib and `strptime` exercise for monthly report files.
- Local follow-up, not auto-checked: read a real `expenses.csv` from disk with `pathlib.Path`, write `summary.json` next to it. Done when running the script twice gives identical output, a missing file prints a clear error and exits non-zero, and invalid rows are reported rather than crashing.

## Day 13: collections, itertools, functools
- `Counter`, `defaultdict` and `deque` in one exercise; `groupby`, `lru_cache` and `partial` in another, checked via results and cache statistics.
- Predict-the-output question on `groupby` and unsorted input.

## Day 14: mini project and Week 1 revision
- The checked part is the engine of a CLI todo app: `TodoStore` with JSON persistence, add, done, remove and list, driven by a command list.
- Definition of done for the local CLI around it (not auto-checked): `todo.py add "text"`, `done ID`, `remove ID`, `list` work with argparse sub-commands; state persists in a JSON file whose path comes from an environment variable or `--file`; a corrupt or missing file is handled with a clear message; unknown ids exit with a non-zero status; at least one test file covers add, done, remove and id reuse.
- Week 1 revision: redo the Day 1 word-frequency, Day 4 decorators and Day 8 BankAccount from blank files with a timer, then write a short note on what you still look up.
