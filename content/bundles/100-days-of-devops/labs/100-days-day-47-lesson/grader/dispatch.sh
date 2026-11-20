R=site-docs; D=/home/labuser/work/day-47
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/deploy.yml"))
except Exception: print("cannot read .gitea/workflows/deploy.yml"); sys.exit(1)
on = d.get(True, d.get("on", {}))
wd = on.get("workflow_dispatch") if isinstance(on, dict) else None
if not isinstance(wd, dict) or "inputs" not in wd: print("workflow_dispatch needs an inputs block"); sys.exit(1)
t = wd["inputs"].get("target", {}); b = wd["inputs"].get("dry_run", {})
if t.get("type") != "choice" or sorted(t.get("options", [])) != ["prod", "staging"] or t.get("default") != "staging": print("input target must be a choice of staging and prod with default staging"); sys.exit(1)
if b.get("type") != "boolean" or b.get("default") not in (False, "false"): print("input dry_run must be a boolean with default false"); sys.exit(1)
if "inputs.target" not in open(".gitea/workflows/deploy.yml").read(): print("use the inputs context in the step"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main first"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("deploy.yml")))]|length>=1' >/dev/null || { echo "no manual (workflow_dispatch) run of deploy.yml for the latest commit: start one through the API"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.event=="workflow_dispatch" and (.path|test("deploy.yml")))]|all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "the manual run is not finished or failed: wait and check ci-status site-docs"; exit 1; }
ci-logs $R deploy | grep -q "^deploy target=prod dry_run=true$" || { echo "the log must show: deploy target=prod dry_run=true (start the run with those inputs)"; exit 1; }
