#!/bin/bash
D=/home/labuser/work/day-58/infra
cd "$D" || exit 1
jq -e '[.resources[]|"\(.type).\(.name)"]|sort==["local_file.settings","random_pet.server"]' state/infra.tfstate >/dev/null || exit 1
jq -e '.backend.type=="local" and .backend.config.path=="state/infra.tfstate"' .terraform/terraform.tfstate >/dev/null || exit 1
terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
