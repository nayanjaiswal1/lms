#!/bin/bash
R=/home/labuser/work/day-16/greeter
g() { git -C "$R" "$@"; }
tip=$(g rev-parse refs/heads/main)
brk=$(g log main --format=%H --grep='^Remove deprecated --shout flag$' -1)
[ -n "$brk" ] || exit 1
[ "$(g cat-file -t refs/tags/v2.0.0 2>/dev/null)" = tag ] || exit 1
[ "$(g rev-parse 'refs/tags/v2.0.0^{commit}')" = "$tip" ] || exit 1
[ "$(g show "$tip:VERSION")" = 2.0.0 ] || exit 1
g merge-base --is-ancestor "$brk" "$tip" || exit 1
[ -z "$(g status --porcelain)" ]
