#!/bin/bash
A=http://127.0.0.1:9090
curl -s -m 3 $A/api/v1/status/runtimeinfo | jq -e '.data.reloadConfigSuccess == true' >/dev/null || exit 1
s=$(date -d "$(curl -s -m 3 $A/api/v1/status/runtimeinfo | jq -r .data.startTime)" +%s) || exit 1
c=$(date -d "$(curl -s -m 3 $A/api/v1/status/runtimeinfo | jq -r .data.lastConfigTime)" +%s) || exit 1
[ $((c - s)) -ge 2 ] || exit 1
for i in $(seq 1 20); do
  n=$(curl -s -m 3 $A/api/v1/query --data-urlencode 'query=up{job="node"}' | jq -r '.data.result[0].value[1] // empty')
  a=$(curl -s -m 3 $A/api/v1/query --data-urlencode 'query=up{job="app"}' | jq -r '.data.result[0].value[1] // empty')
  [ "$n" = "1" ] && [ "$a" = "1" ] && exit 0
  sleep 1
done
exit 1
