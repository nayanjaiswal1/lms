D=/home/labuser/work/day-67
# Start a private Prometheus on 19067 with CFG; targets appear in the API once discovery has run.
start_prom() {
  T=$(mktemp -d)
  ( cd "$D" && exec prometheus --config.file="$1" --storage.tsdb.path="$T/d" --web.listen-address=127.0.0.1:19067 ) >"$T/log" 2>&1 </dev/null &
  P=$!
  trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
  for i in $(seq 1 60); do
    n=$(curl -s -m 1 http://127.0.0.1:19067/api/v1/targets 2>/dev/null | jq '.data.activeTargets | length' 2>/dev/null)
    [ "${n:-0}" -gt 0 ] && return 0
    sleep 0.3
  done
  return 1
}
has_target() { # job url [label=value]
  curl -s -m 3 http://127.0.0.1:19067/api/v1/targets | jq -e --arg j "$1" --arg u "$2" '.data.activeTargets[] | select(.labels.job==$j and .scrapeUrl==$u)' >/dev/null
}

cd "$D" || exit 1
[ -s broken.yml ] || exit 1
promtool check config broken.yml >/dev/null 2>&1 || exit 1
start_prom broken.yml || exit 1
has_target web http://localhost:8067/metrics || exit 1
has_target db http://localhost:9100/metrics
