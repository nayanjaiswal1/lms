#!/bin/bash
cd /home/labuser/work/day-62/drift || exit 1
grep -q '^workers=5$' live/app.conf || exit 1
grep -q 'workers=2' main.tf || exit 1
[ -s drift.tfplan ] && [ drift.tfplan -nt live/app.conf ] || exit 1
terraform show -json drift.tfplan 2>/dev/null | jq -e '(.resource_drift|length>=1) and ([.resource_changes[]|select(.address=="local_file.config")|.change.actions[]]|index("create")!=null)' >/dev/null
