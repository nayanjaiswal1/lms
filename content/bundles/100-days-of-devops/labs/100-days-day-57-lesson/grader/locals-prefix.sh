#!/bin/bash
D=/home/labuser/work/day-57/app
cat "$D"/*.tf | grep -Eq 'locals[[:space:]]*\{' || exit 1
cat "$D"/*.tf | grep -q 'local\.name_prefix' || exit 1
cat "$D"/*.tf | grep -Eq 'variable[[:space:]]+"app_name"' || exit 1
jq -e '[.resources[]|select(.name=="conf")][0].instances[0].attributes.filename|endswith("/shop-staging.conf")' "$D/terraform.tfstate" >/dev/null || exit 1
[ -f "$D/shop-staging.conf" ] && [ ! -e "$D/app.conf" ] || exit 1
terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
