#!/bin/bash
R=/home/labuser/work/day-15/vault
g() { git -C "$R" "$@"; }
[ "$(g rev-parse refs/heads/rescued 2>/dev/null)" = 4506f113e4b6e955f69d8c1db4ca10df2abdda1b ] || exit 1
[ "$(g log -1 --format=%s rescued)" = "Add audit log" ] || exit 1
[ "$(g show rescued:audit.log)" = 'audit: enabled' ]
