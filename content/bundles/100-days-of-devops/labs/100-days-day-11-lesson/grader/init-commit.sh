#!/bin/bash
R=/home/labuser/work/day-11/shop
g() { git -C "$R" "$@"; }
[ "$(g rev-parse --show-toplevel 2>/dev/null)" = "$R" ] || exit 1
[ "$(g symbolic-ref --short HEAD 2>/dev/null)" = main ] || exit 1
[ "$(g rev-list --max-parents=0 HEAD | wc -l)" = 1 ] || exit 1
root=$(g rev-list --max-parents=0 HEAD)
[ "$(g log -1 --format=%s "$root")" = "Initial commit" ] || exit 1
[ "$(g ls-tree -r --name-only "$root" | sort | tr '\n' ' ')" = "README.md hello.sh " ] || exit 1
g show "$root:hello.sh" | grep -q 'hello from shop' || exit 1
g show "$root:README.md" | grep -q '^# Shop' || exit 1
[ -z "$(g status --porcelain)" ]
