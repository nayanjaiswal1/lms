#!/bin/bash
f=/home/labuser/work/day-08/iface.txt
[ -s "$f" ] || exit 1
dev=$(ip -4 route show default | awk '{for(i=1;i<NF;i++) if($i=="dev"){print $(i+1); exit}}')
addr=$(ip -4 -o addr show dev "$dev" | awk '{print $4}' | head -1 | cut -d/ -f1)
[ -n "$dev" ] && [ -n "$addr" ] || exit 1
[ "$(tr -s '[:space:]' ' ' < "$f" | sed 's/^ //; s/ $//')" = "$dev $addr" ]
