R=broken-pipe; D=/home/labuser/work/day-55
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
OUT=$(actionlint -no-color .gitea/workflows/build.yml 2>&1) || { echo "actionlint still reports problems:"; echo "$OUT" | head -8; exit 1; }
python3 - <<'PY' || exit 1
import yaml, sys
d = yaml.safe_load(open(".gitea/workflows/build.yml")); j = d["jobs"]
for n in ("lint", "test", "package"):
    if n not in j: print("job %s is missing: do not remove jobs" % n); sys.exit(1)
def needs(n):
    x = j[n].get("needs", []); return [x] if isinstance(x, str) else x
if needs("test") != ["lint"] or needs("package") != ["test"]: print("test must need lint and package must need test"); sys.exit(1)
m = j["test"].get("strategy", {}).get("matrix", {}).get("mode")
if sorted(m or []) != ["fast", "slow"]: print("test needs the matrix mode: [fast, slow]"); sys.exit(1)
import re
if "shellcheck" not in re.sub(r"(^|\s)#.*", "", " ".join(str(s.get("run", "")) for s in j["lint"].get("steps", []))): print("job lint must still run shellcheck"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("build.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green build.yml run for the latest commit: push and wait (ci-status broken-pipe)"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.path|test("build.yml"))|.jobs[].name]|(index("lint")!=null) and (index("test (fast)")!=null) and (index("test (slow)")!=null) and (index("package")!=null)' >/dev/null || { echo "the run must contain the jobs lint, test (fast), test (slow) and package"; exit 1; }
for m in fast slow; do ci-logs $R "test ($m)" | grep -q "^mode=$m$" || { echo "job test ($m) must print mode=$m"; exit 1; }; done
