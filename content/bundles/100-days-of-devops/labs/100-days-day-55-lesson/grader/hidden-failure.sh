R=broken-pipe; D=/home/labuser/work/day-55
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, re, sys
d = yaml.safe_load(open(".gitea/workflows/tests.yml"))
txt = [str((((d.get("defaults") or {}).get("run")) or {}).get("shell", ""))]
for j in (d.get("jobs") or {}).values():
    txt.append(str((((j.get("defaults") or {}).get("run")) or {}).get("shell", "")))
    for s in j.get("steps") or []: txt += [str(s.get("shell", "")), re.sub(r"(^|\s)#.*", "", str(s.get("run", "")))]
if not any("pipefail" in t for t in txt): print("tests.yml does not enable pipefail (a shell: setting or set -o pipefail in the step script): a failing test must fail the step"); sys.exit(1)
PY
grep -q 'tee' .gitea/workflows/tests.yml && grep -q 'run-tests.sh' .gitea/workflows/tests.yml || { echo "keep running ./run-tests.sh | tee test.log in tests.yml (fix the shell options, do not remove the pipe)"; exit 1; }
grep -qE '\|\|[[:space:]]*(true|:)' .gitea/workflows/tests.yml && { echo "do not hide the exit status with || true"; exit 1; }
cmp -s run-tests.sh $D/.orig/run-tests.sh || { echo "run-tests.sh was changed: fix the library, not the tests"; exit 1; }
[ "$(bash -c 'source ./lib.sh; double 4')" = 8 ] || { echo "double 4 must give 8"; exit 1; }
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("tests.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green tests.yml run for the latest commit: push and wait"; exit 1; }
LOG=$(ci-logs $R unit)
echo "$LOG" | grep -q "^PASS double$" && echo "$LOG" | grep -q "^0 failed$" || { echo "the log must show PASS double and 0 failed"; exit 1; }
