#!/bin/bash
D=/home/labuser/work/day-18
o() { git -C "$D/origin.git" "$@"; }
r=refs/heads/release/1.2
o rev-parse -q --verify $r >/dev/null || exit 1
o merge-base --is-ancestor refs/heads/develop $r || exit 1
[ "$(o rev-parse $r)" != "$(o rev-parse refs/heads/develop)" ] || exit 1
[ "$(o show $r:VERSION)" = 1.2.0 ] || exit 1
o cat-file -e $r:cart.txt || exit 1
! o merge-base --is-ancestor $r refs/heads/main
