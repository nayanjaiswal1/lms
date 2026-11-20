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
