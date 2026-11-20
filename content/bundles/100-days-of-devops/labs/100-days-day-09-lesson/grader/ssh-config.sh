#!/bin/bash
D=/home/labuser/work/day-09
c=$D/ssh_config
[ -s "$c" ] || exit 1
grep -qiE '^[[:space:]]*Host[[:space:]]+lab[[:space:]]*$' "$c" || exit 1
grep -qiE '^[[:space:]]*StrictHostKeyChecking[[:space:]]+(accept-new|yes)' "$c" || exit 1
grep -qiE '^[[:space:]]*UserKnownHostsFile[[:space:]]+'"$D"'/' "$c" || exit 1
! grep -qiE '^[[:space:]]*StrictHostKeyChecking[[:space:]]+(no|off)' "$c" || exit 1
out=$(ssh -F "$c" -o BatchMode=yes -o ConnectTimeout=5 lab 'echo connected-as-$(id -un)' 2>/dev/null) || exit 1
[ "$out" = connected-as-labuser ]
