#!/bin/bash
S=/home/labuser/work/day-10/greet.sh
[ -x "$S" ] || exit 1
[ "$("$S" 2>/dev/null)" = 'Hello, world!' ] || exit 1
[ "$("$S" Ada 2>/dev/null)" = 'Hello, Ada!' ] || exit 1
[ "$("$S" 'Mary Ann' 2>/dev/null)" = 'Hello, Mary Ann!' ] || exit 1
E=$(mktemp); trap 'rm -f "$E"' EXIT
out=$("$S" a b 2>"$E"); rc=$?
[ "$rc" = 2 ] && [ -z "$out" ] && [ -s "$E" ]
