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
