#!/bin/bash
R=/home/labuser/work/day-13/site
g() { git -C "$R" "$@"; }
[ "$(g rev-parse refs/heads/feature/a 2>/dev/null)" = da353df167298ed16ac8626abf03d7f3c501b491 ] || exit 1
for m in $(g rev-list --first-parent --merges refs/heads/main); do
  [ "$(g rev-parse "$m^2")" = da353df167298ed16ac8626abf03d7f3c501b491 ] || continue
  g merge-base --is-ancestor 1f69cf280064cdfd0a5d68bafd607766eb0375be "$m^1" || continue
  g cat-file -e "$m:contact.html" && g cat-file -e "$m:about.html" && exit 0
done
exit 1
