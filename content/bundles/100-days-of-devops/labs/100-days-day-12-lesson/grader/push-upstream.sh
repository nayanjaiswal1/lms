#!/bin/bash
D=/home/labuser/work/day-12
g() { git -C "$D/app" "$@"; }
loc=$(g rev-parse refs/heads/feature/login 2>/dev/null) || exit 1
[ "$(git -C "$D/origin.git" rev-parse refs/heads/feature/login 2>/dev/null)" = "$loc" ] || exit 1
[ "$(g config --get branch.feature/login.remote)" = origin ] || exit 1
[ "$(g config --get branch.feature/login.merge)" = refs/heads/feature/login ]
