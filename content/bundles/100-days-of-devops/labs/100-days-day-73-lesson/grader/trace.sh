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
