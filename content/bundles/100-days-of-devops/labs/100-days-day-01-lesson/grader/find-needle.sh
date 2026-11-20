#!/bin/bash
D=/home/labuser/work/day-01
[ -f "$D/found.txt" ] || exit 1
line=$(head -n1 "$D/found.txt" | tr -d '[:space:]')
[[ "$line" == /* ]] || exit 1
real=$(find "$D/maze" -name needle.txt -type f | head -n1)
[ -n "$real" ] && [ "$(realpath "$line")" = "$(realpath "$real")" ]
