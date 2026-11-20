R=secrets-lab; D=/home/labuser/work/day-50
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/actions/variables | jq -e 'any(.[]; .name=="REGION" and (.data // .value)=="eu-west-1")' >/dev/null || { echo "the variable REGION with the value eu-west-1 does not exist"; exit 1; }
F=.gitea/workflows/show-vars.yml
[ -f $F ] || { echo "cannot read $F"; exit 1; }
grep -q 'vars.REGION' $F || { echo "use the vars context: \${{ vars.REGION }}"; exit 1; }
grep -q 'eu-west-1' $F && { echo "do not type the value in the workflow: read it from vars"; exit 1; }
python3 - <<'PY' || exit 1
import yaml, re, sys
d = yaml.safe_load(open(".gitea/workflows/show-vars.yml")); ok = False
def vmap(e): return {k for k, v in (e or {}).items() if "vars.REGION" in str(v)}
for s in d["jobs"]["show"]["steps"]:
    names = vmap(d.get("env")) | vmap(d["jobs"]["show"].get("env")) | vmap(s.get("env"))
    for line in str(s.get("run", "")).splitlines():
        line = re.sub(r"(^|\s)#.*", "", line)
        if "region=" in line and (re.search(r"\$\{\{\s*vars\.REGION\s*\}\}", line) or any(re.search(r"\$\{?%s\b" % n, line) for n in names)): ok = True
if not ok: print("the line that prints region= must take the value from vars.REGION (directly or through an env variable)"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("show-vars.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green show-vars.yml run for the latest commit: push and wait"; exit 1; }
ci-logs $R show | grep -q "^region=eu-west-1$" || { echo "the log must show: region=eu-west-1"; exit 1; }
