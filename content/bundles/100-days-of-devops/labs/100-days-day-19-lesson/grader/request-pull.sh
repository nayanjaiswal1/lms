#!/bin/bash
D=/home/labuser/work/day-19
P=$D/project
F=$D/fork.git
b=topic/greeting-fix
tip=$(git -C "$P" rev-parse refs/heads/$b) || exit 1
[ "$(git -C "$F" rev-parse refs/heads/$b 2>/dev/null)" = "$tip" ] || exit 1
f=$D/outgoing/pull-request.txt
base=$(git -C "$P" rev-parse refs/remotes/origin/main)
grep -q "The following changes since commit $base" "$f" || exit 1
grep -q "are available in the Git repository at" "$f" || exit 1
grep -q "$F" "$f" || exit 1
grep -q "$b" "$f" || exit 1
grep -q "$tip" "$f"
