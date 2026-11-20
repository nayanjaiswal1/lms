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
cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19071 >"$T/log" 2>&1 </dev/null &
P=$!
trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
ready=
for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19071/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
[ -n "$ready" ] || exit 1
ev() { # expr time -> normalised result or "ERR"
  curl -s -m 5 http://127.0.0.1:19071/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
    jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
}
F=$D/dashboard.json
[ -s "$F" ] || exit 1
valid "$F" || exit 1
jq -e '.uid=="api-overview" and (.panels|length)>=3' "$F" >/dev/null || exit 1
exprs=$(jq -r '.panels[].targets[].expr' "$F")
grep -q '\$' <<<"$exprs" && exit 1
RATE='sum(rate(http_requests_total[5m]))'
P95='histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))'
for t in 1748780400 1748782200; do
  found_rate= ; found_p95=
  want_rate=$(ev "$RATE" $t); want_p95=$(ev "$P95" $t)
  while IFS= read -r e; do
    got=$(ev "$e" $t)
    [ "$got" != '"ERR"' ] && [ "$got" != "[]" ] || exit 1
    [ "$got" = "$want_rate" ] && found_rate=1
    [ "$got" = "$want_p95" ] && found_p95=1
  done <<<"$exprs"
  [ -n "$found_rate" ] && [ -n "$found_p95" ] || exit 1
done
