#!/bin/bash
D=/home/labuser/work/day-57/app
T() { terraform -chdir="$D" plan -input=false -lock=false -no-color "$@" 2>&1; }
out=$(T -var port=80); [ $? -ne 0 ] && grep -q 'Invalid value for variable' <<<"$out" || exit 1
T -var port=9000 -detailed-exitcode >/dev/null; [ $? -eq 2 ] || exit 1
T -var env=prod -detailed-exitcode >/dev/null; [ $? -eq 2 ] || exit 1
T -detailed-exitcode >/dev/null
