R=secure-pipe; D=/home/labuser/work/day-52
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
d = yaml.safe_load(open(".gitea/workflows/build.yml"))
perm = d.get("permissions")
if not isinstance(perm, dict) or perm.get("contents") != "read" or any(v == "write" for v in perm.values()): print("set permissions: contents: read at the top level and grant nothing with write"); sys.exit(1)
steps = d["jobs"]["build"]["steps"]; s = [x for x in steps if x.get("name") == "token-check"]
if not s or "check-token.sh" not in s[0].get("run", ""): print("add a step named token-check that runs ./scripts/check-token.sh"); sys.exit(1)
e = s[0].get("env") or {}
if "secrets.GITHUB_TOKEN" not in str(e.get("T", "")) or "github.repository" not in str(e.get("API", "")): print("token-check needs env T and API as described"); sys.exit(1)
import re
rn = re.sub(r"(^|\s)#.*", "", s[0].get("run", "")).strip()
if "write blocked" in rn or not re.match(r"^(bash |sh )?\./?scripts/check-token\.sh$", rn): print("token-check must run only ./scripts/check-token.sh (the script prints the result, do not print it yourself)"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("build.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green build.yml run for the latest commit: push and wait"; exit 1; }
ci-logs $R build | grep -q "^write blocked (40[13])$" || { echo "the token-check step must print: write blocked (403)"; exit 1; }
