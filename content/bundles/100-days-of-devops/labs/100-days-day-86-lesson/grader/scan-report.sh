T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
ln -s /opt/trivy-cache/db "$T/db"
trv() { trivy --cache-dir "$T" "$@"; }
D=/home/labuser/work/day-86
[ -s "$D/scan.json" ] || { echo "scan.json not found or empty"; exit 1; }
trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --quiet --format json -o "$T/ref.json" "$D/.orig/app" 2>/dev/null
python3 - "$D/scan.json" "$T/ref.json" <<'PY'
import json, sys
def ids(p):
    d = json.load(open(p))
    return {(v["PkgName"], v["VulnerabilityID"], v["Severity"]) for r in d.get("Results") or [] for v in r.get("Vulnerabilities") or []}
try:
    mine = ids(sys.argv[1])
except Exception:
    print("scan.json is not a trivy JSON report"); sys.exit(1)
ref = ids(sys.argv[2])
if not ref: print("internal error: empty reference scan"); sys.exit(1)
if mine != ref:
    print("scan.json does not match a HIGH,CRITICAL --ignore-unfixed scan of the original app (found %d findings, expected %d)" % (len(mine), len(ref))); sys.exit(1)
PY
