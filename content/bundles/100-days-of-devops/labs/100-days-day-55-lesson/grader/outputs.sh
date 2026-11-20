R=broken-pipe; D=/home/labuser/work/day-55
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
grep -q '1\.2\.3' .gitea/workflows/deploy.yml && { echo "do not type the version in the workflow: read it from the VERSION file"; exit 1; }
python3 - <<'PY' || exit 1
import yaml, sys
d = yaml.safe_load(open(".gitea/workflows/deploy.yml")); j = d["jobs"]
o = (j.get("version") or {}).get("outputs") or {}
if "steps.v.outputs.version" not in str(o.get("version", "")): print("job version needs outputs: version: ${{ steps.v.outputs.version }}"); sys.exit(1)
st = [s for s in j["version"]["steps"] if s.get("id") == "v"]
if not st or "GITHUB_OUTPUT" not in st[0].get("run", ""): print("step v must write to $GITHUB_OUTPUT"); sys.exit(1)
if "needs.version.outputs.version" not in str(j["deploy"]["steps"]): print("deploy must read needs.version.outputs.version"); sys.exit(1)
import re
ok = False
for s in j["deploy"]["steps"]:
    names = [k for k, v in (s.get("env") or {}).items() if "needs.version.outputs.version" in str(v)]
    for line in str(s.get("run", "")).splitlines():
        line = re.sub(r"(^|\s)#.*", "", line)
        if "deploying" in line and ("needs.version.outputs.version" in line or any(re.search(r"\$\{?%s\b" % n, line) for n in names)): ok = True
if not ok: print("the deploying line must print the version it got from needs.version.outputs.version"); sys.exit(1)
PY
[ "$(cat VERSION)" = 1.2.3 ] || { echo "VERSION must stay 1.2.3"; exit 1; }
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("deploy.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green deploy.yml run for the latest commit: push and wait"; exit 1; }
ci-logs $R deploy | grep -q "^deploying release-1.2.3$" || { echo "the deploy job must print: deploying release-1.2.3"; exit 1; }
