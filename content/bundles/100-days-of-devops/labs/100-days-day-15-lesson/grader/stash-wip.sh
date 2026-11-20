#!/bin/bash
R=/home/labuser/work/day-15/vault
g() { git -C "$R" "$@"; }
[ "$(g stash list | wc -l)" = 1 ] || exit 1
g stash list --format=%gs | grep -q 'wip: experiment' || exit 1
g show 'stash@{0}:app.py' | grep -q '^# wip: caching' || exit 1
[ "$(g show 'stash@{0}^3:scratch.txt' 2>/dev/null)" = 'scratch notes' ] || exit 1
[ -z "$(g status --porcelain)" ]
