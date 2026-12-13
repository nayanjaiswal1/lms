---
kind: lesson
stable_key: 100-days/day-73/lesson
course: 100-days-of-devops
section: day-73-structured-logging
section_title: 'Day 73: Structured logging'
section_position: 87
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 73: JSON logs, schemas and request ids'
estimated_minutes: 45
source:
  - original
---

Free-text logs are written for people and fail when a machine has to read them. Structured logs are written once as records with named fields, so the same line serves a human with `jq`, a dashboard and an alert. Today you emit them correctly, enforce a schema, and use one id to follow a request through several services.

## One line, one JSON object

A structured log line is a single JSON object with a few fixed keys (`ts`, `level`, `msg`) plus whatever context is useful (`user`, `duration_ms`, `request_id`). Timestamps are UTC in ISO 8601 so they sort as text. Levels are a small closed set. The output is one line per event, because tools split on newlines. The risky part is producing valid JSON: always use an encoder (`jq --arg`, a logging library), never string concatenation.

```bash
jq -nc --arg msg 'said "hi"' '{ts: "2025-06-01T12:00:00Z", level: "INFO", msg: $msg}'
```

[[lab-task:1]]

## A schema as a contract

Every producer will eventually log something odd: an empty message, a level in lower case, a number where a string belongs. A schema states what a valid record looks like and a check rejects the rest. `jq -e -f schema.jq` turns the filter file into a validator: with `-e` the exit status follows the result. In production the same job is done by JSON Schema or a log pipeline, but the principle is identical: validate in tests and in CI, not by reading dashboards.

[[lab-task:2]]

## Correlation ids

A request touches several services, each writing its own log. A correlation (request) id, created at the first service and passed on in a header, is copied into every line. Search for the id and you get the whole path. Rules: create one if none arrived; keep an incoming one; never trust its content, since callers control it.

[[lab-task:3]]

## Reading the story

With the id in every record, reconstruction is a filter and a sort. Timestamps from different machines can tie or drift, so use a deterministic tie-break, and remember that clock skew between hosts is a reason to trust the span and parent structure of tracing (day 74) for ordering inside one request.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d73-q1", "type": "mcq",
    "prompt": "Why should a service replace an incoming request id that does not match the expected format instead of logging it as is?",
    "options": [
      {"id": "a", "text": "Callers control the header; hostile content could forge ids or break the log format"},
      {"id": "b", "text": "Request ids must always be numbers"},
      {"id": "c", "text": "Shorter ids are faster to search"},
      {"id": "d", "text": "Logs cannot contain hexadecimal"}
    ],
    "correct": "a",
    "explanation": "Anything from outside is untrusted input. Accepting only the expected shape keeps logs parseable and ids meaningful." },
  { "id": "d73-q2", "type": "mcq",
    "prompt": "A schema check only verifies that the keys ts, level, msg and request_id exist. What does it miss?",
    "options": [
      {"id": "a", "text": "Wrong values: a lower-case level, an empty message or a malformed id still pass"},
      {"id": "b", "text": "Nothing; key presence is the whole schema"},
      {"id": "c", "text": "Extra fields"},
      {"id": "d", "text": "Records longer than one line"}
    ],
    "correct": "a",
    "explanation": "A schema constrains types and values too. Key presence alone accepts records that dashboards and alerts cannot use." }
] }
```
