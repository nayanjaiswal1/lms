#!/bin/bash
R=/home/labuser/work/day-14/config
g() { git -C "$R" "$@"; }
[ ! -f "$R/.git/MERGE_HEAD" ] || exit 1
for m in $(g rev-list --first-parent --merges refs/heads/main); do
  [ "$(g rev-parse "$m^2")" = 08ce7a277a8b8955775996e1a59deb270aefb863 ] || continue
  g merge-base --is-ancestor 0be520147df922bafef524405175c041385e8a01 "$m^1" || continue
  [ "$(g show "$m:app.conf" | tr '\n' ' ')" = "timeout=45 log=info cache=on retries=5 " ] || exit 1
  g grep -qE '^(<<<<<<<|=======|>>>>>>>|\|\|\|\|\|\|\|)' "$m" && exit 1
  exit 0
done
exit 1
