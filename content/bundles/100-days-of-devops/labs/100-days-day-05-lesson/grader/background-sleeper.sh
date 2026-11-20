#!/bin/bash
f=/home/labuser/work/day-05/sleeper.pid
[ -s "$f" ] || exit 1
p=$(tr -d '[:space:]' < "$f")
[[ "$p" =~ ^[0-9]+$ ]] || exit 1
st=$(ps -o stat= -p "$p" 2>/dev/null | cut -c1) || exit 1
[ -n "$st" ] && [ "$st" != Z ] && [ "$(ps -o args= -p "$p" | sed 's/^ *//')" = "sleep 3000" ]
