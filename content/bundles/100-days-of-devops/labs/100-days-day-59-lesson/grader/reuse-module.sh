#!/bin/bash
D=/home/labuser/work/day-59/stack
[ "$(cat "$D/notes/goodbye.txt" 2>/dev/null)" = "$(printf '# Goodbye\nSee you soon')" ] || exit 1
jq -e '[.resources[].module]|unique|sort==["module.goodbye","module.welcome"]' "$D/terraform.tfstate" >/dev/null || exit 1
terraform -chdir="$D" output -json note_paths 2>/dev/null | jq -e '
  (keys|sort)==["goodbye","welcome"]
  and (.goodbye|endswith("/notes/goodbye.txt")) and (.welcome|endswith("/notes/welcome.txt"))' >/dev/null || exit 1
terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
