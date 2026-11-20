#!/bin/bash
D=/home/labuser/work/day-09
[ -s "$D/id_lab.pub" ] && [ -s "$D/hostkey" ] && [ -s "$D/authorized_keys" ] || exit 1
[ "$(stat -c %a "$D/hostkey")" = 600 ] || exit 1
[ "$(stat -c %a "$D/authorized_keys")" = 600 ] || exit 1
ssh-keygen -y -P '' -f "$D/hostkey" >/dev/null 2>&1 || exit 1
pub=$(cut -d' ' -f1,2 "$D/id_lab.pub")
grep -qxF -e "$pub" <(cut -d' ' -f1,2 "$D/authorized_keys") || exit 1
[ "$(ssh-keygen -y -P '' -f "$D/hostkey" | cut -d' ' -f1,2)" != "$pub" ] || exit 1
/usr/sbin/sshd -t -f "$D/sshd_config"
