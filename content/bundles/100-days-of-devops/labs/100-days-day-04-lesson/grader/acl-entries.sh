#!/bin/bash
D=/home/labuser/work/day-04
getfacl -p "$D/report.txt" 2>/dev/null | grep -qx 'user:www-data:r--' || exit 1
getfacl -p "$D/inbox" 2>/dev/null | grep -qx 'default:user:www-data:rw-' || exit 1
[ "$(stat -c %A "$D/report.txt" | cut -c8-10)" = "r--" ] || exit 1
f="$D/inbox/.acl-probe-$$"; touch "$f"
r=$(getfacl -p "$f" 2>/dev/null | grep -c '^user:www-data:rw-$')
rm -f "$f"
[ "$r" -eq 1 ]
