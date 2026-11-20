#!/bin/bash
R=/home/labuser/work/day-11/shop
g() { git -C "$R" "$@"; }
[ "$(g rev-list --count HEAD 2>/dev/null)" = 2 ] || exit 1
[ "$(g log -1 --format=%s)" = "Add deploy script" ] || exit 1
[ "$(g ls-tree -r --name-only HEAD | sort | tr '\n' ' ')" = ".gitignore README.md deploy.sh hello.sh " ] || exit 1
g show HEAD:deploy.sh | grep -q 'deploying to' || exit 1
[ -f "$R/debug.log" ] && [ -f "$R/secrets.env" ] || exit 1
g check-ignore -q debug.log && g check-ignore -q secrets.env || exit 1
[ -z "$(g status --porcelain)" ] || exit 1
[ "$(g log --format=%s HEAD~1)" = "Initial commit" ]
