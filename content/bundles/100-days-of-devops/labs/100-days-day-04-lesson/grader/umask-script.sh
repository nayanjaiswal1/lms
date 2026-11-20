#!/bin/bash
s=/home/labuser/work/day-04/private-umask.sh
[ -f "$s" ] || exit 1
grep -q umask "$s" || exit 1
grep -qE '(^|[[:space:];&|])chmod[[:space:]]' "$s" && exit 1
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
cd "$t" && (umask 022; bash "$s" >/dev/null 2>&1) || exit 1
[ "$(stat -c %a vault.txt)" = 600 ] && [ "$(stat -c %a vault.d)" = 700 ]
