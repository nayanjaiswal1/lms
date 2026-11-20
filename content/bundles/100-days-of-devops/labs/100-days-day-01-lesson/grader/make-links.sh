#!/bin/bash
D=/home/labuser/work/day-01
[ -L "$D/current" ] || exit 1
[ "$(realpath "$D/current")" = "$(realpath "$D/releases/v2")" ] || exit 1
[ -f "$D/report-link.txt" ] && [ ! -L "$D/report-link.txt" ] || exit 1
[ "$(stat -c %i "$D/report-link.txt")" = "$(stat -c %i "$D/data/report.txt")" ] || exit 1
[ "$(stat -c %h "$D/data/report.txt")" -ge 2 ]
