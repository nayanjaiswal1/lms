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
