#!/bin/bash
D=/home/labuser/work/day-18
o() { git -C "$D/origin.git" "$@"; }
l() { git -C "$D/shop" "$@"; }
[ "$(o rev-list --parents -1 refs/heads/develop | wc -w)" = 3 ] || exit 1
[ "$(o log -1 --format=%s refs/heads/develop^1)" = "Add search" ] || exit 1
o cat-file -e refs/heads/develop:cart.txt || exit 1
! o rev-parse -q --verify refs/heads/feature/cart >/dev/null || exit 1
! l rev-parse -q --verify refs/heads/feature/cart >/dev/null || exit 1
! l rev-parse -q --verify refs/remotes/origin/feature/cart >/dev/null
