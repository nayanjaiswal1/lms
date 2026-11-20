#!/bin/bash
f=/home/labuser/work/day-05/stopped.pid
[ -s "$f" ] || exit 1
p=$(tr -d '[:space:]' < "$f")
[[ "$p" =~ ^[0-9]+$ ]] || exit 1
[ "$(ps -o args= -p "$p" 2>/dev/null | sed 's/^ *//')" = "sleep 4000" ] || exit 1
[ "$(ps -o stat= -p "$p" | cut -c1)" = T ]
