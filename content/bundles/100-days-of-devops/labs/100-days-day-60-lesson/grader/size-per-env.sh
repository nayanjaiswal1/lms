#!/bin/bash
D=/home/labuser/work/day-60/envs
cd "$D" || exit 1
for pair in dev:1 staging:2 prod:3; do
  ws=${pair%%:*}; n=${pair##*:}
  jq -e --argjson n "$n" '[.resources[]|select(.name=="replica")][0].instances|length==$n' "terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
  c=$(ls out/replica-$ws-*.txt 2>/dev/null | wc -l); [ "$c" -eq "$n" ] || exit 1
  TF_WORKSPACE=$ws terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1 || exit 1
done
