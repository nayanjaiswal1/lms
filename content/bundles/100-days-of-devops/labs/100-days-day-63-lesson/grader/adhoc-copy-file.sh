#!/bin/bash
O=/home/labuser/work/day-63/out
[ "$(cat $O/web1.txt 2>/dev/null)" = "web1 serves 80" ] || exit 1
[ "$(cat $O/web2.txt 2>/dev/null)" = "web2 serves 8081" ] || exit 1
[ "$(stat -c %a $O/db 2>/dev/null)" = "750" ] && [ -d $O/db ] || exit 1
[ ! -e $O/db1.txt ]
