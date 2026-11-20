#!/bin/bash
d=/home/labuser/work/day-04/team-drop
[ -d "$d" ] || exit 1
[ "$(stat -c %a "$d")" = 3770 ]
