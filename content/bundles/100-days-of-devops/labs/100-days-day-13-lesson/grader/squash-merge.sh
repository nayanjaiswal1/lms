#!/bin/bash
R=/home/labuser/work/day-13/site
g() { git -C "$R" "$@"; }
[ "$(g rev-parse refs/heads/feature/c 2>/dev/null)" = 2c2ab0d9ce5e322526074d20d46eb06edea10004 ] || exit 1
[ "$(g log -1 --format=%s refs/heads/main)" = "Add search" ] || exit 1
[ "$(g rev-list --parents -1 refs/heads/main | wc -w)" = 2 ] || exit 1
! g merge-base --is-ancestor 2c2ab0d9ce5e322526074d20d46eb06edea10004 refs/heads/main || exit 1
[ "$(g show refs/heads/main:search.txt)" = "$(g show 2c2ab0d9ce5e322526074d20d46eb06edea10004:search.txt)" ] || exit 1
[ "$(g rev-list --parents -1 refs/heads/main~1 | wc -w)" = 3 ]
