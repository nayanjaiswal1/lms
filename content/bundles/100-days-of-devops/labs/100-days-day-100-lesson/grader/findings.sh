D=/home/labuser/work/day-100
export PORT=18991
errs() { grep -E ' [0-9]+$' "$D/logs/app.log" 2>/dev/null | awk '$4 >= 500 {print}'; }
cd "$D" || exit 1
[ -f findings.txt ] || { echo "findings.txt not found"; exit 1; }
python3 - <<'PY'
import re, sys
def fail(m): print(m); sys.exit(1)
bad = []
for l in open("logs/app.log"):
    m = re.match(r"^(\S+)T(\d\d:\d\d:\d\d)Z (\S+) (\S+) (\d{3})$", l.strip())
    if m and int(m.group(5)) >= 500: bad.append((m.group(2), m.group(4)))
if not bad: fail("no failed requests in logs/app.log yet: wait a few seconds")
first = bad[0][0]
kv = dict(l.strip().split("=", 1) for l in open("findings.txt") if "=" in l)
if kv.get("first_error") != first: fail("first_error is the time (HH:MM:SS, UTC) of the first response with a 5xx status in logs/app.log")
paths = {p.split("?")[0] for _, p in bad}
if kv.get("bad_endpoint") != sorted(paths)[0] or len(paths) != 1: fail("bad_endpoint is the one path whose requests fail (for example /something)")
qs = [int(re.search(r"qty=(\d+)", p).group(1)) for _, p in bad]
trig = "qty_over_10" if all(q > 10 for q in qs) else "unknown"
if kv.get("trigger") not in ("qty_over_10", "every_request", "random"): fail("trigger must be one of: qty_over_10, every_request, random")
if kv.get("trigger") != trig: fail("trigger is wrong: compare the quantities of the failed requests with the ones that succeeded")
dep = [l.split() for l in open("deploy.log")]
if kv.get("culprit_release") != "1.2.0": fail("culprit_release is wrong: which release was deployed right when the failures started? (see deploy.log)")
PY
