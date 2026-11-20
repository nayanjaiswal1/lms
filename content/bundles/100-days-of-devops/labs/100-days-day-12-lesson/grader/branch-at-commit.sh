#!/bin/bash
R=/home/labuser/work/day-12/app
g() { git -C "$R" "$@"; }
want=$(g log refs/heads/main --format=%H --grep='^Add health endpoint$' -1)
[ -n "$want" ] || exit 1
[ "$(g rev-parse refs/heads/release/1.0 2>/dev/null)" = "$want" ] || exit 1
[ "$(g symbolic-ref --short HEAD 2>/dev/null)" = main ] || exit 1
[ -z "$(g status --porcelain)" ]
