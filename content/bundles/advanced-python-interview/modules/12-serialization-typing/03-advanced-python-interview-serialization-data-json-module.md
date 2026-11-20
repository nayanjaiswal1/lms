---
kind: lesson
stable_key: advanced-python-interview/serialization-data/json-module
course: advanced-python-interview
section: serialization-typing
section_title: Serialization & Typing
section_position: 12
section_group: Advanced
title: The `json` Module
position: 3
estimated_minutes: 15
source:
  - python-docs/library/json.html
---

`json` is the standard-library bridge between Python objects and the text format every API, config file and message queue speaks. It only understands a small fixed set of types, so most real-world work is about the edges: what silently changes on the round trip, how to teach it your own types, and how to fail cleanly on bad input.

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
