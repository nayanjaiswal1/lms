D=/home/labuser/work/day-75
T=$(mktemp -d)
cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19075 >"$T/log" 2>&1 </dev/null &
P=$!
trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
ready=
for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19075/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
[ -n "$ready" ] || exit 1
ev() {
  curl -s -m 5 http://127.0.0.1:19075/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
    jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
}
f=$D/sli.promql
[ -s "$f" ] || exit 1
e=$(grep -v '^[[:space:]]*#' "$f" | tr '\n' ' ')
grep -q 'http_requests_total' <<<"$e" || exit 1
want='sum(rate(http_requests_total{code!~"5.."}[1h])) / sum(rate(http_requests_total[1h]))'
vals=
for t in 1748782800 1748784600 1748785800; do
  got=$(ev "$e" $t); w=$(ev "$want" $t)
  [ "$w" != '"ERR"' ] && [ "$w" != "[]" ] && [ "$got" = "$w" ] || exit 1
  vals="$vals $(jq -r '.[0].v' <<<"$w")"
done
# the three reference values differ, so a constant cannot pass
[ "$(tr ' ' '\n' <<<"$vals" | grep . | sort -u | wc -l)" = 3 ]
