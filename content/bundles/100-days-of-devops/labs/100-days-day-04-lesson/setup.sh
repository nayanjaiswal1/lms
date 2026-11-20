#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-04
mkdir -p "$D/team-drop" "$D/inbox" "$D/bin-audit"
if [ ! -e "$D/.seeded" ]; then
  chmod 666 "$D/deploy.sh" "$D/secrets.env" "$D/public.html"; chmod 644 "$D/report.txt"
  chmod 755 "$D/team-drop" "$D/inbox"
  for n in backup-tool net-probe log-rotate disk-check mount-helper pw-change; do
    printf '#!/bin/sh\necho %s\n' "$n" > "$D/bin-audit/$n"
    chmod 755 "$D/bin-audit/$n"
  done
  # two random files get the setuid bit; one decoy gets setgid only (different bit, must not be listed)
  names=(backup-tool net-probe log-rotate disk-check mount-helper pw-change)
  i=$((RANDOM % 6)); j=$(( (i + 1 + RANDOM % 5) % 6 )); k=$(( (j + 1) % 6 )); [ "$k" = "$i" ] && k=$(( (k + 1) % 6 ))
  chmod 4755 "$D/bin-audit/${names[$i]}" "$D/bin-audit/${names[$j]}"
  chmod 2755 "$D/bin-audit/${names[$k]}"
  touch "$D/.seeded"
fi
