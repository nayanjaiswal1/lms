---
kind: quiz
id_key: interview-prep-45/code-comeback/python-core
course: interview-prep-45
section: code-comeback
section_title: "100-Day Code Comeback"
section_position: 100
section_group: Personal practice
title: "Code Comeback — Python Core"
position: 0
estimated_minutes: 120
source:
  - "100-Day Coding Comeback Plan (user supplied)"
pass_percentage: 70
duration_minutes: 120
questions:
  - id_key: word-frequency
    type: coding
    difficulty: beginner
    points: 2
    prompt: |-
      **Day 1 — Word frequency.** Read one line from standard input and print a JSON object mapping each case-insensitive word to its count. A word consists only of letters and digits; treat punctuation, including hyphens, as a separator. Preserve the first-seen word order in the JSON output.
    languages: [python]
    starter_code:
      python: |
        import json
        import re
        import sys

        text = sys.stdin.read()

        # Print the frequency object as JSON.
    test_cases:
      - stdin: "To be, or not to be!"
        expected: '{"to": 2, "be": 2, "or": 1, "not": 1}'
        hidden: false
        weight: 1
      - stdin: "one 1 one-1"
        expected: '{"one": 2, "1": 2}'
        hidden: true
        weight: 1
      - stdin: ""
        expected: '{}'
        hidden: true
        weight: 1
    explanation: Normalize before counting so punctuation and casing do not create separate words. Python dictionaries preserve insertion order.
  - id_key: ordered-dedupe
    type: coding
    difficulty: beginner
    points: 2
    prompt: |-
      **Day 2 — Dedupe while keeping order.** Read a JSON list from standard input. Print a JSON list containing only the first occurrence of every value, in the original order. Values are strings or integers.
    languages: [python]
    starter_code:
      python: |
        import json
        import sys

        values = json.loads(sys.stdin.read())

        # Print the de-duplicated list as JSON.
    test_cases:
      - stdin: '["a", "b", "a", "c", "b"]'
        expected: '["a", "b", "c"]'
        hidden: false
        weight: 1
      - stdin: '[1, 1, 2, 3, 2, 4]'
        expected: '[1, 2, 3, 4]'
        hidden: false
        weight: 1
      - stdin: '[]'
        expected: '[]'
        hidden: true
        weight: 1
    explanation: Keep a set for membership checks and a separate list for output order.
  - id_key: employee-sort
    type: coding
    difficulty: intermediate
    points: 3
    prompt: |-
      **Day 3 — Sort employee records.** Read a JSON object with an `employees` array. Every employee is `[name, dept, salary]`. Print the employee array as JSON, sorted by department ascending and salary descending within a department. Keep input order when both keys tie.
    languages: [python]
    starter_code:
      python: |
        import json
        import sys

        employees = json.loads(sys.stdin.read())["employees"]

        # Print the sorted employees as JSON.
    test_cases:
      - stdin: '{"employees":[["Ava","eng",100],["Ben","sales",110],["Cal","eng",130]]}'
        expected: '[["Cal", "eng", 130], ["Ava", "eng", 100], ["Ben", "sales", 110]]'
        hidden: false
        weight: 1
      - stdin: '{"employees":[["A","a",1],["B","a",1]]}'
        expected: '[["A", "a", 1], ["B", "a", 1]]'
        hidden: true
        weight: 1
    explanation: "`sorted` is stable, so sorting once with `(dept, -salary)` retains input order for exact ties."
  - id_key: chunked-iterator
    type: coding
    difficulty: intermediate
    points: 3
    prompt: |-
      **Day 5 — Chunk an iterator.** Read a JSON object with `values` and a positive integer `size`. Print a JSON list of consecutive lists of at most `size` items. Do not emit an empty final chunk.
    languages: [python]
    starter_code:
      python: |
        import json
        import sys

        data = json.loads(sys.stdin.read())

        # Print the chunks as JSON.
    test_cases:
      - stdin: '{"values":[1,2,3,4,5],"size":2}'
        expected: '[[1, 2], [3, 4], [5]]'
        hidden: false
        weight: 1
      - stdin: '{"values":[],"size":3}'
        expected: '[]'
        hidden: true
        weight: 1
      - stdin: '{"values":["a","b"],"size":5}'
        expected: '[["a", "b"]]'
        hidden: true
        weight: 1
    explanation: Build chunks incrementally so the same idea works later with generators rather than only concrete lists.
  - id_key: d01-reverse-words
    type: coding
    difficulty: beginner
    points: 2
    prompt: "**Day 1 \u2014 Reverse words.** Read one line from standard input and print its words in reverse order, separated by exactly one space. Words are separated by any amount of whitespace; leading and trailing whitespace is ignored. Empty input prints an empty line."
    languages:
    - python
    starter_code:
      python: |
        import sys

        text = sys.stdin.read()

        # Print the words in reverse order, joined by single spaces.
    test_cases:
    - stdin: the quick  brown fox
      expected: fox brown quick the
      hidden: false
      weight: 1
    - stdin: single
      expected: single
      hidden: false
      weight: 1
    - stdin: ''
      expected: ''
      hidden: true
      weight: 1
    - stdin: '  padded   words here  '
      expected: here words padded
      hidden: true
      weight: 1
    explanation: '`str.split()` with no argument already collapses runs of whitespace and drops the ends, so no manual cleanup is needed.'
  - id_key: d01-palindrome
    type: coding
    difficulty: beginner
    points: 2
    prompt: "**Day 1 \u2014 Palindrome check.** Read one line from standard input. Ignoring case and every character that is not a letter or digit, print `true` if the text reads the same forwards and backwards, otherwise `false` (lowercase). An empty or punctuation-only line is a palindrome."
    languages:
    - python
    starter_code:
      python: |
        import sys

        text = sys.stdin.read()

        # Print true or false.
    test_cases:
    - stdin: 'A man, a plan, a canal: Panama'
      expected: 'true'
      hidden: false
      weight: 1
    - stdin: race a car
      expected: 'false'
      hidden: false
      weight: 1
    - stdin: ''
      expected: 'true'
      hidden: true
      weight: 1
    - stdin: No 'x' in Nixon
      expected: 'true'
      hidden: true
      weight: 1
    - stdin: 0P
      expected: 'false'
      hidden: true
      weight: 1
    explanation: Normalize first (filter and lower-case), then compare the sequence with its reverse slice.
  - id_key: d02-invert-dict
    type: coding
    difficulty: beginner
    points: 2
    prompt: "**Day 2 \u2014 Invert a dictionary.** Read a JSON object whose values are strings. Print a JSON object that maps every distinct value to the list of keys that had it. Values appear in first-seen order and each key list keeps input order (so duplicate values do not overwrite each other)."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys

        data = json.loads(sys.stdin.read())

        # Print the inverted mapping as JSON.
    test_cases:
    - stdin: '{"a":"x","b":"y","c":"x"}'
      expected: '{"x": ["a", "c"], "y": ["b"]}'
      hidden: false
      weight: 1
    - stdin: '{"one":"1"}'
      expected: '{"1": ["one"]}'
      hidden: false
      weight: 1
    - stdin: '{}'
      expected: '{}'
      hidden: true
      weight: 1
    - stdin: '{"k1":"v","k2":"v","k3":"v"}'
      expected: '{"v": ["k1", "k2", "k3"]}'
      hidden: true
      weight: 1
    explanation: 'A plain `{v: k}` comprehension silently drops colliding keys; `setdefault(value, []).append(key)` keeps them all.'
  - id_key: d02-group-first-letter
    type: coding
    difficulty: beginner
    points: 2
    prompt: "**Day 2 \u2014 Group words by first letter.** Read a JSON list of non-empty words. Print a JSON object mapping each lowercase first letter to the list of words (original spelling, input order) that start with it. Object keys must be sorted alphabetically."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys

        words = json.loads(sys.stdin.read())

        # Print the groups as JSON with sorted keys.
    test_cases:
    - stdin: '["apple","Avocado","banana","blueberry","cherry"]'
      expected: '{"a": ["apple", "Avocado"], "b": ["banana", "blueberry"], "c": ["cherry"]}'
      hidden: false
      weight: 1
    - stdin: '["zed"]'
      expected: '{"z": ["zed"]}'
      hidden: false
      weight: 1
    - stdin: '[]'
      expected: '{}'
      hidden: true
      weight: 1
    - stdin: '["Bob","bob","Alice","alice"]'
      expected: '{"a": ["Alice", "alice"], "b": ["Bob", "bob"]}'
      hidden: true
      weight: 1
    explanation: Lower-case only the grouping key, never the stored word; `sort_keys=True` makes the output deterministic.
  - id_key: d02-flatten-matrix
    type: coding
    difficulty: beginner
    points: 2
    prompt: "**Day 2 \u2014 Flatten a matrix.** Read a JSON list of lists of integers (rows may have different lengths, and may be empty). Print one flat JSON list of every value in row-major order. Aim for a single nested list comprehension."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys

        matrix = json.loads(sys.stdin.read())

        # Print the flattened list as JSON.
    test_cases:
    - stdin: '[[1,2,3],[4,5,6]]'
      expected: '[1, 2, 3, 4, 5, 6]'
      hidden: false
      weight: 1
    - stdin: '[[1],[],[2,3]]'
      expected: '[1, 2, 3]'
      hidden: false
      weight: 1
    - stdin: '[]'
      expected: '[]'
      hidden: true
      weight: 1
    - stdin: '[[],[]]'
      expected: '[]'
      hidden: true
      weight: 1
    explanation: 'In a nested comprehension the loops read in the same order as nested `for` statements: rows first, then values.'
  - id_key: d04-memoize
    type: coding
    difficulty: intermediate
    points: 3
    prompt: "**Day 4 \u2014 memoize decorator.** Write `memoize(fn)` that caches results by positional arguments so that `fn` runs at most once per distinct argument tuple. It must preserve the wrapped function's `__name__` (use `functools.wraps`). The harness feeds a JSON list of integers to a decorated `compute(n)` and prints `{\"results\": [...], \"executed\": [...], \"name\": ...}`, where `executed` lists the arguments for which the real function body actually ran, in order."
    languages:
    - python
    starter_code:
      python: |
        import functools
        import json
        import sys

        # Write memoize(fn) here.
        def memoize(fn):
            pass


        # ===== harness (do not edit) =====
        executed = []


        @memoize
        def compute(n):
            """Pretend this is slow."""
            executed.append(n)
            return n * n + 1


        args = json.loads(sys.stdin.read())
        results = [compute(n) for n in args]
        print(json.dumps({"results": results, "executed": executed, "name": compute.__name__}))
    test_cases:
    - stdin: '[3, 4, 3, 3, 4]'
      expected: '{"results": [10, 17, 10, 10, 17], "executed": [3, 4], "name": "compute"}'
      hidden: false
      weight: 1
    - stdin: '[0, 0, 0]'
      expected: '{"results": [1, 1, 1], "executed": [0], "name": "compute"}'
      hidden: false
      weight: 1
    - stdin: '[]'
      expected: '{"results": [], "executed": [], "name": "compute"}'
      hidden: true
      weight: 1
    - stdin: '[5, 1, 5, 2, 1, 2]'
      expected: '{"results": [26, 2, 26, 5, 2, 5], "executed": [5, 1, 2], "name": "compute"}'
      hidden: true
      weight: 1
    explanation: The cache lives in the closure, so each decorated function gets its own. `functools.wraps` copies `__name__` and `__doc__` so debugging and introspection still work.
  - id_key: d04-retry
    type: coding
    difficulty: intermediate
    points: 3
    prompt: "**Day 4 \u2014 retry decorator.** Write the decorator factory `retry(times)`. The wrapped function is called up to `times` attempts in total; it returns the first successful result immediately, and if every attempt raises, the last exception is re-raised. Preserve `__name__` with `functools.wraps`. The harness gives a flaky function a scripted list of outcomes (`\"fail\"` raises `ValueError`, anything else is returned) and prints `{\"result\", \"attempts\", \"name\"}` on success or `{\"error\": \"ValueError\", \"attempts\", \"name\"}` when all attempts fail."
    languages:
    - python
    starter_code:
      python: |
        import functools
        import json
        import sys

        # Write retry(times) here: a decorator factory returning a decorator.
        def retry(times):
            pass


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        outcomes = list(cfg["outcomes"])
        attempts = 0


        @retry(cfg["times"])
        def flaky():
            global attempts
            attempts += 1
            outcome = outcomes.pop(0)
            if outcome == "fail":
                raise ValueError("boom")
            return outcome


        try:
            print(json.dumps({"result": flaky(), "attempts": attempts, "name": flaky.__name__}))
        except ValueError:
            print(json.dumps({"error": "ValueError", "attempts": attempts, "name": flaky.__name__}))
    test_cases:
    - stdin: '{"times": 3, "outcomes": ["fail", "fail", "ok"]}'
      expected: '{"result": "ok", "attempts": 3, "name": "flaky"}'
      hidden: false
      weight: 1
    - stdin: '{"times": 3, "outcomes": ["fail", "fail", "fail", "ok"]}'
      expected: '{"error": "ValueError", "attempts": 3, "name": "flaky"}'
      hidden: false
      weight: 1
    - stdin: '{"times": 1, "outcomes": ["ok"]}'
      expected: '{"result": "ok", "attempts": 1, "name": "flaky"}'
      hidden: true
      weight: 1
    - stdin: '{"times": 2, "outcomes": ["first", "never"]}'
      expected: '{"result": "first", "attempts": 1, "name": "flaky"}'
      hidden: true
      weight: 1
    explanation: 'A decorator with arguments is three nested layers: factory, decorator, wrapper. Looping `times` attempts and keeping the last exception lets the final failure surface unchanged.'
  - id_key: d06-timer-context
    type: coding
    difficulty: intermediate
    points: 3
    prompt: "**Day 6 \u2014 Timer context manager, two ways.** The harness injects a fake clock (a function returning the next value of a JSON `ticks` list) so results are deterministic. Write (1) a class `Timer(clock)` with `__enter__`/`__exit__` that stores `elapsed = clock() at exit - clock() at enter`, and (2) a generator `timed(clock, sink)` decorated with `contextlib.contextmanager` that appends the elapsed time to the list `sink` even when the block raises. Neither may swallow exceptions. Each reads the clock exactly twice. Output: `{\"timer_elapsed\", \"timed_elapsed\", \"propagated\"}`, where `propagated` says whether the body's `RuntimeError` escaped for each manager."
    languages:
    - python
    starter_code:
      python: |
        import contextlib
        import json
        import sys

        # Write the Timer class here.
        class Timer:
            pass


        # Write the timed generator context manager here.
        def timed(clock, sink):
            pass


        # ===== harness (do not edit) =====
        cfg = json.loads(sys.stdin.read())
        ticks = iter(cfg["ticks"])


        def clock():
            return next(ticks)


        def run(manager):
            try:
                with manager:
                    if cfg["fail"]:
                        raise RuntimeError("boom")
            except RuntimeError:
                return True
            return False


        timer = Timer(clock)
        propagated_class = run(timer)
        sink = []
        propagated_func = run(timed(clock, sink))
        print(json.dumps({"timer_elapsed": timer.elapsed, "timed_elapsed": sink, "propagated": [propagated_class, propagated_func]}))
    test_cases:
    - stdin: '{"ticks": [0, 2.5, 10, 13.5], "fail": false}'
      expected: '{"timer_elapsed": 2.5, "timed_elapsed": [3.5], "propagated": [false, false]}'
      hidden: false
      weight: 1
    - stdin: '{"ticks": [0, 2.5, 10, 13.5], "fail": true}'
      expected: '{"timer_elapsed": 2.5, "timed_elapsed": [3.5], "propagated": [true, true]}'
      hidden: false
      weight: 1
    - stdin: '{"ticks": [1, 1, 5, 9.25], "fail": false}'
      expected: '{"timer_elapsed": 0, "timed_elapsed": [4.25], "propagated": [false, false]}'
      hidden: true
      weight: 1
    - stdin: '{"ticks": [4, 6, 6, 6.5], "fail": true}'
      expected: '{"timer_elapsed": 2, "timed_elapsed": [0.5], "propagated": [true, true]}'
      hidden: true
      weight: 1
    explanation: '`__exit__` returning a falsy value lets exceptions propagate. With `contextmanager`, the `try/finally` around `yield` is what guarantees the timing is recorded when the body fails.'
  - id_key: d06-payment-exceptions
    type: coding
    difficulty: intermediate
    points: 3
    prompt: "**Day 6 \u2014 Payment exception hierarchy.** Define `PaymentError(Exception)` and three subclasses: `InvalidAmountError` (must also be a `ValueError`), `CardDeclinedError` and `InsufficientFundsError`. Write `charge(amount, balance, card)` that checks in this order and raises with these exact messages: `amount <= 0` -> `InvalidAmountError(\"amount must be positive\")`; `card != \"valid\"` -> `CardDeclinedError(\"card <card>\")` (e.g. `card expired`); `amount > balance` -> `InsufficientFundsError(\"short by <amount - balance>\")`. Otherwise return normally. The harness reads a JSON list of attempts (`amount`, `balance`, `card`), catches only `PaymentError`, and prints one result object per attempt with the raised class name."
    languages:
    - python
    starter_code:
      python: |
        import json
        import sys

        # Define the exception classes and charge() here.
        class PaymentError(Exception):
            pass


        def charge(amount, balance, card):
            pass


        # ===== harness (do not edit) =====
        attempts = json.loads(sys.stdin.read())
        out = []
        for a in attempts:
            try:
                charge(a["amount"], a["balance"], a["card"])
                out.append({"status": "ok"})
            except PaymentError as exc:
                out.append({"status": "error", "error": type(exc).__name__, "message": str(exc), "is_value_error": isinstance(exc, ValueError)})
        print(json.dumps(out))
    test_cases:
    - stdin: '[{"amount": 50, "balance": 100, "card": "valid"}, {"amount": 150, "balance": 100, "card": "valid"}]'
      expected: '[{"status": "ok"}, {"status": "error", "error": "InsufficientFundsError", "message": "short by 50", "is_value_error": false}]'
      hidden: false
      weight: 1
    - stdin: '[{"amount": 0, "balance": 100, "card": "valid"}, {"amount": 10, "balance": 100, "card": "expired"}]'
      expected: '[{"status": "error", "error": "InvalidAmountError", "message": "amount must be positive", "is_value_error": true}, {"status": "error", "error": "CardDeclinedError", "message": "card expired", "is_value_error": false}]'
      hidden: false
      weight: 1
    - stdin: '[{"amount": -5, "balance": 0, "card": "blocked"}, {"amount": 20, "balance": 5, "card": "blocked"}, {"amount": 20, "balance": 5, "card": "valid"}]'
      expected: '[{"status": "error", "error": "InvalidAmountError", "message": "amount must be positive", "is_value_error": true}, {"status": "error", "error": "CardDeclinedError", "message": "card blocked", "is_value_error": false}, {"status": "error", "error": "InsufficientFundsError", "message": "short by 15", "is_value_error": false}]'
      hidden: true
      weight: 1
    explanation: One base class lets callers catch every payment failure with a single `except PaymentError`, while subclasses allow precise handling. Multiple inheritance (`ValueError`) lets generic validation handlers still match.
---

# Days 1–7: Python core

Use the editor as a fast feedback loop: write from scratch, press **Run** to check the visible cases, then **Submit** to include hidden cases in your score. There is no lab environment to start.

## Day by day

- Day 1 (3 exercises): word frequency, reverse words and palindrome check. Each reads one line from stdin and is checked by exact stdout match against visible and hidden cases.
- Day 2 (4 exercises): invert a dictionary (collisions kept as lists), dedupe keeping order, group words by first letter, and flatten a matrix with a nested comprehension. All print JSON and are checked by exact match.
- Day 3: sort employees by department then salary descending. Reflect on the mutable-default-argument bug: write a function that appends to a default list, show the bug, then fix it with `None`.
- Day 4 (2 exercises): write `memoize` and `retry(times)` from a blank file. A harness drives them with stdin data and checks call counts, attempt counts and that `__name__` is preserved. A `timer` decorator is not auto-checked (wall time is not deterministic): definition of done is a decorator that prints elapsed time using `time.perf_counter`, keeps `__name__`, and still works when the function raises.
- Day 5: chunk an iterator (checked). Local follow-up, not auto-checked: a `MyRange` class with `__iter__`/`__next__`, and a generator that streams a large file line by line. Done when `MyRange(1, 10, 3)` yields 1, 4, 7, can be looped over twice, and the file generator never holds more than one line in memory.
- Day 6 (2 exercises): the payment exception hierarchy (class names, messages and `ValueError` ancestry are checked) and a `Timer` context manager written both as a class and with `contextlib`, timed by an injected fake clock.
- Day 7: repeat Days 1-6 timed from blank files; record a confidence score for each task. Done when you can finish every checked exercise here without looking at your earlier solution.

Use Run to check the visible cases, then Submit to include hidden cases in your score.
