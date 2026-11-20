#!/bin/bash
D=/home/labuser/work/day-59/stack
for f in main variables outputs; do [ -s "$D/modules/note/$f.tf" ] || exit 1; done
jq -e '[.resources[]|select(.module=="module.welcome" and .type=="local_file" and .name=="note")]|length==1' "$D/terraform.tfstate" >/dev/null || exit 1
[ "$(cat "$D/notes/welcome.txt" 2>/dev/null)" = "$(printf '# Welcome\nHello team')" ] || exit 1
terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
