#!/bin/bash
R=/home/labuser/work/day-12/app
g() { git -C "$R" "$@"; }
main=$(g rev-parse refs/heads/main 2>/dev/null) || exit 1
[ "$main" = 2f5ad82f3edc2b70f31bc7b7dd05206b66a0ee3d ] || exit 1
f=$(g rev-parse refs/heads/feature/login 2>/dev/null) || exit 1
[ "$(g merge-base main feature/login)" = "$main" ] || exit 1
[ "$(g rev-list --count main..feature/login)" -ge 1 ] || exit 1
[ -n "$(g show feature/login:login.txt 2>/dev/null)" ] || exit 1
! g cat-file -e main:login.txt 2>/dev/null
