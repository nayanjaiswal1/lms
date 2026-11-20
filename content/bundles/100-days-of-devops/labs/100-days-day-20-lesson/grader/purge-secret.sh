#!/bin/bash
V=/home/labuser/work/day-20/vault
g() { git -C "$V" "$@"; }
[ -z "$(g log --all --format=%H -- secrets.env)" ] || exit 1
[ -z "$(g for-each-ref refs/original)" ] || exit 1
for s in 'API_KEY=hunter2' 'API_KEY=correct-horse'; do
  h=$(printf '%s\n' "$s" | g hash-object --stdin)
  ! g cat-file -e "$h" 2>/dev/null || exit 1
done
[ "$(g show refs/heads/main:app.conf)" = port=8080 ] || exit 1
g show refs/heads/main:deploy.sh >/dev/null || exit 1
g show refs/heads/main:README.md >/dev/null || exit 1
[ "$(g rev-list --count refs/heads/main)" -ge 3 ] || exit 1
g rev-parse -q --verify refs/tags/v1 >/dev/null || exit 1
g show refs/tags/v1:deploy.sh >/dev/null || exit 1
[ -z "$(g ls-tree -r --name-only refs/tags/v1 | grep -x secrets.env)" ]
