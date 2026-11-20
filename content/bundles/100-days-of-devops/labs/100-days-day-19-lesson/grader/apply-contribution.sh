#!/bin/bash
P=/home/labuser/work/day-19/project
g() { git -C "$P" "$@"; }
[ "$(g rev-parse --abbrev-ref HEAD)" = main ] || exit 1
c=$(g log main --author=alice@example.com --format=%H -1)
[ -n "$c" ] || exit 1
[ "$(g log -1 --format=%s "$c")" = "Add license" ] || exit 1
[ "$(g log -1 --format=%ce "$c")" = student@mindforge.dev ] || exit 1
g log -1 --format=%B "$c" | grep -qx 'Signed-off-by: Dev Student <student@mindforge.dev>' || exit 1
[ "$(g show "$c:LICENSE")" = "MIT License" ] || exit 1
[ ! -d "$P/.git/rebase-apply" ]
