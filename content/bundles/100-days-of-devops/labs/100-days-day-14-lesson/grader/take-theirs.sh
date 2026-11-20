#!/bin/bash
R=/home/labuser/work/day-14/config
g() { git -C "$R" "$@"; }
[ ! -f "$R/.git/MERGE_HEAD" ] || exit 1
for m in $(g rev-list --first-parent --merges refs/heads/main); do
  [ "$(g rev-parse "$m^2")" = 655c18830ce988ad5edcf8b9ead00737844c31e7 ] || continue
  [ "$(g rev-parse "$m:deps.lock")" = "$(g rev-parse 655c18830ce988ad5edcf8b9ead00737844c31e7:deps.lock)" ] || exit 1
  [ "$(g show "$m:README.md" | tr '\n' ' ')" = "# Config  Dependencies are pinned in deps.lock. " ] || exit 1
  g grep -qE '^(<<<<<<<|=======|>>>>>>>)' "$m" && exit 1
  exit 0
done
exit 1
