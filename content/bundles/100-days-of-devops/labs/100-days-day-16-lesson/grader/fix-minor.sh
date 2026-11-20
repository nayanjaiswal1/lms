#!/bin/bash
R=/home/labuser/work/day-16/greeter
g() { git -C "$R" "$@"; }
c=$(g log main --format=%H --grep='^Add farewell command$' -1)
[ -n "$c" ] || exit 1
! g rev-parse -q --verify refs/tags/v1.2.0 >/dev/null || exit 1
[ "$(g cat-file -t refs/tags/v1.1.0 2>/dev/null)" = tag ] || exit 1
[ "$(g rev-parse 'refs/tags/v1.1.0^{commit}')" = "$c" ]
