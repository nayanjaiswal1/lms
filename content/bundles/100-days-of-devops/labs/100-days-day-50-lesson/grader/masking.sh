R=secrets-lab; D=/home/labuser/work/day-50
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
T=$(cat $D/.orig/token); ENC=$(printf '%s' "$T" | base64 -w0)
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your fix to origin main"; exit 1; }
grep -q 'secrets.API_TOKEN' .gitea/workflows/leaky.yml && grep -q 'base64' .gitea/workflows/leaky.yml && grep -q '\${#' .gitea/workflows/leaky.yml || { echo "keep computing the value from the secret and printing its length with \${#...}"; exit 1; }
grep -q 'encoded length 48' .gitea/workflows/leaky.yml && { echo "do not type the length: compute it"; exit 1; }
python3 - <<'PY' || exit 1
import re, sys
ln = [re.sub(r"(^|\s)#.*", "", l) for l in open(".gitea/workflows/leaky.yml") if "encoded length" in l]
if not ln or not all("${#" in l for l in ln): print("the encoded length line must compute the length with ${#...}"); sys.exit(1)
PY
[ "$(git rev-parse HEAD)" != "$(cat $D/.orig/seed-sha)" ] || { echo "fix leaky.yml, commit and push it"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("leaky.yml")))]|length>=1' >/dev/null || { echo "start leaky.yml by hand on the new commit (workflow_dispatch API call)"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("leaky.yml")))]|all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "the manual run is not finished or failed: check ci-status secrets-lab"; exit 1; }
LOG=$(ci-logs $R leak)
echo "$LOG" | grep -q "^encoded length 48$" || { echo "the step must still compute the value and print: encoded length 48"; exit 1; }
echo "$LOG" | grep -qF "$ENC" && { echo "the base64 form of the token is still visible in the log"; exit 1; }
echo "$LOG" | grep -qF "$T" && { echo "the token is visible in the log"; exit 1; }
exit 0
