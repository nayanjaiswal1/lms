#!/bin/bash
cd /home/labuser/work/day-61/app || exit 1
[ "$(sed -n 's/^path *= *"\(.*\)"/\1/p' archive.backend.hcl 2>/dev/null)" = "states/archive/app.tfstate" ] || exit 1
! grep -Eq '^ *path *=' main.tf || exit 1
jq -e '.backend.config.path=="states/archive/app.tfstate"' .terraform/terraform.tfstate >/dev/null || exit 1
jq -e '[.resources[]|select(.type=="local_file" and .name=="motd")]|length==1' states/archive/app.tfstate >/dev/null || exit 1
[ ! -e terraform.tfstate ] || exit 1
terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
