#!/bin/bash
D=/home/labuser/work/day-19
P=$D/project
g() { git -C "$P" "$@"; }
bob=$(git -C "$D/bob.git" rev-parse refs/heads/retry-logic) || exit 1
[ "$(g rev-list --parents -1 refs/heads/main | wc -w)" = 3 ] || exit 1
[ "$(g rev-parse refs/heads/main^2)" = "$bob" ] || exit 1
[ "$(g log -1 --format=%ae "$bob")" = bob@example.com ] || exit 1
g show refs/heads/main:retry.sh >/dev/null || exit 1
[ -z "$(g status --porcelain)" ] || exit 1
[ -z "$(g remote | grep -x bob)" ]
