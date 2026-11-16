---
kind: quiz
id_key: interview-prep-45/code-comeback/mock-interviews
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — Mock Interviews
position: 16
estimated_minutes: 360
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 360
questions:
- id_key: d92-mutable-default
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    def add(x, bucket=[]):
        bucket.append(x)
        return bucket

    add(1)
    print(add(2))
    ```
  multiple: false
  options:
  - text: '[2]'
    correct: false
  - text: '[1]'
    correct: false
  - text: '[1, 2]'
    correct: true
  - text: TypeError
    correct: false
  explanation: The default list is created once at function definition and shared by every call that omits the argument. Use `None` and create the list inside the function.
- id_key: d92-late-binding
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    fs = [lambda: i for i in range(3)]
    print([f() for f in fs])
    ```
  multiple: false
  options:
  - text: '[0, 1, 2]'
    correct: false
  - text: '[3, 3, 3]'
    correct: false
  - text: '[2, 2, 2]'
    correct: true
  - text: '[0, 0, 0]'
    correct: false
  explanation: 'Closures capture the variable, not its value, and `i` is 2 by the time the lambdas run. Bind with a default argument (`lambda i=i: i`) to capture each value.'
- id_key: d92-aliased-grid
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    g = [[0] * 2] * 2
    g[0][0] = 1
    print(g)
    ```
  multiple: false
  options:
  - text: '[[1, 0], [1, 0]]'
    correct: true
  - text: '[[1, 0], [0, 0]]'
    correct: false
  - text: '[[0, 0], [0, 0]]'
    correct: false
  - text: '[[1, 1], [1, 1]]'
    correct: false
  explanation: '`[row] * 2` repeats a reference to the same inner list. Build a grid with a comprehension: `[[0] * 2 for _ in range(2)]`.'
- id_key: d92-augmented-assign
  type: mcq
  difficulty: beginner
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    a = [1, 2]
    b = a
    b += [3]
    print(a, a is b)
    ```
  multiple: false
  options:
  - text: '[1, 2] False'
    correct: false
  - text: '[1, 2] True'
    correct: false
  - text: '[1, 2, 3] True'
    correct: true
  - text: '[1, 2, 3] False'
    correct: false
  explanation: '`+=` on a list extends it in place, so both names see the change. `b = b + [3]` would create a new list.'
- id_key: d92-finally-order
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    log = []


    def f():
        try:
            return log.append('try') or 'ret'
        finally:
            log.append('finally')


    print(f(), log)
    ```
  multiple: false
  options:
  - text: ret ['try']
    correct: false
  - text: ret ['finally', 'try']
    correct: false
  - text: ret ['try', 'finally']
    correct: true
  - text: ret ['finally']
    correct: false
  explanation: The return expression is evaluated first, then `finally` runs before the function actually returns. The list printed afterwards already has both entries.
- id_key: d92-generator-exhausted
  type: mcq
  difficulty: beginner
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    g = (x * x for x in range(3))
    print(list(g), list(g))
    ```
  multiple: false
  options:
  - text: '[0, 1, 4] [0, 1, 4]'
    correct: false
  - text: '[] []'
    correct: false
  - text: '[0, 1, 4] []'
    correct: true
  - text: '[0, 1, 4] None'
    correct: false
  explanation: A generator is a one-shot iterator. Once consumed, a second pass yields nothing; build a list first if you need to iterate twice.
- id_key: d92-fromkeys-shared
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    d = dict.fromkeys('ab', [])
    d['a'].append(1)
    print(d)
    ```
  multiple: false
  options:
  - text: '{''a'': [1], ''b'': []}'
    correct: false
  - text: '{''a'': [1], ''b'': [1]}'
    correct: true
  - text: '{''a'': [1]}'
    correct: false
  - text: KeyError
    correct: false
  explanation: '`dict.fromkeys` uses the same value object for every key. Use a dict comprehension to create one list per key.'
- id_key: d92-slicing
  type: mcq
  difficulty: beginner
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    s = 'interview'
    print(s[::-2], s[-3:])
    ```
  multiple: false
  options:
  - text: wirti new
    correct: false
  - text: ireni iew
    correct: false
  - text: wirti iew
    correct: true
  - text: wirti ter
    correct: false
  explanation: '`[::-2]` walks the string backwards taking every second character starting from the last one, and `[-3:]` takes the last three characters.'
- id_key: d92-sort-stable
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    words = ['bb', 'a', 'cc', 'd']
    print(sorted(words, key=len, reverse=True))
    ```
  multiple: false
  options:
  - text: '[''bb'', ''cc'', ''a'', ''d'']'
    correct: true
  - text: '[''cc'', ''bb'', ''d'', ''a'']'
    correct: false
  - text: '[''bb'', ''cc'', ''d'', ''a'']'
    correct: false
  - text: '[''a'', ''d'', ''bb'', ''cc'']'
    correct: false
  explanation: '`sorted` is stable, and `reverse=True` preserves the original order of equal elements, so `bb` stays before `cc` and `a` before `d`.'
- id_key: d92-unbound-local
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 92 — Python round, predict the output.** What does this program print?

    ```python
    n = 1


    def bump():
        n += 1
        return n


    try:
        print(bump())
    except UnboundLocalError:
        print('UnboundLocalError')
    ```
  multiple: false
  options:
  - text: UnboundLocalError
    correct: true
  - text: '2'
    correct: false
  - text: '1'
    correct: false
  - text: NameError
    correct: false
  explanation: Assigning to a name inside a function makes it local for the whole function, so reading it first fails. Use `global n` (or better, pass and return values).
- id_key: d92-lru-cache
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 92 — LRU cache.** Line 1 of standard input is the capacity. The remaining lines are commands: `PUT <key> <int>` (insert or update, marks the key most recently used, then evicts the least recently used key if over capacity), `GET <key>` (print the value or `-1`, and mark the key most recently used when found) and `KEYS` (print a `json.dumps` list of keys from most to least recently used). Only `GET` and `KEYS` print a line. Implement class `LRU` with `get`, `put` and `keys` methods; both operations should be O(1).'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      lines = [l for l in sys.stdin.read().split("\n") if l.strip()]
      capacity = int(lines[0])

      # >>> YOUR CODE BELOW: write class LRU(capacity) with get, put and keys

      # <<< END OF YOUR CODE
      cache = LRU(capacity)
      for line in lines[1:]:
          p = line.split()
          if p[0] == "PUT":
              cache.put(p[1], int(p[2]))
          elif p[0] == "GET":
              print(cache.get(p[1]))
          elif p[0] == "KEYS":
              print(json.dumps(cache.keys()))
  test_cases:
  - stdin: |
      2
      PUT a 1
      PUT b 2
      GET a
      PUT c 3
      GET b
      KEYS
    expected: |-
      1
      -1
      ["c", "a"]
    hidden: false
    weight: 1
  - stdin: |
      1
      PUT x 9
      PUT y 8
      GET x
      GET y
      KEYS
    expected: |-
      -1
      8
      ["y"]
    hidden: false
    weight: 1
  - stdin: |
      3
      PUT a 1
      PUT b 2
      PUT c 3
      PUT a 10
      PUT d 4
      KEYS
      GET b
      GET a
      KEYS
    expected: |-
      ["d", "a", "c"]
      -1
      10
      ["a", "d", "c"]
    hidden: true
    weight: 1
  explanation: A hash map plus recency order gives O(1) operations. `OrderedDict.move_to_end` and `popitem(last=False)` are exactly the two moves needed. Updating an existing key must also refresh its recency.
- id_key: d92-group-anagrams
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 92 — Group anagrams.** Standard input is a JSON list of lowercase words. Write `group_anagrams(words)` returning a list of groups of words that are anagrams of each other. Inside a group sort the words alphabetically (keep duplicates). Sort the groups by size descending, then by their first word ascending. The harness prints the result with `json.dumps`.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      words = json.loads(sys.stdin.read())

      # >>> YOUR CODE BELOW: write group_anagrams(words)

      # <<< END OF YOUR CODE
      print(json.dumps(group_anagrams(words)))
  test_cases:
  - stdin: '["eat","tea","tan","ate","nat","bat"]'
    expected: '[["ate", "eat", "tea"], ["nat", "tan"], ["bat"]]'
    hidden: false
    weight: 1
  - stdin: '[]'
    expected: '[]'
    hidden: false
    weight: 1
  - stdin: '["a","b","a","ab","ba","abc"]'
    expected: '[["a", "a"], ["ab", "ba"], ["abc"], ["b"]]'
    hidden: true
    weight: 1
  explanation: The sorted letters of a word are a canonical key shared by all of its anagrams. Group by that key in one pass, then sort for deterministic output.
- id_key: d92-merge-intervals
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 92 — Merge intervals.** Standard input is a JSON list of `[start, end]` integer pairs in any order. Write `merge(intervals)` that merges every pair of intervals that overlap or touch (`[1,3]` and `[3,5]` become `[1,5]`) and returns the merged list sorted by start. The harness prints it with `json.dumps`.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      intervals = json.loads(sys.stdin.read())

      # >>> YOUR CODE BELOW: write merge(intervals)

      # <<< END OF YOUR CODE
      print(json.dumps(merge(intervals)))
  test_cases:
  - stdin: '[[1,3],[2,6],[8,10],[15,18]]'
    expected: '[[1, 6], [8, 10], [15, 18]]'
    hidden: false
    weight: 1
  - stdin: '[[1,4],[4,5]]'
    expected: '[[1, 5]]'
    hidden: false
    weight: 1
  - stdin: '[[5,6],[1,10],[2,3]]'
    expected: '[[1, 10]]'
    hidden: true
    weight: 1
  - stdin: '[]'
    expected: '[]'
    hidden: true
    weight: 1
  explanation: Sort by start, then either extend the last merged interval or start a new one. Remember to take the larger end, because an inner interval can sit fully inside the previous one.
- id_key: d93-var-loop-closure
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: |-
    **Day 93 — JavaScript round, predict the output.** What does this Node program print?

    ```javascript
    const out = [];
    for (var i = 0; i < 3; i++) setTimeout(() => out.push(i), 0);
    setTimeout(() => console.log(out.join(',')), 10);
    ```
  multiple: false
  options:
  - text: 0,1,2
    correct: false
  - text: 2,2,2
    correct: false
  - text: undefined,undefined,undefined
    correct: false
  - text: 3,3,3
    correct: true
  explanation: '`var` is function scoped, so all callbacks share one `i`, which is 3 when the timers fire. `let` creates a fresh binding per iteration and prints `0,1,2`.'
- id_key: d93-event-loop-order
  type: mcq
  difficulty: advanced
  points: 1
  prompt: |-
    **Day 93 — JavaScript round, predict the output.** What does this Node program print?

    ```javascript
    const out = [];
    setTimeout(() => out.push('timeout'), 0);
    Promise.resolve().then(() => out.push('promise'));
    queueMicrotask(() => out.push('micro'));
    process.nextTick(() => out.push('tick'));
    out.push('sync');
    setTimeout(() => console.log(out.join(',')), 10);
    ```
  multiple: false
  options:
  - text: sync,timeout,promise,micro,tick
    correct: false
  - text: sync,promise,micro,tick,timeout
    correct: false
  - text: sync,tick,promise,micro,timeout
    correct: true
  - text: timeout,sync,tick,promise,micro
    correct: false
  explanation: Synchronous code runs first, then Node drains `process.nextTick`, then promise microtasks in queue order, and only then timers. In browsers the same order holds minus `nextTick`.
- id_key: d93-this-binding
  type: mcq
  difficulty: advanced
  points: 1
  prompt: |-
    **Day 93 — JavaScript round, predict the output.** What does this Node program print?

    ```javascript
    const o = { n: 1, a() { return this.n; }, b: () => typeof this.n };
    const f = o.a;
    console.log(f(), o.b());
    ```
  multiple: false
  options:
  - text: undefined undefined
    correct: true
  - text: 1 number
    correct: false
  - text: 1 undefined
    correct: false
  - text: undefined number
    correct: false
  explanation: Detaching a method loses its receiver, so `this` is the global object and `n` is undefined. An arrow function takes `this` from where it is defined, which is the module scope here, not `o`.
- id_key: d93-hoisting
  type: mcq
  difficulty: beginner
  points: 1
  prompt: |-
    **Day 93 — JavaScript round, predict the output.** What does this Node program print?

    ```javascript
    console.log(typeof hoisted, typeof notHoisted);
    function hoisted() {}
    var notHoisted = function () {};
    ```
  multiple: false
  options:
  - text: function undefined
    correct: true
  - text: function function
    correct: false
  - text: undefined undefined
    correct: false
  - text: undefined function
    correct: false
  explanation: Function declarations are hoisted with their body. `var` is hoisted as `undefined` and only assigned when execution reaches it.
- id_key: d93-promise-all-settled
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 93 — Polyfill `Promise.allSettled`.** Write `allSettled(items)` WITHOUT using the built-in `Promise.allSettled`. It returns a promise for an array, in input order, of `{status: ''fulfilled'', value}` or `{status: ''rejected'', reason}` objects. It must never reject, must accept plain (non-promise) values, and must resolve to `[]` for an empty input. The harness builds the input from JSON tasks and prints `JSON.stringify` of the resolved array.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const tasks = JSON.parse(require('fs').readFileSync(0, 'utf8'));

      // Each task is {delay, ok, value} (a promise that settles after delay ms) or {raw} (a plain value).
      const inputs = tasks.map((t) =>
        'raw' in t
          ? t.raw
          : new Promise((resolve, reject) => setTimeout(() => (t.ok ? resolve(t.value) : reject(t.value)), t.delay)),
      );

      // >>> YOUR CODE BELOW: write allSettled(items) returning a promise

      // <<< END OF YOUR CODE
      allSettled(inputs).then((r) => console.log(JSON.stringify(r)));
  test_cases:
  - stdin: '[{"delay":20,"ok":true,"value":1},{"delay":5,"ok":false,"value":"boom"},{"raw":7}]'
    expected: '[{"status":"fulfilled","value":1},{"status":"rejected","reason":"boom"},{"status":"fulfilled","value":7}]'
    hidden: false
    weight: 1
  - stdin: '[]'
    expected: '[]'
    hidden: false
    weight: 1
  - stdin: '[{"delay":1,"ok":false,"value":"a"},{"delay":10,"ok":true,"value":"b"},{"delay":3,"ok":false,"value":"c"}]'
    expected: '[{"status":"rejected","reason":"a"},{"status":"fulfilled","value":"b"},{"status":"rejected","reason":"c"}]'
    hidden: true
    weight: 1
  explanation: Convert each rejection into a normal value so `Promise.all` never short-circuits. `Promise.resolve(item)` handles plain values and thenables, and `Promise.all` preserves input order regardless of settle order.
- id_key: d93-curry
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 93 — Write `curry`.** Implement `curry(fn)` so a function can be called with its arguments split across any number of calls: `curry(sum3)(1)(2)(3)`, `curry(sum3)(1, 2)(3)` and `curry(sum3)(1, 2, 3)` all return the same result. Use `fn.length` as the arity. The harness reads a JSON array of cases `{fn, groups}`, where `groups` is a list of argument lists applied one call at a time, and prints `JSON.stringify` of each result on its own line.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const cases = JSON.parse(require('fs').readFileSync(0, 'utf8'));

      const FUNCS = {
        id1: (a) => a,
        mul2: (a, b) => a * b,
        sum3: (a, b, c) => a + b + c,
        cat4: (a, b, c, d) => [a, b, c, d].join('-'),
      };

      // >>> YOUR CODE BELOW: write curry(fn)

      // <<< END OF YOUR CODE
      for (const c of cases) {
        let f = curry(FUNCS[c.fn]);
        for (const g of c.groups) f = f(...g);
        console.log(JSON.stringify(f));
      }
  test_cases:
  - stdin: '[{"fn":"sum3","groups":[[1],[2],[3]]},{"fn":"sum3","groups":[[1,2],[3]]},{"fn":"sum3","groups":[[1,2,3]]}]'
    expected: |-
      6
      6
      6
    hidden: false
    weight: 1
  - stdin: '[{"fn":"mul2","groups":[[6],[7]]},{"fn":"id1","groups":[["x"]]}]'
    expected: |-
      42
      "x"
    hidden: false
    weight: 1
  - stdin: '[{"fn":"cat4","groups":[["a"],["b","c"],["d"]]},{"fn":"cat4","groups":[["a","b","c","d"]]}]'
    expected: |-
      "a-b-c-d"
      "a-b-c-d"
    hidden: true
    weight: 1
  explanation: Collect arguments until `args.length` reaches `fn.length`, then call the original function. Returning a new closure at each step keeps earlier partial applications reusable.
- id_key: d94-calendar-grid
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 94 — Calendar month grid.** Standard input is `YEAR MONTH` (month 1 to 12). Write `monthGrid(year, month)` returning the month as an array of weeks, each week an array of 7 numbers, weeks starting on Sunday. Days are `1..N`; cells before the 1st and after the last day are `0`. Every week must have exactly 7 cells and there is no extra empty week. Use UTC date math so the result does not depend on the machine timezone. The harness prints `JSON.stringify` of the grid.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const [year, month] = require('fs').readFileSync(0, 'utf8').trim().split(/\s+/).map(Number);

      // >>> YOUR CODE BELOW: write monthGrid(year, month)

      // <<< END OF YOUR CODE
      console.log(JSON.stringify(monthGrid(year, month)));
  test_cases:
  - stdin: 2025 6
    expected: '[[1,2,3,4,5,6,7],[8,9,10,11,12,13,14],[15,16,17,18,19,20,21],[22,23,24,25,26,27,28],[29,30,0,0,0,0,0]]'
    hidden: false
    weight: 1
  - stdin: 2024 2
    expected: '[[0,0,0,0,1,2,3],[4,5,6,7,8,9,10],[11,12,13,14,15,16,17],[18,19,20,21,22,23,24],[25,26,27,28,29,0,0]]'
    hidden: false
    weight: 1
  - stdin: 2023 10
    expected: '[[1,2,3,4,5,6,7],[8,9,10,11,12,13,14],[15,16,17,18,19,20,21],[22,23,24,25,26,27,28],[29,30,31,0,0,0,0]]'
    hidden: true
    weight: 1
  - stdin: 2021 2
    expected: '[[0,1,2,3,4,5,6],[7,8,9,10,11,12,13],[14,15,16,17,18,19,20],[21,22,23,24,25,26,27],[28,0,0,0,0,0,0]]'
    hidden: true
    weight: 1
  - stdin: 2026 8
    expected: '[[0,0,0,0,0,0,1],[2,3,4,5,6,7,8],[9,10,11,12,13,14,15],[16,17,18,19,20,21,22],[23,24,25,26,27,28,29],[30,31,0,0,0,0,0]]'
    hidden: true
    weight: 1
  explanation: Find the weekday of the 1st with `getUTCDay`, get the month length from day 0 of the next month, then pad to a multiple of 7. A month that starts on Sunday needs no leading padding, and a 28-day February starting on Sunday is exactly four weeks.
- id_key: d94-poll-reducer
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 94 — Poll vote tally.** Model a poll widget. State is `{options, votes}` where `votes` maps a user id to the option they chose, so every user holds at most one vote and the tally is **derived**, never stored. Write a pure `reducer(state, action)` for `{type:''vote'', user, option}` (ignore options not in `state.options`; changing your vote moves it; re-voting the same option is a no-op), `{type:''retract'', user}` (remove the user''s vote; no-op if none) and `{type:''reset''}` (clear all votes; no-op if empty). Return the same object whenever nothing changes. The harness derives `tally` (option to count, in option order, zero included) and prints `JSON.stringify({tally, renders})`, where `renders` counts actions that produced a new object.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));

      const initialState = { options: input.options, votes: {} };

      // >>> YOUR CODE BELOW: write reducer(state, action)

      // <<< END OF YOUR CODE
      let state = initialState;
      let renders = 0;
      for (const action of input.actions) {
        const next = reducer(state, action);
        if (next !== state) renders += 1;
        state = next;
      }
      const tally = {};
      for (const o of state.options) tally[o] = 0;
      for (const o of Object.values(state.votes)) tally[o] += 1;
      console.log(JSON.stringify({ tally, renders }));
  test_cases:
  - stdin: '{"options":["js","py","go"],"actions":[{"type":"vote","user":"u1","option":"js"},{"type":"vote","user":"u2","option":"js"},{"type":"vote","user":"u1","option":"py"}]}'
    expected: '{"tally":{"js":1,"py":1,"go":0},"renders":3}'
    hidden: false
    weight: 1
  - stdin: '{"options":["a","b"],"actions":[{"type":"vote","user":"u","option":"a"},{"type":"vote","user":"u","option":"a"},{"type":"vote","user":"u","option":"zzz"},{"type":"retract","user":"nobody"},{"type":"retract","user":"u"},{"type":"reset"}]}'
    expected: '{"tally":{"a":0,"b":0},"renders":2}'
    hidden: false
    weight: 1
  - stdin: '{"options":["x","y"],"actions":[{"type":"vote","user":"1","option":"x"},{"type":"vote","user":"2","option":"y"},{"type":"reset"},{"type":"reset"},{"type":"vote","user":"2","option":"x"}]}'
    expected: '{"tally":{"x":1,"y":0},"renders":4}'
    hidden: true
    weight: 1
  explanation: Keeping one vote per user and deriving the counts makes double voting impossible by construction and keeps the tally always consistent with the votes. Returning the same reference for no-ops is what lets React skip the re-render.
- id_key: d95-rest-handler
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 95 — REST handler logic.** Implement `handle(method, path, body)` returning `(status, payload)` for an in-memory `/books` API (ids start at 1 and never get reused):

    - `POST /books` with `{"title": str, "year": int}`: 201 and `{"id","title","year"}`. A missing, non-string or blank title gives 400 `{"error": "invalid title"}`; a non-integer year (booleans do not count) gives 400 `{"error": "invalid year"}`. Check the title first.
    - `GET /books` gives 200 and the list ordered by id; `GET /books?year=2020` filters, and a non-integer year gives 400 `{"error": "invalid year"}`.
    - `GET /books/<id>`: 200 with the book, or 404 `{"error": "not found"}`; a non-integer id gives 400 `{"error": "invalid id"}`.
    - `DELETE /books/<id>`: 204 with payload `None`, or 404 `{"error": "not found"}`.
    - Any other method on a valid path: 405 `{"error": "method not allowed"}`. Any other path: 404 `{"error": "no route"}`.

    Each input line is a JSON object `{"method", "path", "body"}`; the harness prints `<status> <json.dumps(payload)>` per request.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys
      from urllib.parse import parse_qs, urlsplit

      lines = [l for l in sys.stdin.read().split("\n") if l.strip()]

      books = {}
      next_id = 1

      # >>> YOUR CODE BELOW: write handle(method, path, body) returning (status, payload)

      # <<< END OF YOUR CODE
      for line in lines:
          req = json.loads(line)
          status, payload = handle(req["method"], req["path"], req.get("body"))
          print(status, json.dumps(payload))
  test_cases:
  - stdin: |-
      {"method": "POST", "path": "/books", "body": {"title": "Dune", "year": 1965}}
      {"method": "POST", "path": "/books", "body": {"title": "Emma", "year": 1815}}
      {"method": "GET", "path": "/books"}
      {"method": "GET", "path": "/books/2"}
      {"method": "GET", "path": "/books/9"}
    expected: |-
      201 {"id": 1, "title": "Dune", "year": 1965}
      201 {"id": 2, "title": "Emma", "year": 1815}
      200 [{"id": 1, "title": "Dune", "year": 1965}, {"id": 2, "title": "Emma", "year": 1815}]
      200 {"id": 2, "title": "Emma", "year": 1815}
      404 {"error": "not found"}
    hidden: false
    weight: 1
  - stdin: |-
      {"method": "POST", "path": "/books", "body": {"title": "  ", "year": 2000}}
      {"method": "POST", "path": "/books", "body": {"title": "A", "year": "2000"}}
      {"method": "POST", "path": "/books", "body": {"title": "A", "year": true}}
      {"method": "PUT", "path": "/books"}
      {"method": "GET", "path": "/shelves"}
      {"method": "GET", "path": "/books/abc"}
    expected: |-
      400 {"error": "invalid title"}
      400 {"error": "invalid year"}
      400 {"error": "invalid year"}
      405 {"error": "method not allowed"}
      404 {"error": "no route"}
      400 {"error": "invalid id"}
    hidden: false
    weight: 1
  - stdin: |-
      {"method": "POST", "path": "/books", "body": {"title": "A", "year": 2020}}
      {"method": "POST", "path": "/books", "body": {"title": "B", "year": 2021}}
      {"method": "POST", "path": "/books", "body": {"title": "C", "year": 2020}}
      {"method": "GET", "path": "/books?year=2020"}
      {"method": "GET", "path": "/books?year=x"}
      {"method": "DELETE", "path": "/books/1"}
      {"method": "DELETE", "path": "/books/1"}
      {"method": "PATCH", "path": "/books/2"}
      {"method": "POST", "path": "/books", "body": {"title": "D", "year": 1999}}
    expected: |-
      201 {"id": 1, "title": "A", "year": 2020}
      201 {"id": 2, "title": "B", "year": 2021}
      201 {"id": 3, "title": "C", "year": 2020}
      200 [{"id": 1, "title": "A", "year": 2020}, {"id": 3, "title": "C", "year": 2020}]
      400 {"error": "invalid year"}
      204 null
      404 {"error": "not found"}
      405 {"error": "method not allowed"}
      201 {"id": 4, "title": "D", "year": 1999}
    hidden: true
    weight: 1
  explanation: Validate at the boundary before touching state, return the exact status codes and keep the id counter separate from the storage so deleted ids are never reused. Distinguish 404 (no such thing) from 405 (thing exists, wrong verb) and 400 (malformed input).
- id_key: d95-sql-five
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 95 — Five SQL queries.** The harness creates `departments(id, name)` and `employees(id, name, dept_id, salary, manager_id)` in an in-memory SQLite database. Define the dict `QUERIES` with a SQL string for each of keys 1 to 5, exactly as described in the comment block of the starter (top earners per department including ties, departments above the company average, employees earning more than their manager, empty departments, second-highest distinct salary). The input is the query number to run; the harness prints the rows as a JSON list of lists. No parameters are used. Try each query against extra rows of your own (a tie, a NULL manager, a department with no rows) before you submit.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      n = int(sys.stdin.read().strip())
      conn = sqlite3.connect(":memory:")
      conn.executescript("""
      CREATE TABLE departments (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      CREATE TABLE employees (
        id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER REFERENCES departments(id),
        salary INTEGER NOT NULL, manager_id INTEGER REFERENCES employees(id)
      );
      INSERT INTO departments VALUES (1, 'Eng'), (2, 'Sales'), (3, 'HR'), (4, 'Legal');
      INSERT INTO employees VALUES
        (1, 'Asha', 1, 200, NULL), (2, 'Ben', 1, 150, 1), (3, 'Chitra', 1, 220, 1),
        (4, 'Dev', 2, 90, NULL), (5, 'Esha', 2, 95, 4), (6, 'Farid', 2, 80, 4),
        (7, 'Gita', 3, 70, NULL), (8, 'Hari', 3, 70, 7);
      """)

      # Fill QUERIES with five SQL strings (keys 1 to 5):
      #  1 -> [department, employee, salary] for every employee tied for the top salary in their department,
      #       ordered by department then employee name
      #  2 -> [department, average salary rounded to 2 decimals] for departments whose average is above the
      #       company-wide average of all employees, ordered by department
      #  3 -> [name] of employees who earn more than their own manager, ordered by name
      #  4 -> [name] of departments with no employees, ordered by name
      #  5 -> [salary] the second-highest DISTINCT salary as one row (a single NULL row if there is none)
      # >>> YOUR CODE BELOW: assign QUERIES = {1: ..., 2: ..., 3: ..., 4: ..., 5: ...}

      # <<< END OF YOUR CODE
      print(json.dumps([list(r) for r in conn.execute(QUERIES[n]).fetchall()]))
  test_cases:
  - stdin: '1'
    expected: '[["Eng", "Chitra", 220], ["HR", "Gita", 70], ["HR", "Hari", 70], ["Sales", "Esha", 95]]'
    hidden: false
    weight: 1
  - stdin: '2'
    expected: '[["Eng", 190.0]]'
    hidden: false
    weight: 1
  - stdin: '3'
    expected: '[["Chitra"], ["Esha"]]'
    hidden: true
    weight: 1
  - stdin: '4'
    expected: '[["Legal"]]'
    hidden: true
    weight: 1
  - stdin: '5'
    expected: '[[200]]'
    hidden: true
    weight: 1
  explanation: Q1 uses a correlated subquery so ties all appear. Q2 compares a per-group `AVG` in `HAVING` to a scalar subquery. Q3 is a self-join. Q4 is an anti-join (`LEFT JOIN ... WHERE right.id IS NULL`). Q5 uses `DISTINCT ... OFFSET 1` inside a scalar subquery so an absent value becomes NULL instead of no row.
- id_key: d96-vending-machine
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 96 — LLD: vending machine.** Design and code the core. Money is integer paise. Implement class `VendingMachine` with `execute(line)` returning the output line for each command:

    - `STOCK <slot> <price> <qty>`: set (or replace) a slot's price and quantity. Output `OK`.
    - `INSERT <amount>`: add to the balance. Output `BALANCE <total>`; an amount <= 0 outputs `ERR amount`.
    - `SELECT <slot>`: checks in this order: unknown slot `ERR no_slot`; quantity 0 `ERR sold_out`; balance below price `ERR need <missing paise>`; otherwise dispense: quantity drops by 1, the balance resets to 0 and the output is `DISPENSE <slot> CHANGE <change>`. A failed SELECT keeps the balance.
    - `CANCEL`: output `REFUND <balance>` and reset the balance to 0.
    - Anything else: `ERR command`.

    Before coding, write the states (idle, has-money), the events and the transitions on paper; explain how you would add a new payment method without editing `SELECT`.
  languages:
  - python
  starter_code:
    python: |
      import sys

      lines = [l for l in sys.stdin.read().split("\n") if l.strip()]

      # >>> YOUR CODE BELOW: write class VendingMachine with execute(line)

      # <<< END OF YOUR CODE
      machine = VendingMachine()
      for line in lines:
          print(machine.execute(line))
  test_cases:
  - stdin: |
      STOCK A1 3500 2
      INSERT 2000
      SELECT A1
      INSERT 2000
      SELECT A1
      SELECT A1
      INSERT 5000
      SELECT A1
      CANCEL
    expected: |-
      OK
      BALANCE 2000
      ERR need 1500
      BALANCE 4000
      DISPENSE A1 CHANGE 500
      ERR need 3500
      BALANCE 5000
      DISPENSE A1 CHANGE 1500
      REFUND 0
    hidden: false
    weight: 1
  - stdin: |
      SELECT Z9
      INSERT 0
      INSERT 100
      CANCEL
      CANCEL
      HELP
    expected: |-
      ERR no_slot
      ERR amount
      BALANCE 100
      REFUND 100
      REFUND 0
      ERR command
    hidden: false
    weight: 1
  - stdin: |
      STOCK B2 1000 1
      INSERT 1000
      SELECT B2
      INSERT 500
      SELECT B2
      STOCK B2 1000 1
      INSERT 2500
      SELECT B2
      CANCEL
    expected: |-
      OK
      BALANCE 1000
      DISPENSE B2 CHANGE 0
      BALANCE 500
      ERR sold_out
      OK
      BALANCE 3000
      DISPENSE B2 CHANGE 2000
      REFUND 0
    hidden: true
    weight: 1
  explanation: 'Model the machine as a small state machine: the balance is the state, each command is an event, and the order of checks in `SELECT` is the contract. Reset the balance only on success or an explicit cancel. To add payment methods, put them behind a small interface that only adds to the balance.'
- id_key: d97-sql-null
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 97 — Weak-area mixed.** A table has a column `col` with the values `''a''`, `''x''` and `NULL`. How many rows does `SELECT * FROM t WHERE col <> ''x''` return?'
  multiple: false
  options:
  - text: '2'
    correct: false
  - text: '1'
    correct: true
  - text: '0'
    correct: false
  - text: '3'
    correct: false
  explanation: Comparisons with NULL evaluate to unknown, so the NULL row is filtered out. Only `'a'` matches. Use `col IS DISTINCT FROM 'x'` (Postgres) or `col <> 'x' OR col IS NULL` to include it.
- id_key: d97-http-idempotent
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 97 — Weak-area mixed.** A client retries a request after a network timeout. Which request is safe to retry blindly?'
  multiple: false
  options:
  - text: '`PUT /users/5` with a full replacement body'
    correct: true
  - text: '`POST /orders` that creates an order and charges a card'
    correct: false
  - text: '`POST /counters/7/increment`'
    correct: false
  - text: '`PATCH /accounts/3` with `{"balance_delta": -100}`'
    correct: false
  explanation: PUT sets a resource to a given state, so applying it twice yields the same state. The others change state each time unless protected by an idempotency key.
- id_key: d97-react-stale
  type: mcq
  difficulty: advanced
  points: 1
  prompt: '**Day 97 — Weak-area mixed.** A component runs `useEffect(() => { log(count); }, [])` and `count` changes later. What is logged and why?'
  multiple: false
  options:
  - text: The latest `count` on every render, because effects always read live state
    correct: false
  - text: Nothing, because effects never read state
    correct: false
  - text: Only the initial `count`, because the empty dependency array runs the effect once and its closure keeps the first render's value
    correct: true
  - text: The latest `count` once, after the first state change
    correct: false
  explanation: Effects close over the values of the render that created them. Put `count` in the dependency array, or read it through a ref or the functional form of `setState`.
- id_key: d98-dict-lookup
  type: mcq
  difficulty: beginner
  points: 1
  prompt: '**Day 98 — Revision.** What is the average time complexity of `key in some_dict` in Python?'
  multiple: false
  options:
  - text: O(1)
    correct: true
  - text: O(n)
    correct: false
  - text: O(log n)
    correct: false
  - text: O(n log n)
    correct: false
  explanation: Dictionaries are hash tables, so lookup is constant time on average (it degrades only with pathological collisions).
- id_key: d98-composite-index
  type: mcq
  difficulty: advanced
  points: 1
  prompt: '**Day 98 — Revision.** A table has an index on `(tenant_id, created_at)`. Which query can use it efficiently for both filtering and ordering?'
  multiple: false
  options:
  - text: '`WHERE created_at > ''2025-01-01''` with no tenant filter'
    correct: false
  - text: '`WHERE created_at = ''2025-01-01'' AND tenant_id > 0 ORDER BY tenant_id`'
    correct: false
  - text: '`WHERE tenant_id = 7 ORDER BY created_at DESC LIMIT 20`'
    correct: true
  - text: '`ORDER BY created_at` over the whole table with no filter'
    correct: false
  explanation: A composite B-tree index is usable from its leftmost column onward. An equality on `tenant_id` followed by an order on `created_at` matches the index order exactly.
- id_key: d98-docker-cmd
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 98 — Revision.** What is the practical difference between `ENTRYPOINT` and `CMD` in a Dockerfile?'
  multiple: false
  options:
  - text: '`CMD` runs at build time and `ENTRYPOINT` at run time'
    correct: false
  - text: '`ENTRYPOINT` is the fixed executable and `CMD` supplies default arguments that `docker run <image> args` can replace'
    correct: true
  - text: They are identical aliases
    correct: false
  - text: '`ENTRYPOINT` is only for Windows containers'
    correct: false
  explanation: Together they form the start command. Overriding the container's arguments replaces `CMD` but keeps `ENTRYPOINT`.
- id_key: d98-git-reset
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 98 — Revision.** You committed too early and want to undo the commit but keep all changes staged. Which command?'
  multiple: false
  options:
  - text: '`git reset --hard HEAD~1`'
    correct: false
  - text: '`git revert --no-edit HEAD~1`'
    correct: false
  - text: '`git reset --soft HEAD~1`'
    correct: true
  - text: '`git checkout HEAD~1`'
    correct: false
  explanation: '`--soft` moves the branch pointer only, leaving index and working tree intact. `--hard` discards the changes, and `revert` adds a new inverse commit.'
- id_key: d98-js-equality
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 98 — Revision.** In JavaScript, which expression is `true`?'
  multiple: false
  options:
  - text: '`null === undefined`'
    correct: false
  - text: '`NaN === NaN`'
    correct: false
  - text: '`[] === []`'
    correct: false
  - text: '`null == undefined`'
    correct: true
  explanation: Loose equality treats `null` and `undefined` as equal to each other. `NaN` never equals itself and two array literals are different objects.
- id_key: d98-react-key
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 98 — Revision.** Why should list items in React use a stable unique `key` rather than the array index when items can be reordered?'
  multiple: false
  options:
  - text: Keys make the list render faster by disabling the diff
    correct: false
  - text: Keys identify items across renders, so index keys attach state and DOM to the wrong item after a reorder
    correct: true
  - text: The `key` prop is passed to the component as a normal prop for sorting
    correct: false
  - text: React throws without any key, even for static lists
    correct: false
  explanation: React uses keys to match old and new children. Index keys shift when items move, so local state (like an input's text) lands on the wrong row.
- id_key: d98-acid
  type: mcq
  difficulty: advanced
  points: 1
  prompt: '**Day 98 — Revision.** A transfer debits account A then credits account B, and the process crashes between the two statements. Which property, and which tool, keeps the books balanced?'
  multiple: false
  options:
  - text: Atomicity, by running both updates in one transaction so a crash rolls both back
    correct: true
  - text: Durability, by calling `fsync` after each statement
    correct: false
  - text: Isolation, by locking the whole database file
    correct: false
  - text: Consistency, by writing the credit statement first
    correct: false
  explanation: A transaction makes the group of writes all-or-nothing. Durability concerns surviving a crash after commit, and ordering the statements does not remove the window.
- id_key: d98-status-codes
  type: mcq
  difficulty: beginner
  points: 1
  prompt: '**Day 98 — Revision.** A client POSTs a valid new resource and your handler creates it. Which status is the best response?'
  multiple: false
  options:
  - text: 200 OK with an empty body
    correct: false
  - text: 201 Created, with the new resource (or its URL in `Location`)
    correct: true
  - text: 204 No Content
    correct: false
  - text: 302 Found
    correct: false
  explanation: 201 tells the client a resource now exists. 204 means success with nothing to return and 302 is a redirect.
- id_key: d99-machine-tictactoe
  type: coding
  difficulty: intermediate
  points: 5
  prompt: '**Day 99 — Full mock, part 1: machine coding (about 60 min).** Build a tic-tac-toe engine. Class `Game` has `move(r, c)` for a 3x3 board (0-based). Player `X` moves first and players alternate. Each input line is `r c`; print one result per move: `ERR game_over` when the game already ended; else `ERR out_of_range` (checked before occupancy); else `ERR occupied`; else place the mark and print `WIN <player>` if that completes a row, column or diagonal, `DRAW` if the board becomes full without a win, otherwise `OK`. Rejected moves do not change whose turn it is.'
  languages:
  - python
  starter_code:
    python: |
      import sys

      lines = [l for l in sys.stdin.read().split("\n") if l.strip()]

      # >>> YOUR CODE BELOW: write class Game with move(r, c)

      # <<< END OF YOUR CODE
      game = Game()
      for line in lines:
          r, c = (int(x) for x in line.split())
          print(game.move(r, c))
  test_cases:
  - stdin: |
      0 0
      1 1
      0 1
      2 2
      0 2
      0 0
    expected: |-
      OK
      OK
      OK
      OK
      WIN X
      ERR game_over
    hidden: false
    weight: 1
  - stdin: |
      0 0
      0 0
      3 1
      -1 0
      1 1
      0 1
    expected: |-
      OK
      ERR occupied
      ERR out_of_range
      ERR out_of_range
      OK
      OK
    hidden: false
    weight: 1
  - stdin: |
      0 0
      0 1
      0 2
      1 1
      1 0
      1 2
      2 1
      2 0
      2 2
      0 0
    expected: |-
      OK
      OK
      OK
      OK
      OK
      OK
      OK
      OK
      DRAW
      ERR game_over
    hidden: true
    weight: 1
  - stdin: |
      0 2
      0 0
      1 1
      1 0
      2 0
    expected: |-
      OK
      OK
      OK
      OK
      WIN X
    hidden: true
    weight: 1
  explanation: Keep the rules in the engine and the I/O in the harness. Check game-over first, then bounds, then occupancy, so error priority is explicit. Winner detection only needs the mover's lines after each move.
- id_key: d99-lld-elevator
  type: coding
  difficulty: expert
  points: 6
  prompt: |-
    **Day 99 — Full mock, part 2: LLD (about 60 min).** Implement one elevator with SCAN scheduling as class `Elevator` with `execute(line)`. It starts at floor 0 with no direction.

    - `REQUEST <floor>`: add the floor to the pending set (duplicates collapse). Output `OK`.
    - `STEP`: advance by one tick.
      1. No pending floors: set direction to none and output `IDLE <floor>`.
      2. Current floor is pending: remove it and output `STOP <floor>` (no movement).
      3. Otherwise keep the current direction if any pending floor lies ahead in that direction; if not, choose the direction of the nearest pending floor (ties go to the lower floor). Move one floor that way. If the new floor is pending, remove it and output `STOP <floor>`, else output `MOVE <floor>`.
    - Anything else: `ERR command`.

    Sketch the classes and the sequence of one tick on paper first.
  languages:
  - python
  starter_code:
    python: |
      import sys

      lines = [l for l in sys.stdin.read().split("\n") if l.strip()]

      # >>> YOUR CODE BELOW: write class Elevator with execute(line)

      # <<< END OF YOUR CODE
      lift = Elevator()
      for line in lines:
          print(lift.execute(line))
  test_cases:
  - stdin: |
      REQUEST 3
      STEP
      STEP
      STEP
      STEP
    expected: |-
      OK
      MOVE 1
      MOVE 2
      STOP 3
      IDLE 3
    hidden: false
    weight: 1
  - stdin: |
      REQUEST 2
      REQUEST 5
      STEP
      STEP
      REQUEST 1
      STEP
      STEP
      STEP
      STEP
      STEP
      STEP
      STEP
      STEP
    expected: |-
      OK
      OK
      MOVE 1
      STOP 2
      OK
      MOVE 3
      MOVE 4
      STOP 5
      MOVE 4
      MOVE 3
      MOVE 2
      STOP 1
      IDLE 1
    hidden: false
    weight: 1
  - stdin: |
      REQUEST 0
      STEP
      REQUEST 4
      REQUEST 4
      REQUEST 2
      STEP
      STEP
      STEP
      REQUEST 1
      STEP
      STEP
      STEP
      STEP
      STEP
      BOOM
    expected: |-
      OK
      STOP 0
      OK
      OK
      OK
      MOVE 1
      STOP 2
      MOVE 3
      OK
      STOP 4
      MOVE 3
      MOVE 2
      STOP 1
      IDLE 1
      ERR command
    hidden: true
    weight: 1
  explanation: SCAN keeps moving in one direction while there are requests ahead, which avoids the zig-zag of nearest-first scheduling. The pending set, current floor and direction are the entire state, so each tick is a pure function of them.
- id_key: d99-sql-top-customers
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 99 — Full mock, part 3: SQL (about 30 min).** Assign the string `QUERY` described in the comment block: one query with a single `?` placeholder for the minimum paid total in paise, returning `[name, total, count]` per qualifying customer from `status = ''paid''` orders only. The harness runs `conn.execute(QUERY, (threshold,))` and prints the rows as a JSON list of lists. Use a bound parameter, not string formatting.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      threshold = int(sys.stdin.read().strip())
      conn = sqlite3.connect(":memory:")
      conn.executescript("""
      CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER NOT NULL REFERENCES customers(id),
                           amount_paise INTEGER NOT NULL, status TEXT NOT NULL);
      INSERT INTO customers VALUES (1, 'Anu'), (2, 'Bala'), (3, 'Chen'), (4, 'Divya');
      INSERT INTO orders VALUES
        (1, 1, 50000, 'paid'), (2, 1, 25000, 'paid'), (3, 1, 90000, 'refunded'),
        (4, 2, 120000, 'paid'), (5, 2, 5000, 'pending'),
        (6, 3, 75000, 'paid'), (7, 3, 75000, 'paid'),
        (8, 4, 10000, 'pending');
      """)

      # QUERY must contain exactly one ? placeholder for the minimum total (paise).
      # Return [customer name, total paid paise, number of paid orders] for customers whose total of
      # status='paid' orders is at least the threshold, ordered by total descending then name.
      # >>> YOUR CODE BELOW: assign QUERY = a SQL string with one ? placeholder

      # <<< END OF YOUR CODE
      print(json.dumps([list(r) for r in conn.execute(QUERY, (threshold,)).fetchall()]))
  test_cases:
  - stdin: '100000'
    expected: '[["Chen", 150000, 2], ["Bala", 120000, 1]]'
    hidden: false
    weight: 1
  - stdin: '1'
    expected: '[["Chen", 150000, 2], ["Bala", 120000, 1], ["Anu", 75000, 2]]'
    hidden: false
    weight: 1
  - stdin: '150000'
    expected: '[["Chen", 150000, 2]]'
    hidden: true
    weight: 1
  - stdin: '999999'
    expected: '[]'
    hidden: true
    weight: 1
  explanation: Filter in `WHERE` (row level, only paid orders) and on the aggregate in `HAVING`. Putting the status filter in the join keeps customers with only unpaid orders out. Binding the threshold keeps the query injection-safe.
- id_key: d100-solid-definition
  type: mcq
  difficulty: beginner
  points: 1
  prompt: '**Day 100 — Retrospective.** Which evidence best justifies marking a topic as solid?'
  multiple: false
  options:
  - text: You rebuilt it from a blank file without notes, within the time limit, and could explain the trade-offs aloud, on two separate days
    correct: true
  - text: You read the solution and it made sense
    correct: false
  - text: You solved it once while looking at your earlier code
    correct: false
  - text: You remember watching a video about it
    correct: false
  explanation: Recognition is not recall. Solid means repeatable from blank, under time, with reasons you can state, and it holds up after a gap.
- id_key: d100-next-30
  type: mcq
  difficulty: beginner
  points: 1
  prompt: '**Day 100 — Retrospective.** What is the best shape for a plan for the next 30 days?'
  multiple: false
  options:
  - text: Start a brand new topic every day to cover more ground
    correct: false
  - text: Only practise topics already marked solid to stay confident
    correct: false
  - text: Weak topics get most of the time and are revisited at day 1, 3, 7 and 14, with one timed mock a week and a project that uses them
    correct: true
  - text: Stop practising and wait for interviews
    correct: false
  explanation: Spaced repetition on weak areas, a weekly timed mock and applied project work convert a 100-day sprint into lasting skill.
---

# Days 92-100: Mock interviews

Treat each day as a real interview: start a timer, no notes, no autocomplete help beyond what the interview would give you, and talk aloud while you code. The quiz timer is set long enough for the longest block (Day 99); for the shorter days, time yourself with a phone timer and stop when it rings.

## Day 92 — Python round (60 min)

- 10 output-prediction multiple-choice questions (aim for 10 minutes: predict first, then run the snippet to check).
- 3 coding tasks: an LRU cache, anagram grouping, and interval merging (hidden cases check edge cases).
- Afterwards write one line per miss: what you assumed, what Python actually does.

## Day 93 — JavaScript round (60 min)

- 4 multiple-choice questions on closures, `this`, hoisting and the event loop order.
- 2 polyfills in JavaScript: `Promise.allSettled` and `curry`, checked by exact output on hidden cases.
- Explain aloud, before coding, which queue (microtask or macrotask) each step of the first polyfill uses.

## Day 94 — React machine coding (2 hr)

- Pure-logic coding: a calendar month grid generator and a poll vote reducer (checked automatically).
- Then build the whole widget in your React app and grade it with this rubric (one point each, 12 to pass):

| Area | Check |
| --- | --- |
| Behaviour | Calendar shows the right weekday offset for February 2024 and October 2023 |
| Behaviour | Previous and next month buttons roll the year over in December and January |
| Behaviour | Poll vote moves between options; one vote per user; reset clears all |
| State | Tally is derived from votes, not stored separately |
| State | Reducers return the same object on no-ops |
| Accessibility | Buttons are real `<button>` elements with labels; the grid has `role="grid"` or a table with headers |
| Accessibility | Focus is visible; arrow keys or Tab reach every day or option |
| Layout | Usable at 375 px width with no horizontal scroll |
| Code quality | Components under about 80 lines; logic lives in pure functions with tests |
| Code quality | No inline styles for layout; consistent naming; no unused code |
| Testing | At least one test per reducer behaviour and one for the grid |
| Wrap-up | You can name two things you would add with 30 more minutes |

## Day 95 — Backend and SQL (90 min)

- REST handler logic: a `/books` API with validation, filters and exact status codes.
- Five SQL queries on one schema (top per group with ties, above-average groups, self-join, anti-join, second-highest). Run each against extra rows you insert yourself before submitting.
- Spend the last 15 minutes writing the same API in your real framework and adding two tests.

## Day 96 — LLD round (60 min)

- Vending machine state machine, command driven.
- Before coding (10 minutes): write states, events and the transition table on paper; list the classes and one extension point. Then code, then talk through how you would add a new payment method and a new product type.

## Day 97 — Weak-area day

Pick your three weakest days from the sheet like this:

1. Open the tracker and list every day's confidence score (1 to 5) and the "mistakes" column.
2. Sort ascending by confidence; break ties by the day with more recorded mistakes, then by the older day.
3. Keep the top three, but replace any whose topic repeats another pick with the next lowest, so you cover three different topics.
4. Redo each from a blank file with a 45-minute timer, then explain the solution aloud. Mark it solid only if you finish unassisted.
5. Update the confidence score and write the one fact you kept forgetting.

Then answer the three mixed multiple-choice questions here (SQL NULL logic, idempotency, React effect closures).

## Day 98 — Revision

- Ten cross-topic multiple-choice questions on Python, SQL, Docker, Git, JavaScript, React, transactions and HTTP.
- Re-read your Day 92 to 96 mistake notes once; do not start anything new.

## Day 99 — Final full mock (about 2.5 hr, back to back)

Run these without breaks longer than 5 minutes:

1. Machine coding (60 min): tic-tac-toe engine.
2. LLD (60 min): single elevator with SCAN scheduling.
3. SQL (30 min): top customers from paid orders with a bound parameter.

Score yourself: all visible and hidden cases green in each section, unassisted, inside the time. Note any section that overran.

## Day 100 — Retrospective

Definition of done:

1. Open your tracker and mark every day **solid** (rebuilt from blank, explained aloud) or **weak** (needed hints or failed hidden cases).
2. Count solid days per phase; the lowest phase gets the most hours next.
3. Fill in the plan below and save it next to your README.

| Week | Focus (weak areas first) | Daily block | Mock | Done when |
| --- | --- | --- | --- | --- |
| 1 | | 90 min | Timed mock, one round | Weak days redone from blank |
| 2 | | 90 min | Timed mock, one round | Day 1, 3, 7 revisits complete |
| 3 | | 90 min | Timed mock, one round | Applied to a project feature |
| 4 | | 90 min | Full mock (machine coding, LLD, SQL) | All rounds pass first time |

4. Commit the retrospective, tag the repo `v1.0.0-comeback`, and schedule the first mock of the new plan.
5. Answer the two multiple-choice questions on what "solid" means and how to shape the next 30 days.
