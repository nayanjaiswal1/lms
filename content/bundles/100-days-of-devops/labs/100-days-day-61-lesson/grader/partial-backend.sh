#!/bin/bash
cd /home/labuser/work/day-61/app || exit 1
[ "$(sed -n 's/^path *= *"\(.*\)"/\1/p' dev.backend.hcl 2>/dev/null)" = "states/dev.tfstate" ] || exit 1
! grep -Eq '^ *path *=' main.tf || exit 1
jq -e '.backend.type=="local" and .backend.config.path=="states/dev.tfstate"' .terraform/terraform.tfstate >/dev/null || exit 1
[ ! -e terraform.tfstate ] || exit 1
jq -e '[.resources[]|select(.type=="local_file" and .name=="motd")]|length==1' states/dev.tfstate >/dev/null || exit 1
[ "$(cat out/motd.txt 2>/dev/null)" = "state lives in a backend" ] || exit 1
terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
