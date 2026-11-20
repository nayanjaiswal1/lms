T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
ln -s /opt/trivy-cache/db "$T/db"
trv() { trivy --cache-dir "$T" "$@"; }
D=/home/labuser/work/day-86
R="$D/app/requirements.txt"
[ -f "$R" ] || { echo "app/requirements.txt is missing"; exit 1; }
names() { sed -e 's/[=<>~!].*//' -e 's/#.*//' "$1" | tr 'A-Z' 'a-z' | sed '/^\s*$/d' | sort; }
[ "$(names "$R")" = "$(names "$D/.orig/app/requirements.txt")" ] || { echo "the set of packages changed: upgrade them, do not remove or add any"; exit 1; }
grep -qvE '^[A-Za-z0-9_.-]+==[0-9][A-Za-z0-9.+-]*\s*$' "$R" && { echo "every line must stay a pin of the form name==version"; exit 1; }
cd "$T"
if ! trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --ignorefile /dev/null --exit-code 1 --quiet "$D/app" >"$T/out" 2>&1; then
  echo "trivy still reports HIGH/CRITICAL fixable vulnerabilities:"; trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --ignorefile /dev/null --quiet --format json "$D/app" 2>/dev/null | python3 -c "import sys,json;d=json.load(sys.stdin);[print(' ',v['PkgName'],v['InstalledVersion'],'fixed in',v['FixedVersion']) for r in d.get('Results') or [] for v in r.get('Vulnerabilities') or []]" | sort -u | head
  exit 1
fi
