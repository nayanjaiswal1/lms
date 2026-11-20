#!/bin/bash
D=/home/labuser/work/day-02
[ -f "$D/.orig/app.conf" ] && [ -f "$D/app.conf" ] || exit 1
sed 's/^debug=true$/debug=false/; s/^port=8080$/port=9090/' "$D/.orig/app.conf" | diff -q - "$D/app.conf" >/dev/null
