#!/bin/bash
f=/home/labuser/work/day-01/fs.txt
[ -f "$f" ] || exit 1
shell=$(getent passwd labuser | cut -d: -f7)
ver=$(. /etc/os-release; echo "$VERSION_ID")
n=$(find /etc -mindepth 1 -maxdepth 1 -type d | wc -l)
grep -qxF "shell=$shell" "$f" || exit 1
grep -qxF "version=$ver" "$f" || exit 1
grep -qxF "etc_dirs=$n" "$f" || exit 1
[ "$(grep -c . "$f")" -eq 3 ]
