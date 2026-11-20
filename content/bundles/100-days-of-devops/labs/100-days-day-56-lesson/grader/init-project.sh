#!/bin/bash
D=/home/labuser/work/day-56/site
grep -Eq 'resource[[:space:]]+"local_file"[[:space:]]+"motd"' "$D/main.tf" || exit 1
ls "$D"/.terraform/providers/registry.terraform.io/hashicorp/local/*/linux_amd64/terraform-provider-local* >/dev/null 2>&1 || exit 1
grep -q 'registry.terraform.io/hashicorp/local' "$D/.terraform.lock.hcl"
