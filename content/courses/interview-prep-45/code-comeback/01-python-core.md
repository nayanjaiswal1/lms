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
---

# Days 1–7: Python core

Use the editor as a fast feedback loop: write from scratch, press **Run** to check the visible cases, then **Submit** to include hidden cases in your score. There is no lab environment to start.

## The rest of this week

- Day 1: word frequency, reverse words, palindrome check.
- Day 2: invert dictionaries, ordered dedupe, grouping, and flattening.
- Day 3: function arguments, defaults, lambdas, and sorting.
- Day 4: write `timer`, `retry`, and `memoize` decorators from a blank file.
- Day 5: iterator protocol, file generators, and chunking.
- Day 6: a payment exception hierarchy and `Timer` context managers.
- Day 7: repeat Days 1–6 timed; record your confidence for each task.

The four executable challenges above test the input/output parts that can be checked automatically. Days 4 and 6 are deliberately left as from-scratch design practice: their value is in building the API and explaining the trade-offs, not in passing a shallow canned test.
