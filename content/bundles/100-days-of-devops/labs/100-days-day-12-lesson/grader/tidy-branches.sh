#!/bin/bash
R=/home/labuser/work/day-12/app
g() { git -C "$R" "$@"; }
g show-ref --verify -q refs/heads/hotfix/typo && exit 1
g show-ref --verify -q refs/heads/wip-tmp && exit 1
[ "$(g rev-parse refs/heads/feature/search 2>/dev/null)" = c31fc66a8c0c84a607953618040cdbe57d94a1ef ] || exit 1
[ "$(g rev-parse refs/heads/experiment/old 2>/dev/null)" = 80d4b5e1d7bfc34b0af4f9de20a69df8425f52b7 ] || exit 1
[ "$(g rev-parse refs/heads/main)" = 2f5ad82f3edc2b70f31bc7b7dd05206b66a0ee3d ]
