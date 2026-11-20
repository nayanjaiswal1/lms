#!/bin/bash
D=/home/labuser/work/day-09
[ -s "$D/id_lab" ] && [ -s "$D/id_lab.pub" ] || exit 1
[ "$(stat -c %a "$D/id_lab")" = 600 ] || exit 1
ssh-keygen -l -f "$D/id_lab.pub" 2>/dev/null | grep -q 'ED25519' || exit 1
a=$(ssh-keygen -y -P '' -f "$D/id_lab" 2>/dev/null | cut -d' ' -f1,2) || exit 1
b=$(cut -d' ' -f1,2 "$D/id_lab.pub")
[ -n "$a" ] && [ "$a" = "$b" ]
