#!/bin/bash
a=$(git config --global --get alias.lg) || exit 1
for f in --oneline --graph --decorate --all; do grep -q -- "$f" <<<"$a" || exit 1; done
out=$(git -C /home/labuser/work/day-11/legacy lg 2>/dev/null) || exit 1
[ "$(wc -l <<<"$out")" = 6 ] && head -1 <<<"$out" | grep -q '^\* ' && grep -q 'Add app skeleton' <<<"$out"
