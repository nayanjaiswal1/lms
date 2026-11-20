#!/bin/bash
D=/home/labuser/work/day-56/site
S=$D/terraform.tfstate
jq -e '[.resources[]|select(.type=="null_resource" and .name=="stamp")]|length==1' "$S" >/dev/null || exit 1
jq -e '[.resources[]|select(.name=="motd")][0].instances[0].attributes.content|rtrimstr("\n")=="Hello again"' "$S" >/dev/null || exit 1
[ "$(cat "$D/motd.txt")" = "Hello again" ] || exit 1
terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
