#!/bin/bash
D=/home/labuser/work/day-58/infra
cd "$D" || exit 1
[ "$(sort "$D/resources.txt" 2>/dev/null)" = "$(terraform state list | sort)" ] || exit 1
want=$(jq -r '[.resources[]|select(.type=="random_pet")][0].instances[0].attributes.id' terraform.tfstate)
[ -n "$want" ] && [ "$(tr -d '[:space:]' < pet-name.txt 2>/dev/null)" = "$want" ]
