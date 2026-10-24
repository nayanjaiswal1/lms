---
kind: lesson
id_key: 100-days/day-73/lesson
course: 100-days-of-devops
section: day-73-structured-logging
section_title: "Day 73: Structured logging"
section_position: 87
title: "Day 73: JSON logs, schemas and request ids"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-obs:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-73
    mkdir -p "$D/.orig"
    # gen SEED OUTDIR: three service logs (JSONL) with 14 interleaved requests, some events at identical timestamps
    gen() {
    python3 - "$1" "$2" <<'PY'
    import random, sys, json, os
    seed, out = int(sys.argv[1]), sys.argv[2]
    os.makedirs(out, exist_ok=True)
    r = random.Random(seed)
    ev = {"gateway": [], "orders": [], "payments": []}
    def ts(ms): return "2025-06-01T12:%02d:%02d.%03dZ" % (ms // 60000 % 60, ms // 1000 % 60, ms % 1000)
    t = 0
    for k in range(14):
        t += r.randint(5, 400)
        rid = "%016x" % r.getrandbits(64)
        a, b, c, d = t, t + r.randint(0, 30), t + r.randint(30, 60), t + r.randint(60, 90)
        ev["gateway"].append((a, "request received", rid)); ev["orders"].append((b, "order validated", rid))
        ev["payments"].append((c, "charge authorized" if r.random() < 0.8 else "charge declined", rid))
        ev["gateway"].append((d if r.random() < 0.7 else c, "response sent", rid))
        if r.random() < 0.3: ev["orders"].append((c, "stock reserved", rid))
    for s in ev:
        ev[s].append((0, "service started", None))
        lines = []
        for ms, m, rid in sorted(ev[s]):
            o = {"ts": ts(ms), "level": "INFO", "service": s, "msg": m}
            if rid: o["request_id"] = rid
            lines.append(json.dumps(o, separators=(",", ":")))
        open("%s/%s.jsonl" % (out, s), "w").write("\n".join(lines) + "\n")
    PY
    }
    if [ ! -e "$D/.seeded" ]; then
      gen 5 "$D/.orig"
      cp "$D"/.orig/*.jsonl "$D/"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: emit
    title: Emit JSON log lines safely
    points: 25
    is_stateful: true
    description: |
      Write an executable script `/home/labuser/work/day-73/emit.sh` used as `emit.sh LEVEL MSG [key=value ...]`. It prints exactly one line of JSON on stdout with the keys `ts` (current UTC time as `YYYY-MM-DDTHH:MM:SSZ`), `level` (LEVEL in upper case; accepted values DEBUG, INFO, WARN, ERROR in any letter case), `msg`, and one extra string key for every `key=value` argument (split at the first `=`). For an unknown level it prints nothing on stdout, writes a complaint to stderr and exits non-zero. Messages may contain quotes, backslashes, tabs, braces, accents and even newlines; the output must still be one valid JSON line that decodes back to the same message.
    verification_script: |
      D=/home/labuser/work/day-73
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      S=$D/emit.sh
      [ -s "$S" ] || exit 1
      run() { timeout 10 bash "$S" "$@" 2>/dev/null </dev/null; }
      out=$(run info 'plain message') || exit 1
      [ "$(wc -l <<<"$out")" = 1 ] || exit 1
      jq -e '(keys|sort)==["level","msg","ts"] and .level=="INFO" and .msg=="plain message"' <<<"$out" >/dev/null || exit 1
      ts=$(jq -r .ts <<<"$out")
      grep -qE '^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$' <<<"$ts" || exit 1
      now=$(date -u +%s); then=$(date -u -d "$ts" +%s) || exit 1
      [ $((now - then)) -ge -5 ] && [ $((now - then)) -le 120 ] || exit 1
      # characters that break hand-built JSON
      msg=$'say "hi" \\ back\ttab caf\xc3\xa9 {braces} %s \\n'
      out=$(run ERROR "$msg" user=bob attempts=3 'url=http://x/?a=b&c=d') || exit 1
      [ "$(wc -l <<<"$out")" = 1 ] || exit 1
      jq -e --arg m "$msg" '.level=="ERROR" and .msg==$m and .user=="bob" and .attempts=="3" and .url=="http://x/?a=b&c=d"' <<<"$out" >/dev/null || exit 1
      # a message with a real newline still gives one line of output
      out=$(run Warn $'line one\nline two') || exit 1
      [ "$(wc -l <<<"$out")" = 1 ] || exit 1
      jq -e '.level=="WARN" and .msg=="line one\nline two"' <<<"$out" >/dev/null || exit 1
      # unknown level: non-zero and nothing on stdout
      out=$(run LOUD 'x'); rc=$?
      [ "$rc" -ne 0 ] && [ -z "$out" ]
    hint_context: |
      Hint 1: Do not build JSON with `printf`/`echo`: one quote in the message breaks it. Let `jq` do the escaping.
      Hint 2: `jq -nc --arg msg "$msg" '{msg: $msg}'` builds an object with a correctly escaped string. `--arg` always passes strings.
      Hint 3: For the extra fields use `--args` and `$ARGS.positional`: `jq -nc ... '{ts:$ts,level:$level,msg:$msg} + ($ARGS.positional | map(index("=") as $i | {key: .[:$i], value: .[$i+1:]}) | from_entries)' --args "$@"`. Upper-case the level with `tr a-z A-Z` and check it with `case`.
    explanation_context: |
      Structured logging means every line is a parseable record, and the only safe way to produce JSON is a real encoder. String concatenation produces a broken line the first time a message contains a double quote, and one broken line can hide the very event you needed. The check feeds your script quotes, backslashes, tabs, accents and a message with a real newline, then decodes the output and compares the message character for character. It also requires a non-zero exit for a bad level, because a logger that silently accepts any level produces data you cannot filter.
    solution_script: |
      cat > /home/labuser/work/day-73/emit.sh <<'SH'
      #!/bin/bash
      # usage: emit.sh LEVEL MSG [key=value ...]  -> one JSON log line on stdout
      lvl=$(printf '%s' "${1:-}" | tr a-z A-Z)
      case "$lvl" in DEBUG|INFO|WARN|ERROR) ;; *) echo "emit.sh: bad level '${1:-}'" >&2; exit 2 ;; esac
      msg=${2:-}
      shift 2 || shift $#
      jq -nc --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg level "$lvl" --arg msg "$msg" \
        '{ts: $ts, level: $level, msg: $msg} + ($ARGS.positional | map(index("=") as $i | {key: .[:$i], value: .[$i+1:]}) | from_entries)' --args "$@"
      SH
      chmod +x /home/labuser/work/day-73/emit.sh
  - id_key: schema
    title: Enforce a log schema with jq
    points: 25
    is_stateful: true
    description: |
      Write a `jq` program in `/home/labuser/work/day-73/schema.jq` that, when run as `jq -e -f schema.jq` on one log record, succeeds only if the record is valid. Rules: the record is an object; `ts` is a string in the form `YYYY-MM-DDTHH:MM:SSZ`, optionally with fractional seconds (`...SS.123Z`); `level` is exactly one of `DEBUG`, `INFO`, `WARN`, `ERROR`; `msg` is a non-empty string; `request_id` is a string of exactly 16 lowercase hex characters; if `duration_ms` is present it is a number that is not negative. Extra fields are allowed. The checker runs your program on valid and invalid records of many kinds.
    verification_script: |
      D=/home/labuser/work/day-73
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      F=$D/schema.jq
      [ -s "$F" ] || exit 1
      ok() { jq -e -f "$F" <<<"$1" >/dev/null 2>&1; }
      good=(
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00.123Z","level":"ERROR","msg":"db down","request_id":"fedcba9876543210","duration_ms":12.5,"user":"bob"}'
       '{"ts":"2030-12-31T23:59:59Z","level":"DEBUG","msg":"x","request_id":"00000000000000ff","duration_ms":0}'
       '{"ts":"2025-06-01T12:00:00Z","level":"WARN","msg":"slow","request_id":"aaaaaaaaaaaaaaaa"}'
      )
      bad=(
       '{"level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00Z","msg":"ok","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"info","msg":"ok","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"FATAL","msg":"ok","request_id":"0123456789abcdef"}'
       '{"ts":1748779200,"level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01 12:00:00","level":"INFO","msg":"ok","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"","request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":42,"request_id":"0123456789abcdef"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789ABCDEF"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"abc"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":12345678}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789abcdef","duration_ms":"12"}'
       '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ok","request_id":"0123456789abcdef","duration_ms":-1}'
       '"just a string"'
       '[1,2,3]'
      )
      for l in "${good[@]}"; do ok "$l" || exit 1; done
      for l in "${bad[@]}"; do ok "$l" && exit 1; done
      exit 0
    hint_context: |
      Hint 1: `jq -e` exits 0 only if the last output is not `false` or `null`. Your program should be one boolean expression made of conditions joined by `and`.
      Hint 2: Check types before using them: `(.ts | type == "string" and test("^[0-9]{4}-..."))`. The level check can be `.level | IN("DEBUG","INFO","WARN","ERROR")`. In a regex inside a jq string a literal dot is `\\.`.
      Hint 3: An optional field: `(has("duration_ms") | not) or (.duration_ms | type == "number" and . >= 0)`. Start with `type == "object"` so strings and arrays are rejected.
    explanation_context: |
      A schema turns "logs are JSON" into a contract the pipeline can enforce: a service that logs a lower-case level, a numeric request id or an empty message gets caught in CI instead of confusing a dashboard six months later. Checking only that fields exist is not enough; the values need a shape. The checker runs seventeen invalid records, each broken in a different way, against your program, so a filter that only tests for key presence fails.
    solution_script: |
      cat > /home/labuser/work/day-73/schema.jq <<'JQ'
      type == "object"
      and (.ts | type == "string" and test("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?Z$"))
      and (.level | IN("DEBUG", "INFO", "WARN", "ERROR"))
      and (.msg | type == "string" and length > 0)
      and (.request_id | type == "string" and test("^[0-9a-f]{16}$"))
      and ((has("duration_ms") | not) or (.duration_ms | type == "number" and . >= 0))
      JQ
  - id_key: request-id
    title: Generate and propagate a request id
    points: 25
    is_stateful: true
    description: |
      Write an executable script `/home/labuser/work/day-73/request-id.sh` that prints one request id to stdout. If the environment variable `REQUEST_ID` is set and is exactly 16 lowercase hex characters, print it unchanged (an upstream service already assigned one). In every other case (unset, empty or malformed) print a fresh random id of 16 lowercase hex characters. A malformed incoming value must never be echoed back.
    verification_script: |
      D=/home/labuser/work/day-73
      S=$D/request-id.sh
      [ -s "$S" ] || exit 1
      run() { env -u REQUEST_ID "$@" timeout 10 bash "$S" 2>/dev/null </dev/null; }
      ids=$(for i in $(seq 1 20); do env -u REQUEST_ID timeout 10 bash "$S" 2>/dev/null </dev/null; done)
      [ "$(grep -cE '^[0-9a-f]{16}$' <<<"$ids")" = 20 ] || exit 1
      [ "$(sort -u <<<"$ids" | wc -l)" -ge 19 ] || exit 1
      [ "$(REQUEST_ID=deadbeefdeadbeef timeout 10 bash "$S" 2>/dev/null </dev/null)" = deadbeefdeadbeef ] || exit 1
      [ "$(REQUEST_ID=0123456789abcdef timeout 10 bash "$S" 2>/dev/null </dev/null)" = 0123456789abcdef ] || exit 1
      # an empty or malformed incoming id is never trusted or echoed
      for bad in '' 'abc' 'ABCDEF0123456789' '0123456789abcdef0' 'a"}{"x":"y' '../../etc/passwd1'; do
        got=$(REQUEST_ID="$bad" timeout 10 bash "$S" 2>/dev/null </dev/null)
        grep -qE '^[0-9a-f]{16}$' <<<"$got" || exit 1
        [ "$got" != "$bad" ] || exit 1
      done
      exit 0
    hint_context: |
      Hint 1: Test the variable with a bash regex: `[[ "${REQUEST_ID:-}" =~ ^[0-9a-f]{16}$ ]]`.
      Hint 2: Eight random bytes in hex are 16 characters: `od -An -N8 -tx1 /dev/urandom | tr -d ' \n'` (or `head -c8 /dev/urandom | xxd -p`).
      Hint 3: `if [[ ... ]]; then printf '%s\n' "$REQUEST_ID"; else <generate>; echo; fi`.
    explanation_context: |
      One id attached to a request at the edge and copied into every log line it causes is what lets you follow it across services. A service that receives an id keeps it, otherwise it creates one. Incoming headers are user input: accepting any string would let a caller forge ids or inject quotes and newlines into your logs, so only the expected shape is trusted. The check calls your script twenty times to see that ids differ, then with valid and hostile values.
    solution_script: |
      cat > /home/labuser/work/day-73/request-id.sh <<'SH'
      #!/bin/bash
      # prints the incoming REQUEST_ID if it is 16 lowercase hex characters, otherwise a fresh one
      if [[ "${REQUEST_ID:-}" =~ ^[0-9a-f]{16}$ ]]; then
        printf '%s\n' "$REQUEST_ID"
      else
        od -An -N8 -tx1 /dev/urandom | tr -d ' \n'; echo
      fi
      SH
      chmod +x /home/labuser/work/day-73/request-id.sh
  - id_key: trace
    title: Follow one request across services
    points: 25
    is_stateful: true
    description: |
      Three services logged into `/home/labuser/work/day-73/gateway.jsonl`, `orders.jsonl` and `payments.jsonl`. Write an executable script `/home/labuser/work/day-73/trace-request.sh REQUEST_ID` that reads every `*.jsonl` file in the directory named by the environment variable `LOGDIR` (default `/home/labuser/work/day-73`) and prints one line `TS<TAB>SERVICE<TAB>MSG` for every event whose `request_id` equals REQUEST_ID, ordered by `ts`, then by `service`, then by `msg`. Events without a `request_id` are ignored, and an unknown id prints nothing. The checker points `LOGDIR` at logs you have not seen.
    verification_script: |
      D=/home/labuser/work/day-73
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # gen SEED OUTDIR: three service logs (JSONL) with 14 interleaved requests, some events at identical timestamps
      gen() {
      python3 - "$1" "$2" <<'PY'
      import random, sys, json, os
      seed, out = int(sys.argv[1]), sys.argv[2]
      os.makedirs(out, exist_ok=True)
      r = random.Random(seed)
      ev = {"gateway": [], "orders": [], "payments": []}
      def ts(ms): return "2025-06-01T12:%02d:%02d.%03dZ" % (ms // 60000 % 60, ms // 1000 % 60, ms % 1000)
      t = 0
      for k in range(14):
          t += r.randint(5, 400)
          rid = "%016x" % r.getrandbits(64)
          a, b, c, d = t, t + r.randint(0, 30), t + r.randint(30, 60), t + r.randint(60, 90)
          ev["gateway"].append((a, "request received", rid)); ev["orders"].append((b, "order validated", rid))
          ev["payments"].append((c, "charge authorized" if r.random() < 0.8 else "charge declined", rid))
          ev["gateway"].append((d if r.random() < 0.7 else c, "response sent", rid))
          if r.random() < 0.3: ev["orders"].append((c, "stock reserved", rid))
      for s in ev:
          ev[s].append((0, "service started", None))
          lines = []
          for ms, m, rid in sorted(ev[s]):
              o = {"ts": ts(ms), "level": "INFO", "service": s, "msg": m}
              if rid: o["request_id"] = rid
              lines.append(json.dumps(o, separators=(",", ":")))
          open("%s/%s.jsonl" % (out, s), "w").write("\n".join(lines) + "\n")
      PY
      }
      S=$D/trace-request.sh
      [ -s "$S" ] || exit 1
      gen 41 "$T/alt"
      ref() { python3 - "$1" "$2" <<'PY'
      import sys, json, glob
      rows = []
      for f in glob.glob(sys.argv[1] + "/*.jsonl"):
          for l in open(f):
              o = json.loads(l)
              if o.get("request_id") == sys.argv[2]:
                  rows.append((o["ts"], o["service"], o["msg"]))
      for r in sorted(rows): print("\t".join(r))
      PY
      }
      n=0
      for dir in "$T/alt" "$D/.orig"; do
        for id in $(cat "$dir"/*.jsonl | jq -r '.request_id // empty' | sort -u | head -6); do
          ref "$dir" "$id" > "$T/want"
          [ -s "$T/want" ] || exit 1
          LOGDIR=$dir timeout 10 bash "$S" "$id" > "$T/got" 2>/dev/null </dev/null || exit 1
          cmp -s "$T/got" "$T/want" || exit 1
          n=$((n+1))
        done
      done
      # an id that appears nowhere prints nothing
      [ -z "$(LOGDIR=$T/alt timeout 10 bash "$S" ffffffffffffffff 2>/dev/null </dev/null)" ] || exit 1
      # default directory is the day directory (lab data)
      id=$(jq -r '.request_id // empty' "$D/.orig/gateway.jsonl" | head -1)
      ref "$D/.orig" "$id" > "$T/want"
      env -u LOGDIR timeout 10 bash "$S" "$id" > "$T/got" 2>/dev/null </dev/null && cmp -s "$T/got" "$T/want" && [ "$n" -ge 10 ]
    hint_context: |
      Hint 1: `jq -s` reads all input records into one array, even from several files. Then `select(.request_id == $id)` keeps one request; events without the key give `null` and do not match.
      Hint 2: `sort_by([.ts, .service, .msg])` orders by several keys. `@tsv` turns an array into a tab separated line.
      Hint 3: `jq -rs --arg id "$1" '[.[] | select(.request_id == $id)] | sort_by([.ts, .service, .msg])[] | [.ts, .service, .msg] | @tsv' "${LOGDIR:-/home/labuser/work/day-73}"/*.jsonl`.
    explanation_context: |
      With a shared request id, the three logs become one story: gateway received, orders validated, payments authorised, gateway answered. Searching by the id with `grep` also hits any line that mentions the id in a message and mis-orders events from different files; filtering on the field and sorting on the timestamp does not. Events with identical timestamps need a deterministic tie-break, which is why the service and message are part of the sort key.
    solution_script: |
      cat > /home/labuser/work/day-73/trace-request.sh <<'SH'
      #!/bin/bash
      # usage: trace-request.sh REQUEST_ID  (logs in $LOGDIR, default: this directory)
      dir=${LOGDIR:-/home/labuser/work/day-73}
      jq -rs --arg id "$1" '[.[] | select(.request_id == $id)] | sort_by([.ts, .service, .msg])[] | [.ts, .service, .msg] | @tsv' "$dir"/*.jsonl
      SH
      chmod +x /home/labuser/work/day-73/trace-request.sh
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
