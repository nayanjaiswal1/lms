#!/bin/bash
D=/home/labuser/work/day-60/envs
for ws in dev staging; do
  jq -e --arg f "out/env-$ws.txt" '[.resources[]|select(.type=="local_file" and .name=="env")][0].instances[0].attributes.filename|endswith($f)' "$D/terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
  [ "$(cat "$D/out/env-$ws.txt" 2>/dev/null)" = "environment=$ws" ] || exit 1
done
[ ! -e "$D/out/env-default.txt" ]
