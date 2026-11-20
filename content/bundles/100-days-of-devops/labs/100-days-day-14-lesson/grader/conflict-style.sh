#!/bin/bash
R=/home/labuser/work/day-14/config
v=$(git -C "$R" config --local --get merge.conflictstyle) || exit 1
[ "$v" = diff3 ] || [ "$v" = zdiff3 ]
