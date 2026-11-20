D=/home/labuser/work/day-97
curl -sf -m 2 http://127.0.0.1:18970/stats >/dev/null || { echo "the service is not running on port 18970 (run the setup again or restart the lab)"; exit 1; }
cd "$D" || exit 1
[ -f results.csv ] && [ -f plan.txt ] || { echo "results.csv and plan.txt are needed"; exit 1; }
python3 - <<'PY'
import csv, math, sys
def fail(m): print(m); sys.exit(1)
mx = max(float(b) for a, b, c in list(csv.reader(open("results.csv")))[1:])
kv = dict(l.strip().split("=", 1) for l in open("plan.txt") if "=" in l)
want = math.ceil(300 / (mx * 0.7))
if kv.get("instances") != str(want): fail("instances is wrong: peak 300 rps, run each instance at no more than 70 percent of its measured maximum (%.0f rps), round up" % mx)
if not 4 <= want <= 6: fail("your measured maximum looks wrong: this service handles about 100 rps per instance, so the plan should be 4 to 6 instances")
if kv.get("headroom_percent") != "30": fail("add the line headroom_percent=30")
PY
