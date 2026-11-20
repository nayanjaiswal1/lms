R=report-lab; D=/home/labuser/work/day-49
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/package.yml"))
except Exception: print("cannot read .gitea/workflows/package.yml"); sys.exit(1)
j = d.get("jobs", {})
if "build" not in j or "verify-package" not in j: print("jobs build and verify-package are required"); sys.exit(1)
n = j["verify-package"].get("needs", []); n = [n] if isinstance(n, str) else n
if "build" not in n: print("verify-package must declare needs: build"); sys.exit(1)
uses = [s.get("uses", "") for s in j["verify-package"]["steps"]]
if not any(u.startswith("actions/download-artifact") for u in uses): print("verify-package must download the artifact with actions/download-artifact"); sys.exit(1)
if any(u.startswith("actions/checkout") for u in uses): print("verify-package must use the downloaded package, not a fresh checkout"); sys.exit(1)
import re
if "sha256sum -c" not in re.sub(r"(^|\s)#.*", "", " ".join(str(s.get("run", "")) for s in j["verify-package"]["steps"])): print("verify-package must run sha256sum -c itself"); sys.exit(1)
PY
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("package.yml"))]|length>=1 and all(.[]; .status=="completed")' >/dev/null || { echo "no finished package.yml run for the latest commit: push and wait"; exit 1; }
echo "$J" | jq -e '[.runs[]|select(.path|test("package.yml"))|.jobs[]|{(.name):.conclusion}]|add|(.build=="success") and (."verify-package"=="success")' >/dev/null || { echo "both jobs must succeed. Got: $(echo "$J" | jq -c '[.runs[]|select(.path|test("package.yml"))|.jobs[]|{(.name):.conclusion}]')"; exit 1; }
RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("package.yml"))][0].id')
A=$HOME/.ci/artifacts/$RID/dist
[ -f $A/app.tar.gz ] && [ -f $A/app.sha256 ] || { echo "artifact dist must contain app.tar.gz and app.sha256"; exit 1; }
(cd $A && sha256sum -c app.sha256 >/dev/null 2>&1) || { echo "the checksum file does not match the uploaded package"; exit 1; }
tar tzf $A/app.tar.gz | grep -q 'src/app.sh$' || { echo "app.tar.gz must contain the src/ files"; exit 1; }
LOG=$(ci-logs $R verify-package)
echo "$LOG" | grep -q "Downloaded artifact dist" || { echo "verify-package did not download the artifact dist"; exit 1; }
echo "$LOG" | grep -q "app.tar.gz: OK" || { echo "sha256sum -c did not report app.tar.gz: OK in verify-package"; exit 1; }
echo "$LOG" | grep -q "^package verified$" || { echo "verify-package must print: package verified"; exit 1; }
