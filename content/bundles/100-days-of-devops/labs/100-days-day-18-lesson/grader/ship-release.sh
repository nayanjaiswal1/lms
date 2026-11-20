#!/bin/bash
D=/home/labuser/work/day-18
o() { git -C "$D/origin.git" "$@"; }
m=$(o rev-parse refs/heads/main)
rel=$(o rev-parse refs/heads/release/1.2) || exit 1
[ "$(o rev-list --parents -1 "$m" | wc -w)" = 3 ] || exit 1
[ "$(o rev-parse "$m^2")" = "$rel" ] || exit 1
[ "$(o log -1 --format=%s "$m^1")" = "Add catalog" ] || exit 1
[ "$(o cat-file -t refs/tags/v1.2.0 2>/dev/null)" = tag ] || exit 1
[ "$(o rev-parse 'refs/tags/v1.2.0^{commit}')" = "$m" ] || exit 1
o merge-base --is-ancestor "$rel" refs/heads/develop
