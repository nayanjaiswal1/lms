#!/bin/bash
D=/home/labuser/work/day-19
P=$D/project
b=refs/heads/topic/greeting-fix
git -C "$P" rev-parse -q --verify $b >/dev/null || exit 1
n=$(git -C "$P" rev-list --count refs/remotes/origin/main..$b)
[ "$n" -ge 2 ] || exit 1
[ "$(ls "$D"/outgoing/*.patch 2>/dev/null | wc -l)" = "$n" ] || exit 1
git -C "$P" show $b:greeting.txt | grep -qx 'Hello, world' || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
git clone -q "$D/origin.git" "$T/c" >/dev/null 2>&1 || exit 1
cd "$T/c" || exit 1
git -c user.name=v -c user.email=v@example.com am -q "$D"/outgoing/*.patch >/dev/null 2>&1 || exit 1
[ "$(git rev-parse 'HEAD^{tree}')" = "$(git -C "$P" rev-parse "$b^{tree}")" ]
