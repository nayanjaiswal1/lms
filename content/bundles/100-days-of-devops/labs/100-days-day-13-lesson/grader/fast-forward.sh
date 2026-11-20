#!/bin/bash
R=/home/labuser/work/day-13/site
g() { git -C "$R" "$@"; }
[ "$(g rev-parse refs/heads/feature/ff 2>/dev/null)" = 1f69cf280064cdfd0a5d68bafd607766eb0375be ] || exit 1
g rev-list --first-parent refs/heads/main | grep -qx 1f69cf280064cdfd0a5d68bafd607766eb0375be || exit 1
g rev-list --first-parent refs/heads/main | grep -qx 55d8f73d7e41a6fe418357cb8379ed802c6097b7 || exit 1
[ "$(g rev-list --count 55d8f73d7e41a6fe418357cb8379ed802c6097b7..1f69cf280064cdfd0a5d68bafd607766eb0375be)" = 2 ] || exit 1
[ -z "$(g rev-list --merges 55d8f73d7e41a6fe418357cb8379ed802c6097b7..1f69cf280064cdfd0a5d68bafd607766eb0375be)" ]
