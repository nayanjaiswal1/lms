D=/home/labuser/work/day-68
T=$(mktemp -d)
cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19068 >"$T/log" 2>&1 </dev/null &
P=$!
trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
ready=
for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19068/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
[ -n "$ready" ] || exit 1
ev() { # expr time -> normalised result or ERR
  curl -s -m 5 http://127.0.0.1:19068/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
    jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
}
chk() { # file required-regex reference-expression
  f="$D/queries/$1"; [ -s "$f" ] || return 1
  e=$(grep -v '^[[:space:]]*#' "$f" | tr '\n' ' ')
  grep -qE "$2" <<<"$e" || return 1
  nonempty=
  for t in 1748780400 1748782200; do
    got=$(ev "$e" $t); want=$(ev "$3" $t)
    [ "$want" != '"ERR"' ] && [ "$got" = "$want" ] || return 1
    [ "$want" != "[]" ] && nonempty=1
  done
  [ -n "$nonempty" ]
}
chk q3-ratio.promql '/' 'sum by (instance) (rate(http_requests_total{code="500"}[5m])) / sum by (instance) (rate(http_requests_total[5m])) > 0.01'
