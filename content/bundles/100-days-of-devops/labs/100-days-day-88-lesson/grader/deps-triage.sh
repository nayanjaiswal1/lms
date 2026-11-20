T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
ln -s /opt/trivy-cache/db "$T/db"
trv() { trivy --cache-dir "$T" "$@"; }
D=/home/labuser/work/day-88
cd "$D/svc" || exit 1
names() { sed -e 's/[=<>~!].*//' -e 's/#.*//' "$1" | tr 'A-Z' 'a-z' | sed '/^\s*$/d' | sort; }
[ "$(names requirements.txt)" = "$(names "$D/.orig/svc/requirements.txt")" ] || { echo "keep the same three packages: upgrade them, do not remove any"; exit 1; }
cd "$T"
scan() { trv fs --scanners vuln --severity HIGH,CRITICAL --skip-db-update --quiet --format json "$@" 2>/dev/null; }
scan --ignorefile /dev/null "$D/svc" > "$T/raw.json"
python3 - "$T/raw.json" <<'PY'
import json, sys
d = json.load(open(sys.argv[1]))
fixable = sorted({(v["PkgName"], v["InstalledVersion"], v["VulnerabilityID"]) for r in d.get("Results") or [] for v in r.get("Vulnerabilities") or [] if v.get("FixedVersion")})
if fixable:
    print("fixable HIGH/CRITICAL findings remain, upgrade instead of ignoring:")
    for p, ver, c in fixable[:6]: print(" ", p, ver, c)
    sys.exit(1)
PY
[ $? -eq 0 ] || exit 1
unfixed=$(python3 -c "import json;d=json.load(open('$T/raw.json'));print(' '.join(sorted({v['VulnerabilityID'] for r in d.get('Results') or [] for v in r.get('Vulnerabilities') or []})))")
[ -n "$unfixed" ] || { echo "internal error: expected an unfixed finding"; exit 1; }
IGN="$D/svc/.trivyignore.yaml"
[ -s "$IGN" ] || { echo "the finding with no fix is still reported: record it in svc/.trivyignore.yaml with a statement and an expiry date"; exit 1; }
python3 - "$IGN" "$unfixed" <<'PY'
import sys, re, datetime
txt = open(sys.argv[1]).read(); want = set(sys.argv[2].split())
ids = re.findall(r"^\s*-?\s*id:\s*['\"]?([A-Za-z0-9-]+)", txt, re.M)
if set(ids) != want:
    print("the ignore file must list exactly the findings that have no fix (%s), found: %s" % (", ".join(sorted(want)), ", ".join(ids) or "none")); sys.exit(1)
st = re.findall(r"^\s*statement:\s*['\"]?(.+?)['\"]?\s*$", txt, re.M)
if len(st) < len(ids) or any(len(s) < 25 for s in st):
    print("every ignored finding needs a statement of at least 25 characters explaining the decision"); sys.exit(1)
ex = re.findall(r"^\s*expired_at:\s*['\"]?(\d{4}-\d{2}-\d{2})", txt, re.M)
if len(ex) < len(ids):
    print("every ignored finding needs an expired_at date (YYYY-MM-DD)"); sys.exit(1)
today = datetime.date.today()
for e in ex:
    d = datetime.date.fromisoformat(e)
    if d <= today or d > today + datetime.timedelta(days=120):
        print("expired_at %s must be in the future and within 120 days" % e); sys.exit(1)
PY
[ $? -eq 0 ] || exit 1
out=$(scan --ignorefile "$IGN" "$D/svc"); n=$(echo "$out" | python3 -c "import sys,json;d=json.load(sys.stdin);print(sum(len(r.get('Vulnerabilities') or []) for r in d.get('Results') or []))")
[ "$n" = 0 ] || { echo "trivy still reports $n finding(s) with your ignore file"; exit 1; }
