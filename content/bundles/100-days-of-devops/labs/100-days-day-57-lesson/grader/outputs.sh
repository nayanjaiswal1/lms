#!/bin/bash
D=/home/labuser/work/day-57/app
jq -e '[.resources[]|select(.type=="random_password" and .name=="admin")]|length==1' "$D/terraform.tfstate" >/dev/null || exit 1
terraform -chdir="$D" output -json 2>/dev/null | jq -e '
  .app_url.value=="http://localhost:9090"
  and (.config_file.value|endswith("/shop-staging.conf"))
  and .admin_password.sensitive==true
  and (.admin_password.value|length==16)' >/dev/null
