#!/bin/bash
D=/home/labuser/work/day-56/site
S=$D/terraform.tfstate
grep -q '"motd"' "$D/main.tf" && grep -q '"stamp"' "$D/main.tf" || exit 1
[ ! -e "$D/motd.txt" ] || exit 1
jq -e '.resources==[] and (.lineage|length>0) and (.serial>=3) and (.terraform_version|length>0)' "$S" >/dev/null || exit 1
B=$D/terraform.tfstate.backup
[ "$(jq -r .lineage "$S")" = "$(jq -r .lineage "$B" 2>/dev/null)" ] && jq -e '.resources|length>0' "$B" >/dev/null
