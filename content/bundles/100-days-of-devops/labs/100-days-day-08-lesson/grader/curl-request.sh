#!/bin/bash
D=/home/labuser/work/day-08
[ -s "$D/body.txt" ] && [ -s "$D/code.txt" ] || exit 1
[ "$(tr -d '[:space:]' < "$D/code.txt")" = 200 ] || exit 1
grep -qx "token=$(cat "$D/.token")" "$D/body.txt" || exit 1
grep -q '^GET /status HTTP' "$D/server.log"
