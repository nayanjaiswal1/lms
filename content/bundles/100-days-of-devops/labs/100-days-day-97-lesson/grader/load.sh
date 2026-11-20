D=/home/labuser/work/day-97
curl -sf -m 2 http://127.0.0.1:18970/stats >/dev/null || { echo "the service is not running on port 18970 (run the setup again or restart the lab)"; exit 1; }
cd "$D" || exit 1
[ -f results.csv ] || { echo "results.csv not found: run your load.sh"; exit 1; }
served=$(curl -s http://127.0.0.1:18970/stats)
[ "${served:-0}" -ge 1000 ] || { echo "the service has only served $served requests: results.csv must come from a real load test (5 levels x at least 200 requests)"; exit 1; }
u=http://127.0.0.1:18970/
rate() { ab -q -n "$1" -c "$2" "$u" 2>/dev/null | awk '/^Requests per second/ {print $4}'; }
f1=$(rate 15 1); f16=$(rate 80 16)
python3 - "$f1" "$f16" <<'PY'
import csv, sys
def fail(m): print(m); sys.exit(1)
rows = list(csv.reader(open("results.csv")))
if rows[0] != ["concurrency", "rps", "p95_ms"]: fail("the header must be: concurrency,rps,p95_ms")
try: data = [(int(a), float(b), float(c)) for a, b, c in rows[1:]]
except Exception: fail("every row must be three numbers: concurrency,rps,p95_ms")
if [d[0] for d in data] != [1, 2, 4, 8, 16]: fail("measure exactly these concurrency levels, in order: 1 2 4 8 16")
r = {d[0]: d for d in data}
f1, f16 = float(sys.argv[1]), float(sys.argv[2])
if not 0.5 * f1 <= r[1][1] <= 1.5 * f1: fail("rps at concurrency 1 (%.1f) does not match what the service does now (%.1f)" % (r[1][1], f1))
if not 0.5 * f16 <= r[16][1] <= 1.5 * f16: fail("rps at concurrency 16 (%.1f) does not match what the service does now (%.1f)" % (r[16][1], f16))
if r[2][1] < 1.5 * r[1][1]: fail("rps at concurrency 2 should be much higher than at concurrency 1: check the numbers")
if r[16][2] < 2 * r[1][2]: fail("p95 at concurrency 16 should be much larger than at concurrency 1 (queueing): is the column the 95%% latency in ms?")
PY
