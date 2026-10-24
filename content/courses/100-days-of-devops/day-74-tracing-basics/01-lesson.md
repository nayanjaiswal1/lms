---
kind: lesson
id_key: 100-days/day-74/lesson
course: 100-days-of-devops
section: day-74-tracing-basics
section_title: "Day 74: Tracing basics"
section_position: 88
title: "Day 74: Spans, trace ids and the critical path"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-obs:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-74
    mkdir -p "$D/.orig"
    # gen SEED OUT.json: three traces in an OTLP-JSON-like file (spans grouped by service, shuffled)
    gen() {
    python3 - "$1" "$2" <<'PY'
    import random, sys, json
    seed, out = int(sys.argv[1]), sys.argv[2]
    r = random.Random(seed)
    ops = r.sample(["GET /checkout", "POST /orders", "SELECT orders", "reserve stock", "charge card", "INSERT payments", "check fraud", "render receipt", "send email", "lookup user", "price cart", "SELECT stock"], 6)
    svc = r.sample(["gateway", "orders", "inventory", "payments", "ledger", "mailer"], 6)
    spans = []
    for k in range(3):
        t0 = 1748779200000 + k * 60000 + r.randint(0, 9) * 1000
        tid = "%032x" % r.getrandbits(128)
        ids = ["%016x" % r.getrandbits(64) for _ in range(6)]
        j = lambda: r.randint(0, 3)
        a = 36 + j(); b1 = 30 + j(); c1 = 25 + j()
        # role: (index, parent index or None, start offset, duration)
        plan = [(0, None, 0, 66 + j()), (1, 0, 5, a), (2, 0, 5, 50 + j()), (3, 2, 8, b1), (4, 0, 32, 30 + j()), (5, 4, 34, c1)]
        for i, p, st, du in plan:
            err = (k == 2 and i == 5)
            spans.append({"service": svc[i], "span": {"traceId": tid, "spanId": ids[i], "parentSpanId": ids[p] if p is not None else "",
                "name": ops[i], "kind": 2 if i == 0 else 1, "startTimeUnixNano": str((t0 + st) * 1000000),
                "endTimeUnixNano": str((t0 + st + du) * 1000000), "status": {"code": 2 if err else 1}}})
    r.shuffle(spans)
    res = []
    for s in sorted(set(x["service"] for x in spans)):
        res.append({"resource": {"attributes": [{"key": "service.name", "value": {"stringValue": s}}]},
                    "scopeSpans": [{"scope": {"name": "lab"}, "spans": [x["span"] for x in spans if x["service"] == s]}]})
    json.dump({"resourceSpans": res}, open(sys.argv[2], "w"), indent=1)
    PY
    }
    if [ ! -e "$D/.seeded" ]; then
      gen 11 "$D/.orig/traces.json"
      cp "$D/.orig/traces.json" "$D/traces.json"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: flatten
    title: Flatten a trace file with jq
    points: 34
    is_stateful: true
    description: |
      `/home/labuser/work/day-74/traces.json` holds three traces in the OpenTelemetry JSON layout: `resourceSpans` (one entry per service, the name is the `service.name` resource attribute) containing `scopeSpans`, containing `spans`. Times are nanoseconds since the epoch, written as strings. Write a `jq` filter `/home/labuser/work/day-74/flatten.jq` so that `jq -c -f flatten.jq traces.json` prints one JSON object per span with exactly these keys: `trace` (traceId), `span` (spanId), `parent` (the parent's spanId, or `null` for a root span whose `parentSpanId` is an empty string), `service` (the span's service name), `name`, `ms` (duration in whole milliseconds, rounded) and `error` (true when `status.code` is 2). The checker runs it on this file and on a different trace file.
    verification_script: |
      D=/home/labuser/work/day-74
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # gen SEED OUT.json: three traces in an OTLP-JSON-like file (spans grouped by service, shuffled)
      gen() {
      python3 - "$1" "$2" <<'PY'
      import random, sys, json
      seed, out = int(sys.argv[1]), sys.argv[2]
      r = random.Random(seed)
      ops = r.sample(["GET /checkout", "POST /orders", "SELECT orders", "reserve stock", "charge card", "INSERT payments", "check fraud", "render receipt", "send email", "lookup user", "price cart", "SELECT stock"], 6)
      svc = r.sample(["gateway", "orders", "inventory", "payments", "ledger", "mailer"], 6)
      spans = []
      for k in range(3):
          t0 = 1748779200000 + k * 60000 + r.randint(0, 9) * 1000
          tid = "%032x" % r.getrandbits(128)
          ids = ["%016x" % r.getrandbits(64) for _ in range(6)]
          j = lambda: r.randint(0, 3)
          a = 36 + j(); b1 = 30 + j(); c1 = 25 + j()
          # role: (index, parent index or None, start offset, duration)
          plan = [(0, None, 0, 66 + j()), (1, 0, 5, a), (2, 0, 5, 50 + j()), (3, 2, 8, b1), (4, 0, 32, 30 + j()), (5, 4, 34, c1)]
          for i, p, st, du in plan:
              err = (k == 2 and i == 5)
              spans.append({"service": svc[i], "span": {"traceId": tid, "spanId": ids[i], "parentSpanId": ids[p] if p is not None else "",
                  "name": ops[i], "kind": 2 if i == 0 else 1, "startTimeUnixNano": str((t0 + st) * 1000000),
                  "endTimeUnixNano": str((t0 + st + du) * 1000000), "status": {"code": 2 if err else 1}}})
      r.shuffle(spans)
      res = []
      for s in sorted(set(x["service"] for x in spans)):
          res.append({"resource": {"attributes": [{"key": "service.name", "value": {"stringValue": s}}]},
                      "scopeSpans": [{"scope": {"name": "lab"}, "spans": [x["span"] for x in spans if x["service"] == s]}]})
      json.dump({"resourceSpans": res}, open(sys.argv[2], "w"), indent=1)
      PY
      }
      # python reference helpers: ref KIND FILE [TRACE]
      ref() {
      python3 - "$@" <<'PY'
      import sys, json
      kind, f = sys.argv[1], sys.argv[2]
      spans = []
      for rs in json.load(open(f))["resourceSpans"]:
          svc = [a["value"]["stringValue"] for a in rs["resource"]["attributes"] if a["key"] == "service.name"][0]
          for ss in rs["scopeSpans"]:
              for s in ss["spans"]:
                  spans.append(dict(trace=s["traceId"], span=s["spanId"], parent=s["parentSpanId"] or None, service=svc, name=s["name"],
                                    st=round(int(s["startTimeUnixNano"]) / 1e6), en=round(int(s["endTimeUnixNano"]) / 1e6), error=s["status"]["code"] == 2))
      if kind == "flatten":
          for s in spans:
              print(json.dumps(dict(trace=s["trace"], span=s["span"], parent=s["parent"], service=s["service"], name=s["name"], ms=s["en"] - s["st"], error=s["error"]), sort_keys=True, separators=(",", ":")))
          sys.exit()
      tr = [s for s in spans if s["trace"] == sys.argv[3]]
      kids = lambda p: [s for s in tr if s["parent"] == p["span"]]
      if kind == "self":
          best = None
          for s in tr:
              cov, end = 0, None
              for c in sorted(kids(s), key=lambda c: c["st"]):
                  if end is None or c["st"] > end: cov += c["en"] - c["st"]; end = c["en"]
                  elif c["en"] > end: cov += c["en"] - end; end = c["en"]
              v = (-(s["en"] - s["st"] - cov), s["st"])
              if best is None or v < best[0]: best = (v, s["name"])
          print("%s\t%d" % (best[1], -best[0][0]))
      if kind == "path":
          cur = [s for s in tr if s["parent"] is None][0]
          while True:
              print(cur["name"])
              k = kids(cur)
              if not k: break
              cur = max(k, key=lambda c: c["en"])
      PY
      }
      gen 77 "$T/alt.json"
      traces() { jq -r '[.resourceSpans[].scopeSpans[].spans[].traceId] | unique[]' "$1"; }
      F=$D/flatten.jq
      [ -s "$F" ] || exit 1
      for f in "$T/alt.json" "$D/.orig/traces.json"; do
        ref flatten "$f" | LC_ALL=C sort > "$T/want"
        timeout 20 jq -c -f "$F" "$f" 2>/dev/null </dev/null | jq -S -c . | LC_ALL=C sort > "$T/got" || exit 1
        [ "$(wc -l < "$T/want")" = 18 ] || exit 1
        cmp -s "$T/got" "$T/want" || exit 1
      done
    hint_context: |
      Hint 1: Walk down the arrays: `.resourceSpans[] | ... | .scopeSpans[].spans[]`. Bind the service name before descending: `(.resource.attributes[] | select(.key == "service.name") | .value.stringValue) as $svc`.
      Hint 2: The nanosecond fields are strings, so convert with `tonumber`: `(((.endTimeUnixNano | tonumber) - (.startTimeUnixNano | tonumber)) / 1000000 | round)`.
      Hint 3: A root span has `parentSpanId == ""`; map it to `null` with `if .parentSpanId == "" then null else .parentSpanId end`. Build the object with `{trace: .traceId, span: .spanId, parent: ..., service: $svc, name: .name, ms: ..., error: (.status.code == 2)}`.
    explanation_context: |
      A trace is the story of one request: a tree of spans, each with a start, an end, a name, the service that ran it and a pointer to its parent. Exporters group spans by resource (the service), so the first job of any analysis is to flatten them into one row per span with the service attached. The check compares your output with a reference on a trace file you have never seen, with the keys exactly as specified, so a missing service, a duration in nanoseconds or an empty-string parent fails.
    solution_script: |
      cat > /home/labuser/work/day-74/flatten.jq <<'JQ'
      .resourceSpans[]
      | (.resource.attributes[] | select(.key == "service.name") | .value.stringValue) as $svc
      | .scopeSpans[].spans[]
      | {trace: .traceId, span: .spanId,
         parent: (if .parentSpanId == "" then null else .parentSpanId end),
         service: $svc, name: .name,
         ms: (((.endTimeUnixNano | tonumber) - (.startTimeUnixNano | tonumber)) / 1000000 | round),
         error: (.status.code == 2)}
      JQ
  - id_key: slowest
    title: Find where the time really goes
    points: 33
    is_stateful: true
    description: |
      The span with the longest duration is usually the root, which tells you nothing. What matters is **self time**: a span's duration minus the time covered by its children (the union of their intervals, so overlapping children are not counted twice). Write an executable script `/home/labuser/work/day-74/slowest.sh` used as `slowest.sh traces.json TRACE_ID` that prints `NAME<TAB>SELF_MS` for the span of that trace with the largest self time (on a tie, the one that started first). Durations are whole milliseconds. The script may use any tool in the lab, `python3` and `jq` included.
    verification_script: |
      D=/home/labuser/work/day-74
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # gen SEED OUT.json: three traces in an OTLP-JSON-like file (spans grouped by service, shuffled)
      gen() {
      python3 - "$1" "$2" <<'PY'
      import random, sys, json
      seed, out = int(sys.argv[1]), sys.argv[2]
      r = random.Random(seed)
      ops = r.sample(["GET /checkout", "POST /orders", "SELECT orders", "reserve stock", "charge card", "INSERT payments", "check fraud", "render receipt", "send email", "lookup user", "price cart", "SELECT stock"], 6)
      svc = r.sample(["gateway", "orders", "inventory", "payments", "ledger", "mailer"], 6)
      spans = []
      for k in range(3):
          t0 = 1748779200000 + k * 60000 + r.randint(0, 9) * 1000
          tid = "%032x" % r.getrandbits(128)
          ids = ["%016x" % r.getrandbits(64) for _ in range(6)]
          j = lambda: r.randint(0, 3)
          a = 36 + j(); b1 = 30 + j(); c1 = 25 + j()
          # role: (index, parent index or None, start offset, duration)
          plan = [(0, None, 0, 66 + j()), (1, 0, 5, a), (2, 0, 5, 50 + j()), (3, 2, 8, b1), (4, 0, 32, 30 + j()), (5, 4, 34, c1)]
          for i, p, st, du in plan:
              err = (k == 2 and i == 5)
              spans.append({"service": svc[i], "span": {"traceId": tid, "spanId": ids[i], "parentSpanId": ids[p] if p is not None else "",
                  "name": ops[i], "kind": 2 if i == 0 else 1, "startTimeUnixNano": str((t0 + st) * 1000000),
                  "endTimeUnixNano": str((t0 + st + du) * 1000000), "status": {"code": 2 if err else 1}}})
      r.shuffle(spans)
      res = []
      for s in sorted(set(x["service"] for x in spans)):
          res.append({"resource": {"attributes": [{"key": "service.name", "value": {"stringValue": s}}]},
                      "scopeSpans": [{"scope": {"name": "lab"}, "spans": [x["span"] for x in spans if x["service"] == s]}]})
      json.dump({"resourceSpans": res}, open(sys.argv[2], "w"), indent=1)
      PY
      }
      # python reference helpers: ref KIND FILE [TRACE]
      ref() {
      python3 - "$@" <<'PY'
      import sys, json
      kind, f = sys.argv[1], sys.argv[2]
      spans = []
      for rs in json.load(open(f))["resourceSpans"]:
          svc = [a["value"]["stringValue"] for a in rs["resource"]["attributes"] if a["key"] == "service.name"][0]
          for ss in rs["scopeSpans"]:
              for s in ss["spans"]:
                  spans.append(dict(trace=s["traceId"], span=s["spanId"], parent=s["parentSpanId"] or None, service=svc, name=s["name"],
                                    st=round(int(s["startTimeUnixNano"]) / 1e6), en=round(int(s["endTimeUnixNano"]) / 1e6), error=s["status"]["code"] == 2))
      if kind == "flatten":
          for s in spans:
              print(json.dumps(dict(trace=s["trace"], span=s["span"], parent=s["parent"], service=s["service"], name=s["name"], ms=s["en"] - s["st"], error=s["error"]), sort_keys=True, separators=(",", ":")))
          sys.exit()
      tr = [s for s in spans if s["trace"] == sys.argv[3]]
      kids = lambda p: [s for s in tr if s["parent"] == p["span"]]
      if kind == "self":
          best = None
          for s in tr:
              cov, end = 0, None
              for c in sorted(kids(s), key=lambda c: c["st"]):
                  if end is None or c["st"] > end: cov += c["en"] - c["st"]; end = c["en"]
                  elif c["en"] > end: cov += c["en"] - end; end = c["en"]
              v = (-(s["en"] - s["st"] - cov), s["st"])
              if best is None or v < best[0]: best = (v, s["name"])
          print("%s\t%d" % (best[1], -best[0][0]))
      if kind == "path":
          cur = [s for s in tr if s["parent"] is None][0]
          while True:
              print(cur["name"])
              k = kids(cur)
              if not k: break
              cur = max(k, key=lambda c: c["en"])
      PY
      }
      gen 77 "$T/alt.json"
      traces() { jq -r '[.resourceSpans[].scopeSpans[].spans[].traceId] | unique[]' "$1"; }
      S=$D/slowest.sh
      [ -s "$S" ] || exit 1
      n=0
      for f in "$T/alt.json" "$D/.orig/traces.json"; do
        for t in $(traces "$f"); do
          ref self "$f" "$t" > "$T/want"
          [ -s "$T/want" ] || exit 1
          timeout 20 bash "$S" "$f" "$t" > "$T/got" 2>/dev/null </dev/null || exit 1
          cmp -s "$T/got" "$T/want" || exit 1
          n=$((n+1))
        done
      done
      [ "$n" = 6 ]
    hint_context: |
      Hint 1: Group the spans of the trace by `parentSpanId` to find each span's children. Work in whole milliseconds: `round(int(ns) / 1e6)`.
      Hint 2: Self time = `end - start - covered`. For covered time sort the children by start and merge overlaps: add a child's whole length if it starts after the current end, otherwise only the part that extends past it.
      Hint 3: Pick the span with the largest self time with a key such as `(-self, start)` and `min`. Print with `printf "%s\t%d\n"`. Test it on every trace of `traces.json` and check that the answer is not the root.
    explanation_context: |
      Self time points at the code that is actually slow: the root includes everything below it, so it always looks guilty. A span that waits for ten children is slow only because of them; a leaf that runs 40 ms has nothing to blame but itself. Merging overlapping children matters for parallel calls: two calls running at the same time cover only the time they overlap once. The checker uses a trace file where the span names are shuffled, so the answer cannot be memorised.
    solution_script: |
      cat > /home/labuser/work/day-74/slowest.sh <<'SH'
      #!/bin/bash
      # usage: slowest.sh traces.json TRACE_ID -> "NAME<TAB>SELF_MS" of the span with the largest self time
      python3 - "$1" "$2" <<'PY'
      import sys, json
      spans = []
      for rs in json.load(open(sys.argv[1]))["resourceSpans"]:
          for ss in rs["scopeSpans"]:
              for s in ss["spans"]:
                  if s["traceId"] == sys.argv[2]:
                      spans.append((s["spanId"], s["parentSpanId"], s["name"], round(int(s["startTimeUnixNano"]) / 1e6), round(int(s["endTimeUnixNano"]) / 1e6)))
      best = None
      for sid, _, name, st, en in spans:
          covered, end = 0, None
          for c in sorted((x for x in spans if x[1] == sid), key=lambda x: x[3]):
              if end is None or c[3] > end:
                  covered += c[4] - c[3]; end = c[4]
              elif c[4] > end:
                  covered += c[4] - end; end = c[4]
          key = (-(en - st - covered), st)
          if best is None or key < best[0]:
              best = (key, name)
      print("%s\t%d" % (best[1], -best[0][0]))
      PY
      SH
      chmod +x /home/labuser/work/day-74/slowest.sh
  - id_key: critical-path
    title: Compute the critical path
    points: 33
    is_stateful: true
    description: |
      The critical path is the chain of spans that decided how long the request took: starting at the root, the next span is the child that **ends last**, and so on down to a span without children. Write an executable script `/home/labuser/work/day-74/critical-path.sh` used as `critical-path.sh traces.json TRACE_ID` that prints the names of the spans on that path, one per line, root first. An unknown trace id prints nothing.
    verification_script: |
      D=/home/labuser/work/day-74
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # gen SEED OUT.json: three traces in an OTLP-JSON-like file (spans grouped by service, shuffled)
      gen() {
      python3 - "$1" "$2" <<'PY'
      import random, sys, json
      seed, out = int(sys.argv[1]), sys.argv[2]
      r = random.Random(seed)
      ops = r.sample(["GET /checkout", "POST /orders", "SELECT orders", "reserve stock", "charge card", "INSERT payments", "check fraud", "render receipt", "send email", "lookup user", "price cart", "SELECT stock"], 6)
      svc = r.sample(["gateway", "orders", "inventory", "payments", "ledger", "mailer"], 6)
      spans = []
      for k in range(3):
          t0 = 1748779200000 + k * 60000 + r.randint(0, 9) * 1000
          tid = "%032x" % r.getrandbits(128)
          ids = ["%016x" % r.getrandbits(64) for _ in range(6)]
          j = lambda: r.randint(0, 3)
          a = 36 + j(); b1 = 30 + j(); c1 = 25 + j()
          # role: (index, parent index or None, start offset, duration)
          plan = [(0, None, 0, 66 + j()), (1, 0, 5, a), (2, 0, 5, 50 + j()), (3, 2, 8, b1), (4, 0, 32, 30 + j()), (5, 4, 34, c1)]
          for i, p, st, du in plan:
              err = (k == 2 and i == 5)
              spans.append({"service": svc[i], "span": {"traceId": tid, "spanId": ids[i], "parentSpanId": ids[p] if p is not None else "",
                  "name": ops[i], "kind": 2 if i == 0 else 1, "startTimeUnixNano": str((t0 + st) * 1000000),
                  "endTimeUnixNano": str((t0 + st + du) * 1000000), "status": {"code": 2 if err else 1}}})
      r.shuffle(spans)
      res = []
      for s in sorted(set(x["service"] for x in spans)):
          res.append({"resource": {"attributes": [{"key": "service.name", "value": {"stringValue": s}}]},
                      "scopeSpans": [{"scope": {"name": "lab"}, "spans": [x["span"] for x in spans if x["service"] == s]}]})
      json.dump({"resourceSpans": res}, open(sys.argv[2], "w"), indent=1)
      PY
      }
      # python reference helpers: ref KIND FILE [TRACE]
      ref() {
      python3 - "$@" <<'PY'
      import sys, json
      kind, f = sys.argv[1], sys.argv[2]
      spans = []
      for rs in json.load(open(f))["resourceSpans"]:
          svc = [a["value"]["stringValue"] for a in rs["resource"]["attributes"] if a["key"] == "service.name"][0]
          for ss in rs["scopeSpans"]:
              for s in ss["spans"]:
                  spans.append(dict(trace=s["traceId"], span=s["spanId"], parent=s["parentSpanId"] or None, service=svc, name=s["name"],
                                    st=round(int(s["startTimeUnixNano"]) / 1e6), en=round(int(s["endTimeUnixNano"]) / 1e6), error=s["status"]["code"] == 2))
      if kind == "flatten":
          for s in spans:
              print(json.dumps(dict(trace=s["trace"], span=s["span"], parent=s["parent"], service=s["service"], name=s["name"], ms=s["en"] - s["st"], error=s["error"]), sort_keys=True, separators=(",", ":")))
          sys.exit()
      tr = [s for s in spans if s["trace"] == sys.argv[3]]
      kids = lambda p: [s for s in tr if s["parent"] == p["span"]]
      if kind == "self":
          best = None
          for s in tr:
              cov, end = 0, None
              for c in sorted(kids(s), key=lambda c: c["st"]):
                  if end is None or c["st"] > end: cov += c["en"] - c["st"]; end = c["en"]
                  elif c["en"] > end: cov += c["en"] - end; end = c["en"]
              v = (-(s["en"] - s["st"] - cov), s["st"])
              if best is None or v < best[0]: best = (v, s["name"])
          print("%s\t%d" % (best[1], -best[0][0]))
      if kind == "path":
          cur = [s for s in tr if s["parent"] is None][0]
          while True:
              print(cur["name"])
              k = kids(cur)
              if not k: break
              cur = max(k, key=lambda c: c["en"])
      PY
      }
      gen 77 "$T/alt.json"
      traces() { jq -r '[.resourceSpans[].scopeSpans[].spans[].traceId] | unique[]' "$1"; }
      S=$D/critical-path.sh
      [ -s "$S" ] || exit 1
      n=0
      for f in "$T/alt.json" "$D/.orig/traces.json"; do
        for t in $(traces "$f"); do
          ref path "$f" "$t" > "$T/want"
          [ "$(wc -l < "$T/want")" = 3 ] || exit 1
          timeout 20 bash "$S" "$f" "$t" > "$T/got" 2>/dev/null </dev/null || exit 1
          cmp -s "$T/got" "$T/want" || exit 1
          n=$((n+1))
        done
      done
      # unknown trace id: nothing printed
      [ -z "$(timeout 20 bash "$S" "$T/alt.json" 00000000000000000000000000000000 2>/dev/null </dev/null)" ] && [ "$n" = 6 ]
    hint_context: |
      Hint 1: Find the root: the span of that trace whose `parentSpanId` is empty. Its children are the spans whose `parentSpanId` equals the root's `spanId`.
      Hint 2: Of several children, the one that matters is the one that finishes last (largest `endTimeUnixNano`), not the one with the longest duration: speeding up a child that already finished early changes nothing.
      Hint 3: Loop: print the current span's name, find its children, pick the one with the maximum end time, repeat until there are none. In python: `cur = max(kids, key=lambda s: int(s["endTimeUnixNano"]))`.
    explanation_context: |
      When calls run in parallel, the request waits for the slowest finisher. Shortening any other branch does not make the request faster; shortening a span on the critical path does. The longest child by duration is a classic wrong answer: it can start early and finish before a shorter sibling that started later. The check generates a trace in which these two differ.
    solution_script: |
      cat > /home/labuser/work/day-74/critical-path.sh <<'SH'
      #!/bin/bash
      # usage: critical-path.sh traces.json TRACE_ID -> span names from the root down, following the child that ends last
      python3 - "$1" "$2" <<'PY'
      import sys, json
      spans = []
      for rs in json.load(open(sys.argv[1]))["resourceSpans"]:
          for ss in rs["scopeSpans"]:
              for s in ss["spans"]:
                  if s["traceId"] == sys.argv[2]:
                      spans.append(s)
      roots = [s for s in spans if not s["parentSpanId"]]
      cur = roots[0] if roots else None
      while cur:
          print(cur["name"])
          kids = [s for s in spans if s["parentSpanId"] == cur["spanId"]]
          cur = max(kids, key=lambda s: int(s["endTimeUnixNano"])) if kids else None
      PY
      SH
      chmod +x /home/labuser/work/day-74/critical-path.sh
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
