#!/bin/bash
R=/home/labuser/work/day-14/config
g() { git -C "$R" "$@"; }
[ ! -d "$R/.git/rebase-merge" ] && [ ! -d "$R/.git/rebase-apply" ] || exit 1
p=$(g rev-parse refs/heads/feature/ports 2>/dev/null) || exit 1
[ "$p" != beaba5c106a1eb330b76c9552a64d81400dca7a3 ] || exit 1
g merge-base --is-ancestor refs/heads/main "$p" || exit 1
[ "$(g rev-list --count refs/heads/main..$p)" = 2 ] || exit 1
[ -z "$(g rev-list --merges refs/heads/main..$p)" ] || exit 1
[ "$(g log -2 --format=%s "$p" | tr '\n' '|')" = "Document ports|Add https listener|" ] || exit 1
[ "$(g show "$p:ports.conf" | tr '\n' ' ')" = "http=8080 https=8443 admin=9000 " ] || exit 1
g cat-file -e "$p:ports.md" || exit 1
! g grep -qE '^(<<<<<<<|=======|>>>>>>>|\|\|\|\|\|\|\|)' "$p"
