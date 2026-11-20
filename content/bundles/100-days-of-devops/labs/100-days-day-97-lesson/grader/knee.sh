D=/home/labuser/work/day-97
curl -sf -m 2 http://127.0.0.1:18970/stats >/dev/null || { echo "the service is not running on port 18970 (run the setup again or restart the lab)"; exit 1; }
cd "$D" || exit 1
[ -f results.csv ] && [ -f knee.txt ] || { echo "results.csv and knee.txt are needed"; exit 1; }
python3 - <<'PY'
import csv, sys
def fail(m): print(m); sys.exit(1)
data = [(int(a), float(b)) for a, b, c in list(csv.reader(open("results.csv")))[1:]]
mx = max(r for _, r in data)
knee = next(c for c, r in data if r >= 0.75 * mx)
kv = dict(l.strip().split("=", 1) for l in open("knee.txt") if "=" in l)
if kv.get("knee_concurrency") != str(knee): fail("knee_concurrency is wrong: the knee is the smallest concurrency whose throughput is within 25 percent of the maximum")
if knee != 4: fail("your results.csv gives a knee of %d, but the real knee of this service is 4: measure again" % knee)
try: got = float(kv["max_rps"])
except Exception: fail("knee.txt needs a line max_rps=<number>")
if abs(got - mx) > 0.05 * mx: fail("max_rps must be the highest rps of results.csv (about %.0f)" % mx)
PY
