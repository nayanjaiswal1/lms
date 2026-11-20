#!/bin/bash
D=/home/labuser/work/day-03
[ -f "$D/login-users.txt" ] || exit 1
want=$(awk -F: '$3 >= 1000 && $7 !~ /(nologin|false)$/ && $1 != "nobody" {print $1}' "$D/etc-copy/passwd" | sort)
[ -n "$want" ] && [ "$want" = "$(grep . "$D/login-users.txt" | tr -d ' ')" ]
