#!/bin/bash
D=/home/labuser/work/day-10
f=$D/build.sh
[ -x "$f" ] || exit 1
grep -q 'missing_cmd_xyz' "$f" && grep -q 'BUILD DONE' "$f" && grep -q 'RELEASE_NAME' "$f" || exit 1
# Case 1: variable is set, but the pipeline's first command is missing.
out=$(env -i PATH=/usr/bin:/bin RELEASE_NAME=v1 "$f" 2>/dev/null); rc=$?
[ "$rc" != 0 ] && ! grep -q 'BUILD DONE' <<<"$out" || exit 1
# Case 2: the pipeline works, but the variable is unset.
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
sed 's/^missing_cmd_xyz |/echo b |/; s#^D=.*#D='"$T"'#' "$f" > "$T/b.sh"; chmod +x "$T/b.sh"
out=$(env -i PATH=/usr/bin:/bin "$T/b.sh" 2>/dev/null); rc=$?
[ "$rc" != 0 ] && ! grep -q 'BUILD DONE' <<<"$out" || exit 1
# Sanity: with both problems absent it still works.
out=$(env -i PATH=/usr/bin:/bin RELEASE_NAME=v1 "$T/b.sh" 2>/dev/null)
[ "$out" = 'BUILD DONE' ]
