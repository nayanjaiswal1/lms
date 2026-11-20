#!/bin/bash
cd /home/labuser/work/day-62/drift || exit 1
[ "$(cat live/app.conf 2>/dev/null)" = "$(printf 'mode=prod\nworkers=2')" ] || exit 1
grep -q 'workers=2' main.tf || exit 1
terraform plan -detailed-exitcode -input=false -lock=false >/dev/null 2>&1
