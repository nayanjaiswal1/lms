#!/bin/bash
D=/home/labuser/work/day-60/envs
cd "$D" || exit 1
! terraform workspace list | tr -d '* ' | grep -qx staging || exit 1
[ ! -e terraform.tfstate.d/staging ] || exit 1
ls out/*staging* >/dev/null 2>&1 && exit 1
cur=$(terraform workspace show); [ "$cur" != staging ] || exit 1
for ws in dev prod; do
  jq -e '[.resources[]|select(.name=="replica" or .name=="banner")]|length==2' "terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
  [ -e "out/banner-$ws.txt" ] || exit 1
done
exit 0
