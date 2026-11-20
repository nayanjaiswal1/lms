#!/bin/bash
R=/home/labuser/work/day-20/calc
g() { git -C "$R" "$@"; }
[ "$(g rev-list --count cleanup-base..refs/heads/cleanup)" = 2 ] || exit 1
[ "$(g log --reverse --format=%s cleanup-base..refs/heads/cleanup | paste -sd'|')" = "Add power function|Add modulo function" ] || exit 1
[ "$(g rev-parse refs/heads/cleanup^{tree})" = a141d971ac23a84d66c1e24ceddb7ef1f4c118a3 ] || exit 1
g merge-base --is-ancestor cleanup-base refs/heads/cleanup || exit 1
g reflog show refs/heads/cleanup | grep -q 'rebase' || exit 1
[ ! -d "$R/.git/rebase-merge" ]
