#!/bin/bash
W=/home/labuser/work/day-58
D=$W/infra
cd "$D" || exit 1
L=$(terraform state list)
grep -qx 'local_file.settings' <<<"$L" && ! grep -qx 'local_file.cfg' <<<"$L" || exit 1
grep -Eq 'resource[[:space:]]+"local_file"[[:space:]]+"settings"' main.tf || exit 1
! grep -Eq 'resource[[:space:]]+"local_file"[[:space:]]+"cfg"' main.tf || exit 1
[ "$(stat -c %i server.cfg)" = "$(cat "$W/.orig/cfg.inode")" ] || exit 1
terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
