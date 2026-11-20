R=site-docs; D=/home/labuser/work/day-47
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/info.yml"))
except Exception as e: print("cannot read .gitea/workflows/info.yml"); sys.exit(1)
steps = d["jobs"]["info"]["steps"]; by = {s.get("name"): s for s in steps}
if str((d.get("env") or {}).get("DEPLOY_ENV")) != "staging": print("set env: DEPLOY_ENV: staging at workflow level"); sys.exit(1)
c = by.get("context", {}).get("run", "")
for e in ("github.ref", "github.actor", "env.DEPLOY_ENV"):
    if "${{" not in c or e not in c: print("step context must use the expression %s" % e); sys.exit(1)
import re
lit = re.sub(r"\$\{\{.*?\}\}", "", c)
if any(v in lit for v in ("refs/heads", "student", "staging")): print("step context types a value instead of printing the expression: use only the expressions"); sys.exit(1)
if "refs/heads/main" not in str(by.get("main-only", {}).get("if", "")) or "github.ref" not in str(by["main-only"]["if"]): print("main-only needs an if: comparing github.ref with refs/heads/main"); sys.exit(1)
if "pull_request" not in str(by.get("pr-only", {}).get("if", "")) or "github.event_name" not in str(by["pr-only"]["if"]): print("pr-only needs an if: comparing github.event_name with pull_request"); sys.exit(1)
PY
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("info.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished info.yml run for the latest commit: push and wait (ci-status site-docs)"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.path|test("info.yml"))|.jobs[]|select(.name=="info")|.steps[]|{(.name|sub("^Run ";"")):.conclusion}]|add|(.context=="success") and (."main-only"=="success") and (."pr-only"=="skipped")' >/dev/null || { echo "expected context and main-only to succeed and pr-only to be skipped. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("info.yml"))|.jobs[]|select(.name=="info")|.steps[]|{(.name):.conclusion}]')"; exit 1; }
LOG=$(ci-logs $R info)
echo "$LOG" | grep -q "^ref=refs/heads/main actor=student env=staging$" || { echo "the context step must print: ref=refs/heads/main actor=student env=staging"; exit 1; }
echo "$LOG" | grep -q "^on main$" || { echo "main-only did not print 'on main'"; exit 1; }
