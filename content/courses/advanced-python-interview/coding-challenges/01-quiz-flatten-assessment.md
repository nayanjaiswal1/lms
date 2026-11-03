---
kind: quiz
id_key: advanced-python-interview/coding-challenges/flatten-assessment
course: advanced-python-interview
section: coding-challenges
section_title: Coding Challenges
section_position: 13
section_group: Advanced
title: 'Challenge: Flatten a Nested Assessment'
position: 1
estimated_minutes: 45
source:
- user-supplied flatten_assessment problem statement
pass_percentage: 70
duration_minutes: 45
questions:
- id_key: advanced-python-interview/coding-challenges/easy-collect-keys
  type: coding
  difficulty: beginner
  points: 2
  prompt: |-
    **Easy: Collect Question Keys.**
    An assessment stores questions in `items` arrays inside `blocks`, inside `parts`: `{"parts": [{"id": "p1", "blocks": [{"id": "b1", "items": [{"key": "name", "type": "text"}]}]}]}`.
    Blocks do not nest at this level. Read the assessment JSON from stdin and print the **distinct** question keys, in the order they first appear (parts, then blocks, then items), as a JSON list on one line (`json.dumps`). A missing `parts`, `blocks` or `items` array counts as empty; with no questions print `[]`.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      assessment = json.loads(sys.stdin.read())

      # Print the distinct question keys as a JSON list (json.dumps).
  test_cases:
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"name","type":"text"},{"key":"email","type":"text"}]}]}]}'
    expected: '["name", "email"]'
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"a","type":"text"},{"key":"b","type":"text"}]},{"id":"b2","items":[{"key":"b","type":"text"},{"key":"c","type":"text"}]}]},{"id":"p2","blocks":[{"id":"b3","items":[{"key":"a","type":"text"},{"key":"d","type":"text"}]}]}]}'
    expected: '["a", "b", "c", "d"]'
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"empty"},{"id":"b2","items":[{"key":"only","type":"text"}]}]},{"id":"p2"}]}'
    expected: '["only"]'
    hidden: true
    weight: 1
  - stdin: '{}'
    expected: '[]'
    hidden: true
    weight: 1
  explanation: Recurse over parts, blocks and items carrying the path down, and use dict.fromkeys to deduplicate while keeping first-appearance order. Treat every optional array as `x.get(name) or []`.
- id_key: advanced-python-interview/coding-challenges/medium-nested-followups
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Medium: Nested Blocks and Follow-ups.**
    A block can now hold more `blocks` to any depth, and an item can hold a `follow_ups` array of child items (which can have follow-ups of their own). Read the assessment from stdin and print one line per question in depth-first order (an item, then its follow-ups, then the next item; all items of a block before its nested blocks), formatted `<key> <path>`.
    The `path` is the part `id`, then every block `id` down to the question's block, joined by `.`. A follow-up appends its parent item's `key` to the parent's path, so `p1.b1.has_mfa` is the path of a follow-up of `has_mfa` in block `b1` of part `p1`. Print every occurrence of a duplicate key. Missing arrays count as empty.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      assessment = json.loads(sys.stdin.read())

      # Print one line per question: "<key> <path>".
  test_cases:
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"name","type":"text"}]}]}]}'
    expected: name p1.b1
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"has_mfa","type":"boolean","follow_ups":[{"key":"mfa_methods","type":"text"},{"key":"mfa_note","type":"text"}]}],"blocks":[{"id":"b2","items":[{"key":"has_mfa","type":"boolean"}]}]}]}]}'
    expected: |-
      has_mfa p1.b1
      mfa_methods p1.b1.has_mfa
      mfa_note p1.b1.has_mfa
      has_mfa p1.b1.b2
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"a","type":"text","follow_ups":[{"key":"b","type":"text","follow_ups":[{"key":"c","type":"text"}]}]}],"blocks":[{"id":"b2","blocks":[{"id":"b3","items":[{"key":"d","type":"text"}]}]},{"id":"b4","items":[{"key":"e","type":"text"}]}]},{"id":"b5","items":[{"key":"f","type":"text"}]}]},{"id":"p2","blocks":[{"id":"b6","items":[{"key":"g","type":"text"}]}]}]}'
    expected: |-
      a p1.b1
      b p1.b1.a
      c p1.b1.a.b
      d p1.b1.b2.b3
      e p1.b1.b4
      f p1.b5
      g p2.b6
    hidden: true
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"a","type":"text"}],"blocks":[]},{"id":"b2","blocks":[{"id":"b3","items":[{"key":"z","type":"text"}]}]}]}]}'
    expected: |-
      a p1.b1
      z p1.b2.b3
    hidden: true
    weight: 1
  explanation: Recurse over parts, blocks and items carrying the path down, and use dict.fromkeys to deduplicate while keeping first-appearance order. Treat every optional array as `x.get(name) or []`.
- id_key: advanced-python-interview/coding-challenges/hard-options-matrix
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Hard: Options, Matrix Rows and Unique Keys.**
    The full structure. Besides `follow_ups`, a choice item has `options`, each either a string (`"yes"`) or an object `{"value": "never", "follow_ups": [...]}`; a `matrix` item has `rows` (`{"key": ..., "label": ...}`) and every row is a question too.
    Per item, collect in this order: the item, its `follow_ups`, the follow-ups of each object option (in option order), then its matrix rows. Paths work as before; a follow-up of an option adds the item key **and** the option `value` (`part.blk.access_review.never`); a matrix row's path is its item's path plus the matrix key.
    Print one line of `json.dumps({"questions": [{"key": ..., "path": ...}, ...], "unique_keys": [...]})`. A key reused in two blocks appears in `questions` every time but once in `unique_keys` (first-appearance order). Missing or `null` arrays count as empty; do not modify the input.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      assessment = json.loads(sys.stdin.read())

      # Print json.dumps({"questions": [{"key": ..., "path": ...}], "unique_keys": [...]}).
  test_cases:
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"review","type":"single_choice","options":[{"value":"monthly"},{"value":"never","follow_ups":[{"key":"reason","type":"textarea"}]}]}]}]}]}'
    expected: '{"questions": [{"key": "review", "path": "p1.b1"}, {"key": "reason", "path": "p1.b1.review.never"}], "unique_keys": ["review", "reason"]}'
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"yn","type":"single_choice","options":["yes","no"]}]}]}]}'
    expected: '{"questions": [{"key": "yn", "path": "p1.b1"}], "unique_keys": ["yn"]}'
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"part_security","blocks":[{"id":"blk_access","items":[{"key":"has_mfa","type":"boolean","follow_ups":[{"key":"mfa_methods","type":"multi_choice","options":["totp","sms","hardware"]}]},{"key":"access_review","type":"single_choice","options":[{"value":"monthly"},{"value":"never","follow_ups":[{"key":"never_reason","type":"textarea"}]}]}]},{"id":"blk_maturity","items":[{"key":"control_matrix","type":"matrix","rows":[{"key":"ctrl_encryption","label":"Encryption"},{"key":"ctrl_backup","label":"Backup"}]}]}]}]}'
    expected: '{"questions": [{"key": "has_mfa", "path": "part_security.blk_access"}, {"key": "mfa_methods", "path": "part_security.blk_access.has_mfa"}, {"key": "access_review", "path": "part_security.blk_access"}, {"key": "never_reason", "path": "part_security.blk_access.access_review.never"}, {"key": "control_matrix", "path": "part_security.blk_maturity"}, {"key": "ctrl_encryption", "path": "part_security.blk_maturity.control_matrix"}, {"key": "ctrl_backup", "path": "part_security.blk_maturity.control_matrix"}], "unique_keys": ["has_mfa", "mfa_methods", "access_review", "never_reason", "control_matrix", "ctrl_encryption", "ctrl_backup"]}'
    hidden: true
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"has_mfa","type":"boolean","follow_ups":[{"key":"mfa_methods","type":"multi_choice"}]},{"key":"review","type":"single_choice","options":[{"value":"monthly"},{"value":"never","follow_ups":[{"key":"reason","type":"textarea"}]}]}],"blocks":[{"id":"b2","items":[{"key":"has_mfa","type":"boolean"}]}]}]}]}'
    expected: '{"questions": [{"key": "has_mfa", "path": "p1.b1"}, {"key": "mfa_methods", "path": "p1.b1.has_mfa"}, {"key": "review", "path": "p1.b1"}, {"key": "reason", "path": "p1.b1.review.never"}, {"key": "has_mfa", "path": "p1.b1.b2"}], "unique_keys": ["has_mfa", "mfa_methods", "review", "reason"]}'
    hidden: true
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"m","type":"matrix","rows":[{"key":"r1"},{"key":"r2"}],"follow_ups":[{"key":"why","type":"text","options":[{"value":"x","follow_ups":[{"key":"deep","type":"text","follow_ups":[{"key":"deeper","type":"text"}]}]}]}]}]}]}]}'
    expected: '{"questions": [{"key": "m", "path": "p1.b1"}, {"key": "why", "path": "p1.b1.m"}, {"key": "deep", "path": "p1.b1.m.why.x"}, {"key": "deeper", "path": "p1.b1.m.why.x.deep"}, {"key": "r1", "path": "p1.b1.m"}, {"key": "r2", "path": "p1.b1.m"}], "unique_keys": ["m", "why", "deep", "deeper", "r1", "r2"]}'
    hidden: true
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"bare","type":"text","follow_ups":null,"options":null,"rows":null}]}]}]}'
    expected: '{"questions": [{"key": "bare", "path": "p1.b1"}], "unique_keys": ["bare"]}'
    hidden: true
    weight: 1
  explanation: Recurse over parts, blocks and items carrying the path down, and use dict.fromkeys to deduplicate while keeping first-appearance order. Treat every optional array as `x.get(name) or []`.
- id_key: advanced-python-interview/coding-challenges/expert-audit
  type: coding
  difficulty: expert
  points: 8
  prompt: |-
    **Expert: Assessment Audit.**
    Use the same traversal as the Hard version (up to 50 levels of nesting, follow-ups, option follow-ups, matrix rows with type `matrix_row`). Print one line of `json.dumps({"duplicates": ..., "type_counts": ..., "required": ...})`:
    - `duplicates`: every key that occurs more than once, mapped to the list of **all** its paths in traversal order. Keys ordered by first appearance.
    - `type_counts`: number of questions per `type` (`"unknown"` when `type` is missing), ordered by first appearance.
    - `required`: distinct keys of questions where `required` is exactly `true`, ordered by first appearance (a key counts if any occurrence is `true`).
    Missing or `null` arrays count as empty. Do it in one traversal.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      assessment = json.loads(sys.stdin.read())

      # Print json.dumps({"duplicates": ..., "type_counts": ..., "required": ...}).
  test_cases:
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"a","type":"text","required":true},{"key":"b","type":"boolean"},{"key":"c","type":"text"}]}]}]}'
    expected: '{"duplicates": {}, "type_counts": {"text": 2, "boolean": 1}, "required": ["a"]}'
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"has_mfa","type":"boolean","required":true,"follow_ups":[{"key":"mfa_methods","type":"multi_choice"}]}],"blocks":[{"id":"b2","items":[{"key":"has_mfa","type":"boolean","required":false}]}]}]}]}'
    expected: '{"duplicates": {"has_mfa": ["p1.b1", "p1.b1.b2"]}, "type_counts": {"boolean": 2, "multi_choice": 1}, "required": ["has_mfa"]}'
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"part_security","blocks":[{"id":"blk_access","items":[{"key":"has_mfa","type":"boolean","follow_ups":[{"key":"mfa_methods","type":"multi_choice","options":["totp","sms","hardware"]}]},{"key":"access_review","type":"single_choice","options":[{"value":"monthly"},{"value":"never","follow_ups":[{"key":"never_reason","type":"textarea"}]}]}]},{"id":"blk_maturity","items":[{"key":"control_matrix","type":"matrix","rows":[{"key":"ctrl_encryption","label":"Encryption"},{"key":"ctrl_backup","label":"Backup"}]}]}]}]}'
    expected: '{"duplicates": {}, "type_counts": {"boolean": 1, "multi_choice": 1, "single_choice": 1, "textarea": 1, "matrix": 1, "matrix_row": 2}, "required": []}'
    hidden: false
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"x","type":"text","required":true},{"key":"y","type":"text","required":false},{"key":"z","type":"text","required":"yes"}],"blocks":[{"id":"b2","items":[{"key":"x","type":"text","required":true},{"key":"y","type":"text"}]}]}]}]}'
    expected: '{"duplicates": {"x": ["p1.b1", "p1.b1.b2"], "y": ["p1.b1", "p1.b1.b2"]}, "type_counts": {"text": 5}, "required": ["x"]}'
    hidden: true
    weight: 1
  - stdin: '{"parts":[{"id":"p1","blocks":[{"id":"b1","items":[{"key":"t1"},{"key":"t1","type":"text"}]}]}]}'
    expected: '{"duplicates": {"t1": ["p1.b1", "p1.b1"]}, "type_counts": {"unknown": 1, "text": 1}, "required": []}'
    hidden: true
    weight: 1
  - stdin: '{"parts":[{"id":"p","blocks":[{"id":"b1","items":[{"key":"q1","type":"text"}],"blocks":[{"id":"b2","items":[{"key":"q2","type":"text"}],"blocks":[{"id":"b3","items":[{"key":"q3","type":"text"}],"blocks":[{"id":"b4","items":[{"key":"q4","type":"text"}],"blocks":[{"id":"b5","items":[{"key":"q5","type":"text"}],"blocks":[{"id":"b6","items":[{"key":"q6","type":"text"}],"blocks":[{"id":"b7","items":[{"key":"q7","type":"text"}],"blocks":[{"id":"b8","items":[{"key":"q8","type":"text"}],"blocks":[{"id":"b9","items":[{"key":"q9","type":"text"}],"blocks":[{"id":"b10","items":[{"key":"q10","type":"text"}],"blocks":[{"id":"b11","items":[{"key":"q11","type":"text"}],"blocks":[{"id":"b12","items":[{"key":"q12","type":"text"}],"blocks":[{"id":"b13","items":[{"key":"q13","type":"text"}],"blocks":[{"id":"b14","items":[{"key":"q14","type":"text"}],"blocks":[{"id":"b15","items":[{"key":"q15","type":"text"}],"blocks":[{"id":"b16","items":[{"key":"q16","type":"text"}],"blocks":[{"id":"b17","items":[{"key":"q17","type":"text"}],"blocks":[{"id":"b18","items":[{"key":"q18","type":"text"}],"blocks":[{"id":"b19","items":[{"key":"q19","type":"text"}],"blocks":[{"id":"b20","items":[{"key":"q20","type":"text"}],"blocks":[{"id":"b21","items":[{"key":"q21","type":"text"}],"blocks":[{"id":"b22","items":[{"key":"q22","type":"text"}],"blocks":[{"id":"b23","items":[{"key":"q23","type":"text"}],"blocks":[{"id":"b24","items":[{"key":"q24","type":"text"}],"blocks":[{"id":"b25","items":[{"key":"q25","type":"text"}],"blocks":[{"id":"b26","items":[{"key":"q26","type":"text"}],"blocks":[{"id":"b27","items":[{"key":"q27","type":"text"}],"blocks":[{"id":"b28","items":[{"key":"q28","type":"text"}],"blocks":[{"id":"b29","items":[{"key":"q29","type":"text"}],"blocks":[{"id":"b30","items":[{"key":"q30","type":"text"}],"blocks":[{"id":"b31","items":[{"key":"q31","type":"text"}],"blocks":[{"id":"b32","items":[{"key":"q32","type":"text"}],"blocks":[{"id":"b33","items":[{"key":"q33","type":"text"}],"blocks":[{"id":"b34","items":[{"key":"q34","type":"text"}],"blocks":[{"id":"b35","items":[{"key":"q35","type":"text"}],"blocks":[{"id":"b36","items":[{"key":"q36","type":"text"}],"blocks":[{"id":"b37","items":[{"key":"q37","type":"text"}],"blocks":[{"id":"b38","items":[{"key":"q38","type":"text"}],"blocks":[{"id":"b39","items":[{"key":"q39","type":"text"}],"blocks":[{"id":"b40","items":[{"key":"q40","type":"text"}],"blocks":[{"id":"b41","items":[{"key":"q41","type":"text"}],"blocks":[{"id":"b42","items":[{"key":"q42","type":"text"}],"blocks":[{"id":"b43","items":[{"key":"q43","type":"text"}],"blocks":[{"id":"b44","items":[{"key":"q44","type":"text"}],"blocks":[{"id":"b45","items":[{"key":"q45","type":"text"}],"blocks":[{"id":"b46","items":[{"key":"q46","type":"text"}],"blocks":[{"id":"b47","items":[{"key":"q47","type":"text"}],"blocks":[{"id":"b48","items":[{"key":"q48","type":"text"}],"blocks":[{"id":"b49","items":[{"key":"q49","type":"text"}],"blocks":[{"id":"b50","items":[{"key":"leaf","type":"text","required":true}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}]}'
    expected: '{"duplicates": {}, "type_counts": {"text": 50}, "required": ["leaf"]}'
    hidden: true
    weight: 1
  explanation: Record (key, type, required, path) per question in one traversal, then derive duplicates (dict.setdefault of path lists), type counts and required keys from that list.
---
