R=report-lab; D=/home/labuser/work/day-49
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/suites.yml"))
except Exception: print("cannot read .gitea/workflows/suites.yml"); sys.exit(1)
j = d.get("jobs", {}); s = j.get("suite") or {}
if sorted((s.get("strategy") or {}).get("matrix", {}).get("suite", [])) != ["integration", "unit"]: print("job suite needs a matrix suite: [unit, integration]"); sys.exit(1)
if (s.get("strategy") or {}).get("fail-fast") is not False: print("set fail-fast: false so the integration leg is not cancelled"); sys.exit(1)
if "summary" not in j: print("job summary is required"); sys.exit(1)
if "always()" not in str(j["summary"].get("if", "")): print("summary needs if: always() so it also runs after a failed leg"); sys.exit(1)
if not any(str(x.get("uses", "")).startswith("actions/download-artifact") and not (x.get("with") or {}).get("name") for x in j["summary"].get("steps", [])): print("summary must download all artifacts with actions/download-artifact (leave name out)"); sys.exit(1)
PY
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("suites.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished suites.yml run for the latest commit: push and wait"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.path|test("suites.yml"))|.jobs[]|{(.name):.conclusion}]|add|(."suite (unit)"=="failure") and (."suite (integration)"=="success") and (.summary=="success")' >/dev/null || { echo "expected suite (unit) failure, suite (integration) success, summary success. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("suites.yml"))|.jobs[]|{(.name):.conclusion}]|add')"; exit 1; }
RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("suites.yml"))][0].id')
for n in report-unit report-integration; do [ -f $HOME/.ci/artifacts/$RID/$n/integration.xml ] || [ -f $HOME/.ci/artifacts/$RID/$n/unit.xml ] || { echo "artifact $n is missing for this run"; exit 1; }; done
grep -q 'failures="1"' $HOME/.ci/artifacts/$RID/report-unit/unit.xml || { echo "report-unit must hold the real unit report"; exit 1; }
ci-logs $R summary | grep -q "^reports: .*report-integration" && ci-logs $R summary | grep -q "^reports: .*report-unit" || { echo "summary must print: reports: <names of the downloaded artifact directories>"; exit 1; }
