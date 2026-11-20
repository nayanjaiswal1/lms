#!/bin/bash
R=/home/labuser/work/day-20/calc
g() { git -C "$R" "$@"; }
C=f85c5b271553887370965be92f78e6c7eb9f7fd3
TIP=729bf1bb3d9b71b465a1b228215b571690b640da
[ "$(g symbolic-ref --short HEAD)" = main ] || exit 1
g merge-base --is-ancestor "$TIP" refs/heads/main || exit 1
g merge-base --is-ancestor "$C" refs/heads/main || exit 1
[ -n "$(g log refs/heads/main --format=%H --grep="This reverts commit $C" -1)" ] || exit 1
[ -z "$(g status --porcelain)" ] || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
g archive refs/heads/main | tar -x -C "$T" || exit 1
bash "$T/test.sh"
