#!/bin/bash
W=/home/labuser/work/day-58
D=$W/infra
cd "$D" || exit 1
! terraform state list | grep -qx 'local_file.scratch' || exit 1
! grep -Eq '"scratch"' main.tf || exit 1
[ "$(cat scratch.txt 2>/dev/null)" = temporary ] || exit 1
[ "$(stat -c %i scratch.txt)" = "$(cat "$W/.orig/scratch.inode")" ] || exit 1
terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
