D=/home/labuser/work/day-71
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
V=$D/validate.sh
[ -s "$V" ] || exit 1
cat > "$T/good.json" <<'JSON'
{"uid":"u1","title":"T","schemaVersion":39,"panels":[
 {"id":1,"type":"stat","title":"a","datasource":{"uid":"prom"},"gridPos":{"h":4,"w":12,"x":0,"y":0},"targets":[{"expr":"up"}]},
 {"id":2,"type":"stat","title":"b","datasource":{"uid":"prom"},"gridPos":{"h":4,"w":12,"x":12,"y":0},"targets":[{"expr":"up"},{"expr":"count(up)"}]}]}
JSON
run() { timeout 10 bash "$V" "$1" >/dev/null 2>&1 </dev/null; }
run "$T/good.json" || exit 1
jq 'del(.uid)' "$T/good.json" > "$T/c1.json"
jq '.uid=""' "$T/good.json" > "$T/c2.json"
jq '.panels[1].id=1' "$T/good.json" > "$T/c3.json"
jq '.panels[1].targets[1].expr=""' "$T/good.json" > "$T/c4.json"
jq 'del(.panels[0].targets[0].expr)' "$T/good.json" > "$T/c5.json"
jq '.panels[1].gridPos.x=18' "$T/good.json" > "$T/c6.json"
jq '.panels[0].targets=[]' "$T/good.json" > "$T/c7.json"
echo '{"uid":"u1",' > "$T/c8.json"
for i in 1 2 3 4 5 6 7 8; do run "$T/c$i.json" && exit 1; done
# a different valid dashboard must still pass (no hard-coded file name or uid)
jq '.uid="other" | .panels[0].id=7 | .panels[1].id=9 | .panels[1].gridPos.x=0 | .panels[1].gridPos.y=4' "$T/good.json" > "$T/g2.json"
run "$T/g2.json" || exit 1
exit 0
