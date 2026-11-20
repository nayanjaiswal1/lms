#!/bin/bash
O=/home/labuser/work/day-63/out
[ "$(grep -c '^maintenance=on$' $O/web1.txt 2>/dev/null)" = "1" ] || exit 1
[ "$(grep -c 'maintenance' $O/web2.txt 2>/dev/null)" = "0" ] || exit 1
[ "$(head -n1 $O/web1.txt)" = "web1 serves 80" ] || exit 1
[ "$(cat $O/web2.txt)" = "web2 serves 8081" ]
