D=/home/labuser/work/day-87
[ -s "$D/leaks.json" ] || { echo "leaks.json not found or empty"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
gitleaks detect --source "$D/.orig/shop" --no-banner --report-format json --report-path "$T/ref.json" >/dev/null 2>&1 || true
python3 - "$D/leaks.json" "$T/ref.json" <<'PY'
import json, sys
def keys(p):
    return {(f["RuleID"], f["File"], f["Commit"]) for f in json.load(open(p))}
try:
    mine = keys(sys.argv[1])
except Exception:
    print("leaks.json is not a gitleaks JSON report"); sys.exit(1)
ref = keys(sys.argv[2])
if mine != ref:
    print("leaks.json does not match a scan of the whole git history (%d findings, expected %d, with commit ids): scan the history, not just the files" % (len(mine), len(ref))); sys.exit(1)
PY
