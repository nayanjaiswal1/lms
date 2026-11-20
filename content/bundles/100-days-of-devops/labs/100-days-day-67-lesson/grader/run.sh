#!/bin/bash
D=/home/labuser/work/day-67
A=http://127.0.0.1:9090
curl -s -m 3 $A/api/v1/status/buildinfo | jq -e '.data.version' >/dev/null || exit 1
curl -s -m 3 $A/api/v1/status/config | jq -er '.data.yaml' | grep -q 'job_name: app' || exit 1
[ -d "$D/data" ] && ls "$D/data" | grep -q . || exit 1
for i in $(seq 1 15); do
  v=$(curl -s -m 3 $A/api/v1/query --data-urlencode 'query=up{job="app"}' | jq -r '.data.result[0].value[1] // empty')
  [ "$v" = "1" ] && break
  sleep 1
done
[ "$v" = "1" ] || exit 1
curl -s -m 3 $A/api/v1/targets | jq -e '.data.activeTargets[] | select(.labels.job=="app" and .health=="up" and .lastError=="")' >/dev/null
