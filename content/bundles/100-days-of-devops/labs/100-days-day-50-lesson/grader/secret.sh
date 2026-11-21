R=secrets-lab; D=/home/labuser/work/day-50
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
T=$(cat $D/.orig/token)
ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/actions/secrets | jq -e 'any(.[]; .name=="API_TOKEN")' >/dev/null || { echo "the secret API_TOKEN does not exist in the repository settings"; exit 1; }
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/use-secret.yml"))
except Exception: print("cannot read .gitea/workflows/use-secret.yml"); sys.exit(1)
steps = ((d.get("jobs") or {}).get("call") or {}).get("steps") or []
ok = any("secrets.API_TOKEN" in str((s.get("env") or {}).get("API_TOKEN", "")) and "call-api.sh" in s.get("run", "") for s in steps)
if not ok: print("job call needs a step that runs ./call-api.sh with env API_TOKEN: ${{ secrets.API_TOKEN }}"); sys.exit(1)
PY
ENC=$(printf '%s' "$T" | base64 -w0); HEX=$(printf '%s' "$T" | od -An -tx1 | tr -d ' \n'); REV=$(printf '%s' "$T" | python3 -c 'import sys; sys.stdout.write(sys.stdin.read()[::-1])')
if grep -qE 'API_TOKEN=' .gitea/workflows/use-secret.yml; then echo "set API_TOKEN only through the env: block of the step, never inside the script"; exit 1; fi
if git grep -qF -e "$T" -e "$ENC" -e "$HEX" -e "$REV" -- . || git log -p --all | grep -qF -e "$T" -e "$ENC" -e "$HEX" -e "$REV"; then echo "the token value is stored in the repository (a file or a commit): secrets belong in the secret store"; exit 1; fi
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("use-secret.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green use-secret.yml run for the latest commit: push and wait (ci-status secrets-lab)"; exit 1; }
LOG=$(ci-logs $R call)
echo "$LOG" | grep -q "^token ok (36 characters)$" || { echo "the job must run ./call-api.sh with the real token (expected 'token ok (36 characters)')"; exit 1; }
echo "$LOG" | grep -q "$T" && { echo "the token appears in the log"; exit 1; }
exit 0
