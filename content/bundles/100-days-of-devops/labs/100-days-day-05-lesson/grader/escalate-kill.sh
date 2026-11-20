#!/bin/bash
D=/home/labuser/work/day-05
[ -s "$D/stubborn.pid" ] || exit 1
p=$(tr -d '[:space:]' < "$D/stubborn.pid")
st=$(ps -o stat= -p "$p" 2>/dev/null | cut -c1)
{ [ -z "$st" ] || [ "$st" = Z ]; } || exit 1
grep -qx "ignored TERM" "$D/stubborn.log"
