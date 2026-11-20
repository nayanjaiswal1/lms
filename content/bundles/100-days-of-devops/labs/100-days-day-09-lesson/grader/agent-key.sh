#!/bin/bash
D=/home/labuser/work/day-09
[ -S "$D/agent.sock" ] || exit 1
fp=$(ssh-keygen -l -f "$D/id_lab.pub" | awk '{print $2}')
[ -n "$fp" ] || exit 1
SSH_AUTH_SOCK="$D/agent.sock" ssh-add -l 2>/dev/null | grep -qF "$fp"
