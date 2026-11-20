D=/home/labuser/work/day-69
# Load rule file $1 into a private Prometheus (port 19069) and print its /api/v1/rules JSON.
rules_json() {
  local j
  T=$(mktemp -d)
  printf 'rule_files:\n  - %s\n' "$1" > "$T/p.yml"
  prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/d" --web.listen-address=127.0.0.1:19069 >"$T/log" 2>&1 </dev/null &
  P=$!
  trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
  for i in $(seq 1 60); do
    j=$(curl -s -m 2 http://127.0.0.1:19069/api/v1/rules 2>/dev/null)
    [ "$(jq '.data.groups | length' <<<"$j" 2>/dev/null)" -gt 0 ] 2>/dev/null && { echo "$j"; return 0; }
    sleep 0.3
  done
  return 1
}

cd "$D" || exit 1
[ -s rules/alerts.yml ] || exit 1
promtool check rules rules/alerts.yml >/dev/null 2>&1 || exit 1
J=$(rules_json "$D/rules/alerts.yml") || exit 1
jq -e '.data.groups[] | select(.name=="app") | .rules[] | select(.name=="HighErrorRate" and .type=="alerting")
  | (.duration==300 and .labels.severity=="critical" and ((.annotations.summary // "")|length>0)
     and ((.annotations.description // "")|test("\\{\\{ *\\$labels\\.instance *\\}\\}"))
     and (.query|test("http_requests_total")) and (.query|test("0\\.05")) and (.query|test("rate\\(")) and (.query|test("instance")))' <<<"$J" >/dev/null
