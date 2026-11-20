D=/home/labuser/work/day-71
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
cat > "$T/check.jq" <<'JQ'
def ov(a;b): a.x < b.x+b.w and b.x < a.x+a.w and a.y < b.y+b.h and b.y < a.y+a.h;
(.uid|type=="string" and length>0) and (.title|type=="string" and length>0)
and (.schemaVersion|type=="number") and (.panels|type=="array" and length>0)
and ([.panels[].id]|all(type=="number"))
and ([.panels[].id]|length==(unique|length))
and all(.panels[]; (.targets|type=="array" and length>0 and all(.[]; .expr|type=="string" and length>0))
    and (.gridPos|type=="object") and (.gridPos.w>0) and (.gridPos.h>0) and (.gridPos.x>=0) and (.gridPos.x+.gridPos.w<=24)
    and (.datasource.uid|type=="string" and length>0))
and ((.panels|length) as $n | [range(0;$n) as $i | range($i+1;$n) as $j | ov(.panels[$i].gridPos; .panels[$j].gridPos)] | any | not)
JQ
valid() { jq -e -f "$T/check.jq" "$1" >/dev/null 2>&1; }
P=$D/provisioning
DS=$P/datasources/prometheus.yml
PR=$P/dashboards/provider.yml
[ -s "$DS" ] && [ -s "$PR" ] || exit 1
# YAML parsers are not available in the lab, so the layout is checked line by line (block style, 2-space indents).
grep -qE '^apiVersion: 1$' "$DS" && grep -qE '^datasources:$' "$DS" || exit 1
grep -qE '^  - name: Prometheus$' "$DS" && grep -qE '^    type: prometheus$' "$DS" || exit 1
grep -qE '^    url: http://localhost:9090/?$' "$DS" && grep -qE '^    isDefault: true$' "$DS" || exit 1
uid=$(sed -n 's/^    uid: *\([A-Za-z0-9_-]*\) *$/\1/p' "$DS")
[ -n "$uid" ] || exit 1
grep -qE '^apiVersion: 1$' "$PR" && grep -qE '^providers:$' "$PR" || exit 1
grep -qE '^    type: file$' "$PR" || exit 1
path=$(sed -n 's/^      path: *\(.*[^ ]\) *$/\1/p' "$PR")
[ "$path" = "$D/dashboards" ] || exit 1
# The dashboard directory the provider points at must hold at least one valid dashboard that uses the datasource uid.
n=0
for f in "$D"/dashboards/*.json; do
  [ -f "$f" ] || continue
  valid "$f" || exit 1
  jq -e --arg u "$uid" '[.panels[].datasource.uid] | all(. == $u)' "$f" >/dev/null || exit 1
  n=$((n+1))
done
[ "$n" -ge 1 ]
