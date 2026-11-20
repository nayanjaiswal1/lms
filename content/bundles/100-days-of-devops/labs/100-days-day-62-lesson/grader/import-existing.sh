#!/bin/bash
cd /home/labuser/work/day-62/import || exit 1
want=$(sed -n 's/^ticket=\([0-9]*\) .*/\1/p' legacy/ticket.txt)
[ -n "$want" ] || exit 1
grep -q 'random_integer' ./*.tf || exit 1
jq -e --argjson w "$want" '[.resources[]|select(.type=="random_integer" and .name=="ticket")][0].instances[0].attributes | (.result==$w and .min==1000 and .max==999999)' terraform.tfstate >/dev/null || exit 1
terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
