#!/bin/bash
R=/home/labuser/work/day-15/vault
g() { git -C "$R" "$@"; }
g log -1 --format=%s | grep -q '^Hotfix' || exit 1
[ "$(g log -1 --format=%s HEAD~1)" = "Add retry logic" ] || exit 1
[ "$(g show HEAD:VERSION)" = 1.0.1 ] || exit 1
! g show HEAD:app.py | grep -q 'wip: caching' || exit 1
[ -z "$(g stash list)" ] || exit 1
grep -q '^# wip: caching' "$R/app.py" || exit 1
[ "$(cat "$R/scratch.txt")" = 'scratch notes' ] || exit 1
g status --porcelain | grep -q '^ M app.py'
