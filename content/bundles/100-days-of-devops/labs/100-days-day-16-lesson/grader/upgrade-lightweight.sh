#!/bin/bash
R=/home/labuser/work/day-16/greeter
g() { git -C "$R" "$@"; }
c=$(g log main --format=%H --grep='^Fix greet typo$' -1)
[ -n "$c" ] || exit 1
[ "$(g cat-file -t refs/tags/v1.0.1 2>/dev/null)" = tag ] || exit 1
[ "$(g rev-parse 'refs/tags/v1.0.1^{commit}')" = "$c" ] || exit 1
[ -n "$(g for-each-ref --format='%(contents:subject)' refs/tags/v1.0.1)" ]
