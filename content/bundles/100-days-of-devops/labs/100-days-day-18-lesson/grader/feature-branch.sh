#!/bin/bash
D=/home/labuser/work/day-18
o() { git -C "$D/origin.git" "$@"; }
s=$(o log develop --format=%H --grep='^Add search$' -1)
[ -n "$s" ] || exit 1
o rev-parse -q --verify refs/heads/feature/cart >/dev/null || exit 1
o merge-base --is-ancestor "$s" refs/heads/feature/cart || exit 1
o diff --name-only "$s" refs/heads/feature/cart | grep -qx cart.txt || exit 1
c="git -C $D/shop config --local --get"
[ "$($c branch.feature/cart.remote)" = origin ] || exit 1
[ "$($c branch.feature/cart.merge)" = refs/heads/feature/cart ] || exit 1
[ "$(git -C $D/shop rev-parse refs/heads/feature/cart)" = "$(o rev-parse refs/heads/feature/cart)" ]
