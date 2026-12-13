---
kind: lesson
stable_key: 100-days/day-74/lesson
course: 100-days-of-devops
section: day-74-tracing-basics
section_title: 'Day 74: Tracing basics'
section_position: 88
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 74: Spans, trace ids and the critical path'
estimated_minutes: 50
source:
  - original
---

Metrics say the checkout got slow. Logs say which request failed. A trace says where the time went inside one request, across every service it touched. This lab has no tracing backend and no collector (they are not in the image and there is no network), so you work with the data they would store: a trace file in the OpenTelemetry JSON layout.

## Traces and spans

A **trace** is one request's journey, identified by a 128-bit `traceId` (32 hex characters). It is made of **spans**: one unit of work each, with a `spanId` (64 bit, 16 hex characters), a `parentSpanId` (empty for the root), a `name`, a start and an end time in nanoseconds, a `status` (code 1 = ok, 2 = error) and attributes. The parent link turns the list into a tree: the gateway span is the root, it calls orders, which calls the database. Propagation is what makes this work across processes: the caller sends the trace id and its own span id in a header (`traceparent: 00-<traceId>-<spanId>-01`) and the callee creates its span as a child.

In OTLP JSON the spans are grouped by the resource that produced them:

```json
{"resourceSpans": [{
  "resource": {"attributes": [{"key": "service.name", "value": {"stringValue": "gateway"}}]},
  "scopeSpans": [{"spans": [{"traceId": "...", "spanId": "...", "parentSpanId": "",
    "name": "GET /checkout", "startTimeUnixNano": "1748779200000000000",
    "endTimeUnixNano": "1748779200066000000", "status": {"code": 1}}]}]}]}
```

A collector receives such data from many services, batches it and forwards it to a backend; here you read the file directly, which is all a collector's file exporter would give you anyway.

[[lab-task:1]]

## Self time

Open a trace in a viewer and you see bars nested like a flame graph. The widest bar is always the root, so the useful question is: which span spends its time doing its own work rather than waiting for its children? That is its self time. Children that run in parallel overlap, so subtract the union of their intervals, not the sum of their durations.

[[lab-task:2]]

## The critical path

The request finishes when its last child finishes. Follow the child that ends last, then its last-ending child, and you have the critical path: the only spans whose speed-up shortens the whole request. Everything off the path has slack. This is also why a trace beats a pile of per-service latency graphs: it shows which of three parallel calls is actually the one being waited for.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d74-q1", "type": "mcq",
    "prompt": "A request calls services A and B in parallel. A takes 80 ms and ends at 85 ms; B takes 50 ms but starts later and ends at 100 ms. Which one should you optimise first to make the request faster?",
    "options": [
      {"id": "a", "text": "B: it ends last, so it is on the critical path"},
      {"id": "b", "text": "A: it has the longest duration"},
      {"id": "c", "text": "Both equally"},
      {"id": "d", "text": "Neither; parallel calls cannot be improved"}
    ],
    "correct": "a",
    "explanation": "The request waits for the last finisher. Speeding up A gains nothing while B still ends at 100 ms." },
  { "id": "d74-q2", "type": "mcq",
    "prompt": "What must a service do so that its work appears under the caller's span in the same trace?",
    "options": [
      {"id": "a", "text": "Read the incoming trace context (trace id and parent span id) and start its span as a child"},
      {"id": "b", "text": "Generate a new trace id for every request"},
      {"id": "c", "text": "Write its own logs in JSON"},
      {"id": "d", "text": "Send its spans to the same port as the caller"}
    ],
    "correct": "a",
    "explanation": "Propagating the context (for example the traceparent header) is what links spans from different processes into one tree." }
] }
```
