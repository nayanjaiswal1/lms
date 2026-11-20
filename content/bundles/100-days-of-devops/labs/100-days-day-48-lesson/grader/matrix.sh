R=matrix-lab; D=/home/labuser/work/day-48
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/matrix.yml"))
except Exception: print("cannot read .gitea/workflows/matrix.yml"); sys.exit(1)
m = ((d.get("jobs") or {}).get("test") or {}).get("strategy", {}).get("matrix")
if not m: print("job test needs strategy: matrix:"); sys.exit(1)
if not {"tz", "mode"} <= set(m.keys()): print("name the matrix keys tz and mode"); sys.exit(1)
if sorted(m["tz"]) != sorted(["UTC", "Asia/Kolkata", "America/New_York"]) or sorted(m["mode"]) != ["fast", "strict"]: print("tz and mode need exactly the listed values"); sys.exit(1)
if not any(e.get("tz") == "America/New_York" and e.get("mode") == "strict" for e in m.get("exclude", [])): print("exclude America/New_York + strict"); sys.exit(1)
if not any(e.get("tz") == "Pacific/Auckland" and e.get("mode") == "fast" for e in m.get("include", [])): print("include Pacific/Auckland + fast"); sys.exit(1)
PY
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("matrix.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished matrix.yml run for the latest commit: push and wait (ci-status matrix-lab)"; exit 1; }
GOT=$(echo "$J" | jq -r '[.runs[]|select(.path|test("matrix.yml"))|.jobs[].name]|map(gsub(" ";""))|unique|join(",")')
WANT="test(fast,America/New_York),test(fast,Asia/Kolkata),test(fast,Pacific/Auckland),test(fast,UTC),test(strict,Asia/Kolkata),test(strict,UTC)"
[ "$GOT" = "$WANT" ] || { echo "the six jobs are wrong. Got: $GOT"; exit 1; }
for tz in UTC Asia/Kolkata; do
  ci-logs $R "test (fast, $tz)" | grep -q "check tz=$tz mode=fast" || { echo "job test (fast, $tz) does not run ./check.sh with TZ and MODE from the matrix"; exit 1; }
done
