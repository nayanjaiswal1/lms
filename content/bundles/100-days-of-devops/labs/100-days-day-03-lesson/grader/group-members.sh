#!/bin/bash
D=/home/labuser/work/day-03
[ -f "$D/deploy-members.txt" ] || exit 1
gid=$(awk -F: '$1 == "deploy" {print $3}' "$D/etc-copy/group")
{ awk -F: -v g="$gid" '$4 == g {print $1}' "$D/etc-copy/passwd"
  awk -F: '$1 == "deploy" {print $4}' "$D/etc-copy/group" | tr ',' '\n'; } | grep . | sort -u > /tmp/.d03-want
[ -s /tmp/.d03-want ] && [ "$(cat /tmp/.d03-want)" = "$(grep . "$D/deploy-members.txt" | tr -d ' ')" ]
rc=$?; rm -f /tmp/.d03-want; exit $rc
