#!/bin/bash
D=/home/labuser/work/day-60/envs
cd "$D" || exit 1
[ "$(cat out/banner-dev.txt 2>/dev/null)" = "banner=DEV" ] || exit 1
[ "$(cat out/banner-prod.txt 2>/dev/null)" = "banner=PROD" ] || exit 1
for ws in dev prod; do
  jq -e '[.resources[]|select(.name=="banner")]|length==1' "terraform.tfstate.d/$ws/terraform.tfstate" >/dev/null || exit 1
  TF_WORKSPACE=$ws terraform plan -var-file="envs/$ws.tfvars" -detailed-exitcode -input=false -lock=false >/dev/null 2>&1 || exit 1
done
