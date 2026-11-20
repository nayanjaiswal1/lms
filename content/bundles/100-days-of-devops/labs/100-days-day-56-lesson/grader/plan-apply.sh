#!/bin/bash
D=/home/labuser/work/day-56/site
S=$D/terraform.tfstate
jq -e '[.resources[]|select(.type=="local_file" and .name=="motd")][0].instances[0].attributes
       | (.content|rtrimstr("\n"))=="Hello from Terraform" and (.filename|endswith("motd.txt"))' "$S" >/dev/null || exit 1
want=$(jq -r '[.resources[]|select(.name=="motd")][0].instances[0].attributes.content_sha1' "$S")
[ "$(sha1sum < "$D/motd.txt" | cut -d' ' -f1)" = "$want" ] || exit 1
terraform -chdir="$D" show -json tfplan 2>/dev/null | jq -e '.resource_changes|length>0' >/dev/null
