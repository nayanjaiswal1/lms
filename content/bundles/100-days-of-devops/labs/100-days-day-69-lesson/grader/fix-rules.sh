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
[ -s rules/broken.yml ] || exit 1
promtool check rules rules/broken.yml >/dev/null 2>&1 || exit 1
J=$(rules_json "$D/rules/broken.yml") || exit 1
for a in DiskAlmostFull InstanceDown HighCPU; do
  jq -e --arg a "$a" '[.data.groups[].rules[] | select(.name==$a and .type=="alerting")] | length == 1' <<<"$J" >/dev/null || exit 1
done
jq -e '.data.groups[].rules[] | select(.name=="DiskAlmostFull") | .duration==600' <<<"$J" >/dev/null || exit 1
jq -e '.data.groups[].rules[] | select(.name=="InstanceDown") | .query|test("up")' <<<"$J" >/dev/null || exit 1
jq -e '.data.groups[].rules[] | select(.name=="HighCPU") | .query|test("node_cpu_seconds_total")' <<<"$J" >/dev/null
