#!/bin/bash
D=/home/labuser/work/day-59/stack
jq -e '[.resources[].module]|unique|sort==["module.note[\"faq\"]","module.note[\"goodbye\"]","module.note[\"welcome\"]"]' "$D/terraform.tfstate" >/dev/null || exit 1
[ "$(cat "$D/notes/faq.txt" 2>/dev/null)" = "$(printf '# FAQ\nAsk in the channel')" ] || exit 1
[ "$(cat "$D/notes/welcome.txt" 2>/dev/null)" = "$(printf '# Welcome\nHello team')" ] || exit 1
terraform -chdir="$D" output -json note_paths 2>/dev/null | jq -e '(keys|sort)==["faq","goodbye","welcome"] and (.faq|endswith("/notes/faq.txt"))' >/dev/null || exit 1
grep -Eq 'moved[[:space:]]*\{' "$D"/*.tf || exit 1
terraform -chdir="$D" plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
