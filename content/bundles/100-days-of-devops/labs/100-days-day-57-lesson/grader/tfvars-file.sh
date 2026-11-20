#!/bin/bash
D=/home/labuser/work/day-57/app
grep -Eq '^[[:space:]]*env[[:space:]]*=[[:space:]]*"staging"' "$D/terraform.tfvars" || exit 1
grep -Eq '^[[:space:]]*port[[:space:]]*=[[:space:]]*9090' "$D/terraform.tfvars" || exit 1
jq -e '[.resources[]|select(.name=="conf")][0].instances[0].attributes.content=="env=staging\nport=9090\n"' "$D/terraform.tfstate" >/dev/null || exit 1
terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1 || exit 1
terraform -chdir="$D" plan -var port=7000 -detailed-exitcode -input=false -lock=false >/dev/null 2>&1; [ $? -eq 2 ]
