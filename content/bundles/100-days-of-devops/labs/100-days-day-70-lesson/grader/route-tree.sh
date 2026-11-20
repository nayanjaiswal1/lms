D=/home/labuser/work/day-70
A=http://127.0.0.1:19070
# Run a private Alertmanager on 19070 with config $1 (cluster mode off).
start_am() {
  T=$(mktemp -d)
  alertmanager --config.file="$1" --storage.path="$T/d" --web.listen-address=127.0.0.1:19070 --cluster.listen-address= >"$T/log" 2>&1 </dev/null &
  P=$!
  trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
  for i in $(seq 1 60); do curl -sf -m 1 $A/-/ready >/dev/null 2>&1 && return 0; sleep 0.3; done
  return 1
}
post() { # alertname instance severity [team]
  printf '[{"labels":{"alertname":"%s","instance":"%s","severity":"%s"}}]' "$1" "$2" "$3" |
    curl -s -m 3 -XPOST -H 'Content-Type: application/json' -d @- $A/api/v2/alerts >/dev/null
}
rt() { amtool config routes test --config.file="$CFG" "$@" 2>/dev/null; }  # prints receivers

CFG=$D/alertmanager.yml
[ -s "$CFG" ] || exit 1
amtool check-config "$CFG" >/dev/null 2>&1 || exit 1
[ "$(rt severity=critical)" = "pager" ] || exit 1
[ "$(rt team=database)" = "db-team" ] || exit 1
[ "$(rt alertname=Other)" = "default" ] || exit 1
start_am "$CFG" || exit 1
post HighErrorRate a critical; post HighErrorRate b critical
for i in $(seq 1 15); do
  curl -s -m 3 $A/api/v2/alerts/groups | jq -e '[.[] | select(.receiver.name=="pager")] | length==1 and (.[0].alerts|length)==2 and (.[0].labels|keys)==["alertname"]' >/dev/null && exit 0
  sleep 0.5
done
exit 1
